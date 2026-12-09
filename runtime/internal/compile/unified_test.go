package compile

import (
	"path/filepath"
	"testing"

	"github.com/mahik504/orchestra-workflow/runtime/internal/classifier"
	"github.com/mahik504/orchestra-workflow/runtime/internal/dispatch"
	"github.com/mahik504/orchestra-workflow/runtime/internal/resources"
)

func TestCompileUnifiedCombinesRoutingGraphAndProfiles(t *testing.T) {
	routes, err := LoadRoutes(filepath.Join("..", "..", "..", "registries", "routing.json"))
	if err != nil {
		t.Fatal(err)
	}
	graph, err := resources.LoadDesignGraph(filepath.Join("..", "..", "..", "registries", "design-resource-graph.json"))
	if err != nil {
		t.Fatal(err)
	}
	profiles, err := dispatch.LoadModelProfiles(filepath.Join("..", "..", "..", "registries", "model-profiles.json"))
	if err != nil {
		t.Fatal(err)
	}
	avail := map[string]bool{"antigravity": true, "codex": true, "manual": true}

	// 1. Bug fix with file path stays fast & STANDARD without Design Lab
	bugPlan, err := CompileUnified(UnifiedRequest{
		Task:      "Fix crash bug in runtime/internal/scheduler/plan.go",
		Host:      "codex",
		Routes:    routes,
		Graph:     graph,
		Profiles:  profiles,
		Available: avail,
	})
	if err != nil {
		t.Fatal(err)
	}
	if bugPlan.Manifest.Route != "Bug" || !bugPlan.Manifest.Fast {
		t.Fatalf("unexpected bug route/fast: route=%q fast=%v", bugPlan.Manifest.Route, bugPlan.Manifest.Fast)
	}
	if bugPlan.RequiresDesignLab || bugPlan.QualityBar != "STANDARD" {
		t.Fatalf("bug should be STANDARD without design lab, got bar=%s lab=%v", bugPlan.QualityBar, bugPlan.RequiresDesignLab)
	}

	// 2. Premium award-style site triggers Design Lab and picks editorial capabilities
	sitePlan, err := CompileUnified(UnifiedRequest{
		Task:      "Build an award-winning awwwards showcase landing site",
		Host:      "antigravity",
		Routes:    routes,
		Graph:     graph,
		Profiles:  profiles,
		Available: avail,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !sitePlan.RequiresDesignLab || sitePlan.QualityBar != "PREMIUM" {
		t.Fatalf("expected PREMIUM with design lab, got bar=%s lab=%v", sitePlan.QualityBar, sitePlan.RequiresDesignLab)
	}
	if sitePlan.RecommendedHost == "" || sitePlan.RecommendedHost == "manual" {
		t.Fatalf("expected live host recommendation, got %q", sitePlan.RecommendedHost)
	}

	// 3. Obsidian vault prompt routes cleanly to ow-vault + obsidian-cli
	vaultPlan, err := CompileUnified(UnifiedRequest{
		Task:      "Update our second brain obsidian wiki note cleanly",
		Host:      "cursor",
		Routes:    routes,
		Graph:     graph,
		Profiles:  profiles,
		Available: avail,
	})
	if err != nil {
		t.Fatal(err)
	}
	if vaultPlan.Manifest.Route != "Obsidian vault" {
		t.Fatalf("route = %q, want Obsidian vault", vaultPlan.Manifest.Route)
	}
	_ = classifier.Options{}
}
