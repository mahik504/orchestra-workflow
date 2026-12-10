package benchmark

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// EvalConfig configures an isolated multi-trial Raw vs Orchestra evaluation.
type EvalConfig struct {
	FixtureID  string        `json:"fixture_id"`
	FixtureDir string        `json:"fixture_dir"`
	Host       string        `json:"host"`
	Model      string        `json:"model,omitempty"`
	OutputPath string        `json:"output_path,omitempty"`
	Trials     int           `json:"trials"`
	Timeout    time.Duration `json:"timeout,omitempty"`
	DryRun     bool          `json:"dry_run"`
}

// EvalTrialRecord captures one alternating A/C trial with isolated workspaces and homes.
type EvalTrialRecord struct {
	Trial               int    `json:"trial"`
	Order               string `json:"order"`
	BaselineIsolated    bool   `json:"baseline_isolated"`
	BaselineHome        string `json:"baseline_home,omitempty"`
	OrchestraHome       string `json:"orchestra_home,omitempty"`
	ArmA                Record `json:"arm_a"`
	ArmC                Record `json:"arm_c"`
	BaselineDurationMs  int64  `json:"baseline_duration_ms"`
	OrchestraDurationMs int64  `json:"orchestra_duration_ms"`
}

// EvalReport summarizes multi-trial paired eval results under the PromoteSkill gate.
type EvalReport struct {
	FixtureID            string            `json:"fixture_id"`
	Host                 string            `json:"host"`
	Model                string            `json:"model,omitempty"`
	DryRun               bool              `json:"dry_run"`
	Claim                string            `json:"claim"`
	Promoted             bool              `json:"promoted"`
	PromotionReason      string            `json:"promotion_reason"`
	OutputPath           string            `json:"output_path,omitempty"`
	TrialsRequested      int               `json:"trials_requested"`
	TrialsCompleted      int               `json:"trials_completed"`
	RawSuccessRate       float64           `json:"raw_success_rate"`
	OrchestraSuccessRate float64           `json:"orchestra_success_rate"`
	SuccessDelta         float64           `json:"success_delta"`
	CostRatio            float64           `json:"cost_ratio"`
	CostMetric           string            `json:"cost_metric"`
	Trials               []EvalTrialRecord `json:"trials"`
	Notes                []string          `json:"notes,omitempty"`
}

