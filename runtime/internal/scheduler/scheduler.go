package scheduler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/mahik504/orchestra-workflow/runtime/internal/dispatch"
	"github.com/mahik504/orchestra-workflow/runtime/internal/mission"
	"github.com/mahik504/orchestra-workflow/runtime/internal/worktree"
)

const (
	TaskPending      = "pending"
	TaskRunning      = "running"
	TaskCompleted    = "completed"
	TaskWaitingHuman = "waiting_human"
	TaskFailed       = "failed"
)

// Verifier runs deterministic backpressure checks after a worker iteration (build/test/lint/playwright).
type Verifier interface {
	Verify(ctx context.Context, node *TaskNode, res dispatch.ExecutionResult) (passed bool, findings string, err error)
}

// TaskNode is one bounded unit of work inside a DAG mission run.
type TaskNode struct {
	ID                string                       `json:"id"`
	Title             string                       `json:"title"`
	WorkerID          string                       `json:"worker_id"`
	Role              mission.WorkerRole           `json:"role"`
	Specialization    mission.WorkerSpecialization `json:"specialization,omitempty"`
	ModelClass        string                       `json:"model_class,omitempty"`
	PreferredHost     string                       `json:"preferred_host,omitempty"`
	DependsOn         []string                     `json:"depends_on,omitempty"`
	ReadableFiles     []string                     `json:"readable_files,omitempty"`
	OwnedFiles        []string                     `json:"owned_files,omitempty"`
	RequiredArtifacts []string                     `json:"required_artifacts,omitempty"`
	Acceptance        []string                     `json:"acceptance,omitempty"`
	MaxRetries        int                          `json:"max_retries,omitempty"`
	RequiresHumanGate bool                         `json:"requires_human_gate,omitempty"`
	Approved          bool                         `json:"approved,omitempty"`
	Status            string                       `json:"status,omitempty"`
	Attempts          int                          `json:"attempts,omitempty"`
	LastError         string                       `json:"last_error,omitempty"`
}

// DAGMission defines a dependency graph of specialized worker nodes.
type DAGMission struct {
	Mission              *mission.Mission `json:"mission"`
	Workspace            string           `json:"workspace"`
	MaxConcurrentWriters int              `json:"max_concurrent_writers"`
	UseWorktrees         bool             `json:"use_worktrees,omitempty"`
	Nodes                []*TaskNode      `json:"nodes"`
}

// Validate checks dependencies exist, rejects cycles, and blocks conflicting same-mission OwnedFiles on parallel builders.
func (g *DAGMission) Validate() error {
	if g == nil || g.Mission == nil {
		return fmt.Errorf("dag mission requires mission")
	}
	if len(g.Nodes) == 0 {
		return fmt.Errorf("dag mission has no tasks")
	}
	byID := make(map[string]*TaskNode, len(g.Nodes))
	for _, n := range g.Nodes {
		if n == nil || strings.TrimSpace(n.ID) == "" {
			return fmt.Errorf("task node id is required")
		}
		if _, dup := byID[n.ID]; dup {
			return fmt.Errorf("duplicate task id %q", n.ID)
		}
		byID[n.ID] = n
	}
	for _, n := range g.Nodes {
		for _, dep := range n.DependsOn {
			if _, ok := byID[dep]; !ok {
				return fmt.Errorf("task %q depends on missing task %q", n.ID, dep)
			}
		}
	}
	// Cycle check via 3-color DFS
	const (
		unvisited = 0
		visiting  = 1
		visited   = 2
	)
	color := make(map[string]int, len(g.Nodes))
	var visit func(string) error
	visit = func(id string) error {
		switch color[id] {
		case visiting:
			return fmt.Errorf("dependency cycle involving task %q", id)
		case visited:
			return nil
		}
		color[id] = visiting
		for _, dep := range byID[id].DependsOn {
			if err := visit(dep); err != nil {
				return err
			}
		}
		color[id] = visited
		return nil
	}
	for _, n := range g.Nodes {
		if err := visit(n.ID); err != nil {
			return err
		}
	}

	// Same-mission ownership conflict check across parallel-eligible non-judge writers
	var capsules []*mission.Capsule
	for _, n := range g.Nodes {
		if n.Role == mission.RoleJudge || len(n.OwnedFiles) == 0 {
			continue
		}
		workerID := n.WorkerID
		if workerID == "" {
			workerID = n.ID
		}
		capsules = append(capsules, &mission.Capsule{
			MissionID:  g.Mission.ID,
			TaskID:     n.ID,
			WorkerID:   workerID,
			Role:       n.Role,
			OwnedFiles: n.OwnedFiles,
		})
	}
	// If two workers claim the same file, only permit if one strictly depends on the other sequentially.
	for i := 0; i < len(capsules); i++ {
		for j := i + 1; j < len(capsules); j++ {
			conflicts := mission.OwnershipConflict([]*mission.Capsule{capsules[i], capsules[j]})
			if len(conflicts) > 0 && !reaches(byID, capsules[i].TaskID, capsules[j].TaskID) && !reaches(byID, capsules[j].TaskID, capsules[i].TaskID) {
				return fmt.Errorf("concurrent ownership conflict: %s", strings.Join(conflicts, "; "))
			}
		}
	}
	return nil
}

