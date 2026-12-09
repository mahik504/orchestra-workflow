package scheduler

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/mahik504/orchestra-workflow/runtime/internal/dispatch"
	"github.com/mahik504/orchestra-workflow/runtime/internal/runner"
)

// VerifierConfig configures deterministic backpressure checks run after worker iterations.
type VerifierConfig struct {
	Workspace      string
	Commands       []string
	RunFallow      bool
	Runner         runner.CommandRunner
	CommandTimeout time.Duration
}

// CompositeVerifier runs secret hygiene, explicit verification commands, and optional static checks.
type CompositeVerifier struct {
	cfg    VerifierConfig
	runner runner.CommandRunner
}

// NewCompositeVerifier constructs a deterministic backpressure Verifier.
func NewCompositeVerifier(cfg VerifierConfig) *CompositeVerifier {
	r := cfg.Runner
	if r == nil {
		r = runner.NewOSCommandRunner()
	}
	if cfg.CommandTimeout <= 0 {
		cfg.CommandTimeout = 2 * time.Minute
	}
	return &CompositeVerifier{cfg: cfg, runner: r}
}

// Verify runs deterministic checks and returns actionable findings on failure for Ralph retries.
func (v *CompositeVerifier) Verify(ctx context.Context, _ *TaskNode, res dispatch.ExecutionResult) (bool, string, error) {
	// 1. Secret / credential hygiene check on declared artifacts.
	for _, art := range res.Artifacts {
		if isSensitivePath(art) {
			return false, fmt.Sprintf("secret hygiene violation: worker touched sensitive path %q", art), nil
		}
	}

	// 2. Execute each configured verification command safely (no shell wrapper).
	var findings []string
	for _, rawCmd := range v.cfg.Commands {
		cmdStr := strings.TrimSpace(rawCmd)
		if cmdStr == "" {
			continue
		}
		if strings.ContainsAny(cmdStr, "|;&$`><") {
			return false, "", fmt.Errorf("verifier command contains prohibited shell characters: %q", cmdStr)
		}
		parts := strings.Fields(cmdStr)
		if len(parts) == 0 {
			continue
		}
		rr, err := v.runner.Run(ctx, runner.Command{
			Name:      parts[0],
			Args:      parts[1:],
			Dir:       v.cfg.Workspace,
			Timeout:   v.cfg.CommandTimeout,
			StripANSI: true,
		})
		if err != nil || rr == nil || rr.ExitCode != 0 {
			detail := ""
			if rr != nil {
				detail = trimOutput(rr.CombinedOutput, 1800)
			} else if err != nil {
				detail = err.Error()
			}
			findings = append(findings, fmt.Sprintf("command %q failed:\n%s", cmdStr, detail))
		}
	}

	// 3. Optional fallow static analysis for JS/TS repos when requested & installed on PATH.
	if v.cfg.RunFallow && v.cfg.Workspace != "" {
		if _, err := os.Stat(filepath.Join(v.cfg.Workspace, "package.json")); err == nil {
			if _, lpErr := v.runner.LookPath("fallow"); lpErr == nil {
				rr, fErr := v.runner.Run(ctx, runner.Command{
					Name:      "fallow",
					Args:      []string{"check", "--json"},
					Dir:       v.cfg.Workspace,
					Timeout:   v.cfg.CommandTimeout,
					StripANSI: true,
				})
				if fErr != nil || (rr != nil && rr.ExitCode != 0) {
					detail := ""
					if rr != nil {
						detail = trimOutput(rr.CombinedOutput, 1200)
					}
					findings = append(findings, "fallow static health check failed:\n"+detail)
				}
			}
		}
	}

	if len(findings) > 0 {
		return false, strings.Join(findings, "\n---\n"), nil
	}
	return true, "", nil
}

// WorkspaceSnapshot hashes file states to ensure RoleJudge tasks never mutate the workspace.
type WorkspaceSnapshot struct {
	hashes map[string]string
}

// CaptureWorkspaceSnapshot walks non-.git/.orchestra files and hashes contents cleanly.
func CaptureWorkspaceSnapshot(workspace string) (*WorkspaceSnapshot, error) {
	snap := &WorkspaceSnapshot{hashes: map[string]string{}}
	if strings.TrimSpace(workspace) == "" {
		return snap, nil
	}
	err := filepath.WalkDir(workspace, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		name := d.Name()
		if d.IsDir() && (name == ".git" || name == ".orchestra" || name == "node_modules") {
			return filepath.SkipDir
		}
		if d.IsDir() {
			return nil
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(workspace, p)
		sum := sha256.Sum256(raw)
		snap.hashes[filepath.ToSlash(rel)] = hex.EncodeToString(sum[:])
		return nil
	})
	return snap, err
}

// DetectMutations returns any added, removed, or edited relative file paths since the snapshot.
func (s *WorkspaceSnapshot) DetectMutations(workspace string) []string {
	if s == nil || strings.TrimSpace(workspace) == "" {
		return nil
	}
	after, err := CaptureWorkspaceSnapshot(workspace)
	if err != nil {
		return []string{"snapshot error: " + err.Error()}
	}
	var diffs []string
	for k, h := range after.hashes {
		if prev, ok := s.hashes[k]; !ok {
			diffs = append(diffs, "added:"+k)
		} else if prev != h {
			diffs = append(diffs, "modified:"+k)
		}
	}
	for k := range s.hashes {
		if _, ok := after.hashes[k]; !ok {
			diffs = append(diffs, "deleted:"+k)
		}
	}
	return diffs
}

func isSensitivePath(p string) bool {
	base := strings.ToLower(filepath.Base(strings.TrimSpace(p)))
	if base == ".env" || strings.HasPrefix(base, ".env.") || base == "id_rsa" || base == "id_ed25519" {
		return true
	}
	ext := strings.ToLower(filepath.Ext(base))
	return ext == ".pem" || ext == ".key" || ext == ".p12" || ext == ".jks"
}

func trimOutput(s string, maxChars int) string {
	s = strings.TrimSpace(s)
	if len(s) <= maxChars {
		return s
	}
	return s[:maxChars] + "\n... [truncated]"
}
