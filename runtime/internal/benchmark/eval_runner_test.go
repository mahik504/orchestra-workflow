package benchmark

import (
	"context"
	"path/filepath"
	"testing"
)

func TestEvalRunnerDryRunIsolatesHomesAndBuildsSummary(t *testing.T) {
	fixDir := filepath.Join("..", "..", "benchmarks", "fixtures", "t3-debug")
	rep, err := RunPairedEval(context.Background(), EvalConfig{
		FixtureID:  "t3-debug",
		FixtureDir: fixDir,
		Trials:     2,
		DryRun:     true,
		Host:       "codex",
	})
	if err != nil {
		t.Fatalf("RunPairedEval dry-run: %v", err)
	}
	if rep.FixtureID != "t3-debug" || len(rep.Trials) != 2 {
		t.Fatalf("unexpected report: %+v", rep)
	}
	if rep.Claim != ClaimNone {
		t.Fatalf("dry-run with <3 live trials must keep ClaimNone, got %s", rep.Claim)
	}
	if rep.Promoted {
		t.Fatal("dry-run must never promote a skill")
	}
	for _, tr := range rep.Trials {
		if !tr.BaselineIsolated {
			t.Fatalf("trial %d missing isolated HOME", tr.Trial)
		}
	}
}
