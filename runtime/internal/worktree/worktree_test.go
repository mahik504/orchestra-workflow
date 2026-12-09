package worktree

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func initTempGitRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	runGit(t, dir, "init")
	runGit(t, dir, "config", "user.name", "Orchestra Test")
	runGit(t, dir, "config", "user.email", "test@orchestra.local")
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("alpha\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.txt"), []byte("beta\n"), 0644); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", ".")
	runGit(t, dir, "commit", "-m", "init")
	return dir
}

func runGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
	}
	return string(out)
}

func TestWorktreeCreateSyncBackAndCleanup(t *testing.T) {
	repo := initTempGitRepo(t)
	mgr := NewManager(nil)
	ctx := context.Background()

	wt, err := mgr.Create(ctx, repo, "T-01")
	if err != nil {
		t.Fatalf("Create worktree: %v", err)
	}
	if !strings.Contains(wt.Path, filepath.Join(".orchestra", "worktrees")) {
		t.Fatalf("unexpected worktree path: %s", wt.Path)
	}
	if err := os.WriteFile(filepath.Join(wt.Path, "a.txt"), []byte("alpha-updated\n"), 0644); err != nil {
		t.Fatal(err)
	}
	// Main repo must remain untouched before SyncBack.
	mainA, _ := os.ReadFile(filepath.Join(repo, "a.txt"))
	if string(mainA) != "alpha\n" {
		t.Fatalf("main repo changed prematurely: %q", string(mainA))
	}

	changed, err := mgr.SyncBack(ctx, wt, []string{"a.txt"})
	if err != nil {
		t.Fatalf("SyncBack: %v", err)
	}
	if len(changed) != 1 || changed[0] != "a.txt" {
		t.Fatalf("changed = %v, want [a.txt]", changed)
	}
	afterA, _ := os.ReadFile(filepath.Join(repo, "a.txt"))
	if string(afterA) != "alpha-updated\n" {
		t.Fatalf("main repo not updated after SyncBack: %q", string(afterA))
	}

	if err := mgr.Cleanup(ctx, wt); err != nil {
		t.Fatalf("Cleanup: %v", err)
	}
	if _, err := os.Stat(wt.Path); !os.IsNotExist(err) {
		t.Fatalf("worktree dir still exists: %s", wt.Path)
	}
}

func TestWorktreeSyncBackBlocksUnownedWrite(t *testing.T) {
	repo := initTempGitRepo(t)
	mgr := NewManager(nil)
	ctx := context.Background()

	wt, err := mgr.Create(ctx, repo, "T-02")
	if err != nil {
		t.Fatalf("Create worktree: %v", err)
	}
	defer func() { _ = mgr.Cleanup(ctx, wt) }()

	_ = os.WriteFile(filepath.Join(wt.Path, "a.txt"), []byte("alpha-updated\n"), 0644)
	_ = os.WriteFile(filepath.Join(wt.Path, "b.txt"), []byte("unauthorized\n"), 0644)

	_, err = mgr.SyncBack(ctx, wt, []string{"a.txt"})
	if err == nil {
		t.Fatal("expected ownership boundary error for unowned b.txt")
	}
	afterB, _ := os.ReadFile(filepath.Join(repo, "b.txt"))
	if string(afterB) != "beta\n" {
		t.Fatalf("unowned file b.txt leaked into main repo: %q", string(afterB))
	}
}

func TestWorktreeRejectsTraversalTaskID(t *testing.T) {
	repo := initTempGitRepo(t)
	mgr := NewManager(nil)
	if _, err := mgr.Create(context.Background(), repo, "../escape"); err == nil {
		t.Fatal("expected traversal task id to fail")
	}
}
