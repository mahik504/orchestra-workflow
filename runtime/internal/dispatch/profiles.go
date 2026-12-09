package dispatch

import (
	"encoding/json"
	"fmt"
	"os"
)

type ExecutorSpec struct {
	Host                    string `json:"host"`
	DispatchMode            string `json:"dispatch_mode"`
	Binary                  string `json:"binary"`
	SupportsReadOnlySandbox bool   `json:"supports_readonly_sandbox"`
	SupportsWorktrees       bool   `json:"supports_worktrees"`
	Notes                   string `json:"notes,omitempty"`
}

type RouteProfile struct {
	ModelClass         string   `json:"model_class"`
	Specializations    []string `json:"specializations,omitempty"`
	PreferredExecutors []string `json:"preferred_executors"`
	FallbackMode       string   `json:"fallback_mode"`
	ReadOnlyRequired   bool     `json:"readonly_required"`
}

type ModelProfiles struct {
	Version              string                  `json:"version"`
	DefaultProfile       string                  `json:"default_profile"`
	MaxConcurrentWriters int                     `json:"max_concurrent_writers"`
	AllowPaidOverage     bool                    `json:"allow_paid_overage"`
	Executors            map[string]ExecutorSpec `json:"executors"`
	Routes               []RouteProfile          `json:"routes"`
}

func LoadModelProfiles(path string) (*ModelProfiles, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var p ModelProfiles
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, fmt.Errorf("invalid model profiles %s: %w", path, err)
	}
	if p.MaxConcurrentWriters <= 0 {
		p.MaxConcurrentWriters = 2
	}
	return &p, nil
}

// SelectExecutor resolves the highest-priority available executor matching modelClass or specialization.
func (p *ModelProfiles) SelectExecutor(modelClass, specialization string, available map[string]bool) (string, bool) {
	if p == nil {
		return "manual", false
	}
	for _, r := range p.Routes {
		if r.ModelClass == modelClass || containsString(r.Specializations, specialization) {
			for _, host := range r.PreferredExecutors {
				if available[host] {
					return host, r.ReadOnlyRequired
				}
			}
			return "manual", r.ReadOnlyRequired
		}
	}
	return "manual", false
}

func containsString(items []string, target string) bool {
	if target == "" {
		return false
	}
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}
