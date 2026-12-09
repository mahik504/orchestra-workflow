package scheduler

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mahik504/orchestra-workflow/runtime/internal/dispatch"
	"github.com/mahik504/orchestra-workflow/runtime/internal/mission"
)

func TestCommandVerifierPassAndFailFeedback(t *testing.T) {
	dir := t.TempDir()
	// Valid Go module verify check
	_ = os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/chk\n\ngo 1.22\n"), 0644)
	_ = os.WriteFile(filepath.Join(dir, "sum.go"), []byte("package chk\nfunc Sum(a, b int) int { return a + b }\n"), 0644)
	_ = os.WriteFile(filepath.Join(dir, "sum_test.go"), []byte("package chk\nimport \"testing\"\nfunc TestSum(t *testing.T){ if Sum(1,2)!=3 { t.Fatal(\"bad\") } }\n"), 0644)

	v := NewCompositeVerifier(VerifierConfig{
		Workspace: dir,
		Commands:  []string{"go test ./..."},
	})
	ok, findings, err := v.Verify(context.Background(), &TaskNode{ID: "B-1", Role: mission.RoleBuilder}, dispatch.ExecutionResult{Status: dispatch.StatusCompleted})
	if err != nil || !ok {
		t.Fatalf("expected verifier pass, got ok=%v err=%v findings=%s", ok, err, findings)
	}

	// Break test and verify clear backpressure findings
	_ = os.WriteFile(filepath.Join(dir, "sum.go"), []byte("package chk\nfunc Sum(a, b int) int { return a - b }\n"), 0644)
	ok, findings, err = v.Verify(context.Background(), &TaskNode{ID: "B-1", Role: mission.RoleBuilder}, dispatch.ExecutionResult{Status: dispatch.StatusCompleted})
	if err != nil || ok {
		t.Fatalf("expected verifier failure on broken Sum, got ok=%v err=%v", ok, err)
	}
	if !strings.Contains(findings, "FAIL") {
		t.Fatalf("expected test failure output in findings, got: %s", findings)
	}

	// Reject shell metacharacters
	badV := NewCompositeVerifier(VerifierConfig{
		Workspace: dir,
		Commands:  []string{"go test ./...; echo pwned"},
	})
	if _, _, err := badV.Verify(context.Background(), &TaskNode{ID: "B-1", Role: mission.RoleBuilder}, dispatch.ExecutionResult{}); err == nil {
		t.Fatal("expected shell operator command to be rejected")
	}
}

func TestCompositeVerifierBlocksSecretArtifacts(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, ".env"), []byte("API_KEY=secret\n"), 0644)

	v := NewCompositeVerifier(VerifierConfig{Workspace: dir})
	ok, findings, err := v.Verify(context.Background(), &TaskNode{ID: "B-1", Role: mission.RoleBuilder}, dispatch.ExecutionResult{
		Status:    dispatch.StatusCompleted,
		Artifacts: []string{".env"},
	})
	if err != nil || ok {
		t.Fatalf("expected verifier to fail on .env artifact, ok=%v err=%v", ok, err)
	}
	if !strings.Contains(strings.ToLower(findings), ".env") {
		t.Fatalf("expected .env mention in findings, got %s", findings)
	}
}

func TestJudgeBoundaryGuardDetectsModifiedWorkspace(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "app.txt"), []byte("clean\n"), 0644)

	guard, err := CaptureWorkspaceSnapshot(dir)
	if err != nil {
		t.Fatal(err)
	}
	// Judge illegally mutates file in workspace
	_ = os.WriteFile(filepath.Join(dir, "app.txt"), []byte("mutated-by-judge\n"), 0644)
	diff := guard.DetectMutations(dir)
	if len(diff) == 0 {
		t.Fatal("expected DetectMutations to report mutated file app.txt")
	}
}
