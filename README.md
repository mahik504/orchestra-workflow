# Orchestra Workflow

Orchestra 5.5.1 is the control plane for Cursor, Claude Code, Antigravity, Codex, jcode, and the agents host. One chat conducts. Skills, MCPs, plugins, and libraries are capabilities. Agents execute. A private Obsidian vault remembers. Registries catalog what exists. Host configs act only as adapters.

The pin in [`VERSION`](VERSION) is **5.5.1**. Previous tags `v5.5.0` (`f13f17e`), `v5.0.0` (`24ad53c`), `v4.7.0` (`62b58d8`), and `v4.6.0` (`6d05e43`) stay anchored to their commits.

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

## What's New in 5.5.1 (Why & How)

`5.5.1` turns Orchestra from a single-host prompt router into a hardened multi-worker control plane with zero stub skills and a universal Obsidian second-brain starter:

- **Worker Capsule & Permission Hardening (`runtime/internal/mission`):** Added unique `TaskID` and `WorkerID` identities plus orthogonal `Specialization` types under `planner`, `builder`, and `judge`. Separated read-only `ReadableFiles` from writable `OwnedFiles`, enforced zero mutating tools and zero owned write paths for `judge` workers, caught same-mission inter-worker file collisions, and switched mission/run state writes (`state.go`) to atomic temp-file renames.
- **Cross-Host Dispatch & Bounded DAG Scheduler (`dispatch` + `scheduler`):** Added [`registries/model-profiles.json`](registries/model-profiles.json), provider adapters in [`runtime/internal/dispatch`](runtime/internal/dispatch/dispatch.go) (`CodexExecutor`, `AntigravityExecutor`, `ManualExecutor`), a dependency-validating DAG runner in [`runtime/internal/scheduler`](runtime/internal/scheduler/scheduler.go) with `max_concurrent_writers: 2`, human gates, and bounded Ralph retry loops, plus `orchestra executors` on the rebuilt Go CLI.
- **Zero Stub Skills (`112` Canonical Skills):** Replaced all 14 remaining `stub: true` `ow-*` skills (`ow-benchmark`, `ow-brainstorm`, `ow-coach`, `ow-component-discovery`, `ow-deploy`, `ow-focus`, `ow-fresh-review`, `ow-motion-engineering`, `ow-onboard`, `ow-resource-scout`, `ow-showcase`, `ow-skill-advisor`, `ow-skill-security-check`, `ow-store-release`) with concrete procedures, consolidated `ow-ship-safe`, and vendored MIT `obsidian-cli`, `obsidian-bases`, and `json-canvas`.
- **Searchable Resource Catalog (`290` Resources):** Updated [`registries/resources.json`](registries/resources.json) (`54` verified dated entries, `236` unverified catalog rows with `UsageNoneRecorded`), expanded [`registries/design-resource-graph.json`](registries/design-resource-graph.json) to `35` capabilities and `49` domains across `40` routes, and generated [`docs/RESOURCES_INDEX.md`](docs/RESOURCES_INDEX.md) so agents find vetted UI kits, 3D/shader tools, voice/SFX/video pipelines, security analyzers, and mobile harnesses without reading raw JSON.
- **Universal Obsidian Second Brain (`workspace-template/`):** Added a Karpathy `llm-wiki` starter layout (`WIKI/index.md`, `concepts/`, `patterns/`, `postmortems/`), clean `ADR`/`PROJECT_BRIEF`/`LESSON`/`SESSION_HANDOFF` templates, and multi-stack `.gitignore` presets (`workspace-template/gitignore-presets.md`) so anyone cloning this repo gets a clean self-reinforcing memory vault.
- **Host Parity Across 7 Hosts:** Added `--host codex` hook enforcement (`guard.mjs`), BOM-free TOML MCP synchronization (`sync-mcp.ps1`), `Claude-3p` / Claude Desktop indexing (`122` skills), and clean verification across `check-versions`, `check-skills`, `check-schemas`, `check-registry`, `check-route-agreement`, `check-41`, `check-mermaid`, `hygiene`, `measure-context`, and `orchestra-doctor`.

Paired multi-model benchmarks (`runtime/internal/benchmark/compare.go`) remain intentionally disabled (`claim: none`) until `6.0` runs real isolated-`HOME` trials across live hosts.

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

## Version Comparison (`4.2` -> `5.5.1`)