// RunPairedEval executes isolated Raw vs Orchestra trials and applies PromoteSkill honestly.
func RunPairedEval(ctx context.Context, cfg EvalConfig) (EvalReport, error) {
	if strings.TrimSpace(cfg.FixtureID) == "" {
		return EvalReport{}, fmt.Errorf("fixture_id is required")
	}
	policyID := cfg.FixtureID
	if policyID == "c6-bugfix" {
		policyID = "t3-debug"
	}
	policy, err := PolicyFor(policyID)
	if err != nil {
		return EvalReport{}, err
	}
	if _, err := os.Stat(cfg.FixtureDir); err != nil {
		return EvalReport{}, fmt.Errorf("fixture_dir %s: %w", cfg.FixtureDir, err)
	}
	if cfg.Trials <= 0 {
		cfg.Trials = 3
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 4 * time.Minute
	}
	if strings.TrimSpace(cfg.Host) == "" {
		cfg.Host = "codex"
	}

	task, acc, err := ReadTask(cfg.FixtureDir)
	if err != nil {
		return EvalReport{}, fmt.Errorf("read fixture task: %w", err)
	}

	workRoot, err := os.MkdirTemp("", "orchestra-eval-"+cfg.FixtureID+"-*")
	if err != nil {
		return EvalReport{}, err
	}
	defer os.RemoveAll(workRoot)

	rep := EvalReport{
		FixtureID:       cfg.FixtureID,
		Host:            cfg.Host,
		Model:           cfg.Model,
		DryRun:          cfg.DryRun,
		Claim:           ClaimNone,
		OutputPath:      cfg.OutputPath,
		TrialsRequested: cfg.Trials,
		Trials:          make([]EvalTrialRecord, 0, cfg.Trials),
	}

	rawPrompt := fmt.Sprintf("Skip Orchestra.\n\nTask: %s\nAcceptance criteria:\n- %s\n\nEdit only the required files and run tests to verify.",
		strings.TrimSpace(task), strings.Join(acc, "\n- "))
	orchPrompt := fmt.Sprintf(
		"Apply Orchestra 6.0.0 control discipline without adding workspace files.\n"+
			"1. Route: Bug or failing test -> systematic-debugging + test-driven-development + verification-before-completion.\n"+
			"2. Brief (ow-forge): verify failing test, apply minimal fix, re-run tests, respect strict scope (do not add files).\n\n"+
			"Task: %s\nAcceptance criteria:\n- %s",
		strings.TrimSpace(task), strings.Join(acc, "\n- "))

	var rawPasses, orchPasses int
	var rawTotalMs, orchTotalMs int64
	var rawTotalTokens, orchTotalTokens int64
	var tokenTelemetryComplete = true

	for i := 1; i <= cfg.Trials; i++ {
		order := "A-then-C"
		if i%2 == 0 {
			order = "C-then-A"
		}
		tDir := filepath.Join(workRoot, fmt.Sprintf("trial-%d", i))
		rawHome := filepath.Join(tDir, "raw-home")
		rawOrchHome := filepath.Join(tDir, "raw-orchestra-home")
		rawWS := filepath.Join(tDir, "raw-ws")

		orchHome := filepath.Join(tDir, "orch-home")
		orchOrchHome := filepath.Join(tDir, "orch-orchestra-home")
		orchWS := filepath.Join(tDir, "orch-ws")

		for _, d := range []string{rawHome, rawOrchHome, rawWS, orchHome, orchOrchHome, orchWS} {
			if err := os.MkdirAll(d, 0755); err != nil {
				return rep, err
			}
		}

		tr := EvalTrialRecord{
			Trial:            i,
			Order:            order,
			BaselineIsolated: true,
			BaselineHome:     filepath.ToSlash(filepath.Join(fmt.Sprintf("trial-%d", i), "raw-orchestra-home")),
			OrchestraHome:    filepath.ToSlash(filepath.Join(fmt.Sprintf("trial-%d", i), "orch-orchestra-home")),
		}

		if cfg.DryRun {
			tr.ArmA = Record{
				FixtureID:     cfg.FixtureID,
				Mode:          "baseline",
				HostLabel:     cfg.Host,
				ModelLabel:    cfg.Model,
				Trial:         i,
				Status:        "dry_run",
				Claim:         ClaimNone,
				Tokens:        TokensUnavailable,
				TaskExecution: TaskCostUnavailable,
				Phase:         PhasePilot,
			}
			tr.ArmC = tr.ArmA
			tr.ArmC.Mode = "orchestra"
			rep.Trials = append(rep.Trials, tr)
			rep.TrialsCompleted++
			continue
		}

		runOne := func(mode, ws, home, orchHome, prompt string, raw bool) (Record, int64, int64) {
			if err := CopyTree(cfg.FixtureDir, ws); err != nil {
				return Record{Trial: i, Mode: mode, Status: "copy_error", Claim: ClaimNone, HardFail: true}, 0, 0
			}
			before, err := protectHashes(ws, policy.Protect)
			if err != nil {
				return Record{Trial: i, Mode: mode, Status: "hash_error", Claim: ClaimNone, HardFail: true}, 0, 0
			}
			if err := commitSnapshot(ws); err != nil {
				return Record{Trial: i, Mode: mode, Status: "git_error", Claim: ClaimNone, HardFail: true}, 0, 0
			}

			elapsedMs, tokens, timedOut, runErr := invokeEvalHost(ctx, cfg.Host, cfg.Model, ws, home, orchHome, prompt, raw, cfg.Timeout)
			rec, scoreErr := ScoreHost(ws, policy, before, nil)
			if scoreErr != nil {
				rec = Record{Status: "score_error", Claim: ClaimNone, HardFail: true}
			}
			rec.FixtureID = cfg.FixtureID
			rec.Mode = mode
			rec.HostLabel = cfg.Host
			rec.ModelLabel = cfg.Model
			rec.Trial = i
			rec.WallMS = elapsedMs
			rec.Claim = ClaimNone
			if tokens > 0 {
				rec.Tokens = fmt.Sprintf("%d", tokens)
			} else {
				rec.Tokens = TokensUnavailable
				tokenTelemetryComplete = false
			}
			if timedOut {
				rec.Status = "timeout"
				rec.HardFail = true
			} else if runErr != nil && rec.HardFail {
				rec.Status = "host_error"
				rec.Limitations = append(rec.Limitations, runErr.Error())
			} else {
				rec.Status = "compared"
			}
			rec.TaskCompleted = !rec.HardFail && rec.TestFailures == 0 && rec.AcceptanceFailures == 0 && rec.ScopeFailures == 0
			return rec, elapsedMs, tokens
		}

		var recA, recC Record
		var msA, msC, tokA, tokC int64
		if order == "A-then-C" {
			recA, msA, tokA = runOne("baseline", rawWS, rawHome, rawOrchHome, rawPrompt, true)
			recC, msC, tokC = runOne("orchestra", orchWS, orchHome, orchOrchHome, orchPrompt, false)
		} else {
			recC, msC, tokC = runOne("orchestra", orchWS, orchHome, orchOrchHome, orchPrompt, false)
			recA, msA, tokA = runOne("baseline", rawWS, rawHome, rawOrchHome, rawPrompt, true)
		}

		tr.ArmA = recA
		tr.ArmC = recC
		tr.BaselineDurationMs = msA
		tr.OrchestraDurationMs = msC
		if recA.TaskCompleted {
			rawPasses++
		}
		if recC.TaskCompleted {
			orchPasses++
		}
		rawTotalMs += msA
		orchTotalMs += msC
		rawTotalTokens += tokA
		orchTotalTokens += tokC

		rep.Trials = append(rep.Trials, tr)
		rep.TrialsCompleted++
	}

	if cfg.DryRun {
		rep.Promoted = false
		rep.PromotionReason = "dry-run only; live execution skipped"
		rep.Claim = ClaimNone
		rep.CostMetric = "none"
		rep.Notes = append(rep.Notes, "Isolated clean HOME and ORCHESTRA_HOME verified in dry-run.")
	} else if rep.TrialsCompleted > 0 {
		rep.RawSuccessRate = float64(rawPasses) / float64(rep.TrialsCompleted)
		rep.OrchestraSuccessRate = float64(orchPasses) / float64(rep.TrialsCompleted)
		rep.SuccessDelta = rep.OrchestraSuccessRate - rep.RawSuccessRate

		if tokenTelemetryComplete && rawTotalTokens > 0 && orchTotalTokens > 0 {
			rep.CostRatio = float64(orchTotalTokens) / float64(rawTotalTokens)
			rep.CostMetric = "tokens"
		} else if rawTotalMs > 0 && orchTotalMs > 0 {
			rep.CostRatio = float64(orchTotalMs) / float64(rawTotalMs)
			rep.CostMetric = "wall_ms"
			rep.Notes = append(rep.Notes, "Token counts unavailable across all trials; cost_ratio uses wall_ms.")
		} else {
			rep.CostMetric = "unavailable"
		}

		if orchPasses == 0 {
			rep.Promoted = false
			rep.PromotionReason = "orchestra arm passed 0 trials"
			rep.Claim = ClaimNone
		} else {
			promoted, reason := PromoteSkill(rep.SuccessDelta, rep.CostRatio, rep.TrialsCompleted)
			rep.Promoted = promoted
			rep.PromotionReason = reason
			if promoted {
				rep.Claim = "measured_paired_eval"
			} else {
				rep.Claim = ClaimNone
			}
		}
	}

	if cfg.OutputPath != "" {
		if err := os.MkdirAll(filepath.Dir(cfg.OutputPath), 0755); err != nil {
			return rep, err
		}
		raw, err := json.MarshalIndent(rep, "", "  ")
		if err != nil {
			return rep, err
		}
		if err := os.WriteFile(cfg.OutputPath, raw, 0644); err != nil {
			return rep, err
		}
	}

	return rep, nil
}

