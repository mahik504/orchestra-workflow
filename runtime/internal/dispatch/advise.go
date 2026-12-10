package dispatch

import (
	"fmt"
	"strings"
)

// StageAssignment maps one workflow stage to an available executor host and model tier.
type StageAssignment struct {
	Stage          string `json:"stage"`
	Role           string `json:"role"`
	Specialization string `json:"specialization"`
	ModelClass     string `json:"model_class"`
	Host           string `json:"host"`
	Model          string `json:"model,omitempty"`
	ReadOnly       bool   `json:"readonly"`
	Rationale      string `json:"rationale"`
}

// AllocationAdvisory recommends how to divide one task across active subscriptions and models.
type AllocationAdvisory struct {
	Task               string            `json:"task"`
	QualityBar         string            `json:"quality_bar"`
	Archetype          string            `json:"archetype,omitempty"`
	DesignGateRequired bool              `json:"design_gate_required"`
	PromptChecklist    []string          `json:"prompt_checklist"`
	Assignments        []StageAssignment `json:"assignments"`
}

// BuildAllocationAdvisory divides a task across discovered hosts without hardcoding vendor locks.
func BuildAllocationAdvisory(task, bar, archetype string, profiles *ModelProfiles, caps []Capabilities) AllocationAdvisory {
	normalizedBar := strings.ToUpper(strings.TrimSpace(bar))
	if normalizedBar == "" {
		normalizedBar = "STANDARD"
	}

	available := map[string]bool{"manual": true}
	capByHost := make(map[string]Capabilities, len(caps))
	for _, c := range caps {
		capByHost[c.Host] = c
		if c.Available {
			available[c.Host] = true
		}
	}

	designGate := normalizedBar == "PREMIUM" || containsAnyToken(task+" "+archetype,
		"portfolio", "3d", "webgl", "design", "landing", "ui", "frontend", "shader", "brand")
	isBackend := containsAnyToken(task+" "+archetype, "api", "backend", "server", "db", "postgres", "auth", "cli", "go ")

	pickModel := func(host, modelClass string) string {
		if c, ok := capByHost[host]; ok && len(c.Models) > 0 {
			if modelClass == "coding-fast" {
				for _, m := range c.Models {
					if strings.Contains(strings.ToLower(m), "hydrogen") || strings.Contains(strings.ToLower(m), "flash") {
						return m
					}
				}
			}
			return c.Models[0]
		}
		if host == "codex" {
			return "codex-subscription-default"
		}
		return "operator-selected"
	}

	addStage := func(stage, role, spec, class, rationale string) StageAssignment {
		host, ro := profiles.SelectExecutor(class, spec, available)
		return StageAssignment{
			Stage:          stage,
			Role:           role,
			Specialization: spec,
			ModelClass:     class,
			Host:           host,
			Model:          pickModel(host, class),
			ReadOnly:       ro,
			Rationale:      rationale,
		}
	}

	assignments := make([]StageAssignment, 0, 6)
	if designGate {
		assignments = append(assignments,
			addStage("Research", "planner", "research-specialist", "research-web",
				"Explore domain references and open-source baselines before locking implementation structure."),
			addStage("Creative Direction", "planner", "creative-director", "frontend-design-high",
				"Produce DESIGN.md and desktop/mobile golden stills to pass the design gate before coding."),
		)
	}

	assignments = append(assignments,
		addStage("Architecture", "planner", "technical-architect", "reasoning-high",
			"Define interfaces, dependencies, file ownership, and acceptance checks cleanly without modifying runtime files."),
	)

	implSpec := "frontend-engineer"
	if isBackend && !designGate {
		implSpec = "backend-engineer"
	}
	assignments = append(assignments,
		addStage("Core Implementation", "builder", implSpec, "coding-precise",
			fmt.Sprintf("Implement scoped %s deliverables matching the approved plan and verify tests.", implSpec)),
	)

	if normalizedBar == "PREMIUM" {
		assignments = append(assignments,
			addStage("Rapid Execution", "builder", "rapid-executor", "coding-fast",
				"Handle mechanical wiring, responsive refinements, metadata, and fixture generation on fast tier."),
		)
	}

	if designGate {
		assignments = append(assignments,
			addStage("Visual QA", "judge", "visual-qa", "review",
				"Inspect running renders across desktop/mobile viewports against the approved golden stills."),
		)
	}

	assignments = append(assignments,
		addStage("Independent Audit", "judge", "engineering-auditor", "security-high",
			"Read-only review of diff correctness, security boundaries, simplification, and verified tests."),
	)

	checklist := []string{
		"Shape prompt into ow-forge 5-field Brief (Route, Acceptance, Refs, Constraints, Out of scope).",
		"Bind explicit shell/test verification commands (AC-01, AC-02...) before editing.",
		"Restrict concurrent writers with separate git worktrees and disjoint owned_files.",
	}
	if designGate {
		checklist = append(checklist, "Clear the Design Lab gate (DESIGN.md + desktop/mobile stills) before product frontend edits.")
	}

	return AllocationAdvisory{
		Task:               task,
		QualityBar:         normalizedBar,
		Archetype:          archetype,
		DesignGateRequired: designGate,
		PromptChecklist:    checklist,
		Assignments:        assignments,
	}
}

func containsAnyToken(text string, tokens ...string) bool {
	lower := strings.ToLower(text)
	for _, tok := range tokens {
		if strings.Contains(lower, tok) {
			return true
		}
	}
	return false
}