func reaches(byID map[string]*TaskNode, target, start string) bool {
	seen := map[string]bool{}
	stack := []string{start}
	for len(stack) > 0 {
		cur := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		node := byID[cur]
		if node == nil {
			continue
		}
		for _, dep := range node.DependsOn {
			if dep == target {
				return true
			}
			if !seen[dep] {
				seen[dep] = true
				stack = append(stack, dep)
			}
		}
	}
	return false
}

// RunReport summarizes DAG completion, paused gates, or bounded loop failures.
type RunReport struct {
	MissionID string                              `json:"mission_id"`
	Status    mission.MissionStatus               `json:"status"`
	StatePath string                              `json:"state_path"`
	TasksPath string                              `json:"tasks_path"`
	Results   map[string]dispatch.ExecutionResult `json:"results"`
	PausedOn  string                              `json:"paused_on,omitempty"`
}

// Run executes ready tasks in topological order respecting MaxConcurrentWriters, human gates, and bounded Ralph retries.
func Run(ctx context.Context, g *DAGMission, executors map[string]dispatch.Executor, verifier Verifier) (RunReport, error) {
	rep := RunReport{Results: map[string]dispatch.ExecutionResult{}}
	if err := g.Validate(); err != nil {
		return rep, err
	}
	rep.MissionID = g.Mission.ID
	maxWriters := g.MaxConcurrentWriters
	if maxWriters <= 0 {
		maxWriters = 2
	}
	for _, n := range g.Nodes {
		if n.Status == "" {
			n.Status = TaskPending
		}
	}

	byID := make(map[string]*TaskNode, len(g.Nodes))
	for _, n := range g.Nodes {
		byID[n.ID] = n
	}

	persist := func(status mission.MissionStatus) error {
		rep.Status = status
		var err error
		rep.StatePath, rep.TasksPath, err = writeCheckpoints(g, status)
		return err
	}

	for {
		if err := ctx.Err(); err != nil {
			_ = persist(mission.StatusFailed)
			return rep, err
		}

		var ready []*TaskNode
		waitingGate := ""
		failedTask := ""
		allDone := true
		for _, n := range g.Nodes {
			if n.Status == TaskFailed {
				failedTask = n.ID
				allDone = false
				continue
			}
			if n.Status == TaskCompleted {
				continue
			}
			allDone = false
			depsOK := true
			for _, dep := range n.DependsOn {
				if byID[dep].Status != TaskCompleted {
					depsOK = false
					break
				}
			}
			if !depsOK {
				continue
			}
			if !artifactsExist(g.Workspace, n.RequiredArtifacts) {
				n.Status = TaskFailed
				n.LastError = "required artifacts missing from prior stage"
				failedTask = n.ID
				continue
			}
			if n.RequiresHumanGate && !n.Approved {
				n.Status = TaskWaitingHuman
				if waitingGate == "" {
					waitingGate = n.ID
				}
				continue
			}
			ready = append(ready, n)
		}

		if failedTask != "" {
			_ = persist(mission.StatusFailed)
			return rep, fmt.Errorf("task %q failed: %s", failedTask, byID[failedTask].LastError)
		}
		if allDone {
			if err := persist(mission.StatusSucceeded); err != nil {
				return rep, err
			}
			return rep, nil
		}
		if len(ready) == 0 && waitingGate != "" {
			rep.PausedOn = waitingGate
			if err := persist(mission.StatusWaitingHuman); err != nil {
				return rep, err
			}
			return rep, nil
		}
		if len(ready) == 0 {
			_ = persist(mission.StatusFailed)
			return rep, errors.New("scheduler stalled: no runnable tasks")
		}

		// Cap concurrent builders to MaxConcurrentWriters.
		var batch []*TaskNode
		writers := 0
		for _, n := range ready {
			if n.Role != mission.RoleJudge {
				if writers >= maxWriters {
					continue
				}
				writers++
			}
			batch = append(batch, n)
		}

		var mu sync.Mutex
		var wg sync.WaitGroup
		for _, node := range batch {
			n := node
			n.Status = TaskRunning
			wg.Add(1)
			go func() {
				defer wg.Done()
				res := executeNodeRalphLoop(ctx, g, n, executors, verifier)
				mu.Lock()
				rep.Results[n.ID] = res
				mu.Unlock()
			}()
		}
		wg.Wait()
		_ = persist(mission.StatusRunning)
	}
}