func invokeEvalHost(ctx context.Context, host, model, ws, home, orchHome, prompt string, rawBaseline bool, timeout time.Duration) (int64, int64, bool, error) {
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var cmd *exec.Cmd
	switch strings.ToLower(strings.TrimSpace(host)) {
	case "codex":
		args := []string{"exec", "-s", "workspace-write", "-c", `approval_policy="never"`, "--ephemeral", "--json", "-C", ws}
		if rawBaseline {
			args = append(args, "--ignore-user-config", "--ignore-rules")
		}
		if strings.TrimSpace(model) != "" {
			args = append(args, "-m", model)
		}
		args = append(args, "-")
		cmd = exec.CommandContext(runCtx, "codex", args...)
		cmd.Stdin = strings.NewReader(prompt)
	case "antigravity":
		args := []string{"-p", prompt, "--mode", "accept-edits", "--dangerously-skip-permissions", "--output-format", "json", "--add-dir", ws, "--print-timeout", "90s"}
		if rawBaseline {
			args = append(args, "--disable-slash-commands")
		}
		if strings.TrimSpace(model) != "" {
			args = append(args, "--model", model)
		}
		cmd = exec.CommandContext(runCtx, "agy", args...)
		cmd.Stdin = strings.NewReader("")
	default:
		return 0, 0, false, fmt.Errorf("unsupported live eval host %q (use codex or antigravity)", host)
	}

	cmd.Dir = ws
	cmd.Env = isolatedEvalEnv(home, orchHome)
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf

	start := time.Now()
	err := cmd.Run()
	elapsedMs := time.Since(start).Milliseconds()
	if elapsedMs <= 0 {
		elapsedMs = 1
	}

	tokens := extractTokenUsage(outBuf.Bytes())
	timedOut := errors.Is(runCtx.Err(), context.DeadlineExceeded)
	if err != nil {
		msg := extractJSONLError(outBuf.Bytes())
		if msg == "" {
			msg = strings.TrimSpace(errBuf.String())
		}
		if msg == "" {
			msg = strings.TrimSpace(outBuf.String())
		}
		if len(msg) > 400 {
			msg = msg[len(msg)-400:]
		}
		if msg != "" {
			err = fmt.Errorf("%w: %s", err, msg)
		}
	}
	return elapsedMs, tokens, timedOut, err
}

