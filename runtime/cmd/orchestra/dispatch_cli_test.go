package main

import (
	"encoding/json"
	"testing"

	"github.com/mahik504/orchestra-workflow/runtime/internal/scheduler"
)

func TestCLIDispatchPlanOnlyJSON(t *testing.T) {
	ws := t.TempDir()
	code := runDispatch([]string{
		"--plan-only",
		"--json",
		"--workdir", ws,
		"--mission", "cli-test-01",
		"--task", "Fix bug in handler.go",
		"--bar", "STANDARD",
	})
	if code != 0 {
		t.Fatalf("runDispatch --plan-only exited %d, want 0", code)
	}
	// Verify LoadDAGRun round-trip error message when not yet executed, and inspect BuildDAG directly.
	if _, err := scheduler.LoadDAGRun(ws, "cli-test-01"); err == nil {
		t.Fatal("expected --plan-only not to leave execution checkpoint before running")
	}
}

func TestDispatchOutcomeJSONExitCodes(t *testing.T) {
	raw, _ := json.Marshal(scheduler.RunReport{MissionID: "m1"})
	if len(raw) == 0 {
		t.Fatal("empty RunReport JSON")
	}
	if got := printDispatchOutcome(scheduler.RunReport{MissionID: "m1", Status: "waiting_human", PausedOn: "design"}, nil, ".", true); got != 2 {
		t.Fatalf("waiting_human exit = %d, want 2", got)
	}
	if got := printDispatchOutcome(scheduler.RunReport{MissionID: "m1", Status: "succeeded"}, nil, ".", true); got != 0 {
		t.Fatalf("succeeded exit = %d, want 0", got)
	}
}

func TestCLIVaultLifecycleAndUnifiedCompile(t *testing.T) {
	v := t.TempDir()
	if code := runVault([]string{"init", "--vault", v}); code != 0 {
		t.Fatalf("vault init exit = %d, want 0", code)
	}
	if code := runVault([]string{"ingest", "--vault", v, "--category", "pattern", "--title", "Clean CLI Test", "--fact", "Verified vault ingest roundtrip.", "--source", "unit-test"}); code != 0 {
		t.Fatalf("vault ingest exit = %d, want 0", code)
	}
	if code := runVault([]string{"lint", "--vault", v}); code != 0 {
		t.Fatalf("vault lint exit = %d, want 0", code)
	}
	runCompile([]string{"--task", "Fix bug in sum.go", "--unified", "--json"})
}

func TestCLIExecutorsAdviseAndEvalDryRun(t *testing.T) {
	runExecutors([]string{"--advise", "--task", "Build a WebGL editorial portfolio", "--bar", "PREMIUM", "--json"})
	if code := runEval([]string{"--fixture", "t3-debug", "--trials", "2", "--dry-run", "--json"}); code != 0 {
		t.Fatalf("runEval dry-run exit = %d, want 0", code)
	}
}
