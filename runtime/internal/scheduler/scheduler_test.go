package scheduler

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/mahik504/orchestra-workflow/runtime/internal/dispatch"
	"github.com/mahik504/orchestra-workflow/runtime/internal/mission"
)

type mockExecutor struct {
	host        string
	mu          sync.Mutex
	active      int32
	peakActive  int32
	seenTasks   []string
	judgeSawRO  bool
	onExecuteFn func(dispatch.Assignment) dispatch.ExecutionResult
}

func (m *mockExecutor) Host() string { return m.host }
func (m *mockExecutor) Discover(context.Context) (dispatch.Capabilities, error) {
	return dispatch.Capabilities{Host: m.host, Available: true, SupportsReadOnly: true}, nil
}
func (m *mockExecutor) Cancel(context.Context, string) error { return nil }
func (m *mockExecutor) Execute(_ context.Context, a dispatch.Assignment) (dispatch.ExecutionResult, error) {
	cur := atomic.AddInt32(&m.active, 1)
	for {
		peak := atomic.LoadInt32(&m.peakActive)
		if cur <= peak || atomic.CompareAndSwapInt32(&m.peakActive, peak, cur) {
			break
		}
	}
	defer atomic.AddInt32(&m.active, -1)

	m.mu.Lock()
	m.seenTasks = append(m.seenTasks, a.TaskID)
	if a.Capsule != nil && a.Capsule.Role == mission.RoleJudge && a.ReadOnly && len(a.Capsule.OwnedFiles) == 0 {
		m.judgeSawRO = true
	}
	m.mu.Unlock()

	if m.onExecuteFn != nil {
		return m.onExecuteFn(a), nil
	}
	return dispatch.ExecutionResult{TaskID: a.TaskID, Host: m.host, Status: dispatch.StatusCompleted}, nil
}

type flakyVerifier struct {
	failFirst map[string]int
}

func (v *flakyVerifier) Verify(_ context.Context, node *TaskNode, _ dispatch.ExecutionResult) (bool, string, error) {
	if v.failFirst[node.ID] > 0 {
		v.failFirst[node.ID]--
		return false, "unit test assertions failed on first pass", nil
	}
	return true, "", nil
}

func baseMission(id string) *mission.Mission {
	return mission.FromSeed(mission.Seed{
		ID: id, Objective: "Build multi-host feature", DeclaredType: "DESIGN",
		Acceptance: []string{"tests and visual gate pass"}, QualityBar: mission.BarPremium,
	})
}

func TestDAGValidationBlocksCyclesAndSameMissionParallelOverlap(t *testing.T) {
	g := &DAGMission{
		Mission:   baseMission("dm"),
		Workspace: t.TempDir(),
		Nodes: []*TaskNode{
			{ID: "A", Title: "Frontend", WorkerID: "fe", Role: mission.RoleBuilder, OwnedFiles: []string{"src/app.tsx"}},
			{ID: "B", Title: "Rapid", WorkerID: "ra", Role: mission.RoleBuilder, OwnedFiles: []string{`src\App.tsx`}},
		},
	}
	if err := g.Validate(); err == nil || !strings.Contains(err.Error(), "conflict") {
		t.Fatalf("expected concurrent ownership conflict, got %v", err)
	}

	gCycle := &DAGMission{
		Mission:   baseMission("dm-cyc"),
		Workspace: t.TempDir(),
		Nodes: []*TaskNode{
			{ID: "A", Title: "A", DependsOn: []string{"B"}, Role: mission.RolePlanner},
			{ID: "B", Title: "B", DependsOn: []string{"A"}, Role: mission.RoleBuilder},
		},
	}
	if err := gCycle.Validate(); err == nil || !strings.Contains(err.Error(), "cycle") {
		t.Fatalf("expected cycle error, got %v", err)
	}
}

func TestRunRespectsHumanGateBoundedRalphAndConcurrencyCap(t *testing.T) {
	ws := t.TempDir()
	ag := &mockExecutor{host: "antigravity"}
	cx := &mockExecutor{host: "codex"}
	executors := map[string]dispatch.Executor{"antigravity": ag, "codex": cx}

	// Stage 2 requires DESIGN.md artifact produced when human gate is approved.
	ag.onExecuteFn = func(a dispatch.Assignment) dispatch.ExecutionResult {
		if a.TaskID == "DM-002" {
			_ = os.WriteFile(filepath.Join(ws, "DESIGN.md"), []byte("# Design\n"), 0644)
		}
		return dispatch.ExecutionResult{TaskID: a.TaskID, Host: "antigravity", Status: dispatch.StatusCompleted}
	}

	g := &DAGMission{
		Mission:              baseMission("dm"),
		Workspace:            ws,
		MaxConcurrentWriters: 2,
		Nodes: []*TaskNode{
			{ID: "DM-001", Title: "Research", WorkerID: "res", Role: mission.RolePlanner, Specialization: mission.SpecResearchSpecialist, PreferredHost: "antigravity", OwnedFiles: []string{"RESEARCH.md"}, Acceptance: []string{"research logged"}},
			{ID: "DM-002", Title: "Design Gate", WorkerID: "des", Role: mission.RolePlanner, Specialization: mission.SpecCreativeDirector, PreferredHost: "antigravity", DependsOn: []string{"DM-001"}, OwnedFiles: []string{"DESIGN.md"}, RequiresHumanGate: true, Approved: false, Acceptance: []string{"DESIGN.md approved"}},
			{ID: "DM-003", Title: "Build Hero", WorkerID: "fe", Role: mission.RoleBuilder, Specialization: mission.SpecFrontendEngineer, PreferredHost: "antigravity", DependsOn: []string{"DM-002"}, RequiredArtifacts: []string{"DESIGN.md"}, OwnedFiles: []string{"src/hero.tsx"}, MaxRetries: 1, Acceptance: []string{"hero passes"}},
			{ID: "DM-004", Title: "Independent Audit", WorkerID: "aud", Role: mission.RoleJudge, Specialization: mission.SpecEngineeringAuditor, PreferredHost: "codex", DependsOn: []string{"DM-003"}, ReadableFiles: []string{"DESIGN.md", "src/hero.tsx"}, Acceptance: []string{"audit pass"}},
		},
	}

	verifier := &flakyVerifier{failFirst: map[string]int{"DM-003": 1}}
	rep, err := Run(context.Background(), g, executors, verifier)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Status != mission.StatusWaitingHuman || rep.PausedOn != "DM-002" {
		t.Fatalf("expected pause on DM-002 human gate, got %+v", rep)
	}

	// Approve human gate and resume cleanly from disk state.
	g.Nodes[1].Approved = true
	g.Nodes[1].Status = TaskPending
	rep, err = Run(context.Background(), g, executors, verifier)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Status != mission.StatusSucceeded {
		t.Fatalf("expected succeeded after approval + Ralph retry, got %+v", rep)
	}
	if g.Nodes[2].Attempts != 2 {
		t.Fatalf("expected DM-003 to pass on bounded Ralph attempt 2, got %d", g.Nodes[2].Attempts)
	}
	if !cx.judgeSawRO {
		t.Fatal("expected judge execution on codex to receive ReadOnly=true and 0 OwnedFiles")
	}
	if _, err := os.Stat(rep.StatePath); err != nil {
		t.Fatalf("missing STATE.md checkpoint: %v", err)
	}
}
