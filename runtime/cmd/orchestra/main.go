package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/mahik504/orchestra-workflow/runtime/internal/adapters"
	"github.com/mahik504/orchestra-workflow/runtime/internal/benchmark"
	"github.com/mahik504/orchestra-workflow/runtime/internal/classifier"
	"github.com/mahik504/orchestra-workflow/runtime/internal/compile"
	"github.com/mahik504/orchestra-workflow/runtime/internal/dispatch"
	"github.com/mahik504/orchestra-workflow/runtime/internal/engine"
	"github.com/mahik504/orchestra-workflow/runtime/internal/handoff"
	"github.com/mahik504/orchestra-workflow/runtime/internal/mcpserver"
	"github.com/mahik504/orchestra-workflow/runtime/internal/memory"
	"github.com/mahik504/orchestra-workflow/runtime/internal/mission"
	"github.com/mahik504/orchestra-workflow/runtime/internal/onboard"
	"github.com/mahik504/orchestra-workflow/runtime/internal/resources"
	"github.com/mahik504/orchestra-workflow/runtime/internal/scheduler"
	"github.com/mahik504/orchestra-workflow/runtime/internal/vault"
	"github.com/mahik504/orchestra-workflow/runtime/internal/visual"
)

var buildVersion = "dev"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]
	args := os.Args[2:]

	switch command {
	case "init":
		runInit(args)
	case "doctor":
		runDoctor(args)
	case "classify":
		runClassify(args)
	case "route", "plan":
		runPlan(args)
	case "run":
		runRun(args)
	case "verify":
		os.Exit(runVerify(args))
	case "handoff":
		runHandoff(args)
	case "receipt":
		runReceipt(args)
	case "sync":
		runSync(args)
	case "memory":
		runMemory(args)
	case "add":
		runAdd(args)
	case "compile":
		runCompile(args)
	case "vault":
		os.Exit(runVault(args))
	case "dispatch":
		os.Exit(runDispatch(args))
	case "resume":
		os.Exit(runResume(args))
	case "executors":
		runExecutors(args)
	case "eval":
		os.Exit(runEval(args))
	case "mcp-serve":
		if err := mcpserver.Serve(os.Stdin, os.Stdout, resolveRegistryFile("routing.json", "")); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "lifecycle":
		runLifecycle(args)
	default:
		fmt.Printf("Unknown command: %s\n", command)
		printUsage()
		os.Exit(1)
	}
}

func binaryLine() string {
	pin := contractVersion()
	if buildVersion == pin {
		return fmt.Sprintf("Binary:         [OK] %s\n", pin)
	}
	return fmt.Sprintf("Binary:         [NOTE] process reports %s; VERSION is %s. Rebuild with kit/install-local-engine.ps1\n", buildVersion, pin)
}

func quarantineReport(workspace, quarantinePath string) string {
	info, err := os.Stat(quarantinePath)
	if err != nil || !info.IsDir() {
		return fmt.Sprintf("Quarantine:      [ABSENT] %s\n", quarantinePath)
	}
	status, _ := resources.AuditQuarantineState(workspace, quarantinePath)
	if status != nil && !status.IsStrictlyIsolated {
		return fmt.Sprintf("Quarantine:      [FAIL] %s is inside the workspace\n", quarantinePath)
	}
	count := 0
	if status != nil {
		count = status.QuarantinedCount
	}
	return fmt.Sprintf("Quarantine:      [ISOLATED] %d entries at %s\n", count, quarantinePath)
}

func parityDoctorLine(report *adapters.ParityReport, err error) string {
	if err != nil || report == nil {
		return fmt.Sprintf("Host Parity:     [FAIL] Could not verify host skill parity: %v\n", err)
	}
	if report.HostsPresent == 0 {
		return "Host Parity:     [NOT_RUN] no host skill directory exists\n"
	}
	if !report.IsParityComplete {
		return fmt.Sprintf("Host Parity:     [WARN] present=%d absent=%s\n", report.HostsPresent, report.AbsentHosts)
	}
	return fmt.Sprintf("Host Parity:     [OK] %d skills on %d hosts\n", report.CanonicalSkillCount, report.HostsPresent)
}

func planTask(flagValue string, rest []string) (string, error) {
	raw := strings.TrimSpace(flagValue)
	if raw == "" && len(rest) > 0 {
		raw = strings.TrimSpace(strings.Join(rest, " "))
	}
	if raw == "" {
		return "", fmt.Errorf("task is required")
	}
	return raw, nil
}

func printCompileManifest(task, host string) error {
	routes, err := compile.LoadRoutes(resolveRegistryFile("routing.json", ""))
	if err != nil {
		return err
	}
	manifest, err := compile.Compile(task, host, routes)
	if err != nil {
		return err
	}
	raw, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(raw))
	return nil
}

func contractVersion() string {
	raw, err := os.ReadFile(filepath.Join(resolveWorkflowRoot(), "VERSION"))
	if err != nil {
		return "unknown"
	}
	return strings.TrimSpace(string(raw))
}

func printUsage() {
	fmt.Printf("Orchestra %s — control plane for agentic IDEs\n", contractVersion())
	fmt.Println("ORCHESTRA = CONTROL PLANE. SKILLS / MCPs / PLUGINS / LIBRARIES = CAPABILITIES. AGENTS = EXECUTORS. BRAIN = MEMORY. REGISTRY = RESOURCE KNOWLEDGE.")
	if pin := os.Getenv("ORCHESTRA_CONTRACT"); pin != "" {
		fmt.Printf("ORCHESTRA_CONTRACT pin: %s (see kit/ROLLBACK.md)\n", pin)
	}
	fmt.Println("Usage: orchestra <command> [arguments]")
	fmt.Println("\nCommands:")
	fmt.Println("  init      Initialize a fresh orchestra workspace")
	fmt.Println("  doctor    Exhaustive environment, registry, quarantine, and visual QA diagnostic")
	fmt.Println("  classify  Parse and classify a task request")
	fmt.Println("  plan      Synthesize 8-stage execution manifest without side effects")
	fmt.Println("  route     Alias for plan")
	fmt.Println("  run       Execute full 8-stage pipeline (Discover -> Classify -> Research -> Synthesize -> Design System -> Implement -> Visual QA -> Iterate)")
	fmt.Println("  verify    Run standalone multi-viewport Visual QA and project verification")
	fmt.Println("  handoff   Inspect or initialize state handoff between agents")
	fmt.Println("  receipt   Write an execution receipt for a capsule that was run")
	fmt.Println("  sync      Synchronize and verify active skill parity across configured hosts")
	fmt.Println("  memory    Query, record, or scrub private resource telemetry (list, stats, record, scrub)")
	fmt.Println("  add        Add a resource URL from user intent (Brain overlay, not the public router)")
	fmt.Println("  compile   Print the task manifest as JSON (--unified merges graph & profiles). No installs.")
	fmt.Println("  vault     Manage private Obsidian Brain WIKI (status | init | ingest | lint)")
	fmt.Println("  dispatch  Plan and run a bounded cross-host DAG mission (antigravity/codex/manual)")
	fmt.Println("  resume    Approve a paused human gate and resume a persisted DAG mission")
	fmt.Println("  executors Discover available cross-host executors and advise model division (--advise)")
	fmt.Println("  eval      Run isolated multi-trial Raw vs Orchestra comparison (--fixture t3-debug --trials 3)")
	fmt.Println("  mcp-serve Experimental stdio MCP for compile and provenance_check")
	fmt.Println("  lifecycle  Prove submit → inspect → infer → route → memory for one resource")
}

func resolveRegistryFile(filename string, customPath string) string {
	if customPath != "" {
		if _, err := os.Stat(customPath); err == nil {
			return customPath
		}
	}

	candidates := []string{
		filepath.Join("registries", filename),
		filepath.Join("..", "registries", filename),
		filepath.Join("..", "..", "registries", filename),
		filepath.Join("..", "..", "..", "registries", filename),
	}
	if root := os.Getenv("ORCHESTRA_WORKFLOW_ROOT"); root != "" {
		candidates = append(candidates, filepath.Join(root, "registries", filename))
	}

	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return filepath.Join("registries", filename)
}

