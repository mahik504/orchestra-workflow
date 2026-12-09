package scheduler

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/mahik504/orchestra-workflow/runtime/internal/dispatch"
	"github.com/mahik504/orchestra-workflow/runtime/internal/mission"
)

// BuildRequest defines parameters to synthesize an adaptive DAG mission from a classified brief.
type BuildRequest struct {
	MissionID   string
	Task        string
	Archetype   string
	QualityBar  string
	Workspace   string
	Profiles    *dispatch.ModelProfiles
	Available   map[string]bool
	OwnedFiles  []string
	Acceptance  []string
	AutoApprove bool
	ForceHost   string
	MaxRetries  int
}

// BuildDAG constructs a task dependency graph scaled to task quality bar and archetype (never bloating simple fixes).
func BuildDAG(req BuildRequest) (*DAGMission, error) {
	task := strings.TrimSpace(req.Task)
	if task == "" {
		return nil, fmt.Errorf("task is required to build DAG")
	}
	id := strings.TrimSpace(req.MissionID)
	if id == "" {
		slug := strings.ToLower(firstWords(task, 4))
		slug = strings.NewReplacer(" ", "-", ".", "-", "/", "-", `\`, "-").Replace(slug)
		id = "dag-" + mission.SanitizeID(slug)
	}
	bar := req.QualityBar
	if bar == "" {
		bar = mission.BarStandard
	}
	retries := req.MaxRetries
	if retries <= 0 {
		retries = 2
	}

	seed := mission.Seed{
		ID:             id,
		Objective:      task,
		WorkspaceRoot:  req.Workspace,
		QualityBar:     bar,
		SkipVisualGate: req.AutoApprove,
		RequiresVisual: bar == mission.BarPremium || bar == mission.BarExperimental,
		Acceptance:     formatAcceptance(req.Acceptance, task, bar),
	}
	m := mission.FromSeed(seed)
	m.Status = mission.StatusReady

	selectHost := func(modelClass string, spec mission.WorkerSpecialization) string {
		if strings.TrimSpace(req.ForceHost) != "" && req.ForceHost != "auto" {
			return req.ForceHost
		}
		if req.Profiles != nil {
			// Second return value is readonly_required, not a "found" boolean.
			if host, _ := req.Profiles.SelectExecutor(modelClass, string(spec), req.Available); host != "" {
				return host
			}
		}
		return "manual"
	}

	maxWriters := 2
	if req.Profiles != nil && req.Profiles.MaxConcurrentWriters > 0 {
		maxWriters = req.Profiles.MaxConcurrentWriters
	}

	arch := strings.ToLower(strings.TrimSpace(req.Archetype))
	var nodes []*TaskNode

	switch {
	case bar == mission.BarPremium || bar == mission.BarExperimental:
		nodes = []*TaskNode{
			{
				ID:             "research",
				Title:          "Research references & capabilities for: " + task,
				WorkerID:       "research-01",
				Role:           mission.RolePlanner,
				Specialization: mission.SpecResearchSpecialist,
				ModelClass:     "research-web",
				PreferredHost:  selectHost("research-web", mission.SpecResearchSpecialist),
				OwnedFiles:     []string{"RESEARCH.md", "REFERENCES.md"},
				Acceptance:     []string{"AC-01: Produce grounded RESEARCH.md and REFERENCES.md without writing app code"},
			},
			{
				ID:                "design",
				Title:             "Synthesize DESIGN.md & Golden Stills for: " + task,
				WorkerID:          "creative-director-01",
				Role:              mission.RolePlanner,
				Specialization:    mission.SpecCreativeDirector,
				ModelClass:        "frontend-design-high",
				PreferredHost:     selectHost("frontend-design-high", mission.SpecCreativeDirector),
				DependsOn:         []string{"research"},
				ReadableFiles:     []string{"RESEARCH.md", "REFERENCES.md"},
				OwnedFiles:        []string{"DESIGN.md"},
				RequiresHumanGate: !req.AutoApprove,
				Approved:          req.AutoApprove,
				Acceptance:        []string{"AC-02: Lock DESIGN.md tokens and pre-implementation golden stills before frontend writes"},
			},
			{
				ID:             "architect",
				Title:          "Produce SPEC.md & component ownership for: " + task,
				WorkerID:       "architect-01",
				Role:           mission.RolePlanner,
				Specialization: mission.SpecTechnicalArchitect,
				ModelClass:     "reasoning-high",
				PreferredHost:  selectHost("reasoning-high", mission.SpecTechnicalArchitect),
				DependsOn:      []string{"design"},
				ReadableFiles:  []string{"RESEARCH.md", "DESIGN.md"},
				OwnedFiles:     []string{"SPEC.md", "ARCHITECTURE.md"},
				Acceptance:     []string{"AC-03: Preserve approved DESIGN.md contract and define component boundaries"},
			},
			{
				ID:             "build-core",
				Title:          "Implement approved solution for: " + task,
				WorkerID:       "frontend-eng-01",
				Role:           mission.RoleBuilder,
				Specialization: mission.SpecFrontendEngineer,
				ModelClass:     "coding-precise",
				PreferredHost:  selectHost("coding-precise", mission.SpecFrontendEngineer),
				DependsOn:      []string{"architect"},
				ReadableFiles:  []string{"DESIGN.md", "SPEC.md", "ARCHITECTURE.md"},
				OwnedFiles:     nonEmptyOr(req.OwnedFiles, []string{"src/"}),
				MaxRetries:     retries,
				Acceptance:     m.Acceptance,
			},
			{
				ID:             "visual-qa",
				Title:          "Run independent Visual QA against golden stills",
				WorkerID:       "visual-qa-01",
				Role:           mission.RoleJudge,
				Specialization: mission.SpecVisualQA,
				ModelClass:     "review",
				PreferredHost:  selectHost("review", mission.SpecVisualQA),
				DependsOn:      []string{"build-core"},
				ReadableFiles:  []string{"DESIGN.md", "src/"},
				Acceptance:     []string{"AC-04: Verify live multi-viewport visuals, contrast, and responsive layout without modifying code"},
			},
			{
				ID:             "audit",
				Title:          "Independent correctness & simplification audit",
				WorkerID:       "auditor-01",
				Role:           mission.RoleJudge,
				Specialization: mission.SpecEngineeringAuditor,
				ModelClass:     "security-high",
				PreferredHost:  selectHost("security-high", mission.SpecEngineeringAuditor),
				DependsOn:      []string{"build-core"},
				ReadableFiles:  []string{"SPEC.md", "src/"},
				Acceptance:     []string{"AC-05: Confirm tests pass cleanly and report any defects read-only"},
			},
		}

	case arch == "bug" || arch == "one-control" || arch == "typescript-review":
		nodes = []*TaskNode{
			{
				ID:             "fix",
				Title:          task,
				WorkerID:       "builder-01",
				Role:           mission.RoleBuilder,
				Specialization: mission.SpecRapidExecutor,
				ModelClass:     "coding-fast",
				PreferredHost:  selectHost("coding-fast", mission.SpecRapidExecutor),
				OwnedFiles:     req.OwnedFiles,
				MaxRetries:     retries,
				Acceptance:     m.Acceptance,
			},
			{
				ID:             "audit",
				Title:          "Verify fix & simplify check for: " + task,
				WorkerID:       "auditor-01",
				Role:           mission.RoleJudge,
				Specialization: mission.SpecSimplifier,
				ModelClass:     "review",
				PreferredHost:  selectHost("review", mission.SpecSimplifier),
				DependsOn:      []string{"fix"},
				ReadableFiles:  req.OwnedFiles,
				Acceptance:     []string{"AC-02: Confirm minimal diff and passing deterministic checks without modifying files"},
			},
		}

	default:
		nodes = []*TaskNode{
			{
				ID:             "plan",
				Title:          "Design technical spec & acceptance criteria for: " + task,
				WorkerID:       "architect-01",
				Role:           mission.RolePlanner,
				Specialization: mission.SpecTechnicalArchitect,
				ModelClass:     "reasoning-high",
				PreferredHost:  selectHost("reasoning-high", mission.SpecTechnicalArchitect),
				OwnedFiles:     []string{"SPEC.md"},
				Acceptance:     []string{"AC-01: Define clean boundaries and acceptance criteria"},
			},
			{
				ID:             "implement",
				Title:          task,
				WorkerID:       "builder-01",
				Role:           mission.RoleBuilder,
				Specialization: mission.SpecBackendEngineer,
				ModelClass:     "coding-precise",
				PreferredHost:  selectHost("coding-precise", mission.SpecBackendEngineer),
				DependsOn:      []string{"plan"},
				ReadableFiles:  []string{"SPEC.md"},
				OwnedFiles:     req.OwnedFiles,
				MaxRetries:     retries,
				Acceptance:     m.Acceptance,
			},
			{
				ID:             "audit",
				Title:          "Independent security & correctness audit for: " + task,
				WorkerID:       "auditor-01",
				Role:           mission.RoleJudge,
				Specialization: mission.SpecSecurityAuditor,
				ModelClass:     "security-high",
				PreferredHost:  selectHost("security-high", mission.SpecSecurityAuditor),
				DependsOn:      []string{"implement"},
				ReadableFiles:  append([]string{"SPEC.md"}, req.OwnedFiles...),
				Acceptance:     []string{"AC-02: Read-only verification of correctness, security boundaries, and test coverage"},
			},
		}
	}

	dag := &DAGMission{
		Mission:              m,
		Workspace:            req.Workspace,
		MaxConcurrentWriters: maxWriters,
		Nodes:                nodes,
	}
	if err := dag.Validate(); err != nil {
		return nil, err
	}
	return dag, nil
}

// LoadDAGRun reloads a persisted DAG mission and tasks.json from .orchestra/runs/<missionID>/.
func LoadDAGRun(workspace, missionID string) (*DAGMission, error) {
	dir := mission.RunDir(workspace, missionID)
	mRaw, err := os.ReadFile(filepath.Join(dir, "mission.json"))
	if err != nil {
		return nil, fmt.Errorf("read mission.json: %w", err)
	}
	var m mission.Mission
	if err := json.Unmarshal(mRaw, &m); err != nil {
		return nil, fmt.Errorf("parse mission.json: %w", err)
	}
	tRaw, err := os.ReadFile(filepath.Join(dir, "tasks.json"))
	if err != nil {
		return nil, fmt.Errorf("read tasks.json: %w", err)
	}
	var nodes []*TaskNode
	if err := json.Unmarshal(tRaw, &nodes); err != nil {
		return nil, fmt.Errorf("parse tasks.json: %w", err)
	}
	return &DAGMission{
		Mission:              &m,
		Workspace:            workspace,
		MaxConcurrentWriters: 2,
		Nodes:                nodes,
	}, nil
}

// ApproveNode unblocks a paused human-gate node (or all paused nodes when taskID == "all").
func ApproveNode(dag *DAGMission, taskID string) error {
	if dag == nil {
		return fmt.Errorf("nil dag mission")
	}
	approvedAny := false
	for _, n := range dag.Nodes {
		if taskID == "all" || n.ID == taskID {
			if n.RequiresHumanGate || n.Status == TaskWaitingHuman {
				n.Approved = true
				if n.Status == TaskWaitingHuman {
					n.Status = TaskPending
				}
				approvedAny = true
			}
		}
	}
	if !approvedAny {
		return fmt.Errorf("no pending human gate matched %q", taskID)
	}
	return nil
}

func formatAcceptance(items []string, task, bar string) []string {
	if len(items) > 0 {
		out := make([]string, 0, len(items))
		for i, item := range items {
			if strings.HasPrefix(strings.ToUpper(strings.TrimSpace(item)), "AC-") {
				out = append(out, strings.TrimSpace(item))
			} else {
				out = append(out, fmt.Sprintf("AC-%02d: %s", i+1, strings.TrimSpace(item)))
			}
		}
		return out
	}
	out := []string{
		fmt.Sprintf("AC-01: Satisfy task objective (%s) cleanly inside owned paths", firstWords(task, 12)),
		"AC-02: Pass build, tests, and static checks with zero placeholder code",
	}
	if bar == mission.BarPremium || bar == mission.BarExperimental {
		out = append(out, "AC-03: Preserve approved DESIGN.md contract across desktop & mobile stills")
	}
	return out
}

func firstWords(s string, max int) string {
	fields := strings.Fields(s)
	if len(fields) <= max {
		return strings.Join(fields, " ")
	}
	return strings.Join(fields[:max], " ")
}

func nonEmptyOr(v, fallback []string) []string {
	if len(v) > 0 {
		return v
	}
	return fallback
}
