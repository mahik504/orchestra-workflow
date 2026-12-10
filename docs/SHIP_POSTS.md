# Orchestra Workflow 6.0.0 — Launch & Sharing Pack

All posts below follow strict verification rules:
- Cite only observed repository counts, architecture details, and test results.
- Keep paired benchmark claims honest (`t3-debug-codex-v6.json` logged Codex hitting an account usage limit and left `"claim": "none"` under `PromoteSkill`; zero synthetic wins).
- Zero filler hype, contrast templates, or exaggerated boasts.

---

## 1. X / Twitter Launch Thread

**Post 1 (Hook + Core Idea)**
I got tired of installing four AI coding frameworks that all compete to hijack prompt #1 inside the same chat window.

So I shipped Orchestra Workflow 6.0.0: one compact control plane (`AGENTS.md`, ~2 KB) across Cursor, Antigravity, Codex, and Claude Code.

What changed and why I built it: 🧵

**Post 2 (Architecture + Routing)**
Instead of loading 50+ skills onto every request, `orchestra compile --unified` scores the task against a 42-job routing table and 37 capabilities, loading one narrow slice (`L0–L4`):
- Task & acceptance (`L0`)
- Single route row (`L1`)
- Selected `SKILL.md` (`L2`)
- References & tool output (`L3–L4`)

A backend SQL fix never drags WebGL or mobile packages into context.

**Post 3 (Pre-Code UI Design Gate)**
For `PREMIUM` UI work, builders aren't allowed to jump straight into CSS and React components.

The `Design Lab` gate requires a written `DESIGN.md` plus desktop and mobile golden stills first. Once approved, downstream builders follow that contract and Playwright checks running viewports (`375px`, `768px`, `1440px`) against the stills.

**Post 4 (Multi-Subscription Division + Git Worktrees)**
If you run both Antigravity Pro and Codex CLI subscriptions, `orchestra executors --advise` maps stages cleanly to authenticated local tools:
- Creative direction & UI craft -> design tier
- Architecture & read-only security/correctness audit -> reasoning/security judge (`zero` write ownership + post-judge SHA-256 mutation check)
- Concurrent writers -> isolated git worktrees (`max_concurrent_writers: 2`)

**Post 5 (Obsidian Second Brain + Anti-Fabrication)**
`orchestra vault init|ingest|lint` turns any private Obsidian folder into a zero-database Karpathy-style `WIKI/` (with `.base` tables, `.canvas` architecture maps, secret rejection before writes, and wikilink linting).

And `orchestra eval` refuses completion or superiority claims until isolated alternating trials pass `PromoteSkill` cleanly—if a host hits a quota cap, it outputs `"claim": "none"`.

**Post 6 (Link + Setup)**
MIT-licensed, Go runtime + CLI + 114 canonical skills (`ow-*` + curated MIT/Apache upstream skills) + 290 curated resources.

Clone once, paste the one-block setup prompt from the README into Antigravity, Codex, or Cursor, and let it configure itself:
https://github.com/mahik504/orchestra-workflow

---

## 2. Threads Post

Built Orchestra Workflow 6.0.0 to solve one recurring problem with modern AI coding tools: piling plugins on top of each other until five system prompts burn half your context window before writing a line of code.

Orchestra keeps one compact control plane (`AGENTS.md` under 3 KB) that works across Antigravity, Codex CLI, Cursor, and Claude Code:
1. Routes each task to only the narrow skill slice it needs (42 routes, 114 skills, 290 curated resources covering coding, 3D WebGL, research papers, teaching, storytelling, and Obsidian notes).
2. Holds a human approval gate (`DESIGN.md` + golden stills) before `PREMIUM` UI code is written.
3. Splits planning, concurrent git-worktree builds, and read-only audits across the subscriptions you already pay for (`orchestra executors --advise`).
4. Distills real project lessons into your private Obsidian vault (`orchestra vault ingest` & `lint`) with secret scanning.
5. Gates every claim with real execution evidence (`orchestra eval`), keeping `"claim": "none"` whenever external hosts hit limits or fail.

Full code, architecture diagrams, and paste-once agent setup prompt: https://github.com/mahik504/orchestra-workflow

---

## 3. LinkedIn Engineering Post