func executeNodeRalphLoop(ctx context.Context, g *DAGMission, n *TaskNode, executors map[string]dispatch.Executor, verifier Verifier) dispatch.ExecutionResult {
	maxAttempts := 1 + n.MaxRetries
	if maxAttempts < 1 {
		maxAttempts = 1
	}
	ex := resolveExecutor(n.PreferredHost, executors)
	workerID := n.WorkerID
	if workerID == "" {
		workerID = n.ID
	}

	var lastRes dispatch.ExecutionResult
	var feedback string
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		n.Attempts = attempt
		cap, _, err := mission.Compile(mission.CompileRequest{
			Mission:        g.Mission,
			TaskID:         n.ID,
			WorkerID:       workerID,
			Role:           n.Role,
			Specialization: n.Specialization,
			Files:          n.OwnedFiles,
			ReadableFiles:  n.ReadableFiles,
		})
		if err != nil {
			n.Status = TaskFailed
			n.LastError = err.Error()
			return dispatch.ExecutionResult{TaskID: n.ID, Status: dispatch.StatusFailed, Error: err.Error()}
		}

		prompt := n.Title + "\n\nAcceptance:\n- " + strings.Join(n.Acceptance, "\n- ")
		if feedback != "" {
			prompt += "\n\nPrevious attempt failed backpressure checks:\n" + feedback
		}

		execWorkdir := g.Workspace
		var wtMgr *worktree.Manager
		var wt *worktree.Worktree
		if g.UseWorktrees && n.Role != mission.RoleJudge && strings.TrimSpace(g.Workspace) != "" {
			wtMgr = worktree.NewManager(nil)
			if wtMgr.IsGitRepo(ctx, g.Workspace) {
				if created, werr := wtMgr.Create(ctx, g.Workspace, n.ID); werr == nil {
					wt = created
					execWorkdir = created.Path
				}
			}
		}

		var preJudgeSnap *WorkspaceSnapshot
		if n.Role == mission.RoleJudge && strings.TrimSpace(g.Workspace) != "" {
			preJudgeSnap, _ = CaptureWorkspaceSnapshot(g.Workspace)
		}

		res, err := ex.Execute(ctx, dispatch.Assignment{
			MissionID: g.Mission.ID,
			TaskID:    n.ID,
			WorkerID:  workerID,
			Host:      ex.Host(),
			Prompt:    prompt,
			Workdir:   execWorkdir,
			ReadOnly:  n.Role == mission.RoleJudge,
			Capsule:   cap,
		})

		if wt != nil && wtMgr != nil {
			if err == nil && res.Status == dispatch.StatusCompleted {
				changed, syncErr := wtMgr.SyncBack(ctx, wt, n.OwnedFiles)
				if syncErr != nil {
					_ = wtMgr.Cleanup(ctx, wt)
					feedback = syncErr.Error()
					lastRes = dispatch.ExecutionResult{
						TaskID: n.ID,
						Host:   ex.Host(),
						Status: dispatch.StatusFailed,
						Error:  syncErr.Error(),
					}
					continue
				}
				if len(changed) > 0 {
					res.Artifacts = append(res.Artifacts, changed...)
				}
			}
			_ = wtMgr.Cleanup(ctx, wt)
		}

		if preJudgeSnap != nil {
			if diffs := preJudgeSnap.DetectMutations(g.Workspace); len(diffs) > 0 {
				msg := fmt.Sprintf("judge boundary violation: read-only worker modified files %v", diffs)
				res.Status = dispatch.StatusFailed
				res.Error = msg
				lastRes = res
				n.Status = TaskFailed
				n.LastError = msg
				return res
			}
		}

		lastRes = res
		if res.Status == dispatch.StatusAwaitingOperator {
			n.Status = TaskWaitingHuman
			return res
		}
		if err != nil || res.Status != dispatch.StatusCompleted {
			feedback = res.Error
			if err != nil && feedback == "" {
				feedback = err.Error()
			}
			continue
		}
		if verifier != nil {
			ok, findings, verr := verifier.Verify(ctx, n, res)
			if verr != nil {
				feedback = verr.Error()
				continue
			}
			if !ok {
				feedback = findings
				continue
			}
		}
		n.Status = TaskCompleted
		n.LastError = ""
		return res
	}
	n.Status = TaskFailed
	if feedback == "" {
		feedback = "exceeded bounded Ralph retry budget"
	}
	n.LastError = feedback
	return lastRes
}

