package dispatch

import "testing"

func TestBuildAllocationAdvisory(t *testing.T) {
	profiles := &ModelProfiles{
		DefaultProfile:       "subscription-first",
		MaxConcurrentWriters: 2,
		Routes: []RouteProfile{
			{ModelClass: "research-web", Specializations: []string{"research-specialist"}, PreferredExecutors: []string{"antigravity", "codex", "manual"}},
			{ModelClass: "frontend-design-high", Specializations: []string{"creative-director"}, PreferredExecutors: []string{"antigravity", "codex", "manual"}},
			{ModelClass: "reasoning-high", Specializations: []string{"technical-architect"}, PreferredExecutors: []string{"codex", "antigravity", "manual"}},
			{ModelClass: "coding-precise", Specializations: []string{"frontend-engineer", "backend-engineer"}, PreferredExecutors: []string{"antigravity", "codex", "manual"}},
			{ModelClass: "security-high", Specializations: []string{"engineering-auditor"}, PreferredExecutors: []string{"codex", "manual"}},
		},
	}
	caps := []Capabilities{
		{Host: "antigravity", Available: true, Models: []string{"gemini-4-hydrogen-high"}},
		{Host: "codex", Available: true},
		{Host: "manual", Available: true},
	}

	plan := BuildAllocationAdvisory("Build a premium WebGL portfolio", "PREMIUM", "3d-portfolio", profiles, caps)
	if len(plan.Assignments) < 4 {
		t.Fatalf("expected multi-stage subscription assignments for PREMIUM, got %d", len(plan.Assignments))
	}
	if !plan.DesignGateRequired {
		t.Fatal("expected DesignGateRequired=true on PREMIUM 3d-portfolio")
	}
	var sawCodexAudit, sawAgyDesign bool
	for _, a := range plan.Assignments {
		if a.Stage == "Architecture" || a.Stage == "Independent Audit" {
			if a.Host == "codex" {
				sawCodexAudit = true
			}
		}
		if a.Stage == "Creative Direction" && a.Host == "antigravity" {
			sawAgyDesign = true
		}
	}
	if !sawCodexAudit || !sawAgyDesign {
		t.Fatalf("expected Codex audit/arch + Antigravity creative assignment, got %+v", plan.Assignments)
	}
}
