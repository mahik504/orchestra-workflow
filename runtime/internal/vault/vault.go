package vault

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var secretMatchers = []*regexp.Regexp{
	regexp.MustCompile(`sk-[A-Za-z0-9]{20,}`),
	regexp.MustCompile(`ghp_[A-Za-z0-9]{20,}`),
	regexp.MustCompile(`gho_[A-Za-z0-9]{20,}`),
	regexp.MustCompile(`github_pat_[A-Za-z0-9_]{20,}`),
	regexp.MustCompile(`AIza[0-9A-Za-z_\-]{30,}`),
	regexp.MustCompile(`sk-ant-[A-Za-z0-9_\-]{20,}`),
	regexp.MustCompile(`AKIA[0-9A-Z]{16}`),
	regexp.MustCompile(`(?i)bearer\s+[A-Za-z0-9._\-]{24,}`),
	regexp.MustCompile(`-----BEGIN (?:RSA |EC |OPENSSH )?PRIVATE KEY-----`),
}

var wikilinkRe = regexp.MustCompile(`\[\[([^\]|#]+)(?:#[^\]|]+)?(?:\|[^\]]+)?\]\]`)

// InitResult lists infrastructure files created vs untouched existing files.
type InitResult struct {
	VaultRoot string   `json:"vault_root"`
	Created   []string `json:"created"`
	Skipped   []string `json:"skipped"`
}

// IngestRequest describes one distilled knowledge entry to save into WIKI/.
type IngestRequest struct {
	Category   string
	Title      string
	Project    string
	Fact       string
	Source     string
	Confidence string
}

// LintReport summarizes structural, link, and secret hygiene checks over an Obsidian vault.
type LintReport struct {
	VaultRoot       string   `json:"vault_root"`
	NoteCount       int      `json:"note_count"`
	WikiCount       int      `json:"wiki_count"`
	BrokenLinks     []string `json:"broken_links"`
	SecretFindings  []string `json:"secret_findings"`
	OrphanWikiNotes []string `json:"orphan_wiki_notes"`
}

// StatusReport inspects whether Karpathy WIKI & template infrastructure is present on a vault.
type StatusReport struct {
	VaultRoot string `json:"vault_root"`
	Exists    bool   `json:"exists"`
	HasWiki   bool   `json:"has_wiki"`
	HasBase   bool   `json:"has_base"`
	HasCanvas bool   `json:"has_canvas"`
	NoteCount int    `json:"note_count"`
	WikiCount int    `json:"wiki_count"`
}

// ResolveRoot picks explicit flag > ORCHESTRA_VAULT > ORCHESTRA_HOME.
func ResolveRoot(explicit string) (string, error) {
	for _, c := range []string{explicit, os.Getenv("ORCHESTRA_VAULT"), os.Getenv("ORCHESTRA_HOME")} {
		if t := strings.TrimSpace(c); t != "" {
			return filepath.Abs(t)
		}
	}
	return "", fmt.Errorf("no vault configured: set ORCHESTRA_VAULT or pass --vault <path>")
}

// Status reports current vault readiness without modifying disk.
func Status(vaultRoot string) (StatusReport, error) {
	rep := StatusReport{VaultRoot: vaultRoot}
	info, err := os.Stat(vaultRoot)
	if err != nil || !info.IsDir() {
		return rep, nil
	}
	rep.Exists = true
	_, wErr := os.Stat(filepath.Join(vaultRoot, "WIKI", "index.md"))
	rep.HasWiki = wErr == nil
	_, bErr := os.Stat(filepath.Join(vaultRoot, "WIKI", "knowledge.base"))
	rep.HasBase = bErr == nil
	_, cErr := os.Stat(filepath.Join(vaultRoot, "WIKI", "architecture.canvas"))
	rep.HasCanvas = cErr == nil

	_ = filepath.WalkDir(vaultRoot, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		if d.IsDir() {
			n := d.Name()
			if n == ".git" || n == ".obsidian" || n == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.EqualFold(filepath.Ext(d.Name()), ".md") {
			rep.NoteCount++
			rel, _ := filepath.Rel(vaultRoot, p)
			slash := filepath.ToSlash(rel)
			if strings.HasPrefix(slash, "WIKI/") && slash != "WIKI/index.md" {
				rep.WikiCount++
			}
		}
		return nil
	})
	return rep, nil
}

