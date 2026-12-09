package compile

import (
	"strings"

	"github.com/mahik504/orchestra-workflow/runtime/internal/classifier"
	"github.com/mahik504/orchestra-workflow/runtime/internal/dispatch"
	"github.com/mahik504/orchestra-workflow/runtime/internal/mission"
	"github.com/mahik504/orchestra-workflow/runtime/internal/resources"
)

// UnifiedRequest merges routing.json selection, capability-graph classification, and model-profile routing.
type UnifiedRequest struct {
	Task       string
	Host       string
	QualityBar string
	ForceHost  string
	Routes     []Route
	Graph      *resources.DesignResourceGraph
	Profiles   *dispatch.ModelProfiles
	Available  map[string]bool
}

// UnifiedPlan is the single canonical execution manifest produced by merging compile + classifier + profiles.
type UnifiedPlan struct {
	Manifest          Manifest `json:"manifest"`
	Archetype         string   `json:"archetype"`
	CapabilityID      string   `json:"capability_id,omitempty"`
	QualityBar        string   `json:"quality_bar"`
	RequiresDesignLab bool     `json:"requires_design_lab"`
	RecommendedHost   string   `json:"recommended_host"`
}

// CompileUnified produces one reconciled routing and execution plan without split classifier vs router state.
func CompileUnified(req UnifiedRequest) (UnifiedPlan, error) {
	manifest, err := Compile(req.Task, req.Host, req.Routes)
	if err != nil {
		return UnifiedPlan{}, err
	}

	bar := strings.ToUpper(strings.TrimSpace(req.QualityBar))
	var capID string
	var arch string
	var designLab bool

	if req.Graph != nil {
		brief := classifier.NewClassifierWithGraph(req.Graph).ClassifyBrief(req.Task, classifier.Options{})
		capID = brief.CapabilityID
		designLab = brief.DesignLabRequired || bar == mission.BarPremium || bar == mission.BarExperimental
		if bar == "" {
			bar = strings.ToUpper(strings.TrimSpace(brief.QualityBar))
		}
		if capID != "" && capID != "unspecified" {
			arch = capID
		}
	}

	if arch == "" && manifest.Route != "" && manifest.Route != "unspecified" && manifest.Route != "none" && manifest.Route != "ambiguous" {
		arch = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(manifest.Route), " ", "-"))
	}
	if bar == "" {
		if manifest.ModelClass == "frontend-design-high" {
			bar = mission.BarPremium
			designLab = true
		} else {
			bar = mission.BarStandard
		}
	}
	if arch == "" {
		if bar == mission.BarPremium || bar == mission.BarExperimental {
			arch = "premium-ui"
		} else {
			arch = "feature"
		}
	}

	host := strings.TrimSpace(req.ForceHost)
	if host == "" || host == "auto" {
		if req.Profiles != nil {
			selected, _ := req.Profiles.SelectExecutor(manifest.ModelClass, "", req.Available)
			if selected != "" {
				host = selected
			}
		}
		if host == "" {
			host = "manual"
		}
	}

	return UnifiedPlan{
		Manifest:          manifest,
		Archetype:         arch,
		CapabilityID:      capID,
		QualityBar:        bar,
		RequiresDesignLab: designLab,
		RecommendedHost:   host,
	}, nil
}
