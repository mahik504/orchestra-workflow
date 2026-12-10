package dispatch

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/mahik504/orchestra-workflow/runtime/internal/runner"
)

// CodexExecutor runs scoped non-interactive tasks via `codex exec` using existing subscription auth.
type CodexExecutor struct {
	Runner runner.CommandRunner
	Binary string

	mu     sync.Mutex
	active map[string]context.CancelFunc
}

func NewCodexExecutor(cmdRunner runner.CommandRunner) *CodexExecutor {
	if cmdRunner == nil {
		cmdRunner = runner.NewOSCommandRunner()
	}
	return &CodexExecutor{
		Runner: cmdRunner,
		Binary: "codex",
		active: map[string]context.CancelFunc{},
	}
}

func (e *CodexExecutor) Host() string { return "codex" }

func (e *CodexExecutor) Discover(ctx context.Context) (Capabilities, error) {
	caps := Capabilities{
		Host:             e.Host(),
		SupportsJSON:     true,
		SupportsWorktree: true,
		SupportsReadOnly: true,
	}
	bin := e.Binary
	if strings.TrimSpace(bin) == "" {
		bin = "codex"
	}
	p, err := e.Runner.LookPath(bin)
	if err != nil {
		caps.Notes = err.Error()
		return caps, nil
	}
	caps.Available = true
	caps.BinaryPath = p
	return caps, nil
}

func (e *CodexExecutor) BuildArgs(a Assignment) []string {
	enforceJudgeReadOnly(&a)
	sandbox := "workspace-write"
	if a.ReadOnly {
		sandbox = "read-only"
	}
	args := []string{"exec", "--sandbox", sandbox, "-c", `approval_policy="never"`, "--json"}
	if strings.TrimSpace(a.Workdir) != "" {
		args = append(args, "-C", a.Workdir)
	}
	if strings.TrimSpace(a.Model) != "" && a.Model != "auto" {
		args = append(args, "-m", a.Model)
	}
	if strings.TrimSpace(a.OutputSchema) != "" {
		args = append(args, "--output-schema", a.OutputSchema)
	}
	if strings.TrimSpace(a.OutputFile) != "" {
		args = append(args, "-o", a.OutputFile)
	}
	args = append(args, a.Prompt)
	return args
}

func (e *CodexExecutor) Execute(ctx context.Context, a Assignment) (ExecutionResult, error) {
	execID := newExecutionID("codex")
	res := ExecutionResult{ExecutionID: execID, Host: e.Host(), TaskID: a.TaskID}
	bin := strings.TrimSpace(e.Binary)
	if bin == "" {
		bin = "codex"
	}
	if _, err := e.Runner.LookPath(bin); err != nil {
		res.Status = StatusFailed
		res.Error = fmt.Sprintf("%v: %v", ErrExecutorUnavailable, err)
		return res, fmt.Errorf("%w: %v", ErrExecutorUnavailable, err)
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
		res.Error = err.Error()
		return res, err
	}
	res.Status = StatusCompleted
	if strings.TrimSpace(a.OutputFile) != "" {
		res.Artifacts = append(res.Artifacts, a.OutputFile)
	}
	return res, nil
}

func (e *CodexExecutor) Cancel(_ context.Context, executionID string) error {
	e.mu.Lock()
	cancel, ok := e.active[executionID]
	e.mu.Unlock()
	if !ok {
		return ErrExecutionNotFound
	}
	cancel()
	return nil
}