// Init non-destructively installs WIKI/ folders, starter .base/.canvas files, templates, and gitignore presets.
func Init(vaultRoot, workflowRoot string) (InitResult, error) {
	if strings.TrimSpace(vaultRoot) == "" {
		return InitResult{}, fmt.Errorf("vault root is required")
	}
	if err := os.MkdirAll(vaultRoot, 0755); err != nil {
		return InitResult{}, err
	}
	res := InitResult{VaultRoot: vaultRoot}
	for _, relDir := range []string{
		filepath.Join("WIKI", "concepts"),
		filepath.Join("WIKI", "patterns"),
		filepath.Join("WIKI", "postmortems"),
		"templates",
		"memory",
		"projects",
	} {
		if err := os.MkdirAll(filepath.Join(vaultRoot, relDir), 0755); err != nil {
			return res, err
		}
	}

	tmplDir := filepath.Join(workflowRoot, "workspace-template")
	copies := []struct {
		srcRel      string
		dstRel      string
		defaultBody string
	}{
		{"WIKI/index.md", "WIKI/index.md", defaultWikiIndex},
		{"WIKI/knowledge.base", "WIKI/knowledge.base", defaultBaseYAML},
		{"WIKI/architecture.canvas", "WIKI/architecture.canvas", defaultCanvasJSON},
		{"templates/ADR.md", "templates/ADR.md", ""},
		{"templates/PROJECT_BRIEF.md", "templates/PROJECT_BRIEF.md", ""},
		{"templates/LESSON.md", "templates/LESSON.md", ""},
		{"templates/SESSION_HANDOFF.md", "templates/SESSION_HANDOFF.md", ""},
		{"gitignore-presets.md", "gitignore-presets.md", ""},
	}
	for _, item := range copies {
		dst := filepath.Join(vaultRoot, filepath.FromSlash(item.dstRel))
		if _, err := os.Stat(dst); err == nil {
			res.Skipped = append(res.Skipped, item.dstRel)
			continue
		}
		var raw []byte
		if strings.TrimSpace(workflowRoot) != "" {
			src := filepath.Join(tmplDir, filepath.FromSlash(item.srcRel))
			if b, err := os.ReadFile(src); err == nil {
				raw = b
			}
		}
		if len(raw) == 0 && item.defaultBody != "" {
			raw = []byte(item.defaultBody)
		}
		if len(raw) == 0 {
			continue
		}
		if err := atomicWriteFile(dst, raw); err != nil {
			return res, err
		}
		res.Created = append(res.Created, item.dstRel)
	}
	return res, nil
}

