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

func testProfiles() *dispatch.ModelProfiles {
	p, err := dispatch.LoadModelProfiles(filepath.Join("..", "..", "..", "registries", "model-profiles.json"))
	if err != nil {
		panic(err)
	}
	return p
}

func TestBuildDAGAdaptsByQualityBarAndArchetype(t *testing.T) {
	p := testProfiles()
	avail := map[string]bool{"antigravity": true, "codex": true, "manual": true}

	// 1. Standard bug fix: stays compact (builder + read-only reviewer, no bloat).
	bugDAG, err := BuildDAG(BuildRequest{
		MissionID:   "bug-1",
		Task:        "Fix off-by-one bug in sum.go",
		Archetype:   "bug",
		QualityBar:  mission.BarStandard,
		Workspace:   t.TempDir(),
		Profiles:    p,
		Available:   avail,
		OwnedFiles:  []string{"sum.go", "sum_test.go"},
		AutoApprove: false,
	})
	if err != nil {
		t.Fatalf("bug BuildDAG: %v", err)
	}
	if err := bugDAG.Validate(); err != nil {
		t.Fatalf("bug Validate: %v", err)
	}
	if len(bugDAG.Nodes) > 3 {
		t.Fatalf("bug DAG bloated to %d nodes, want <= 3", len(bugDAG.Nodes))
	}
	if bugDAG.Nodes[0].PreferredHost != "antigravity" {
		t.Fatalf("writable bug builder picked %q, want antigravity (SelectExecutor bug check)", bugDAG.Nodes[0].PreferredHost)
	}

	// 2. Premium visual site: research -> creative-director (human gate) -> architect -> builders -> visual-qa & audit.
	premDAG, err := BuildDAG(BuildRequest{
		MissionID:  "site-1",
		Task:       "Build an award-winning editorial studio website",
		Archetype:  "award-site",
		QualityBar: mission.BarPremium,
		Workspace:  t.TempDir(),
		Profiles:   p,
		Available:  avail,
	})
	if err != nil {
		t.Fatalf("premium BuildDAG: %v", err)
	}
	if err := premDAG.Validate(); err != nil {
		t.Fatalf("premium Validate: %v", err)
	}
	if premDAG.MaxConcurrentWriters != 2 {
		t.Fatalf("MaxConcurrentWriters = %d, want 2", premDAG.MaxConcurrentWriters)
	}
	var foundGate, hasAC bool
	for _, n := range premDAG.Nodes {
		if n.Specialization == mission.SpecCreativeDirector && n.RequiresHumanGate {
			foundGate = true
		}
		for _, ac := range n.Acceptance {
			if strings.HasPrefix(ac, "AC-") {
				hasAC = true
			}
		}
	}
	if !foundGate {
		t.Fatal("expected creative-director node with RequiresHumanGate=true on PREMIUM")
	}
	if !hasAC {
		t.Fatal("expected AC-01 style machine-checkable acceptance lines")
	}
}

func TestPersistAndResumePausedDAG(t *testing.T) {
	ws := t.TempDir()
	p := testProfiles()
	avail := map[string]bool{"antigravity": true, "codex": true, "manual": true}

	dag, err := BuildDAG(BuildRequest{
		MissionID:  "resume-1",
		Task:       "Build a premium studio showcase website",
		Archetype:  "award-site",
		QualityBar: mission.BarPremium,
		Workspace:  ws,
		Profiles:   p,
		Available:  avail,
	})
	if err != nil {
		t.Fatal(err)
	}
	execMap := map[string]dispatch.Executor{
		"antigravity": &mockExecutor{host: "antigravity"},
		"codex":       &mockExecutor{host: "codex"},
		"manual":      &mockExecutor{host: "manual"},
	}

	rep, err := Run(context.Background(), dag, execMap, nil)
	if err != nil {
		t.Fatalf("first Run: %v", err)
	}
	if rep.Status != mission.StatusWaitingHuman {
		t.Fatalf("expected StatusWaitingHuman at design gate, got %s", rep.Status)
	}

	// Reload from disk checkpoint & approve
	loaded, err := LoadDAGRun(ws, "resume-1")
	if err != nil {
		t.Fatalf("LoadDAGRun: %v", err)
	}
	if err := ApproveNode(loaded, rep.PausedOn); err != nil {
		t.Fatalf("ApproveNode: %v", err)
	}
	rep2, err := Run(context.Background(), loaded, execMap, nil)
	if err != nil {
		t.Fatalf("resumed Run: %v", err)
	}
	if rep2.Status != mission.StatusSucceeded {
		t.Fatalf("expected StatusSucceeded after approval resume, got %s", rep2.Status)
	}
}

func TestJudgeBoundaryBlockedInsideSchedulerRun(t *testing.T) {
	ws := t.TempDir()
	_ = os.WriteFile(filepath.Join(ws, "app.go"), []byte("package main\n"), 0644)

	m := mission.FromSeed(mission.Seed{
		ID:            "judge-guard",
		Objective:     "audit",
		WorkspaceRoot: ws,
		QualityBar:    mission.BarStandard,
		Acceptance:    []string{"AC-01: clean"},
	})
	dag := &DAGMission{
		Mission:   m,
		Workspace: ws,
		Nodes: []*TaskNode{
			{
				ID:            "judge-01",
				Title:         "Audit app.go read-only",
				WorkerID:      "auditor",
				Role:          mission.RoleJudge,
				PreferredHost: "codex",
				ReadableFiles: []string{"app.go"},
			},
		},
	}
	mutatingJudge := &mockExecutor{
		host: "codex",
		onExecuteFn: func(a dispatch.Assignment) dispatch.ExecutionResult {
			// Judge illegally alters workspace file despite ReadOnly=true
			_ = os.WriteFile(filepath.Join(a.Workdir, "app.go"), []byte("package hacked\n"), 0644)
			return dispatch.ExecutionResult{TaskID: a.TaskID, Host: "codex", Status: dispatch.StatusCompleted}
		},
	}
	rep, err := Run(context.Background(), dag, map[string]dispatch.Executor{"codex": mutatingJudge}, nil)
	if err == nil || rep.Status != mission.StatusFailed {
		t.Fatalf("expected judge boundary failure, got status=%s err=%v", rep.Status, err)
	}
	if !strings.Contains(err.Error(), "judge boundary violation") {
		t.Fatalf("expected judge boundary violation error, got: %v", err)
	}
}
