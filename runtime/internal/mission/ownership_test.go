package mission

import "testing"

func TestOwnedFilesConflictAcrossMissions(t *testing.T) {
	left := &Capsule{MissionID: "a", OwnedFiles: []string{"src/app.tsx", "README.md"}}
	right := &Capsule{MissionID: "b", OwnedFiles: []string{"src/app.tsx"}}
	same := &Capsule{MissionID: "a", OwnedFiles: []string{"README.md"}}
	if got := OwnershipConflict([]*Capsule{left, same}); len(got) != 0 {
		t.Fatalf("same mission conflicted: %v", got)
	}
	got := OwnershipConflict([]*Capsule{left, right})
	if len(got) != 1 || got[0] == "" {
		t.Fatalf("conflicts %v", got)
	}
	windowsPath := &Capsule{MissionID: "b", OwnedFiles: []string{`src\app.tsx`}}
	slash := OwnershipConflict([]*Capsule{left, windowsPath})
	if len(slash) != 1 {
		t.Fatalf("slash conflicts %v", slash)
	}
	otherCase := &Capsule{MissionID: "c", OwnedFiles: []string{"src/App.tsx"}}
	folded := OwnershipConflict([]*Capsule{left, otherCase})
	if len(folded) != 1 {
		t.Fatalf("case conflicts %v", folded)
	}
}

func TestCompileCopiesOwnedFiles(t *testing.T) {
	m := FromSeed(Seed{
		ID: "job", Objective: "Fix parser crash", DeclaredType: "BUGFIX",
		Acceptance: []string{"parser returns the node"}, QualityBar: BarStandard,
	})
	capsule, _, err := Compile(CompileRequest{Mission: m, Files: []string{"runtime/internal/mission/capsule.go"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(capsule.OwnedFiles) != 1 || capsule.OwnedFiles[0] != "runtime/internal/mission/capsule.go" {
		t.Fatalf("owned %v", capsule.OwnedFiles)
	}
	if len(capsule.ReadableFiles) != 1 || capsule.ReadableFiles[0] != "runtime/internal/mission/capsule.go" {
		t.Fatalf("readable %v", capsule.ReadableFiles)
	}
}

func TestSameMissionDistinctWorkerConflict(t *testing.T) {
	frontend := &Capsule{
		MissionID:      "divine-magenta",
		TaskID:         "DM-004",
		WorkerID:       "frontend-01",
		Role:           RoleBuilder,
		Specialization: SpecFrontendEngineer,
		OwnedFiles:     []string{"src/tokens.css", "src/hero.tsx"},
	}
	rapid := &Capsule{
		MissionID:      "divine-magenta",
		TaskID:         "DM-005",
		WorkerID:       "rapid-01",
		Role:           RoleBuilder,
		Specialization: SpecRapidExecutor,
		OwnedFiles:     []string{`src\Tokens.css`, "src/footer.tsx"},
	}
	judge := &Capsule{
		MissionID:  "divine-magenta",
		TaskID:     "DM-006",
		WorkerID:   "judge-01",
		Role:       RoleJudge,
		OwnedFiles: []string{"src/hero.tsx"},
	}
	got := OwnershipConflict([]*Capsule{frontend, rapid, judge})
	if len(got) != 1 {
		t.Fatalf("expected 1 same-mission multi-worker conflict, got %v", got)
	}
}

func TestJudgeCapsuleHasNoOwnedFilesAndBlocksWriteTools(t *testing.T) {
	m := FromSeed(Seed{
		ID: "audit", Objective: "Review portfolio contrast", DeclaredType: "DESIGN",
		Acceptance: []string{"4.5:1 contrast verified"}, QualityBar: BarPremium,
	})
	capsule, _, err := Compile(CompileRequest{
		Mission:        m,
		TaskID:         "DM-007",
		WorkerID:       "auditor-01",
		Role:           RoleJudge,
		Specialization: SpecEngineeringAuditor,
		Files:          []string{"DESIGN.md", "src/hero.tsx"},
		ReadableFiles:  []string{"RESEARCH.md"},
		ToolsAllowed:   []string{"read_file", "rg", "write_file", "bash", "apply_patch", "pwsh", "create_dir"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(capsule.OwnedFiles) != 0 {
		t.Fatalf("judge must own 0 files, got %v", capsule.OwnedFiles)
	}
	if len(capsule.ReadableFiles) != 3 {
		t.Fatalf("expected 3 readable files, got %v", capsule.ReadableFiles)
	}
	if len(capsule.ToolsAllowed) != 2 || capsule.ToolsAllowed[0] != "read_file" || capsule.ToolsAllowed[1] != "rg" {
		t.Fatalf("unexpected judge tools: %v", capsule.ToolsAllowed)
	}
}