// Ingest writes one distilled, secret-free wiki note and links it cleanly in WIKI/index.md.
func Ingest(vaultRoot string, req IngestRequest) (string, error) {
	cat := strings.ToLower(strings.TrimSpace(req.Category))
	folder := ""
	switch cat {
	case "concept", "concepts":
		cat = "concept"
		folder = "concepts"
	case "pattern", "patterns":
		cat = "pattern"
		folder = "patterns"
	case "postmortem", "postmortems":
		cat = "postmortem"
		folder = "postmortems"
	default:
		return "", fmt.Errorf("invalid category %q (want concept|pattern|postmortem)", req.Category)
	}
	if strings.TrimSpace(req.Title) == "" || strings.TrimSpace(req.Fact) == "" {
		return "", fmt.Errorf("title and fact are required")
	}
	combined := req.Title + "\n" + req.Fact + "\n" + req.Source
	if hit := findSecret(combined); hit != "" {
		return "", fmt.Errorf("secret detected (%s); refusing to write credential to Obsidian vault", hit)
	}
	slug := slugify(req.Title)
	proj := strings.TrimSpace(req.Project)
	if proj == "" {
		proj = "global"
	}
	conf := strings.TrimSpace(req.Confidence)
	if conf == "" {
		conf = "high"
	}
	src := strings.TrimSpace(req.Source)
	if src == "" {
		src = "observed session check"
	}
	today := time.Now().UTC().Format("2006-01-02")

	noteRel := filepath.ToSlash(filepath.Join("WIKI", folder, slug+".md"))
	notePath := filepath.Join(vaultRoot, filepath.FromSlash(noteRel))
	if err := os.MkdirAll(filepath.Dir(notePath), 0755); err != nil {
		return "", err
	}
	body := fmt.Sprintf("---\ntype: %s\nproject: %s\nsource: %s\nconfidence: %s\nstatus: active\ndate: %s\n---\n\n# %s\n\n%s\n\n- **Source:** %s\n- **Back:** [[WIKI/index]]\n",
		cat, proj, src, conf, today, req.Title, strings.TrimSpace(req.Fact), src)
	if err := atomicWriteFile(notePath, []byte(body)); err != nil {
		return "", err
	}

	idxPath := filepath.Join(vaultRoot, "WIKI", "index.md")
	idxBytes, err := os.ReadFile(idxPath)
	if err != nil {
		idxBytes = []byte(defaultWikiIndex)
	}
	idxText := string(idxBytes)
	wikiTarget := "[[WIKI/" + folder + "/" + slug + "]]"
	summary := strings.ReplaceAll(strings.TrimSpace(req.Fact), "\n", " ")
	summary = strings.ReplaceAll(summary, "|", "\\|")
	if len(summary) > 120 {
		summary = summary[:117] + "..."
	}
	rowLine := fmt.Sprintf("| %s | %s | %s | %s | %s |", wikiTarget, capitalizeWord(folder), proj, today, summary)
	if !strings.Contains(idxText, wikiTarget) {
		marker := "## Curation Rules"
		if pos := strings.Index(idxText, marker); pos >= 0 {
			before := strings.TrimRight(idxText[:pos], "\r\n")
			after := idxText[pos:]
			idxText = before + "\n" + rowLine + "\n\n" + after
		} else {
			idxText = strings.TrimRight(idxText, "\r\n") + "\n" + rowLine + "\n"
		}
		if err := atomicWriteFile(idxPath, []byte(idxText)); err != nil {
			return "", err
		}
	}
	return notePath, nil
}