| Version | Key Architectural Change | What Was Measured |
| --- | --- | --- |
| **5.5.1** | Worker `TaskID`/`WorkerID`/`Specialization`, strict read-only `judge`, atomic mission state, `dispatch` + `scheduler` + `model-profiles.json` + `orchestra executors`, Codex `--host codex` hooks/TOML MCPs, zero `ow-*` stubs (`112` skills), MIT Obsidian skills + `workspace-template/WIKI/`, `290` resources + `RESOURCES_INDEX.md` | 28 Go packages (`802` tests passed, `6` opt-in live-host skips); `32/32` Node tests; 13/13 repo checks & `orchestra-doctor -Private` clean (`0` warnings/problems) |
| **5.5.0** (`f13f17e`) | Miss confidence `0`, `NOT_RUN` for unexecuted checks, SHA-256 hashed memory ledger + `orchestra memory scrub`, Codex default map, `ow-qa` browser regression route, 30 licenses resolved | Go suite `795` passed in `26` packages; paired eval not run (`claim: none`) |
| **5.0.0** (`24ad53c`) | Site recon, app recon, scrape, UI assembly, waves, and MCP audit routes; `orchestra mcp-serve` added; shrunk bloated conductor docs | Eval fixtures `not_run` |
| **4.7.0** (`62b58d8`) | `PREPARED` vs real build status, strict `orchestra verify` exit codes, shared [`docs/ROUTING.md`](docs/ROUTING.md), hooks warn-before-strict, adapters under `3 KB` | No host comparison study |
| **4.6.0** (`6d05e43`) | EGM 3-pass spec review (`egm-draft`/`review`/`resolve`), hash-safe sync & backup restores, Mermaid CI validation, root plugin manifests | C1 landing rerun recorded (`claim: none`) |
| **4.2.0 – 4.5.0** | Standardized `ow-*` prefix, vendored curated Pocock/Addy/Superpowers skills (`<=4` selective skills), refused multi-conductor packs | `composer-2.5-fast` c1/c6 exploratory runs (`claim: none`) |

---

## Competitor & Harness Comparison

Most teams try to chain separate frameworks (`GSD Core` for phase state + `gstack` for review personas + `Superpowers` for TDD + `taste`/`impeccable` for visual craft), which introduces overlapping session-start instructions and token waste. Orchestra unifies routing, design gates, cross-host capsules, and Obsidian memory under one contract.

> [!NOTE]
> Capabilities below reflect verified inspection of source repositories (see [`docs/evaluations/harnesses.md`](docs/evaluations/harnesses.md) and [`docs/audit/COMPETITOR-MATRIX-5.5.md`](docs/audit/COMPETITOR-MATRIX-5.5.md)) alongside Orchestra `5.5.1`. Where automated live-host head-to-head trials have not run yet, cells stay explicit rather than claiming an unmeasured benchmark win.

| Capability | Orchestra `5.5.1` | Superpowers (`obra`) | Matt Pocock (`skills`) | ECC (`affaan-m`) | GStack (`garrytan`) | GSD Core (`open-gsd`) | Karpathy (`llm-wiki` / `autoresearch`) | Spec Kit / BMAD |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| **Conductor Role** | Single control plane (`skip orchestra` opt-out) | Session-start skill framework & TDD loop | Standalone workflow skill pack | Plugin pack + instincts/hooks overlay | Role slash-command overlay (`CLAUDE.md` edits) | Standalone multi-phase loop (`/gsd-*`) | Research loop & Markdown wiki discipline | Spec/persona workflow scaffolders |
| **Task Classification & Progressive Disclosure** | `40`-job scored table (`docs/ROUTING.md`), `L0–L4` progressive loading, `AGENTS.md` `2047` chars | Skill triggers from frontmatter | Explicit skill selection | Heavy pack surface across hosts | Slash commands per role | Phase loop router | None | Heavy spec templates / multi-persona chatter |
| **Pre-Code Visual & Design Lab Gate** | Hard gate (`DESIGN.md` + Desktop/Mobile Golden Stills before `PREMIUM` UI code; `unslop`/`impeccable`/`taste-design`) | Absent | Absent | Absent | Design review commands | Absent | Absent | Absent |
| **Cross-Host Dispatch & Worktrees** | `Antigravity` + `Codex` + `Claude` + `Cursor` (`dispatch` + `scheduler` + `model-profiles.json`; worktree CLI wire next in `5.6`) | Claude-first subagent patterns (adapter shims) | Plugin manifests | Multi-host folders | Claude Code centered | Node installer across CLI harnesses | Standalone scripts | Prompt packs |
| **Durable Second Brain Memory** | Local human-owned Obsidian Vault + `workspace-template/WIKI/` + vendored `obsidian-cli`/`bases`/`canvas` + SHA-256 ledger | Absent | Absent | Memory/instinct guides | `gbrain` (requires Postgres + pgvector) | Disk `.planning/` (`STATE.md` / `CONTEXT.md`) | Plain Markdown `llm-wiki` pattern | Repo spec files |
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
