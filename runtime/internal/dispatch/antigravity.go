package dispatch

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/mahik504/orchestra-workflow/runtime/internal/runner"
)

// AntigravityExecutor uses agy CLI (-p/--mode/--output-format) when available and falls back to structured handoff.
type AntigravityExecutor struct {
	Runner runner.CommandRunner
	Binary string

	mu     sync.Mutex
	active map[string]context.CancelFunc
}

func NewAntigravityExecutor(cmdRunner runner.CommandRunner) *AntigravityExecutor {
	if cmdRunner == nil {
		cmdRunner = runner.NewOSCommandRunner()
	}
	return &AntigravityExecutor{
		Runner: cmdRunner,
		Binary: "agy",
		active: map[string]context.CancelFunc{},
	}
}

func (e *AntigravityExecutor) Host() string { return "antigravity" }

func (e *AntigravityExecutor) Discover(ctx context.Context) (Capabilities, error) {
	caps := Capabilities{
		Host:             e.Host(),
		SupportsJSON:     true,
		SupportsReadOnly: true,
	}
	bin := strings.TrimSpace(e.Binary)
	if bin == "" {
		bin = "agy"
	}
	p, err := e.Runner.LookPath(bin)
	if err != nil {
		caps.Notes = "agy CLI not found on PATH; use manual handoff fallback"
		return caps, nil
	}
	caps.Available = true
	caps.BinaryPath = p
	rr, runErr := e.Runner.Run(ctx, runner.Command{
		Name:      bin,
		Args:      []string{"models"},
		Timeout:   10 * time.Second,
		StripANSI: true,
	})
	if runErr == nil && rr != nil {
		for _, line := range strings.Split(rr.Stdout, "\n") {
			fields := strings.Fields(line)
			if len(fields) >= 1 && !strings.HasPrefix(line, "Fetching") && !strings.HasPrefix(line, "Usage") {
				caps.Models = append(caps.Models, fields[0])
			}
		}
	}
	return caps, nil
}

func (e *AntigravityExecutor) BuildArgs(a Assignment) []string {
	enforceJudgeReadOnly(&a)
	mode := "accept-edits"
	if a.ReadOnly {
		mode = "plan"
	}
	args := []string{"-p", a.Prompt, "--mode", mode, "--output-format", "json"}
	if strings.TrimSpace(a.Model) != "" && a.Model != "auto" {
		args = append(args, "--model", a.Model)
	}
	if strings.TrimSpace(a.Effort) != "" {
		args = append(args, "--effort", a.Effort)
	}
	if strings.TrimSpace(a.OutputSchema) != "" {
		args = append(args, "--json-schema", a.OutputSchema)
	}
	return args
}

func (e *AntigravityExecutor) Execute(ctx context.Context, a Assignment) (ExecutionResult, error) {
	execID := newExecutionID("agy")
	res := ExecutionResult{ExecutionID: execID, Host: e.Host(), TaskID: a.TaskID}
	bin := strings.TrimSpace(e.Binary)
	if bin == "" {
		bin = "agy"
	}
	if _, err := e.Runner.LookPath(bin); err != nil {
		manual := NewManualExecutor()
		mres, merr := manual.Execute(ctx, a)
		mres.Host = e.Host()
		return mres, merr
	}

	runCtx, cancel := context.WithCancel(ctx)
	e.mu.Lock()
	if e.active == nil {
		e.active = map[string]context.CancelFunc{}
	}
	e.active[execID] = cancel
	e.mu.Unlock()
	defer func() {
		cancel()
		e.mu.Lock()
		delete(e.active, execID)
		e.mu.Unlock()
	}()

	start := time.Now()
	rr, err := e.Runner.Run(runCtx, runner.Command{
		Name:      bin,
		Args:      e.BuildArgs(a),
		Dir:       a.Workdir,
		Timeout:   a.Timeout,
		StripANSI: true,
	})
	res.Duration = time.Since(start)
	if rr != nil {
		res.ExitCode = rr.ExitCode
		res.Stdout = rr.Stdout
		res.Stderr = rr.Stderr
	}
	if runCtx.Err() == context.Canceled {
		res.Status = StatusCanceled
		res.Error = "execution canceled"
		return res, context.Canceled
	}
	if rr != nil && rr.TimedOut {
		res.Status = StatusTimedOut
		res.Error = runner.ErrCommandTimeout.Error()
		return res, runner.ErrCommandTimeout
	}
	if err != nil {
		res.Status = StatusFailed
		res.Error = fmt.Sprintf("agy dispatch failed: %v", err)
		return res, err
	}
	res.Status = StatusCompleted
	return res, nil
}

func (e *AntigravityExecutor) Cancel(_ context.Context, executionID string) error {
	e.mu.Lock()
	cancel, ok := e.active[executionID]
	e.mu.Unlock()
	if !ok {
		return ErrExecutionNotFound
	}
	cancel()
	return nil
}