**Shipping Orchestra Workflow 6.0.0: A Provider-Neutral Control Plane for Multi-Model Engineering**

Running multiple AI coding tools—such as Antigravity, Codex CLI, Cursor, and Claude Code—side by side creates predictable failure modes: duplicated bootstrap instructions eating context budget, agents skipping straight to UI code without visual constraints, conflicting file writes, and self-reported "done" statuses without command verification.

Over the `5.5.1` -> `6.0.0` releases of **Orchestra Workflow**, we consolidated the solution into an open-source Go runtime and portable host adapter layer:

- **Progressive Capability Disclosure (`L0–L4`):** Keeps global adapters compact (`~2 KB`) while classifying tasks cleanly across 42 routes, 37 capabilities, 114 canonical skills, and 290 curated resources (`orchestra compile --unified`).
- **Subscription-Aware Stage Allocation:** `orchestra executors --advise` inspects locally authenticated hosts and assigns read/write responsibilities (`Research`, `Creative Direction`, `Architecture`, `Core Implementation`, `Visual QA`, `Independent Audit`) without vendor lock-in.
- **Worktree & Read-Only Judge Enforcement:** Concurrent writers run inside isolated `git worktree` sandboxes with disjoint `OwnedFiles`; independent auditors are read-only at the OS/sandbox boundary and guarded by a post-judge SHA-256 mutation check.
- **Portable Obsidian Second Brain:** `orchestra vault` automates Karpathy-style `WIKI/` creation, Obsidian `.base` / `.canvas` starter layouts, secret-checked note ingestion, and orphan/wikilink linting inside your private vault.
- **Honest Isolated Evaluation:** `orchestra eval` executes alternating clean-`HOME` baselines vs Orchestra runs and enforces `PromoteSkill` before allowing any benchmark claim (when live CLI quotas block execution, reports cleanly retain `"claim": "none"`).

MIT licensed (`github.com/mahik504/orchestra-workflow`). Read the full architecture diagrams, honest comparison against existing harnesses (`Superpowers`, `GSD Core`, `GStack`, `ECC`, `Spec Kit`), and paste-once onboarding prompt in the repository README.

---

## 4. GitHub Release Body (`v6.0.0`)

### What's New in Orchestra 6.0.0
- **Subscription Allocation Advisor (`orchestra executors --advise`):** Recommends multi-model stage division across authenticated local hosts (`Antigravity`, `Codex`, `Claude`, `Manual`) with `ow-forge` prompt checklists.
- **Isolated Paired Evaluation Runner (`orchestra eval`):** Alternating `A-then-C`/`C-then-A` comparison runner with isolated per-arm `HOME`/`ORCHESTRA_HOME`, clean stdin handling + non-interactive `codex exec` `approval_policy` wiring (`dispatch/codex.go` & `eval_runner.go`), Antigravity JSON token accounting, and strict `PromoteSkill` gating (`zero-pass` promotion blocked cleanly). Recorded live Codex quota check in `runtime/benchmarks/t3-debug-codex-v6.json` (`claim: none`).
- **Complete Domain & Prose Routing (`114` skills / `42` routes / `37` capabilities):** Added `ow-teach` and `ow-storytelling`, updated `routing.json`, `design-resource-graph.json`, `host-stack.json`, and regenerated all docs/manifests.
- **Cross-Host Hook & Doc Consolidation:** Added Codex `UserPromptSubmit` `hookSpecificOutput` support in `kit/hooks/guard.mjs` (`15/15` hook tests), removed redundant `docs/EVAL-5.5.md` and stale benchmark binaries, and published flagship `README.md` + `docs/SHIP_POSTS.md`.

### Verification Summary (`v6.0.0`)
Verified across `30` Go packages (`821` tests passed, `0` failed, `6` opt-in live-host skips), `33/33` Node tests, `13/13` hygiene/schema/registry/route/Mermaid checks, `7/7` local host sync parity (`missing=0, hash-mismatch=0`), `orchestra doctor -Private` (`0` errors, `0` warnings), and live private vault `orchestra vault lint` (`0` secrets, `0` broken links, `0` orphans). Live Codex paired trial [`runtime/benchmarks/t3-debug-codex-v6.json`](../runtime/benchmarks/t3-debug-codex-v6.json) hit an account usage limit and retained `"claim": "none"`.
