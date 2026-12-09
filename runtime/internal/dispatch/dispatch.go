package dispatch

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	"github.com/mahik504/orchestra-workflow/runtime/internal/mission"
)

var (
	ErrExecutorUnavailable = errors.New("executor binary unavailable on PATH")
	ErrExecutionNotFound   = errors.New("execution id not active")
)

const (
	StatusCompleted        = "completed"
	StatusFailed           = "failed"
	StatusTimedOut         = "timed_out"
	StatusCanceled         = "canceled"
	StatusAwaitingOperator = "awaiting_operator"
)

// Capabilities reports what a local host executor supports at runtime.
type Capabilities struct {
	Host             string   `json:"host"`
	Available        bool     `json:"available"`
	BinaryPath       string   `json:"binary_path,omitempty"`
	SupportsJSON     bool     `json:"supports_json"`
	SupportsWorktree bool     `json:"supports_worktree"`
	SupportsReadOnly bool     `json:"supports_readonly"`
	Models           []string `json:"models,omitempty"`
	Notes            string   `json:"notes,omitempty"`
}

// Assignment binds one mission capsule or scoped prompt to an executor without hardcoding vendor lock-in.
type Assignment struct {
	MissionID    string           `json:"mission_id"`
	TaskID       string           `json:"task_id"`
	WorkerID     string           `json:"worker_id"`
	Host         string           `json:"host,omitempty"`
	Model        string           `json:"model,omitempty"`
	Effort       string           `json:"effort,omitempty"`
	Prompt       string           `json:"prompt"`
	Workdir      string           `json:"workdir"`
	ReadOnly     bool             `json:"read_only"`
	Capsule      *mission.Capsule `json:"capsule,omitempty"`
	Timeout      time.Duration    `json:"timeout,omitempty"`
	OutputSchema string           `json:"output_schema,omitempty"`
	OutputFile   string           `json:"output_file,omitempty"`
}

// ExecutionResult captures verifiable executor outputs for downstream artifacts and receipts.
type ExecutionResult struct {
	ExecutionID  string        `json:"execution_id"`
	Host         string        `json:"host"`
	TaskID       string        `json:"task_id"`
	Status       string        `json:"status"`
	ExitCode     int           `json:"exit_code"`
	Stdout       string        `json:"stdout,omitempty"`
	Stderr       string        `json:"stderr,omitempty"`
	Artifacts    []string      `json:"artifacts,omitempty"`
	ManualPacket string        `json:"manual_packet,omitempty"`
	Duration     time.Duration `json:"duration"`
	Error        string        `json:"error,omitempty"`
}

// Executor abstracts host-specific non-interactive CLI or manual handoff execution.
type Executor interface {
	Host() string
	Discover(ctx context.Context) (Capabilities, error)
	Execute(ctx context.Context, a Assignment) (ExecutionResult, error)
	Cancel(ctx context.Context, executionID string) error
}

func enforceJudgeReadOnly(a *Assignment) {
	if a.Capsule != nil && a.Capsule.Role == mission.RoleJudge {
		a.ReadOnly = true
		a.Capsule.OwnedFiles = nil
	}
}

func newExecutionID(prefix string) string {
	var b [6]byte
	if _, err := rand.Read(b[:]); err != nil {
		return prefix + "-fallback"
	}
	return prefix + "-" + hex.EncodeToString(b[:])
}
