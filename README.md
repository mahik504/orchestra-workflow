# Orchestra Workflow

Orchestra 5.7.0 is the control plane for Cursor, Claude Code, Antigravity, Codex, jcode, and the agents host. One chat conducts. Skills, MCPs, plugins, and libraries are capabilities. Agents execute. A private Obsidian vault remembers. Registries catalog what exists. Host configs act only as adapters.

The pin in [`VERSION`](VERSION) is **5.7.0**. Previous tags `v5.5.0` (`f13f17e`), `v5.0.0` (`24ad53c`), `v4.7.0` (`62b58d8`), and `v4.6.0` (`6d05e43`) stay anchored to their commits.

```
ORCHESTRA  = CONTROL PLANE
SKILLS / MCPs / PLUGINS / LIBRARIES = CAPABILITIES
AGENTS     = EXECUTORS
BRAIN      = MEMORY (OBS VAULT)
REGISTRY   = RESOURCE KNOWLEDGE
```

This repository is the method. Product code, API keys, and personal taste stay in your private vault (`workspace-template/`).

[CI](https://github.com/mahik504/orchestra-workflow/actions/workflows/ci.yml) run [43292132146](https://github.com/mahik504/orchestra-workflow/actions/runs/43292132146) and [Hygiene](https://github.com/mahik504/orchestra-workflow/actions/workflows/hygiene.yml) run [43292132536](https://github.com/mahik504/orchestra-workflow/actions/runs/43292132536) passed on `v5.5.0` (`f13f17e`).

---

## Why This Exists

Most AI coding setups stack skills, slash commands, MCP servers, and workflow plugins together until five bootstrap hooks fight inside one chat window. Every prompt loads unrelated instructions, frontend jobs pick up mobile packages, unverified commands get reported as passes, and agents write hundreds of lines of unapproved UI code before anyone checks typography or layout.

Orchestra stops that by keeping **one conductor**, classifying every task into a scored route, loading only the narrow capability slice that job needs (`L0`–`L4` progressive disclosure), holding a design approval gate before UI implementation begins, and refusing to mark work complete until an actual command or browser check passes.

## What's New in 5.7.0 (Unified Compiler & Obsidian Brain v2 CLI)

`5.7.0` unifies route/graph classification and automates Karpathy `llm-wiki` management inside your private Obsidian vault:

- **Unified Selector (`runtime/internal/compile/unified.go`):** `CompileUnified` (`orchestra compile --unified --json`) merges `routing.json` keyword scoring, `design-resource-graph.json` capability classification, and `model-profiles.json` executor selection into one canonical selection receipt used directly by `orchestra dispatch`.
- **Obsidian Brain v2 CLI (`runtime/internal/vault` + `orchestra vault`):**
  - `orchestra vault init`: Non-destructively provisions `WIKI/{index.md, concepts/, patterns/, postmortems/}`, Obsidian `knowledge.base`, `architecture.canvas`, templates (`ADR`, `PROJECT_BRIEF`, `LESSON`, `SESSION_HANDOFF`), and `gitignore-presets.md` without touching existing personal notes.
  - `orchestra vault ingest`: Validates against secret/token leakage before atomically writing YAML-frontmattered Markdown lessons and deduplicated `WIKI/index.md` backlinks.
  - `orchestra vault lint`: Scans vaults for broken `[[wikilinks]]`, accidental credential strings, and orphan unindexed `WIKI/` files.
- **Single-Brain Host Alignment:** `ow-vault` docs, `workspace-template/WIKI/` (`.base` + `.canvas`), and live private vault checks align cleanly without secondary vector stores or synthetic telemetry.

Previous `5.6.0` additions (`orchestra dispatch`, `resume`, `run --dag`, isolated git worktrees, and backpressure verifiers) remain active. Paired multi-model evals (`compare.go`) run next in `6.0`.

---

## System Architecture

### Control Plane Overview

```mermaid
flowchart TB
  human[Human Request]
  chat[One Conductor Chat]
  plane[Orchestra Control Plane]
  caps[Scoped Capabilities: Skills MCPs Libraries]
  exec[Host Executors: Antigravity Codex Cursor Claude]
  brain[Private Obsidian Vault + WIKI]
  reg[Registries: 290 Resources and 35 Capabilities]
  app[Running App + Verifiers]

  human --> chat --> plane
  plane --> caps
  plane --> exec
  plane --> brain
  plane --> reg
  exec --> app
  app --> chat
```

### Eight-Stage Task Loop & Progressive Disclosure

`ow-forge` turns an open request into a concrete brief and acceptance line (`STANDARD` bug fixes naming files skip straight to build). `orchestra compile` selects one route from [`docs/ROUTING.md`](docs/ROUTING.md) and loads files in strict order: **task & acceptance (`L0`) → route row (`L1`) → selected `SKILL.md` (`L2`) → `references/` (`L3`) → tool output (`L4`)**. Unrelated skills never enter context.

```mermaid
flowchart TD
  brief[Forge brief or fast path]
  classify[Classify single route in docs/ROUTING.md]
  gate{Premium UI}
  lab[Design Lab: DESIGN.md + Golden Stills]
  stills[Human approves contract and stills]
  build[Scoped build on owned files]
  verify[Exercise running app + tests + static checks]
  review[Separate correctness and simplify passes]
  remember[Distill lesson into Obsidian Brain and WIKI]

  brief --> classify --> gate
  gate -->|yes| lab --> stills --> build
  gate -->|no| build
  build --> verify --> review --> remember
```

### Cross-Host Worker Dispatch & Bounded Retries (`5.5.1` Runtime Layer)

```mermaid
flowchart LR
  plan[DAG Task Nodes + model-profiles.json]
  dispatch[Cross-Host Dispatcher]
  agy[Antigravity Executor]
  cdx[Codex Executor]
  man[Manual Handoff Executor]
  loop[Bounded Ralph Iteration Loop]
  judge[Read-Only Judge: zero write ownership]

  plan --> dispatch
  dispatch --> agy
  dispatch --> cdx
  dispatch --> man
  agy --> loop
  cdx --> loop
  man --> loop
  loop --> judge
  judge -->|defect routed to owner| dispatch
```

---

## Version Comparison (`4.2` -> `5.7.0`)

| Version | Key Architectural Change | What Was Measured |
| --- | --- | --- |
| **5.7.0** | `CompileUnified` (`compile --unified`, merging `routing.json` + capability graph + `model-profiles.json`), `runtime/internal/vault` (`orchestra vault status\|init\|ingest\|lint` with secret rejection, wikilink lint, `.base` & `.canvas` starters) | 30 Go packages (`818` tests passed, `6` opt-in live-host skips); `32/32` Node tests; `13/13` checks & `orchestra-doctor -Private` clean |
| **5.6.0** (`df94148`) | `orchestra dispatch` / `resume` / `run --dag`, Plan-to-DAG (`AC-01..AC-N`), real `internal/worktree` (`git worktree` isolation + `OwnedFiles` sync-back), `CompositeVerifier` (`--verify-cmd` + secret guard + `fallow`), post-judge workspace SHA-256 mutation guard | 29 Go packages (`813` tests passed, `6` opt-in live-host skips); `32/32` Node tests; `13/13` checks & `orchestra-doctor -Private` clean (`0` problems) |
| **5.5.1** (`1eb3df6`) | Worker `TaskID`/`WorkerID`/`Specialization`, strict read-only `judge`, atomic mission state, `dispatch` + `scheduler` + `model-profiles.json` + `orchestra executors`, Codex `--host codex` hooks/TOML MCPs, zero `ow-*` stubs (`112` skills), MIT Obsidian skills + `workspace-template/WIKI/`, `290` resources + `RESOURCES_INDEX.md` | 28 Go packages (`802` tests passed, `6` opt-in live-host skips); `32/32` Node tests; 13/13 repo checks & `orchestra-doctor -Private` clean (`0` warnings/problems) |
| **5.5.0** (`f13f17e`) | Miss confidence `0`, `NOT_RUN` for unexecuted checks, SHA-256 hashed memory ledger + `orchestra memory scrub`, Codex default map, `ow-qa` browser regression route, 30 licenses resolved | Go suite `795` passed in `26` packages; paired eval not run (`claim: none`) |
| **5.0.0** (`24ad53c`) | Site recon, app recon, scrape, UI assembly, waves, and MCP audit routes; `orchestra mcp-serve` added; shrunk bloated conductor docs | Eval fixtures `not_run` |
| **4.7.0** (`62b58d8`) | `PREPARED` vs real build status, strict `orchestra verify` exit codes, shared [`docs/ROUTING.md`](docs/ROUTING.md), hooks warn-before-strict, adapters under `3 KB` | No host comparison study |
| **4.6.0** (`6d05e43`) | EGM 3-pass spec review (`egm-draft`/`review`/`resolve`), hash-safe sync & backup restores, Mermaid CI validation, root plugin manifests | C1 landing rerun recorded (`claim: none`) |
| **4.2.0 – 4.5.0** | Standardized `ow-*` prefix, vendored curated Pocock/Addy/Superpowers skills (`<=4` selective skills), refused multi-conductor packs | `composer-2.5-fast` c1/c6 exploratory runs (`claim: none`) |

---

## Competitor & Harness Comparison

Most teams try to chain separate frameworks (`GSD Core` for phase state + `gstack` for review personas + `Superpowers` for TDD + `taste`/`impeccable` for visual craft), which introduces overlapping session-start instructions and token waste. Orchestra unifies routing, design gates, cross-host capsules, and Obsidian memory under one contract.

> [!NOTE]
> Capabilities below reflect verified inspection of source repositories (see [`docs/evaluations/harnesses.md`](docs/evaluations/harnesses.md) and [`docs/audit/COMPETITOR-MATRIX-5.5.md`](docs/audit/COMPETITOR-MATRIX-5.5.md)) alongside Orchestra `5.7.0`. Where automated live-host head-to-head trials have not run yet, cells stay explicit rather than claiming an unmeasured benchmark win.

| Capability | Orchestra `5.7.0` | Superpowers (`obra`) | Matt Pocock (`skills`) | ECC (`affaan-m`) | GStack (`garrytan`) | GSD Core (`open-gsd`) | Karpathy (`llm-wiki` / `autoresearch`) | Spec Kit / BMAD |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| **Conductor Role** | Single control plane (`skip orchestra` opt-out) | Session-start skill framework & TDD loop | Standalone workflow skill pack | Plugin pack + instincts/hooks overlay | Role slash-command overlay (`CLAUDE.md` edits) | Standalone multi-phase loop (`/gsd-*`) | Research loop & Markdown wiki discipline | Spec/persona workflow scaffolders |
| **Task Classification & Progressive Disclosure** | Unified compiler (`compile --unified`, `40`-job scored table, `L0–L4`, `AGENTS.md` `2047` chars) | Skill triggers from frontmatter | Explicit skill selection | Heavy pack surface across hosts | Slash commands per role | Phase loop router | None | Heavy spec templates / multi-persona chatter |
| **Pre-Code Visual & Design Lab Gate** | Hard gate (`DESIGN.md` + Desktop/Mobile Golden Stills before `PREMIUM` UI code; `unslop`/`impeccable`/`taste-design`) | Absent | Absent | Absent | Design review commands | Absent | Absent | Absent |
| **Cross-Host Dispatch & Worktrees** | Live `orchestra dispatch` / `resume` / `--worktrees` (`Antigravity` + `Codex` + `Manual`, strict `OwnedFiles` sync-back) | Claude-first subagent patterns (adapter shims) | Plugin manifests | Multi-host folders | Claude Code centered | Node installer across CLI harnesses | Standalone scripts | Prompt packs |
| **Durable Second Brain Memory** | Automated `orchestra vault init\|ingest\|lint`, `.base` & `.canvas`, Karpathy `WIKI/` + SHA-256 ledger | Absent | Absent | Memory/instinct guides | `gbrain` (requires Postgres + pgvector) | Disk `.planning/` (`STATE.md` / `CONTEXT.md`) | Plain Markdown `llm-wiki` pattern | Repo spec files |
| **Security & Static Verification** | `guard.mjs` (`--host codex`/Cursor), read-only `judge` enforcement, Strix/Semgrep/Cloudflare Audit/`fallow` catalog + real-app `verify` | Verification before completion (vendored into Orchestra) | TDD workflows | Security guides | Destructive command guard + browser QA | Verification gates | Metric check inside training loop | Review roles (`agents/` in Orchestra) |
| **Zero-Slop / Anti-Fabrication Policy** | Explicit `NOT_RUN` states; `compare.go` stays `disabled` until isolated-`HOME` trials pass `PromoteSkill` | Honest test gating | Engineering rigor | Self-reported docs | Self-reported productivity docs | Self-reported `200k` claims | Experiment metric discipline | N/A |

### Popularity Reference (Not a Task Score)

Star counts below were recorded via the GitHub API on `2026-11-13` (more notes in [`docs/evaluations/harnesses.md`](docs/evaluations/harnesses.md)):

| Repository | Stars | License | Pushed | How Orchestra Treats It |
| --- | ---: | --- | --- | --- |
| [mattpocock/skills](https://github.com/mattpocock/skills) | 322894 | MIT | 2026-11-12 | Four focused skills vendored (`grilling`, `domain-modeling`, `to-tickets`); setup command stays out |
| [obra/superpowers](https://github.com/obra/superpowers) | 316701 | MIT | 2026-11-03 | Disciplined TDD/debug/review skills vendored; competing plugin stays off |
| [affaan-m/ECC](https://github.com/affaan-m/ECC) | 301909 | MIT | 2026-11-09 | Reference patterns studied; pack stays out to prevent bloat |
| [NousResearch/hermes-agent](https://github.com/NousResearch/hermes-agent) | 262932 | MIT | 2026-11-12 | Reference only; remote installer stays out |
| [github/spec-kit](https://github.com/github/spec-kit) | 149521 | MIT | 2026-11-12 | Acceptance rules folded into `ow-forge`; separate CLI stays out |
| [garrytan/gstack](https://github.com/garrytan/gstack) | 141364 | MIT | 2026-11-12 | Role rigor studied; `CLAUDE.md` rewriting stays out |
| [karpathy/autoresearch](https://github.com/karpathy/autoresearch) | 99937 | see-upstream | 2026-03-26 | Iteration budget loop adapted into `ow-ml-experiment`; `llm-wiki` adapted into `workspace-template/WIKI/` |
| [bmad-code-org/BMAD-METHOD](https://github.com/bmad-code-org/BMAD-METHOD) | 55304 | see-upstream | 2026-11-12 | Two clean reviewer role files kept (`correctness` + `simplifier`) |
| [EveryInc/compound-engineering-plugin](https://github.com/EveryInc/compound-engineering-plugin) | 26050 | MIT | 2026-11-12 | Compounding lesson loop adapted into `ow-vault` + `WIKI/` |
| [open-gsd/gsd-core](https://github.com/open-gsd/gsd-core) | 11486 | MIT | 2026-11-12 | Persistent `STATE.md` checkpointing adapted cleanly into `internal/scheduler`; external installer stays out |

---

## Install & Universal Setup

Clone the repository once. Sync copies only indexed skills cleanly without touching your custom skills (`ow-sync.mjs` hashes source/destination trees and backs up any overwritten Orchestra copy). Never run `npx skills add --all`.

### Option A — Paste-Once Setup Prompt (For Antigravity, Cursor, Codex, Claude Code, OpenCode, Kimi)

Paste this prompt into any host agent to bootstrap Orchestra, multi-host routing, core MCPs, and a private Karpathy-wiki Obsidian Brain cleanly:

```text
You are running Orchestra. AGENTS.md in the orchestra-workflow checkout is the single control plane.
1. If not already cloned locally, clone https://github.com/mahik504/orchestra-workflow.git (do NOT install competing session-start plugins or run `npx skills add --all`).
2. Inspect local hosts (Cursor, Claude Code, Antigravity, Codex, OpenCode, Kimi) and show the dry-run plan first: run `kit/bootstrap.ps1` (Windows) or `./kit/bootstrap.sh` (macOS/Linux), plus `node runtime/tools/ow-sync.mjs`.
3. After I approve, run the apply form (`node runtime/tools/ow-sync.mjs --apply` + `kit/sync-mcp.ps1` on Windows where applicable), build the Go CLI via `kit/install-local-engine.ps1` (or `.sh`), and verify with `kit/orchestra-doctor.ps1` (`-Private` once Obsidian Brain is set) + `orchestra executors`.
4. Ask before installing Obsidian (`winget install --id Obsidian.Obsidian -e` or `brew install --cask obsidian`). Once confirmed, initialize a private Obsidian vault from `workspace-template/` (`WIKI/`, `templates/`, `gitignore-presets.md`) pointed at by `ORCHESTRA_VAULT`, and keep it on a private git remote.
5. Behavior contract for every session:
   - Read `docs/ROUTING.md` on classification (`orchestra compile` / `orchestra executors`) and load only the route's skills (`L0-L4`), consulting `docs/RESOURCES_INDEX.md` before building anything from scratch.
   - Lock requirements (`ow-forge` + Q&A), write `DESIGN.md` + desktop/mobile golden stills BEFORE frontend implementation on `PREMIUM` tasks, verify on the live app, and distill lasting preferences/lessons/decisions into the Obsidian vault (`ow-vault`).
   - Never commit API keys, secrets, or personal vault paths into public code. Say `skip orchestra` to stand the conductor down.
```

### Option B — CLI Commands

#### Windows (PowerShell)

```powershell
git clone https://github.com/mahik504/orchestra-workflow.git
cd orchestra-workflow
powershell -NoProfile -ExecutionPolicy Bypass -File kit/install-git-hooks.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File kit/bootstrap.ps1 -Hosts cursor,claude,antigravity,codex
powershell -NoProfile -ExecutionPolicy Bypass -File kit/sync-ides.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File kit/sync-ides.ps1 -Sync
powershell -NoProfile -ExecutionPolicy Bypass -File kit/install-local-engine.ps1
orchestra doctor
orchestra executors
```

#### macOS or Linux

```bash
git clone https://github.com/mahik504/orchestra-workflow.git
cd orchestra-workflow
chmod +x kit/bootstrap.sh kit/sync-ides.sh kit/install-local-engine.sh
./kit/bootstrap.sh --hosts cursor,claude,antigravity,codex
./kit/sync-ides.sh
./kit/sync-ides.sh --apply
./kit/install-local-engine.sh
orchestra doctor
orchestra executors
```

Backups go under `%LOCALAPPDATA%\orchestra\backups` (Windows) or `~/.local/state/orchestra/backups` (Unix) unless `OW_BACKUP_ROOT` is set.

### Plugin Install (Machines Without `ow-sync`)

Use a host plugin **only** on machines not already running `ow-sync` (running both copies every skill twice):

- **Claude Code:** `claude plugin marketplace add mahik504/orchestra-workflow` then `claude plugin install orchestra@orchestra`
- **Cursor:** Install `mahik504/orchestra-workflow` from the plugin panel ([`.cursor-plugin/marketplace.json`](.cursor-plugin/marketplace.json))
- **Codex / Antigravity:** [`.codex-plugin/plugin.json`](.codex-plugin/plugin.json), [`.plugin/plugin.json`](.plugin/plugin.json), and [`.agents/plugins/marketplace.json`](.agents/plugins/marketplace.json)

---

## Key Documentation & Directories

| Guide | What It Covers |
| --- | --- |
| [`docs/ROUTING.md`](docs/ROUTING.md) | 40-job scored route table & unloaded skip rules |
| [`docs/RESOURCES_INDEX.md`](docs/RESOURCES_INDEX.md) | Searchable directory of all `290` curated repos, UI/3D kits, SFX/voice/video tools, and rejected packs |
| [`docs/skills.md`](docs/skills.md) | Index of all `112` canonical skills (`core` `ow-*` + vendored MIT/Apache skills) |
| [`ARCHITECTURE.md`](ARCHITECTURE.md) | Eight stages, worker capsules, budgets, cross-host dispatch & safety gates |
| [`WORKFLOW.md`](WORKFLOW.md) | Operator walkthrough (`orchestra init` -> `Design Lab` -> `verify` -> `review` -> `vault`) |
| [`workspace-template/`](workspace-template/START.md) | Universal Obsidian vault + Karpathy `WIKI/` + `.gitignore` starter |
| [`docs/getting-started.md`](docs/getting-started.md) & [`docs/hosts.md`](docs/hosts.md) | Per-host paths, sync mechanics, and troubleshooting |

---

## Uninstall

1. Delete only the skill directories listed in `.ow-manifest.json` inside each host skill folder (personal folders are untouched; backed-up aliases live in your backup root).
2. Remove the block between `<!-- orchestra:start -->` and `<!-- orchestra:end -->` from `AGENTS.md`, `CLAUDE.md`, `GEMINI.md`, or `.cursorrules`.

## License & Credits

Created and maintained by **Mahaveer Singh Gehlot** under the **MIT License** ([`LICENSE`](LICENSE)). Upstream vendored skill licenses, commits, and notices are preserved in [`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md) and [`docs/evaluations/upstream.md`](docs/evaluations/upstream.md).