func runInit(args []string) {
	workdir, _ := os.Getwd()
	if len(args) > 0 && args[0] != "" {
		workdir = args[0]
	}

	dirs := []string{
		filepath.Join(workdir, ".orchestra"),
		filepath.Join(workdir, ".orchestra", "handoff"),
		filepath.Join(workdir, ".orchestra", "qa"),
		filepath.Join(workdir, "memory"),
		filepath.Join(workdir, "skills"),
		filepath.Join(workdir, "projects"),
	}

	for _, d := range dirs {
		if err := os.MkdirAll(d, 0755); err != nil {
			fmt.Printf("Error creating directory %s: %v\n", d, err)
			os.Exit(1)
		}
	}

	configPath := filepath.Join(workdir, ".orchestra", "config.json")
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		cfg := map[string]interface{}{
			"version":          contractVersion(),
			"default_agent":    "antigravity",
			"ponytail_mode":    "full",
			"isolation_mode":   "strict_clean",
			"storage_provider": "local_git",
		}
		bytes, _ := json.MarshalIndent(cfg, "", "  ")
		_ = os.WriteFile(configPath, bytes, 0644)
	}

	fmt.Println("[OK] Fresh Orchestra workspace initialized successfully.")
	fmt.Printf("Workspace root: %s\n", workdir)
	fmt.Println("Created clean directories: .orchestra/, memory/, skills/, projects/")
}

func runDoctor(args []string) {
	fmt.Printf("=== Orchestra %s Environment & System Doctor ===\n", contractVersion())
	if pin := os.Getenv("ORCHESTRA_CONTRACT"); pin != "" {
		fmt.Printf("Contract pin:    ORCHESTRA_CONTRACT=%s (see kit/ROLLBACK.md)\n", pin)
	} else {
		fmt.Printf("Contract pin:    unset (using VERSION %s)\n", contractVersion())
	}

	checkCmd := func(name string, args ...string) (string, bool) {
		out, err := exec.Command(name, args...).Output()
		if err != nil {
			return "[MISSING] Not detected in PATH", false
		}
		lines := strings.Split(string(out), "\n")
		return "[OK] " + strings.TrimSpace(lines[0]), true
	}

	// 1. Core Toolchain
	gitOut, _ := checkCmd("git", "--version")
	nodeOut, _ := checkCmd("node", "--version")
	npmOut, _ := checkCmd("npm", "--version")
	goOut, _ := checkCmd("go", "version")
	pyOut, _ := checkCmd("python", "--version")

	fmt.Printf("Git:             %s\n", gitOut)
	fmt.Printf("Node.js:         %s\n", nodeOut)
	fmt.Printf("npm:             %s\n", npmOut)
	fmt.Printf("Go Runtime:      %s\n", goOut)
	fmt.Printf("Python:          %s\n", pyOut)
	fmt.Print(binaryLine())

	// 2. Canonical Registries & Graph
	catPath := resolveRegistryFile("resources.json", "")
	graphPath := resolveRegistryFile("design-resource-graph.json", "")

	if cat, err := resources.LoadResourceCatalog(catPath); err == nil {
		fmt.Printf("Registry:        [OK] %s (%d canonical resources)\n", catPath, cat.Count())
	} else {
		fmt.Printf("Registry:        [FAIL] %s (%v)\n", catPath, err)
	}

	if graph, err := resources.LoadDesignGraph(graphPath); err == nil {
		fmt.Printf("Design Graph:    [OK] %s (%d domains, %d capabilities)\n", graphPath, len(graph.Domains), len(graph.Capabilities))
	} else {
		fmt.Printf("Design Graph:    [FAIL] %s (%v)\n", graphPath, err)
	}

	homeDir, _ := os.UserHomeDir()
	quarantinePath := os.Getenv("ORCHESTRA_QUARANTINE_PATH")
	if quarantinePath == "" {
		quarantinePath = filepath.Join(homeDir, ".gemini", "config", "skills_library")
	}
	fmt.Print(quarantineReport(".", quarantinePath))

	// 4. Visual QA Tooling (project-local Playwright library + Chromium).
	// Playwright MCP / Cursor browser are host adapters, not Layer A owners.
	pw := visual.ProbePlaywright()
	if pw.Available {
		fmt.Printf("Playwright lib:  [OK] %s\n", pw.Library)
		fmt.Printf("Chromium:        [OK] %s\n", pw.Chromium)
	} else {
		fmt.Printf("Playwright lib:  [OPTIONAL] %s — Layer A needs runtime/ npm install + npx playwright install chromium\n", pw.Error)
	}
	fmt.Println("Playwright MCP:  adapter only (not Layer A pass/fail)")

	// 5. Resource memory diagnostics
	workdir, _ := os.Getwd()
	memPath := memory.ResolveDefaultMemoryPath(workdir)
	if store, err := memory.NewResourceMemoryStore(memPath); err != nil {
		fmt.Printf("Memory:          [NOTE] %s (%v)\n", memPath, err)
	} else if !store.Exists() {
		fmt.Printf("Memory:          [NOT_RUN] %s is absent\n", memPath)
	} else {
		total, _, _, rate := store.GetSummary()
		aggs := store.ListAggregates()
		fmt.Printf("Memory:          [OK] %s (%d resources, %d evaluations, %.1f%% success rate)\n",
			memPath, len(aggs), total, rate*100)
	}

	overlayPath := onboard.ResolveOverlayPath(workdir)
	if doc, err := onboard.LoadOverlay(overlayPath); err == nil {
		fmt.Printf("Overlay:         [OK] %s (%d user-added resources)\n", overlayPath, len(doc.Resources))
	} else {
		fmt.Printf("Overlay:         [NOTE] %s (%v)\n", overlayPath, err)
	}

	// 6. Host Synchronization & Skill Parity
	syncEngine := adapters.NewHostSyncEngine(workdir)
	userHome, _ := os.UserHomeDir()
	parityRep, parityErr := syncEngine.VerifyParity(userHome)
	fmt.Print(parityDoctorLine(parityRep, parityErr))

	// 7. Antigravity customization budget
	if budget, err := adapters.CheckAntigravityBudget(userHome); err == nil {
		printAGBudget(budget)
	}
}

func printAGBudget(budget *adapters.AGBudgetReport) {
	if budget.GlobalSkillCount > 0 {
		fmt.Printf("AG Global skills: [OK] %d installed: %s\n",
			budget.GlobalSkillCount, strings.Join(budget.GlobalSkillNames, ", "))
	} else {
		fmt.Println("AG Global skills: [NOTE] ~/.gemini/config/skills not present")
	}

	if len(budget.BannedEnabled) > 0 {
		fmt.Printf("AG plugins:      [WARN] banned Global plugins enabled: %s\n",
			strings.Join(budget.BannedEnabled, ", "))
		fmt.Println("                 Disable science and data-agent-kit-plugin in Antigravity Settings > Customizations.")
		fmt.Println("                 Re-enable only for a job that needs AlphaFold / BigQuery.")
	} else if len(budget.BannedPresent) > 0 {
		fmt.Printf("AG plugins:      [OK] %s installed but disabled\n",
			strings.Join(budget.BannedPresent, ", "))
	} else {
		fmt.Println("AG plugins:      [OK] science / data-agent-kit not installed as Global")
	}

	if budget.HeadroomGone {
		fmt.Println("AG headroom:     [WARN] customization budget is gone — banned plugins are Global on top of the canonical skill core")
	}

	if len(budget.MCPServers) == 0 {
		fmt.Println("AG MCP:          [NOTE] no mcp_config.json (or empty)")
		return
	}
	fmt.Println("AG MCP:")
	for _, s := range budget.MCPServers {
		fmt.Printf("  %-22s %s\n", s.Name, s.Health)
	}
}

func runClassify(args []string) {
	fs := flag.NewFlagSet("classify", flag.ExitOnError)
	graphPath := fs.String("graph", "", "Path to design-resource-graph.json")
	asJSON := fs.Bool("json", false, "Emit the full brief as JSON")
	silent := fs.Bool("assume", false, "Answer no clarifying question; take the lower-risk route")
	_ = fs.Parse(args)

	raw := strings.Join(fs.Args(), " ")
	if raw == "" {
		fmt.Println("Usage: orchestra classify [--json] [--assume] \"<task description>\"")
		os.Exit(1)
	}

	graph, err := resources.LoadDesignGraph(resolveRegistryFile("design-resource-graph.json", *graphPath))
	if err != nil {
		fmt.Printf("Error loading capability graph: %v\n", err)
		os.Exit(1)
	}

	brief := classifier.NewClassifierWithGraph(graph).ClassifyBrief(raw, classifier.Options{ExtraTags: overlayTags(raw)})
	if brief.Ambiguous && *silent {
		brief.ResolveSilence()
	}

	if *asJSON {
		out, _ := json.MarshalIndent(brief, "", "  ")
		fmt.Println(string(out))
		printOverlayDecisions(raw)
		return
	}

	printBrief(brief)
	printOverlayDecisions(raw)
}