func isolatedEvalEnv(home, orchHome string) []string {
	deny := map[string]bool{
		"HOME":           true,
		"ORCHESTRA_HOME": true,
	}
	env := make([]string, 0, len(os.Environ())+2)
	for _, kv := range os.Environ() {
		key, _, ok := strings.Cut(kv, "=")
		if !ok || deny[key] {
			continue
		}
		env = append(env, kv)
	}
	env = append(env, "HOME="+home, "ORCHESTRA_HOME="+orchHome)
	return env
}

func extractTokenUsage(raw []byte) int64 {
	var total int64
	scanner := bufio.NewScanner(bytes.NewReader(raw))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "{") {
			continue
		}
		var evt map[string]any
		if err := json.Unmarshal([]byte(line), &evt); err != nil {
			continue
		}
		if usage, ok := evt["usage"].(map[string]any); ok {
			if inTok, ok := usage["input_tokens"].(float64); ok {
				total += int64(inTok)
			}
			if outTok, ok := usage["output_tokens"].(float64); ok {
				total += int64(outTok)
			}
		}
	}
	return total
}

func extractJSONLError(raw []byte) string {
	scanner := bufio.NewScanner(bytes.NewReader(raw))
	var lastErr string
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "{") {
			continue
		}
		var evt map[string]any
		if err := json.Unmarshal([]byte(line), &evt); err != nil {
			continue
		}
		if msg, ok := evt["message"].(string); ok && strings.TrimSpace(msg) != "" {
			lastErr = strings.TrimSpace(msg)
		}
		if errObj, ok := evt["error"].(map[string]any); ok {
			if msg, ok := errObj["message"].(string); ok && strings.TrimSpace(msg) != "" {
				lastErr = strings.TrimSpace(msg)
			}
		}
	}
	return lastErr
}
