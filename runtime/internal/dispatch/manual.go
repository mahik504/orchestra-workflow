package dispatch

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ManualExecutor emits a deterministic operator handoff packet when automated CLI dispatch is unavailable or interactive.
type ManualExecutor struct{}

func NewManualExecutor() *ManualExecutor { return &ManualExecutor{} }

func (e *ManualExecutor) Host() string { return "manual" }

func (e *ManualExecutor) Discover(_ context.Context) (Capabilities, error) {
	return Capabilities{
		Host:             e.Host(),
		Available:        true,
		SupportsReadOnly: true,
		Notes:            "Always-ready structured operator handoff fallback",
	}, nil
}

func (e *ManualExecutor) Execute(_ context.Context, a Assignment) (ExecutionResult, error) {
	enforceJudgeReadOnly(&a)
	execID := newExecutionID("manual")
	taskID := strings.TrimSpace(a.TaskID)
	if taskID == "" {
		taskID = "task"
	}
	var b strings.Builder
	b.WriteString("# Orchestra Operator Handoff Packet\n\n")
	b.WriteString(fmt.Sprintf("- **Mission:** `%s`\n", a.MissionID))
	b.WriteString(fmt.Sprintf("- **Task:** `%s` (`%s`)\n", taskID, a.WorkerID))
	b.WriteString(fmt.Sprintf("- **ReadOnly:** `%v`\n", a.ReadOnly))
	if a.Model != "" {
		b.WriteString(fmt.Sprintf("- **Preferred Model:** `%s`\n", a.Model))
	}
	if a.Capsule != nil {
		b.WriteString(fmt.Sprintf("- **Role / Specialization:** `%s` / `%s`\n", a.Capsule.Role, a.Capsule.Specialization))
		if len(a.Capsule.ReadableFiles) > 0 {
			b.WriteString("- **Readable Files:** " + strings.Join(a.Capsule.ReadableFiles, ", ") + "\n")
		}
		if len(a.Capsule.OwnedFiles) > 0 {
			b.WriteString("- **Owned Files (Writable):** " + strings.Join(a.Capsule.OwnedFiles, ", ") + "\n")
		}
	}
	b.WriteString("\n## Prompt\n\n" + a.Prompt + "\n")

	out := ExecutionResult{
		ExecutionID: execID,
		Host:        e.Host(),
		TaskID:      taskID,
		Status:      StatusAwaitingOperator,
	}
	if strings.TrimSpace(a.Workdir) != "" {
		dir := filepath.Join(a.Workdir, ".orchestra", "handoff")
		if err := os.MkdirAll(dir, 0755); err == nil {
			packetPath := filepath.Join(dir, taskID+".md")
			if err := os.WriteFile(packetPath, []byte(b.String()), 0644); err == nil {
				out.ManualPacket = packetPath
				out.Artifacts = append(out.Artifacts, packetPath)
			}
		}
	}
	return out, nil
}

func (e *ManualExecutor) Cancel(_ context.Context, _ string) error {
	return ErrExecutionNotFound
}
