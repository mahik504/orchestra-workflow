package vault

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVaultInitPreservesExistingPersonalNotes(t *testing.T) {
	v := t.TempDir()
	wf := filepath.Join("..", "..", "..")
	prefPath := filepath.Join(v, "Preferences.md")
	const customPref = "# Personal Preferences\n- Keep monochrome ink.\n"
	if err := os.WriteFile(prefPath, []byte(customPref), 0644); err != nil {
		t.Fatal(err)
	}

	res, err := Init(v, wf)
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	if len(res.Created) == 0 {
		t.Fatal("expected missing WIKI/template files to be created")
	}

	gotPref, _ := os.ReadFile(prefPath)
	if string(gotPref) != customPref {
		t.Fatalf("Init overwrote existing Preferences.md! got=%q", string(gotPref))
	}

	for _, mustExist := range []string{
		filepath.Join(v, "WIKI", "index.md"),
		filepath.Join(v, "WIKI", "knowledge.base"),
		filepath.Join(v, "WIKI", "architecture.canvas"),
		filepath.Join(v, "templates", "ADR.md"),
		filepath.Join(v, "templates", "LESSON.md"),
		filepath.Join(v, "gitignore-presets.md"),
	} {
		if _, err := os.Stat(mustExist); err != nil {
			t.Fatalf("expected %s to exist: %v", mustExist, err)
		}
	}

	// Running Init again must be idempotent (Created == 0)
	res2, err := Init(v, wf)
	if err != nil {
		t.Fatalf("second Init: %v", err)
	}
	if len(res2.Created) != 0 {
		t.Fatalf("expected idempotent second Init, recreated: %v", res2.Created)
	}
}

func TestVaultIngestAndIndexLink(t *testing.T) {
	v := t.TempDir()
	wf := filepath.Join("..", "..", "..")
	if _, err := Init(v, wf); err != nil {
		t.Fatal(err)
	}

	// Secret rejection check
	if _, err := Ingest(v, IngestRequest{
		Category: "pattern",
		Title:    "Bad Token",
		Project:  "demo",
		Fact:     "Do not commit ghp_" + strings.Repeat("9", 36) + "!",
		Source:   "commit",
	}); err == nil {
		t.Fatal("expected secret payload in Ingest to be rejected")
	}

	notePath, err := Ingest(v, IngestRequest{
		Category:   "postmortem",
		Title:      "SelectExecutor Boolean Bug",
		Project:    "orchestra",
		Fact:       "Always check host != \"\" rather than treating readonly_required as ok.",
		Source:     "plan.go",
		Confidence: "high",
	})
	if err != nil {
		t.Fatalf("Ingest: %v", err)
	}
	rawNote, err := os.ReadFile(notePath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(rawNote), "SelectExecutor Boolean Bug") {
		t.Fatalf("unexpected note body: %s", string(rawNote))
	}

	// Ingest same title twice: WIKI/index.md must stay deduplicated cleanly.
	if _, err := Ingest(v, IngestRequest{
		Category:   "postmortem",
		Title:      "SelectExecutor Boolean Bug",
		Project:    "orchestra",
		Fact:       "Always check host != \"\" rather than treating readonly_required as ok.",
		Source:     "plan.go",
		Confidence: "high",
	}); err != nil {
		t.Fatal(err)
	}
	idxRaw, _ := os.ReadFile(filepath.Join(v, "WIKI", "index.md"))
	if strings.Count(string(idxRaw), "[[WIKI/postmortems/selectexecutor-boolean-bug]]") != 1 {
		t.Fatalf("duplicate or missing index link in WIKI/index.md:\n%s", string(idxRaw))
	}

	rep, err := Lint(v)
	if err != nil {
		t.Fatalf("Lint: %v", err)
	}
	if len(rep.BrokenLinks) != 0 || len(rep.SecretFindings) != 0 || len(rep.OrphanWikiNotes) != 0 {
		t.Fatalf("expected clean lint report, got %+v", rep)
	}
}

func TestVaultLintCatchesBrokenLinksSecretsAndOrphans(t *testing.T) {
	v := t.TempDir()
	wf := filepath.Join("..", "..", "..")
	if _, err := Init(v, wf); err != nil {
		t.Fatal(err)
	}

	// 1. Orphan unindexed wiki note with broken wikilink & secret
	orphan := filepath.Join(v, "WIKI", "concepts", "orphan-note.md")
	_ = os.WriteFile(orphan, []byte("# Orphan\nSee [[does-not-exist-anywhere]]\nkey=sk-"+strings.Repeat("x", 28)+"\n"), 0644)

	rep, err := Lint(v)
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.BrokenLinks) == 0 {
		t.Fatal("expected BrokenLinks to report [[does-not-exist-anywhere]]")
	}
	if len(rep.SecretFindings) == 0 {
		t.Fatal("expected SecretFindings to flag sk-... key")
	}
	if len(rep.OrphanWikiNotes) == 0 {
		t.Fatal("expected OrphanWikiNotes to flag orphan-note.md")
	}
}
