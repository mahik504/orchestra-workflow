package dispatch

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mahik504/orchestra-workflow/runtime/internal/mission"
	"github.com/mahik504/orchestra-workflow/runtime/internal/runner"
)

type fakeRunner struct {
	lookPathFn func(string) (string, error)
	runFn      func(context.Context, runner.Command) (*runner.RunResult, error)
	lastCmd    runner.Command
}

func (f *fakeRunner) LookPath(file string) (string, error) {
	if f.lookPathFn != nil {
		return f.lookPathFn(file)
	}
	return "/usr/local/bin/" + file, nil
}

func (f *fakeRunner) Run(ctx context.Context, cmd runner.Command) (*runner.RunResult, error) {
	f.lastCmd = cmd
	if f.runFn != nil {
		return f.runFn(ctx, cmd)
	}
	return &runner.RunResult{Command: cmd.Name, Args: cmd.Args, ExitCode: 0, Stdout: `{"status":"ok"}`}, nil
}

func TestCodexExecutorEnforcesJudgeReadOnly(t *testing.T) {
	fr := &fakeRunner{}
	ex := NewCodexExecutor(fr)
	m := mission.FromSeed(mission.Seed{
		ID: "dm", Objective: "Audit implementation", DeclaredType: "DESIGN",
		Acceptance: []string{"clean audit"}, QualityBar: mission.BarPremium,
	})
	cap, _, err := mission.Compile(mission.CompileRequest{
		Mission: m, TaskID: "DM-007", WorkerID: "judge-01", Role: mission.RoleJudge,
		Files: []string{"src/app.tsx"},
	})
	if err != nil {
		t.Fatal(err)
	}
	res, err := ex.Execute(context.Background(), Assignment{
		MissionID: "dm",
		TaskID:    "DM-007",
		WorkerID:  "judge-01",
		Prompt:    "Audit src/app.tsx",
		Workdir:   t.TempDir(),
		ReadOnly:  false, // intentionally attempt writable flag; judge capsule must override to read-only
		Capsule:   cap,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != StatusCompleted {
		t.Fatalf("status=%s", res.Status)
	}
	joined := strings.Join(fr.lastCmd.Args, " ")
	if !strings.Contains(joined, "--sandbox read-only") {
		t.Fatalf("expected --sandbox read-only in args, got %s", joined)
	}
}

func TestAntigravityExecutorFallsBackToManualWhenMissing(t *testing.T) {
	fr := &fakeRunner{
		lookPathFn: func(string) (string, error) { return "", runner.ErrCommandNotFound },
	}
	ex := NewAntigravityExecutor(fr)
	tmp := t.TempDir()
	res, err := ex.Execute(context.Background(), Assignment{
		MissionID: "dm",
		TaskID:    "DM-002",
		WorkerID:  "creative-01",
		Model:     "Claude Opus",
		Prompt:    "Create DESIGN.md",
		Workdir:   tmp,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != StatusAwaitingOperator || res.ManualPacket == "" {
		t.Fatalf("expected manual fallback awaiting_operator, got %+v", res)
	}
	if _, err := os.Stat(res.ManualPacket); err != nil {
		t.Fatalf("missing manual packet %s: %v", res.ManualPacket, err)
	}
}

func TestLoadModelProfilesAndSelect(t *testing.T) {
	p, err := LoadModelProfiles(filepath.Join("..", "..", "..", "registries", "model-profiles.json"))
	if err != nil {
		t.Fatal(err)
	}
	if p.MaxConcurrentWriters != 2 {
		t.Fatalf("expected max_concurrent_writers=2, got %d", p.MaxConcurrentWriters)
	}
	host, readonly := p.SelectExecutor("security-high", "engineering-auditor", map[string]bool{"codex": true, "manual": true})
	if host != "codex" || !readonly {
		t.Fatalf("unexpected selection host=%s readonly=%v", host, readonly)
	}
	fallback, _ := p.SelectExecutor("security-high", "engineering-auditor", map[string]bool{"manual": true})
	if fallback != "manual" {
		t.Fatalf("expected manual fallback, got %s", fallback)
	}
}