func resolveExecutor(preferred string, executors map[string]dispatch.Executor) dispatch.Executor {
	if preferred != "" {
		if ex, ok := executors[preferred]; ok && ex != nil {
			return ex
		}
	}
	if ex, ok := executors["manual"]; ok && ex != nil {
		return ex
	}
	return dispatch.NewManualExecutor()
}

func artifactsExist(workspace string, reqs []string) bool {
	if len(reqs) == 0 || strings.TrimSpace(workspace) == "" {
		return true
	}
	for _, rel := range reqs {
		p := rel
		if !filepath.IsAbs(p) {
			p = filepath.Join(workspace, rel)
		}
		if _, err := os.Stat(p); err != nil {
			return false
		}
	}
	return true
}

func writeCheckpoints(g *DAGMission, status mission.MissionStatus) (string, string, error) {
	dir := mission.RunDir(g.Workspace, g.Mission.ID)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", "", err
	}
	if g.Mission != nil {
		mCopy := *g.Mission
		mCopy.Status = status
		if rawM, merr := json.MarshalIndent(mCopy, "", "  "); merr == nil {
			if werr := atomicWrite(filepath.Join(dir, "mission.json"), rawM); werr != nil {
				return "", "", werr
			}
		}
	}
	tasksPath := filepath.Join(dir, "tasks.json")
	rawTasks, err := json.MarshalIndent(g.Nodes, "", "  ")
	if err != nil {
		return "", "", err
	}
	if err := atomicWrite(tasksPath, rawTasks); err != nil {
		return "", "", err
	}

	var md strings.Builder
	md.WriteString(fmt.Sprintf("# Mission State: %s\n\n", g.Mission.ID))
	md.WriteString(fmt.Sprintf("- **Status:** `%s`\n", status))
	md.WriteString(fmt.Sprintf("- **Updated:** `%s`\n\n", time.Now().UTC().Format(time.RFC3339)))
	md.WriteString("| Task | Worker | Role / Specialization | Status | Attempts |\n| :--- | :--- | :--- | :--- | :--- |\n")
	for _, n := range g.Nodes {
		md.WriteString(fmt.Sprintf("| %s | %s | %s / %s | `%s` | %d |\n",
			n.ID, n.WorkerID, n.Role, n.Specialization, n.Status, n.Attempts))
	}
	statePath := filepath.Join(dir, "STATE.md")
	return statePath, tasksPath, atomicWrite(statePath, []byte(md.String()))
}

func atomicWrite(path string, raw []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()
	if _, err := tmp.Write(raw); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	cleanup = false
	return nil
}