// Lint scans markdown notes inside a vault for broken wikilinks, leaked secret shapes, and unindexed wiki notes.
func Lint(vaultRoot string) (LintReport, error) {
	rep := LintReport{VaultRoot: vaultRoot}
	info, err := os.Stat(vaultRoot)
	if err != nil || !info.IsDir() {
		return rep, fmt.Errorf("vault root missing: %s", vaultRoot)
	}

	knownTargets := map[string]bool{}
	var notes []string
	var wikiNotes []string

	err = filepath.WalkDir(vaultRoot, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		name := d.Name()
		if d.IsDir() {
			if name == ".git" || name == ".obsidian" || name == "node_modules" || name == "attachments" {
				return filepath.SkipDir
			}
			relDir := filepath.ToSlash(relPath(vaultRoot, p))
			knownTargets[relDir] = true
			knownTargets[filepath.Base(relDir)] = true
			return nil
		}
		rel := filepath.ToSlash(relPath(vaultRoot, p))
		knownTargets[rel] = true
		if strings.EqualFold(filepath.Ext(name), ".md") {
			noExt := strings.TrimSuffix(rel, ".md")
			knownTargets[noExt] = true
			knownTargets[strings.TrimSuffix(name, ".md")] = true
			knownTargets[name] = true
			notes = append(notes, p)
			rep.NoteCount++
			if strings.HasPrefix(rel, "WIKI/") && rel != "WIKI/index.md" {
				wikiNotes = append(wikiNotes, noExt)
				rep.WikiCount++
			}
		}
		return nil
	})
	if err != nil {
		return rep, err
	}

	idxRaw, _ := os.ReadFile(filepath.Join(vaultRoot, "WIKI", "index.md"))
	idxText := string(idxRaw)
	for _, wn := range wikiNotes {
		base := filepath.Base(wn)
		if !strings.Contains(idxText, "[["+wn+"]]") && !strings.Contains(idxText, "[["+base+"]]") {
			rep.OrphanWikiNotes = append(rep.OrphanWikiNotes, wn+".md")
		}
	}

	for _, np := range notes {
		raw, err := os.ReadFile(np)
		if err != nil {
			continue
		}
		rel := filepath.ToSlash(relPath(vaultRoot, np))
		text := string(raw)
		if hit := findSecret(text); hit != "" {
			rep.SecretFindings = append(rep.SecretFindings, fmt.Sprintf("%s (%s)", rel, hit))
		}
		// Skip template examples under templates/ when checking unresolved [[wikilink]] placeholders.
		if strings.HasPrefix(rel, "templates/") {
			continue
		}
		stripped := stripFencedCode(text)
		for _, m := range wikilinkRe.FindAllStringSubmatch(stripped, -1) {
			target := strings.TrimSuffix(strings.TrimSpace(m[1]), "/")
			if target == "" || strings.Contains(target, "<") || strings.Contains(target, ">") {
				continue
			}
			noExtTarget := strings.TrimSuffix(target, ".md")
			if !knownTargets[target] && !knownTargets[noExtTarget] && !knownTargets[filepath.Base(noExtTarget)] {
				rep.BrokenLinks = append(rep.BrokenLinks, fmt.Sprintf("%s -> [[%s]]", rel, target))
			}
		}
	}
	return rep, nil
}

func findSecret(s string) string {
	for _, re := range secretMatchers {
		if re.MatchString(s) {
			return re.String()
		}
	}
	return ""
}

func stripFencedCode(s string) string {
	fenced := regexp.MustCompile("(?s)```.*?```")
	s = fenced.ReplaceAllString(s, "")
	inline := regexp.MustCompile("`[^`\\r\\n]+`")
	return inline.ReplaceAllString(s, "")
}

func relPath(root, p string) string {
	r, err := filepath.Rel(root, p)
	if err != nil {
		return p
	}
	return r
}

func slugify(s string) string {
	low := strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	prevDash := false
	for _, r := range low {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevDash = false
		} else if !prevDash && b.Len() > 0 {
			b.WriteRune('-')
			prevDash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "note"
	}
	return out
}

func capitalizeWord(s string) string {
	if s == "" {
		return ""
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func atomicWriteFile(path string, raw []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".vault-tmp-*")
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

const defaultWikiIndex = `# Second-Brain Wiki Index

A lightweight Karpathy-style markdown wiki maintained alongside every build: the human sets intent and reviews insights; Orchestra agents distill verified concepts, reusable patterns, and root-cause postmortems here instead of re-learning mistakes.

## Directories
- concepts/
- patterns/
- postmortems/

## Active Index

| Note | Category | Project | Last Verified | Summary |
| --- | --- | --- | --- | --- |

## Curation Rules
1. Add a wiki entry only when a fact or fix was directly observed in code, tests, docs, or live preview.
2. Mark outdated approaches status: superseded rather than deleting history silently.
`

const defaultBaseYAML = `filters:
  and:
    - 'file.inFolder("WIKI")'
    - 'file.ext == "md"'
views:
  - type: table
    name: "Second-Brain Index"
    order:
      - file.name
      - note.type
      - note.project
      - note.confidence
      - note.status
`

const defaultCanvasJSON = `{"nodes":[{"id":"a1b2c3d4e5f60001","type":"text","x":0,"y":0,"width":260,"height":100,"text":"# Orchestra Brain\nStart at WIKI/index.md"}],"edges":[]}`
