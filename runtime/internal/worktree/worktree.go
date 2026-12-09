package worktree

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/mahik504/orchestra-workflow/runtime/internal/runner"
)

var (
	ErrInvalidTaskID      = errors.New("invalid task id for worktree")
	ErrOwnershipViolation = errors.New("worker modified files outside OwnedFiles")
)

var validTaskID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)

// Worktree tracks an isolated git worktree checked out for one builder task.
type Worktree struct {
	RepoRoot string `json:"repo_root"`
	TaskID   string `json:"task_id"`
	Branch   string `json:"branch"`
	Path     string `json:"path"`
}

// Manager creates, validates, merges back, and cleans up git worktrees.
type Manager struct {
	Runner runner.CommandRunner
}

// NewManager initializes a Manager with the default OS runner when nil is passed.
func NewManager(cmdRunner runner.CommandRunner) *Manager {
	if cmdRunner == nil {
		cmdRunner = runner.NewOSCommandRunner()
	}
	return &Manager{Runner: cmdRunner}
}

// IsGitRepo reports whether workspace has a valid git top-level tree.
func (m *Manager) IsGitRepo(ctx context.Context, workspace string) bool {
	rr, err := m.Runner.Run(ctx, runner.Command{
		Name: "git",
		Args: []string{"rev-parse", "--show-toplevel"},
		Dir:  workspace,
	})
	return err == nil && rr != nil && rr.ExitCode == 0
}

// Create provisions an isolated git worktree under <repo>/.orchestra/worktrees/<taskID>.
func (m *Manager) Create(ctx context.Context, repoRoot, taskID string) (*Worktree, error) {
	id := strings.TrimSpace(taskID)
	if !validTaskID.MatchString(id) || strings.Contains(id, "..") {
		return nil, fmt.Errorf("%w: %q", ErrInvalidTaskID, taskID)
	}
	absRoot, err := filepath.Abs(repoRoot)
	if err != nil {
		return nil, err
	}
	wtBase := filepath.Join(absRoot, ".orchestra", "worktrees")
	if err := os.MkdirAll(wtBase, 0755); err != nil {
		return nil, err
	}
	wtPath := filepath.Join(wtBase, id)
	branch := "orchestra/wt-" + strings.ToLower(id)

	// Clean any leftover worktree with the same task ID first.
	_, _ = m.Runner.Run(ctx, runner.Command{
		Name: "git",
		Args: []string{"worktree", "remove", "--force", wtPath},
		Dir:  absRoot,
	})
	_, _ = m.Runner.Run(ctx, runner.Command{
		Name: "git",
		Args: []string{"branch", "-D", branch},
		Dir:  absRoot,
	})

	rr, err := m.Runner.Run(ctx, runner.Command{
		Name: "git",
		Args: []string{"worktree", "add", "-b", branch, wtPath, "HEAD"},
		Dir:  absRoot,
	})
	if err != nil || rr == nil || rr.ExitCode != 0 {
		msg := ""
		if rr != nil {
			msg = strings.TrimSpace(rr.CombinedOutput)
		}
		return nil, fmt.Errorf("git worktree add failed: %v %s", err, msg)
	}
	return &Worktree{
		RepoRoot: absRoot,
		TaskID:   id,
		Branch:   branch,
		Path:     wtPath,
	}, nil
}

// ChangedFiles lists paths modified, added, or untracked inside the isolated worktree.
func (m *Manager) ChangedFiles(ctx context.Context, wt *Worktree) ([]string, error) {
	if wt == nil {
		return nil, fmt.Errorf("nil worktree")
	}
	rr, err := m.Runner.Run(ctx, runner.Command{
		Name: "git",
		Args: []string{"status", "--porcelain", "--untracked-files=all"},
		Dir:  wt.Path,
	})
	if err != nil || rr == nil || rr.ExitCode != 0 {
		return nil, fmt.Errorf("git status in worktree failed: %v", err)
	}
	var changed []string
	for _, line := range strings.Split(rr.Stdout, "\n") {
		line = strings.TrimRight(line, "\r\n")
		if len(line) < 4 {
			continue
		}
		rel := strings.TrimSpace(line[3:])
		if idx := strings.Index(rel, " -> "); idx >= 0 {
			rel = rel[idx+4:]
		}
		rel = strings.Trim(rel, `"`)
		rel = filepath.ToSlash(filepath.Clean(rel))
		if rel != "" && rel != "." {
			changed = append(changed, rel)
		}
	}
	return changed, nil
}

// SyncBack enforces OwnedFiles scope (when non-empty) and copies owned changes cleanly back to RepoRoot.
func (m *Manager) SyncBack(ctx context.Context, wt *Worktree, ownedFiles []string) ([]string, error) {
	changed, err := m.ChangedFiles(ctx, wt)
	if err != nil {
		return nil, err
	}
	if len(changed) == 0 {
		return nil, nil
	}
	if len(ownedFiles) > 0 {
		for _, ch := range changed {
			if !matchesOwned(ch, ownedFiles) {
				return nil, fmt.Errorf("%w: %s (owned: %v)", ErrOwnershipViolation, ch, ownedFiles)
			}
		}
	}
	for _, rel := range changed {
		src := filepath.Join(wt.Path, filepath.FromSlash(rel))
		dst := filepath.Join(wt.RepoRoot, filepath.FromSlash(rel))
		if !isWithin(wt.RepoRoot, dst) || !isWithin(wt.Path, src) {
			return nil, fmt.Errorf("unsafe path escapes repository: %s", rel)
		}
		info, statErr := os.Stat(src)
		if os.IsNotExist(statErr) {
			_ = os.Remove(dst)
			continue
		}
		if statErr != nil {
			return nil, statErr
		}
		if info.IsDir() {
			continue
		}
		if err := copyFile(src, dst, info.Mode()); err != nil {
			return nil, err
		}
	}
	return changed, nil
}

// Cleanup removes the worktree directory and temporary branch without disturbing main branch history.
func (m *Manager) Cleanup(ctx context.Context, wt *Worktree) error {
	if wt == nil {
		return nil
	}
	rr, err := m.Runner.Run(ctx, runner.Command{
		Name: "git",
		Args: []string{"worktree", "remove", "--force", wt.Path},
		Dir:  wt.RepoRoot,
	})
	_ = os.RemoveAll(wt.Path)
	_, _ = m.Runner.Run(ctx, runner.Command{
		Name: "git",
		Args: []string{"branch", "-D", wt.Branch},
		Dir:  wt.RepoRoot,
	})
	if err != nil && (rr == nil || rr.ExitCode != 0) {
		return fmt.Errorf("git worktree cleanup %s: %v", wt.TaskID, err)
	}
	return nil
}

func matchesOwned(rel string, owned []string) bool {
	norm := strings.ToLower(filepath.ToSlash(filepath.Clean(rel)))
	for _, pattern := range owned {
		p := strings.ToLower(strings.TrimSuffix(filepath.ToSlash(filepath.Clean(pattern)), "/"))
		if p == "" || p == "." {
			continue
		}
		if norm == p || strings.HasPrefix(norm, p+"/") {
			return true
		}
	}
	return false
}

func isWithin(base, target string) bool {
	rel, err := filepath.Rel(base, target)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func copyFile(src, dst string, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp, err := os.CreateTemp(filepath.Dir(dst), ".wt-sync-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()
	if _, err := io.Copy(tmp, in); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	_ = os.Chmod(tmpName, mode)
	if err := os.Rename(tmpName, dst); err != nil {
		return err
	}
	cleanup = false
	return nil
}