// printBrief renders the re-brief a human is expected to correct before any
// work starts. Declined routes are shown because "why not that one?" is the
// question that catches a bad classification early.
func printBrief(b *classifier.Brief) {
	fmt.Printf("Archetype:     %s", b.Archetype)
	if b.CapabilityID != "" {
		fmt.Printf("  (%s)", b.CapabilityID)
	}
	fmt.Printf("\n               %s\n", b.ArchetypeReason)
	fmt.Printf("Task type:     %s\n", b.Type)
	fmt.Printf("Quality bar:   %s — %s\n", b.QualityBar, b.QualityBarReason)
	fmt.Printf("Platform:      %s\n", b.Platform)
	fmt.Printf("Research:      %s\n", b.ResearchDepth)
	fmt.Printf("Verify:        %s\n", b.VerifyDepth)
	fmt.Printf("Design Lab:    %v — %s\n", b.DesignLabRequired, b.DesignLabReason)

	if len(b.HardConstraints) > 0 {
		fmt.Println("Constraints:")
		for _, c := range b.HardConstraints {
			fmt.Printf("  - %s\n", c)
		}
	}
	if b.Assumed {
		fmt.Printf("\n[ASSUMED] %s\n", b.AssumptionNote)
	}
	if b.Ambiguous {
		fmt.Printf("\n[QUESTION] %s\n", b.ClarifyingQuestion)
	}
	if len(b.UnknownTechnology) > 0 {
		fmt.Printf("\n[UNKNOWN] not in the graph, research and register: %s\n", strings.Join(b.UnknownTechnology, ", "))
	}

	fmt.Println("\nRoutes considered:")
	for _, c := range b.Considered {
		mark := "take"
		if c.Declined {
			mark = "skip"
		}
		fmt.Printf("  [%s] %-21s %6.2f  %s\n", mark, c.CapabilityID, c.Score, c.DeclineReason)
	}
}

func runPlan(args []string) {
	fs := flag.NewFlagSet("plan", flag.ExitOnError)
	taskStr := fs.String("task", "", "Task description or PRD text")
	catalogPath := fs.String("catalog", "", "Path to resources.json")
	graphPath := fs.String("graph", "", "Path to design-resource-graph.json")
	outputFormat := fs.String("output", "manifest", "Output format: manifest, json, summary")
	skipGate := fs.Bool("skip-visual-gate", false, "Bypass human approval gate")
	showCompile := fs.Bool("manifest", false, "Also print the compile manifest")
	_ = fs.Parse(args)

	rawTask, err := planTask(*taskStr, fs.Args())
	if err != nil {
		fmt.Println("Usage: orchestra plan --task \"<task description>\"")
		os.Exit(1)
	}
	if *showCompile {
		if err := printCompileManifest(rawTask, "cursor"); err != nil {
			fmt.Printf("[FAIL] compile manifest: %v\n", err)
			os.Exit(1)
		}
	}

	resolvedCat := resolveRegistryFile("resources.json", *catalogPath)
	catalog, err := resources.LoadResourceCatalog(resolvedCat)
	if err != nil {
		fmt.Printf("[FAIL] Could not load resource catalog from %s: %v\n", resolvedCat, err)
		os.Exit(1)
	}
	attachOverlay(catalog)

	resolvedGraph := resolveRegistryFile("design-resource-graph.json", *graphPath)
	graph, err := resources.LoadDesignGraph(resolvedGraph)
	if err != nil {
		fmt.Printf("[FAIL] Could not load design graph from %s: %v\n", resolvedGraph, err)
		os.Exit(1)
	}

	pipeline := engine.NewDesignPipeline(catalog, graph, nil, nil)
	taskReq := &engine.TaskRequest{
		ID:             "cli-plan-task",
		RawRequest:     rawTask,
		SkipVisualGate: *skipGate,
		DryRun:         true,
	}

	plan, err := pipeline.Plan(context.Background(), taskReq)
	if err != nil {
		fmt.Printf("[FAIL] Planning failed: %v\n", err)
		os.Exit(1)
	}

	switch strings.ToLower(*outputFormat) {
	case "json":
		b, _ := json.MarshalIndent(plan, "", "  ")
		fmt.Println(string(b))
	case "summary":
		fmt.Printf("Task Archetype:       %s\n", plan.PrimaryArchetype)
		fmt.Printf("Estimated Token Cost: %.0f tokens\n", plan.EstimatedTokenCost)
		fmt.Printf("Human Gate Required:  %v (%s)\n", plan.RequiresHumanGate, plan.ApprovalReason)
		fmt.Printf("Active Directives:    %d\n", len(plan.ExecutionDirectives))
	default:
		fmt.Println(plan.GenerateExecutionManifest())
		fmt.Printf("Estimated Context Cost: %.0f tokens\n", plan.EstimatedTokenCost)
		if plan.RequiresHumanGate {
			fmt.Printf("\n[GATE ALERT] Human approval gate is REQUIRED before execution.\nReason: %s\n", plan.ApprovalReason)
		}
	}
}

func runRun(args []string) {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	taskStr := fs.String("task", "", "Task description")
	workdir := fs.String("workdir", ".", "Project working directory")
	autoApprove := fs.Bool("auto-approve", false, "Auto-approve human design gate")
	skipGate := fs.Bool("skip-visual-gate", false, "Bypass Design Lab write lock")
	maxIterations := fs.Int("max-iterations", 3, "Max QA iteration loops")
	catalogPath := fs.String("catalog", "", "Path to resources.json")
	graphPath := fs.String("graph", "", "Path to design-resource-graph.json")
	showCompile := fs.Bool("manifest", false, "Also print the compile manifest")
	useDAG := fs.Bool("dag", false, "Run via cross-host DAG dispatcher & scheduler")
	_ = fs.Parse(args)

	if *useDAG {
		var dagArgs []string
		if *taskStr != "" {
			dagArgs = append(dagArgs, "--task", *taskStr)
		}
		if *workdir != "" {
			dagArgs = append(dagArgs, "--workdir", *workdir)
		}
		if *autoApprove || *skipGate {
			dagArgs = append(dagArgs, "--auto-approve")
		}
		dagArgs = append(dagArgs, fs.Args()...)
		os.Exit(runDispatch(dagArgs))
	}

	rawTask, err := planTask(*taskStr, fs.Args())
	if err != nil {
		fmt.Println("Usage: orchestra run --task \"<task description>\" [--auto-approve]")
		os.Exit(1)
	}
	if *showCompile {
		if err := printCompileManifest(rawTask, "cursor"); err != nil {
			fmt.Printf("[FAIL] compile manifest: %v\n", err)
			os.Exit(1)
		}
	}

	resolvedCat := resolveRegistryFile("resources.json", *catalogPath)
	catalog, err := resources.LoadResourceCatalog(resolvedCat)
	if err != nil {
		fmt.Printf("[FAIL] Resource catalog error from %s: %v\n", resolvedCat, err)
		os.Exit(1)
	}
	attachOverlay(catalog)

	resolvedGraph := resolveRegistryFile("design-resource-graph.json", *graphPath)
	graph, err := resources.LoadDesignGraph(resolvedGraph)
	if err != nil {
		fmt.Printf("[FAIL] Design graph error from %s: %v\n", resolvedGraph, err)
		os.Exit(1)
	}

	pipeline := engine.NewDesignPipeline(catalog, graph, nil, nil)
	pipeline.MaxIterations = *maxIterations

	taskReq := &engine.TaskRequest{
		ID:             "cli-exec-task",
		RawRequest:     rawTask,
		WorkspaceRoot:  *workdir,
		SkipVisualGate: *autoApprove || *skipGate,
		MaxIterations:  *maxIterations,
	}

	fmt.Printf("[Orchestra] Starting 8-stage execution for: %s\n", rawTask)
	result, err := pipeline.Execute(context.Background(), taskReq)
	if err != nil {
		if err == engine.ErrHumanGateRequired {
			fmt.Println("\n[GATE HALTED] Human approval required before writing code.")
			fmt.Println("Run with --auto-approve to bypass in automated testing environments.")
			os.Exit(2)
		}
		fmt.Printf("\n[FAIL] Pipeline execution failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("\n=== Pipeline Execution Summary ===")
	fmt.Printf("Status:        %s\n", result.Status)
	fmt.Printf("Archetype:     %s\n", result.Archetype)
	fmt.Printf("Iterations:    %d\n", result.IterationCount)
	fmt.Printf("Duration:      %s\n", result.TotalDuration)
	if result.ReferenceLogPath != "" {
		fmt.Printf("Reference Log: %s\n", result.ReferenceLogPath)
	}
	if result.DesignMDPath != "" {
		fmt.Printf("DESIGN.md:     %s\n", result.DesignMDPath)
	}
	fmt.Printf("Visual QA:     Passed=%v (Screenshots: %d)\n", result.VisualQAPassed, len(result.Screenshots))
	if result.HandoffStatePath != "" {
		fmt.Printf("Handoff State: %s\n", result.HandoffStatePath)
	}
}

func runVerify(args []string) int {
	fs := flag.NewFlagSet("verify", flag.ExitOnError)
	viewportsStr := fs.String("viewports", "desktop,tablet,mobile", "Viewports to verify")
	outDir := fs.String("output-dir", filepath.Join(".orchestra", "qa"), "Output directory for screenshots and report")
	strict := fs.Bool("strict", false, "Fail on any warning or anti-pattern match")
	_ = fs.Parse(args)

	fmt.Println("=== Orchestra V3 Multi-Viewport Visual QA Runner ===")
	selected, err := visual.SelectViewports(*viewportsStr)
	if err != nil {
		fmt.Printf("[FAIL] %v\n", err)
		return 1
	}
	fmt.Printf("Viewports:       %s\n", *viewportsStr)
	fmt.Printf("Report Dir:      %s\n", *outDir)

	workdir, _ := os.Getwd()
	pkgJson := filepath.Join(workdir, "package.json")
	if _, err := os.Stat(pkgJson); err == nil {
		fmt.Println("[OK] Web project detected.")
	}

	verifier := engine.NewPlaywrightVerifier(*outDir)
	verifier.Viewports = selected
	taskCtx := &engine.TaskContext{
		Task: &engine.TaskRequest{
			WorkspaceRoot: workdir,
		},
		Classification: &engine.ClassificationData{
			RequiresVisual: true,
		},
	}

	qaRes, err := verifier.Verify(context.Background(), taskCtx)
	if err != nil {
		fmt.Printf("[FAIL] Verification execution error: %v\n", err)
		return 1
	}

	for _, vp := range qaRes.ViewportResults {
		status := "[PASS]"
		if !vp.Passed {
			status = "[FAIL]"
		}
		fmt.Printf("Viewport %-8s %s (Overflow: %v, Screenshot: %s)\n",
			vp.ViewportName, status, vp.HasOverflow, vp.ScreenshotPath)
	}

	hardFail := false
	warnings := false
	switch qaRes.Verdict {
	case engine.CheckFail, engine.CheckBlocked, engine.CheckNotRun:
		hardFail = true
	case engine.CheckNotApplicable:
		fmt.Println("\n[NOT_APPLICABLE] Visual QA did not run. This is not a pass.")
	case engine.CheckPass:
		fmt.Println("\n[PASS] All viewports verified successfully. Zero horizontal overflow.")
	default:
		if qaRes.AllPassed {
			fmt.Println("\n[PASS] All viewports verified successfully. Zero horizontal overflow.")
		} else {
			hardFail = true
		}
	}
	if hardFail {
		fmt.Println("\n[FAIL] Visual QA defects detected:")
		for _, d := range qaRes.DetectedViolations {
			fmt.Printf(" - %s\n", d)
		}
	}

	// 2. Host Active Skill Parity Verification
	syncEngine := adapters.NewHostSyncEngine(workdir)
	userHome, _ := os.UserHomeDir()
	if parityRep, err := syncEngine.VerifyParity(userHome); err != nil || parityRep == nil {
		warnings = true
		fmt.Printf("Host Parity:     [FAIL] %v\n", err)
	} else if parityRep.HostsPresent == 0 {
		fmt.Printf("Host Parity:     [NOT_RUN] no host skill directory exists\n")
	} else if !parityRep.IsParityComplete {
		warnings = true
		fmt.Printf("Host Parity:     [WARN] present=%d absent=%s byte-identical=%v\n",
			parityRep.HostsPresent, parityRep.AbsentHosts, parityRep.ByteIdentical)
	} else {
		fmt.Printf("Host Parity:     [PASS] %d skills on %d hosts (byte-identical=%v)\n",
			parityRep.CanonicalSkillCount, parityRep.HostsPresent, parityRep.ByteIdentical)
	}

	// 3. Resource memory integrity verification
	memPath := memory.ResolveDefaultMemoryPath(workdir)
	if store, err := memory.NewResourceMemoryStore(memPath); err != nil {
		warnings = true
		fmt.Printf("Memory:          [WARN] %s unreadable: %v\n", memPath, err)
	} else if !store.Exists() {
		fmt.Printf("Memory:          [NOT_RUN] %s is absent\n", memPath)
	} else {
		total, succ, fail, rate := store.GetSummary()
		fmt.Printf("Memory:          [PASS] %s valid (total=%d, succ=%d, fail=%d, rate=%.1f%%)\n",
			memPath, total, succ, fail, rate*100)
	}
	return verifyExitCode(qaRes.Verdict, qaRes.AllPassed, *strict, warnings)
}

func verifyExitCode(verdict string, allPassed, strict, warnings bool) int {
	hard := verdict == engine.CheckFail || verdict == engine.CheckBlocked || verdict == engine.CheckNotRun
	if verdict == "" && !allPassed {
		hard = true
	}
	if hard || (strict && warnings) {
		return 1
	}
	return 0
}

func runHandoff(args []string) {
	workdir, _ := os.Getwd()
	state, err := handoff.ReadState(workdir)
	if err != nil {
		fmt.Printf("[NOTE] No active handoff state: %v\n", err)
		fmt.Println("To create a handoff, write state to .orchestra/handoff/state.json")
		return
	}

	bytes, _ := json.MarshalIndent(state, "", "  ")
	fmt.Println("=== Current Handoff State ===")
	fmt.Println(string(bytes))

	conflicts, err := handoff.DetectConflicts(state, workdir)
	if err != nil {
		fmt.Printf("Error detecting conflicts: %v\n", err)
		return
	}

	if len(conflicts) > 0 {
		fmt.Printf("[ALERT] %d out-of-band conflict(s) detected:\n", len(conflicts))
		for _, c := range conflicts {
			fmt.Printf(" - %s\n", c)
		}
	} else {
		fmt.Println("[OK] Zero out-of-band file conflicts detected.")
	}
}

func runSync(args []string) {
	fs := flag.NewFlagSet("sync", flag.ExitOnError)
	host := fs.String("host", "all", "Target host to sync: cursor, claude, antigravity, agents, all")
	checkOnly := fs.Bool("check", false, "Check active skill parity without writing changes")
	_ = fs.Parse(args)

	fmt.Println("=== Orchestra V3 Host Configuration & Skill Parity Sync ===")
	workdir, _ := os.Getwd()
	userHome, err := os.UserHomeDir()
	if err != nil {
		fmt.Printf("[FAIL] Could not determine user home directory: %v\n", err)
		os.Exit(1)
	}

	engine := adapters.NewHostSyncEngine(workdir)

	if !*checkOnly {
		fmt.Printf("Synchronizing %d canonical active skills to host(s): %s...\n", len(adapters.CanonicalActiveSkills), *host)
		if err := engine.SyncAll(userHome, *host); err != nil {
			fmt.Printf("[FAIL] Synchronization failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("[OK] Skill synchronization completed successfully.")
	}

	report, err := engine.VerifyParity(userHome)
	if err != nil {
		fmt.Printf("[FAIL] Parity check failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\n--- Active Skill Parity Audit (%d Canonical Skills) ---\n", report.CanonicalSkillCount)
	for h, count := range report.HostSkillCounts {
		status := "[OK]"
		if count != report.CanonicalSkillCount {
			status = "[WARN]"
		}
		fmt.Printf("Host %-12s: %s %d skills installed\n", h, status, count)
	}

	if len(report.MissingSkills) > 0 {
		for h, missing := range report.MissingSkills {
			if len(missing) > 0 {
				fmt.Printf(" - %s missing skills (%d): %s\n", h, len(missing), strings.Join(missing, ", "))
			}
		}
	}

	if len(report.ExtraSkills) > 0 {
		for h, extra := range report.ExtraSkills {
			if len(extra) > 0 {
				fmt.Printf(" - %s unapproved extra skills (%d): %s\n", h, len(extra), strings.Join(extra, ", "))
			}
		}
	}

	if len(report.QuarantineViolations) > 0 {
		fmt.Println("\n[SECURITY VIOLATION] Quarantine boundary breaches detected:")
		for _, v := range report.QuarantineViolations {
			fmt.Printf(" ! %s\n", v)
		}
		os.Exit(1)
	}

	if report.HostsPresent == 0 {
		fmt.Println("\n[NOT_RUN] no host skill directory exists.")
	} else if report.IsParityComplete && report.ByteIdentical {
		fmt.Printf("\n[PASS] skill bytes match on %d hosts.\n", report.HostsPresent)
	} else if report.IsParityComplete {
		fmt.Println("\n[NOTE] Skill names match across hosts, but minor file differences were detected.")
	} else {
		fmt.Println("\n[FAIL] Skill parity incomplete. Run 'orchestra sync' to resolve.")
		if *checkOnly {
			os.Exit(1)
		}
	}
}

func runReceipt(args []string) {
	fs := flag.NewFlagSet("receipt", flag.ExitOnError)
	capsule := fs.String("capsule", "", "Capsule hash")
	host := fs.String("host", "", "Host that ran the capsule")
	command := fs.String("command", "", "Command that ran")
	exitCode := fs.Int("exit", 0, "Exit code of that command")
	changed := fs.String("file", "", "Changed file")
	verdict := fs.String("verdict", "", "PASS marks the receipt VERIFIED")
	root := fs.String("workdir", ".", "Workspace root")
	_ = fs.Parse(args)

	receipt := handoff.Receipt{
		CapsuleHash: *capsule,
		Host:        *host,
		Verdict:     *verdict,
	}
	if *command != "" {
		receipt.Commands = []string{*command}
		receipt.ExitCodes = []int{*exitCode}
	}
	if *changed != "" {
		receipt.ChangedFiles = []string{*changed}
	}
	path, err := handoff.WriteReceipt(*root, receipt)
	if err != nil {
		fmt.Printf("[FAIL] %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("[OK] %s status=%s\n", path, receipt.StatusFor())
}

func runMemory(args []string) {
	if len(args) == 0 {
		fmt.Println("Usage: orchestra memory <list|stats|record> [options]")
		return
	}

	sub := args[0]
	subArgs := args[1:]
	workdir, _ := os.Getwd()
	memPath := memory.ResolveDefaultMemoryPath(workdir)

	store, err := memory.NewResourceMemoryStore(memPath)
	if err != nil {
		fmt.Printf("[FAIL] Could not load resource memory from %s: %v\n", memPath, err)
		os.Exit(1)
	}

	switch sub {
	case "list":
		fs := flag.NewFlagSet("memory list", flag.ExitOnError)
		filter := fs.String("filter", "", "Filter by resource ID")
		asJSON := fs.Bool("json", false, "Output as JSON")
		_ = fs.Parse(subArgs)

		aggs := store.ListAggregates()
		if *filter != "" {
			var filtered []*memory.ResourceAggregate
			for _, a := range aggs {
				if strings.Contains(a.ResourceID, strings.ToLower(*filter)) {
					filtered = append(filtered, a)
				}
			}
			aggs = filtered
		}

		if *asJSON {
			b, _ := json.MarshalIndent(aggs, "", "  ")
			fmt.Println(string(b))
			return
		}

		fmt.Printf("=== Orchestra V3 Resource Memory (%s) ===\n", memPath)
		fmt.Printf("%-18s %-16s %-20s %-6s %-10s %-12s %-8s\n",
			"RESOURCE ID", "DOMAIN", "CAPABILITY", "EVALS", "SUCCESS", "AVG LATENCY", "QUALITY")
		fmt.Println(strings.Repeat("-", 95))
		for _, a := range aggs {
			fmt.Printf("%-18s %-16s %-20s %-6d %-9.1f%% %-10.1fms %-8.2f\n",
				a.ResourceID, a.Domain, a.Capability, a.TotalEvaluations, a.SuccessRate*100, a.AverageLatencyMs, a.AverageQualityScore)
		}

	case "record":
		fs := flag.NewFlagSet("memory record", flag.ExitOnError)
		resID := fs.String("resource", "", "Resource ID (required)")
		outcome := fs.String("outcome", "success", "Outcome: success or failure")
		domain := fs.String("domain", "general", "Domain")
		capability := fs.String("capability", "general", "Capability")
		taskID := fs.String("task", "manual-cli", "Task ID")
		score := fs.Float64("score", 1.0, "Quality score [0.0 - 1.0]")
		latency := fs.Int64("latency", 100, "Latency in ms")
		errDetails := fs.String("error", "", "Error details")
		notes := fs.String("notes", "", "Notes")
		_ = fs.Parse(subArgs)

		if *resID == "" {
			fmt.Println("Error: --resource is required")
			os.Exit(1)
		}

		eval := &memory.ResourceEvaluation{
			ResourceID:   *resID,
			Domain:       *domain,
			Capability:   *capability,
			TaskID:       *taskID,
			Outcome:      memory.Outcome(*outcome),
			QualityScore: *score,
			LatencyMs:    *latency,
			ErrorDetails: *errDetails,
			Notes:        *notes,
		}

		if err := store.Record(eval); err != nil {
			fmt.Printf("[FAIL] Recording evaluation failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("[OK] Recorded evaluation for %s (%s, score=%.2f, latency=%dms)\n", *resID, *outcome, *score, *latency)

	case "stats", "summary":
		total, succ, fail, rate := store.GetSummary()
		aggs := store.ListAggregates()
		fmt.Printf("=== Private Brain Resource Memory Summary ===\n")
		fmt.Printf("Ledger File:         %s\n", memPath)
		fmt.Printf("Tracked Resources:   %d\n", len(aggs))
		fmt.Printf("Total Evaluations:   %d\n", total)
		fmt.Printf("Successful Runs:     %d\n", succ)
		fmt.Printf("Failed Runs:         %d\n", fail)
		fmt.Printf("Overall Success:     %.1f%%\n", rate*100)

	case "scrub":
		if !store.Exists() {
			fmt.Printf("[NOT_RUN] %s is absent\n", memPath)
			return
		}
		n, err := store.Scrub()
		if err != nil {
			fmt.Printf("[FAIL] scrub: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("[OK] scrubbed %d evaluation(s) in %s\n", n, memPath)

	default:
		fmt.Printf("Unknown memory command: %s. Use list, record, stats, or scrub.\n", sub)
	}
}

func attachOverlay(catalog *resources.ResourceCatalog) {
	path := onboard.ResolveOverlayPath(".")
	doc, err := onboard.LoadOverlay(path)
	if err != nil {
		return
	}
	store, _ := memory.NewResourceMemoryStore(memory.ResolveDefaultMemoryPath("."))
	onboard.ApplyMemoryPolicy(doc, store)
	_ = onboard.MergeIntoCatalog(catalog, doc)
}

func loadedOverlay() *onboard.OverlayDocument {
	doc, err := onboard.LoadOverlay(onboard.ResolveOverlayPath("."))
	if err != nil {
		return nil
	}
	store, _ := memory.NewResourceMemoryStore(memory.ResolveDefaultMemoryPath("."))
	onboard.ApplyMemoryPolicy(doc, store)
	return doc
}

func overlayTags(task string) []string {
	var tags []string
	for _, d := range onboard.EvaluateTask(task, loadedOverlay()) {
		if d.Action == onboard.ActionActivated {
			tags = append(tags, d.ResourceID)
		}
	}
	return tags
}

func printOverlayDecisions(task string) {
	doc := loadedOverlay()
	if doc == nil || len(doc.Resources) == 0 {
		return
	}
	fmt.Println("\nOverlay resources (Brain, not public registry):")
	for _, d := range onboard.EvaluateTask(task, doc) {
		fmt.Printf("  [%s] %s — %s\n", d.Action, d.ResourceID, d.Reason)
	}
}

func resolveWorkflowRoot() string {
	if r := os.Getenv("ORCHESTRA_WORKFLOW_ROOT"); r != "" {
		return r
	}
	dir, _ := os.Getwd()
	for i := 0; i < 8; i++ {
		if _, err := os.Stat(filepath.Join(dir, "AGENTS.md")); err == nil {
			if _, err := os.Stat(filepath.Join(dir, "registries")); err == nil {
				return dir
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "."
}

func runAdd(args []string) {
	fs := flag.NewFlagSet("add", flag.ExitOnError)
	urlFlag := fs.String("url", "", "Resource URL")
	intent := fs.String("intent", "", "Natural-language add request")
	_ = fs.Parse(args)
	rest := strings.Join(fs.Args(), " ")

	rawURL := *urlFlag
	text := *intent
	if text == "" {
		text = rest
	} else if rest != "" && rawURL == "" {
		rawURL = rest
	}
	if rawURL == "" {
		rawURL = onboard.ExtractURL(text)
	}
	if rawURL == "" && rest != "" && !strings.Contains(rest, " ") {
		rawURL = rest
	}
	if rawURL == "" {
		fmt.Println("Usage: orchestra add [--url URL] [--intent \"Add this GitHub repository...\"]")
		fmt.Println("The resource is stored in the Brain overlay. registries/resources.json is not edited.")
		os.Exit(1)
	}

	entry, _, err := onboard.AddFromIntent(onboard.Options{
		URL:    rawURL,
		Intent: text,
		Origin: "user_intent",
	})
	if err != nil {
		fmt.Printf("[FAIL] add: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("[OK] added %s as %s (%s)\n", entry.Resource.ID, entry.Kind, entry.KindReason)
	fmt.Printf("     overlay: %s\n", onboard.ResolveOverlayPath("."))
	fmt.Printf("     scope:   %s via %s\n", entry.InstallScope, entry.Resource.AcquisitionMethod)
	fmt.Printf("     public registries/resources.json was not written\n")
}

func runCompile(args []string) {
	fs := flag.NewFlagSet("compile", flag.ContinueOnError)
	task := fs.String("task", "", "task text")
	host := fs.String("host", "cursor", "host id")
	unified := fs.Bool("unified", false, "include unified capability-graph classification and recommended executor")
	asJSON := fs.Bool("json", false, "print JSON")
	if err := fs.Parse(args); err != nil {
		os.Exit(2)
	}
	if strings.TrimSpace(*task) == "" {
		fmt.Println("usage: orchestra compile --task \"...\" --host cursor [--unified] --json")
		os.Exit(2)
	}
	routing := filepath.Join(resolveWorkflowRoot(), "registries", "routing.json")
	routes, err := compile.LoadRoutes(routing)
	if err != nil {
		fmt.Printf("[FAIL] compile: %v\n", err)
		os.Exit(1)
	}
	if *unified {
		graph, _ := resources.LoadDesignGraph(resolveRegistryFile("design-resource-graph.json", ""))
		profiles, _ := dispatch.LoadModelProfiles(resolveRegistryFile("model-profiles.json", ""))
		_, avail := buildExecutorSet()
		plan, err := compile.CompileUnified(compile.UnifiedRequest{
			Task:      *task,
			Host:      *host,
			Routes:    routes,
			Graph:     graph,
			Profiles:  profiles,
			Available: avail,
		})
		if err != nil {
			fmt.Printf("[FAIL] compile --unified: %v\n", err)
			os.Exit(1)
		}
		if !*asJSON {
			fmt.Printf("%s -> archetype=%s bar=%s host=%s loads %s\n",
				plan.Manifest.Route, plan.Archetype, plan.QualityBar, plan.RecommendedHost, strings.Join(plan.Manifest.Skills, ", "))
			return
		}
		raw, _ := json.MarshalIndent(plan, "", "  ")
		fmt.Println(string(raw))
		return
	}
	manifest, err := compile.Compile(*task, *host, routes)
	if err != nil {
		fmt.Printf("[FAIL] compile: %v\n", err)
		os.Exit(1)
	}
	if !*asJSON {
		fmt.Printf("%s on %s loads %s\n", manifest.Route, manifest.Host, strings.Join(manifest.Skills, ", "))
		return
	}
	raw, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		fmt.Printf("[FAIL] compile: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(string(raw))
}

func runExecutors(args []string) {
	fs := flag.NewFlagSet("executors", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "print JSON")
	advise := fs.Bool("advise", false, "print multi-model subscription allocation plan")
	taskFlag := fs.String("task", "", "task summary for advisory mode")
	barFlag := fs.String("bar", "STANDARD", "quality bar (LOW, STANDARD, PREMIUM)")
	archFlag := fs.String("archetype", "", "optional project archetype")
	if err := fs.Parse(args); err != nil {
		os.Exit(2)
	}
	ctx := context.Background()
	runnerImpl := dispatch.NewCodexExecutor(nil)
	agyImpl := dispatch.NewAntigravityExecutor(nil)
	manualImpl := dispatch.NewManualExecutor()

	caps := make([]dispatch.Capabilities, 0, 3)
	for _, ex := range []dispatch.Executor{agyImpl, runnerImpl, manualImpl} {
		c, err := ex.Discover(ctx)
		if err != nil {
			c.Notes = err.Error()
		}
		caps = append(caps, c)
	}
	profiles, pErr := dispatch.LoadModelProfiles(resolveRegistryFile("model-profiles.json", ""))
	if *advise {
		taskText := strings.TrimSpace(*taskFlag)
		if taskText == "" {
			taskText = strings.Join(fs.Args(), " ")
		}
		plan := dispatch.BuildAllocationAdvisory(taskText, *barFlag, *archFlag, profiles, caps)
		if *asJSON {
			raw, _ := json.MarshalIndent(map[string]any{"executors": caps, "advisory": plan}, "", "  ")
			fmt.Println(string(raw))
			return
		}
		fmt.Printf("=== Orchestra Allocation Plan (%s | design_gate=%v) ===\n", plan.QualityBar, plan.DesignGateRequired)
		for _, a := range plan.Assignments {
			fmt.Printf("  %-20s host=%-11s model=%-28s spec=%-20s ro=%v\n",
				a.Stage, a.Host, a.Model, a.Specialization, a.ReadOnly)
		}
		fmt.Println("\nPrompt Engineering Checklist:")
		for _, step := range plan.PromptChecklist {
			fmt.Printf("  - %s\n", step)
		}
		return
	}
	if *asJSON {
		out := map[string]any{
			"executors": caps,
		}
		if pErr == nil {
			out["model_profiles"] = profiles
		}
		raw, _ := json.MarshalIndent(out, "", "  ")
		fmt.Println(string(raw))
		return
	}
	fmt.Println("=== Orchestra Cross-Host Executors ===")
	for _, c := range caps {
		state := "ABSENT"
		if c.Available {
			state = "READY"
		}
		fmt.Printf("%-12s %-7s readonly=%v worktree=%v json=%v %s\n",
			c.Host, state, c.SupportsReadOnly, c.SupportsWorktree, c.SupportsJSON, c.BinaryPath)
	}
	if pErr == nil {
		fmt.Printf("\nModel Profile: %s (max_concurrent_writers=%d, routes=%d)\n",
			profiles.DefaultProfile, profiles.MaxConcurrentWriters, len(profiles.Routes))
	}
}

func runEval(args []string) int {
	fs := flag.NewFlagSet("eval", flag.ContinueOnError)
	fixtureFlag := fs.String("fixture", "t3-debug", "benchmark fixture ID (t3-debug, t1-api)")
	fixtureDirFlag := fs.String("fixture-dir", "", "optional explicit fixture directory")
	hostFlag := fs.String("host", "codex", "target host CLI (codex or antigravity)")
	modelFlag := fs.String("model", "", "optional explicit model identifier")
	trialsFlag := fs.Int("trials", 3, "number of paired alternation trials")
	liveFlag := fs.Bool("live", false, "execute real host CLI trials (default is isolated dry-run)")
	dryRunFlag := fs.Bool("dry-run", false, "skip live CLI execution while testing isolated workspace prep")
	outFlag := fs.String("out", "", "optional JSON output report file")
	timeoutFlag := fs.Duration("timeout", 4*time.Minute, "per-arm execution timeout")
	asJSON := fs.Bool("json", false, "print JSON report")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	dryRun := !*liveFlag || *dryRunFlag
	fixDir := strings.TrimSpace(*fixtureDirFlag)
	if fixDir == "" {
		sub := *fixtureFlag
		if sub == "c6-bugfix" {
			sub = "t3-debug"
		}
		root := resolveWorkflowRoot()
		fixDir = filepath.Join(root, "runtime", "benchmarks", "fixtures", sub)
	}

	rep, err := benchmark.RunPairedEval(context.Background(), benchmark.EvalConfig{
		FixtureID:  *fixtureFlag,
		FixtureDir: fixDir,
		Host:       *hostFlag,
		Model:      *modelFlag,
		OutputPath: *outFlag,
		Trials:     *trialsFlag,
		Timeout:    *timeoutFlag,
		DryRun:     dryRun,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "[FAIL] eval: %v\n", err)
		return 1
	}
	if *asJSON {
		raw, _ := json.MarshalIndent(rep, "", "  ")
		fmt.Println(string(raw))
		return 0
	}
	fmt.Printf("=== Orchestra Paired Eval (%s on %s, trials=%d, dry_run=%v) ===\n",
		rep.FixtureID, rep.Host, rep.TrialsCompleted, rep.DryRun)
	fmt.Printf("  Raw success:       %.2f\n", rep.RawSuccessRate)
	fmt.Printf("  Orchestra success: %.2f (delta=%+.2f)\n", rep.OrchestraSuccessRate, rep.SuccessDelta)
	fmt.Printf("  Cost ratio (%s):   %.2f\n", rep.CostMetric, rep.CostRatio)
	fmt.Printf("  PromoteSkill:      %v (%s) | Claim=%s\n", rep.Promoted, rep.PromotionReason, rep.Claim)
	return 0
}

func runLifecycle(args []string) {
	fs := flag.NewFlagSet("lifecycle", flag.ExitOnError)
	urlFlag := fs.String("url", "", "Resource URL")
	intent := fs.String("intent", "", "Natural-language add request")
	match := fs.String("match", "", "Matching task")
	mismatch := fs.String("mismatch", "", "Non-matching task")
	artifacts := fs.String("artifacts", "", "Directory for per-step proof files")
	_ = fs.Parse(args)
	rest := strings.Join(fs.Args(), " ")

	rawURL := *urlFlag
	text := *intent
	if text == "" {
		text = rest
	}
	if rawURL == "" {
		rawURL = onboard.ExtractURL(text)
	}
	if rawURL == "" {
		fmt.Println("Usage: orchestra lifecycle --url URL [--intent \"...\"] [--match \"...\"] [--mismatch \"...\"]")
		os.Exit(1)
	}

	root := resolveWorkflowRoot()
	artifactDir := *artifacts
	if artifactDir == "" {
		if home := os.Getenv("ORCHESTRA_HOME"); home != "" {
			artifactDir = filepath.Join(home, "memory", "lifecycle-pass-a")
		}
	}
	rep, err := onboard.RunLifecycle(onboard.Options{
		URL:           rawURL,
		Intent:        text,
		Origin:        "user_intent",
		MatchTask:     *match,
		MismatchTask:  *mismatch,
		PublicCatalog: resolveRegistryFile("resources.json", ""),
		WorkflowRoot:  root,
		ArtifactDir:   artifactDir,
	})
	if err != nil {
		if rep != nil {
			fmt.Print(onboard.FormatReport(rep))
		}
		fmt.Printf("[FAIL] lifecycle: %v\n", err)
		os.Exit(1)
	}
	fmt.Print(onboard.FormatReport(rep))
}

func buildExecutorSet() (map[string]dispatch.Executor, map[string]bool) {
	agy := dispatch.NewAntigravityExecutor(nil)
	cdx := dispatch.NewCodexExecutor(nil)
	man := dispatch.NewManualExecutor()
	execs := map[string]dispatch.Executor{
		"antigravity": agy,
		"codex":       cdx,
		"manual":      man,
	}
	avail := map[string]bool{"manual": true}
	if _, err := exec.LookPath("agy"); err == nil {
		avail["antigravity"] = true
	}
	if _, err := exec.LookPath("codex"); err == nil {
		avail["codex"] = true
	}
	return execs, avail
}

func splitCSV(raw string) []string {
	var out []string
	for _, item := range strings.Split(raw, ",") {
		if t := strings.TrimSpace(item); t != "" {
			out = append(out, t)
		}
	}
	return out
}

func runDispatch(args []string) int {
	fs := flag.NewFlagSet("dispatch", flag.ContinueOnError)
	taskStr := fs.String("task", "", "Task description")
	workdir := fs.String("workdir", ".", "Workspace root")
	missionID := fs.String("mission", "", "Explicit mission id")
	bar := fs.String("bar", "", "Override quality bar: STANDARD, PREMIUM, EXPERIMENTAL")
	host := fs.String("host", "auto", "Force executor host or auto-select via model-profiles.json")
	owned := fs.String("owned", "", "Comma-separated owned file paths for builders")
	verifyCmd := fs.String("verify-cmd", "", "Semicolon/newline? Pass one deterministic verify command without shell operators")
	useWorktrees := fs.Bool("worktrees", false, "Isolate parallel non-judge writers in git worktrees")
	useFallow := fs.Bool("fallow", false, "Run fallow static analysis in verifier when installed")
	autoApprove := fs.Bool("auto-approve", false, "Auto-approve human design gates")
	planOnly := fs.Bool("plan-only", false, "Emit DAG & acceptances without executing workers")
	asJSON := fs.Bool("json", false, "Print JSON output")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	rawTask, err := planTask(*taskStr, fs.Args())
	if err != nil {
		fmt.Println("Usage: orchestra dispatch --task \"<task>\" [--workdir .] [--plan-only] [--worktrees] [--verify-cmd \"go test ./...\"]")
		return 1
	}

	ctx := context.Background()
	execs, avail := buildExecutorSet()
	profiles, _ := dispatch.LoadModelProfiles(resolveRegistryFile("model-profiles.json", ""))
	routes, _ := compile.LoadRoutes(resolveRegistryFile("routing.json", ""))
	graph, _ := resources.LoadDesignGraph(resolveRegistryFile("design-resource-graph.json", ""))

	archetype := "feature"
	qualityBar := strings.ToUpper(strings.TrimSpace(*bar))
	if uPlan, uErr := compile.CompileUnified(compile.UnifiedRequest{
		Task:       rawTask,
		Host:       "cursor",
		QualityBar: qualityBar,
		ForceHost:  *host,
		Routes:     routes,
		Graph:      graph,
		Profiles:   profiles,
		Available:  avail,
	}); uErr == nil {
		archetype = uPlan.Archetype
		qualityBar = uPlan.QualityBar
	} else if qualityBar == "" {
		qualityBar = mission.BarStandard
	}
	dag, err := scheduler.BuildDAG(scheduler.BuildRequest{
		MissionID:   *missionID,
		Task:        rawTask,
		Archetype:   archetype,
		QualityBar:  qualityBar,
		Workspace:   *workdir,
		Profiles:    profiles,
		Available:   avail,
		OwnedFiles:  splitCSV(*owned),
		AutoApprove: *autoApprove,
		ForceHost:   *host,
	})
	if err != nil {
		fmt.Printf("[FAIL] dispatch build DAG: %v\n", err)
		return 1
	}
	dag.UseWorktrees = *useWorktrees

	if *planOnly {
		if *asJSON {
			raw, _ := json.MarshalIndent(dag, "", "  ")
			fmt.Println(string(raw))
			return 0
		}
		fmt.Printf("Mission: %s (%s, %s, worktrees=%v)\n", dag.Mission.ID, archetype, qualityBar, dag.UseWorktrees)
		for _, n := range dag.Nodes {
			fmt.Printf("  - %-12s host=%-11s role=%-7s spec=%-20s deps=%v gate=%v\n",
				n.ID, n.PreferredHost, n.Role, n.Specialization, n.DependsOn, n.RequiresHumanGate)
		}
		return 0
	}

	var cmds []string
	if strings.TrimSpace(*verifyCmd) != "" {
		cmds = append(cmds, *verifyCmd)
	}
	verifier := scheduler.NewCompositeVerifier(scheduler.VerifierConfig{
		Workspace: *workdir,
		Commands:  cmds,
		RunFallow: *useFallow,
	})
	rep, rerr := scheduler.Run(ctx, dag, execs, verifier)
	return printDispatchOutcome(rep, rerr, *workdir, *asJSON)
}

func runResume(args []string) int {
	fs := flag.NewFlagSet("resume", flag.ContinueOnError)
	missionID := fs.String("mission", "", "Mission ID under .orchestra/runs/")
	workdir := fs.String("workdir", ".", "Workspace root")
	approve := fs.String("approve", "", "Task ID to approve, or 'all'")
	verifyCmd := fs.String("verify-cmd", "", "Deterministic verify command")
	useWorktrees := fs.Bool("worktrees", false, "Isolate non-judge writers in git worktrees")
	useFallow := fs.Bool("fallow", false, "Run fallow static check when installed")
	asJSON := fs.Bool("json", false, "Print JSON output")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if strings.TrimSpace(*missionID) == "" {
		fmt.Println("Usage: orchestra resume --mission <id> [--approve <task-id|all>] [--workdir .]")
		return 1
	}
	dag, err := scheduler.LoadDAGRun(*workdir, *missionID)
	if err != nil {
		fmt.Printf("[FAIL] resume load mission: %v\n", err)
		return 1
	}
	dag.UseWorktrees = *useWorktrees
	if strings.TrimSpace(*approve) != "" {
		if err := scheduler.ApproveNode(dag, strings.TrimSpace(*approve)); err != nil {
			fmt.Printf("[FAIL] approve: %v\n", err)
			return 1
		}
	}
	ctx := context.Background()
	execs, _ := buildExecutorSet()
	var cmds []string
	if strings.TrimSpace(*verifyCmd) != "" {
		cmds = append(cmds, *verifyCmd)
	}
	verifier := scheduler.NewCompositeVerifier(scheduler.VerifierConfig{
		Workspace: *workdir,
		Commands:  cmds,
		RunFallow: *useFallow,
	})
	rep, rerr := scheduler.Run(ctx, dag, execs, verifier)
	return printDispatchOutcome(rep, rerr, *workdir, *asJSON)
}

func printDispatchOutcome(rep scheduler.RunReport, rerr error, workdir string, asJSON bool) int {
	if asJSON {
		raw, _ := json.MarshalIndent(rep, "", "  ")
		fmt.Println(string(raw))
	} else {
		fmt.Printf("Mission %s: status=%s\n", rep.MissionID, rep.Status)
		if rep.StatePath != "" {
			fmt.Printf("State: %s\n", rep.StatePath)
		}
		if rep.Status == mission.StatusWaitingHuman && rep.PausedOn != "" {
			fmt.Printf("[GATE] Paused on %q. Approve & resume with:\n  orchestra resume --mission %s --approve %s --workdir %s\n",
				rep.PausedOn, rep.MissionID, rep.PausedOn, workdir)
		}
		if rerr != nil {
			fmt.Printf("[FAIL] %v\n", rerr)
		}
	}
	if rep.Status == mission.StatusWaitingHuman {
		return 2
	}
	if rerr != nil || rep.Status == mission.StatusFailed {
		return 1
	}
	return 0
}

func runVault(args []string) int {
	if len(args) == 0 {
		fmt.Println("Usage: orchestra vault <status|init|ingest|lint> [--vault <path>]")
		return 1
	}
	sub := args[0]
	subArgs := args[1:]

	switch sub {
	case "status":
		fs := flag.NewFlagSet("vault status", flag.ContinueOnError)
		vFlag := fs.String("vault", "", "Obsidian vault path")
		asJSON := fs.Bool("json", false, "print JSON")
		if err := fs.Parse(subArgs); err != nil {
			return 2
		}
		root, err := vault.ResolveRoot(*vFlag)
		if err != nil {
			fmt.Printf("[FAIL] %v\n", err)
			return 1
		}
		rep, _ := vault.Status(root)
		if *asJSON {
			raw, _ := json.MarshalIndent(rep, "", "  ")
			fmt.Println(string(raw))
			return 0
		}
		fmt.Printf("Vault: %s (exists=%v wiki=%v base=%v canvas=%v notes=%d wiki_notes=%d)\n",
			rep.VaultRoot, rep.Exists, rep.HasWiki, rep.HasBase, rep.HasCanvas, rep.NoteCount, rep.WikiCount)
		return 0

	case "init":
		fs := flag.NewFlagSet("vault init", flag.ContinueOnError)
		vFlag := fs.String("vault", "", "Obsidian vault path")
		asJSON := fs.Bool("json", false, "print JSON")
		if err := fs.Parse(subArgs); err != nil {
			return 2
		}
		root, err := vault.ResolveRoot(*vFlag)
		if err != nil {
			fmt.Printf("[FAIL] %v\n", err)
			return 1
		}
		res, err := vault.Init(root, resolveWorkflowRoot())
		if err != nil {
			fmt.Printf("[FAIL] vault init: %v\n", err)
			return 1
		}
		if *asJSON {
			raw, _ := json.MarshalIndent(res, "", "  ")
			fmt.Println(string(raw))
			return 0
		}
		fmt.Printf("[OK] Vault initialized: %s (created=%d skipped_existing=%d)\n", res.VaultRoot, len(res.Created), len(res.Skipped))
		return 0

	case "ingest":
		fs := flag.NewFlagSet("vault ingest", flag.ContinueOnError)
		vFlag := fs.String("vault", "", "Obsidian vault path")
		cat := fs.String("category", "pattern", "concept | pattern | postmortem")
		title := fs.String("title", "", "Note title")
		proj := fs.String("project", "global", "Project slug")
		fact := fs.String("fact", "", "Distilled factual finding")
		src := fs.String("source", "observed session check", "Provenance source")
		conf := fs.String("confidence", "high", "high | medium | tentative")
		if err := fs.Parse(subArgs); err != nil {
			return 2
		}
		root, err := vault.ResolveRoot(*vFlag)
		if err != nil {
			fmt.Printf("[FAIL] %v\n", err)
			return 1
		}
		p, err := vault.Ingest(root, vault.IngestRequest{
			Category:   *cat,
			Title:      *title,
			Project:    *proj,
			Fact:       *fact,
			Source:     *src,
			Confidence: *conf,
		})
		if err != nil {
			fmt.Printf("[FAIL] vault ingest: %v\n", err)
			return 1
		}
		fmt.Printf("[OK] Ingested wiki note: %s\n", p)
		return 0

	case "lint":
		fs := flag.NewFlagSet("vault lint", flag.ContinueOnError)
		vFlag := fs.String("vault", "", "Obsidian vault path")
		asJSON := fs.Bool("json", false, "print JSON")
		if err := fs.Parse(subArgs); err != nil {
			return 2
		}
		root, err := vault.ResolveRoot(*vFlag)
		if err != nil {
			fmt.Printf("[FAIL] %v\n", err)
			return 1
		}
		rep, err := vault.Lint(root)
		if err != nil {
			fmt.Printf("[FAIL] vault lint: %v\n", err)
			return 1
		}
		if *asJSON {
			raw, _ := json.MarshalIndent(rep, "", "  ")
			fmt.Println(string(raw))
		} else {
			fmt.Printf("Vault lint %s: notes=%d wiki=%d broken_links=%d secrets=%d orphans=%d\n",
				rep.VaultRoot, rep.NoteCount, rep.WikiCount, len(rep.BrokenLinks), len(rep.SecretFindings), len(rep.OrphanWikiNotes))
			for _, b := range rep.BrokenLinks {
				fmt.Printf("  [broken-link] %s\n", b)
			}
			for _, s := range rep.SecretFindings {
				fmt.Printf("  [secret] %s\n", s)
			}
			for _, o := range rep.OrphanWikiNotes {
				fmt.Printf("  [orphan] %s\n", o)
			}
		}
		if len(rep.SecretFindings) > 0 {
			return 2
		}
		if len(rep.BrokenLinks) > 0 || len(rep.OrphanWikiNotes) > 0 {
			return 1
		}
		return 0

	default:
		fmt.Printf("Unknown vault subcommand %q (want status|init|ingest|lint)\n", sub)
		return 1
	}
}
