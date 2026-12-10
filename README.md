# Orchestra Workflow 6.0.0

Orchestra 6.0.0 is the provider-neutral control plane for **Cursor, Claude Code, Antigravity, Codex, jcode, and the agents host**. One chat conducts. Skills, MCPs, plugins, and libraries act as scoped capabilities. Authenticated host CLIs execute across isolated worktrees. A private Obsidian vault remembers across sessions. Registries catalog what exists. Host configs stay thin adapters.

The pin in [`VERSION`](VERSION) is **6.0.0**. Previous release tags `v5.7.0` (`8294e0b`), `v5.6.0` (`df94148`), `v5.5.1` (`1eb3df6`), `v5.5.0` (`f13f17e`), `v5.0.0` (`24ad53c`), `v4.7.0` (`62b58d8`), and `v4.6.0` (`6d05e43`) remain anchored in git history.

```
ORCHESTRA  = CONTROL PLANE (compile, classify, schedule, gate, verify)
SKILLS / MCPs / PLUGINS / LIBRARIES = SCOPED CAPABILITIES (L0-L4)
AGENTS     = CROSS-HOST EXECUTORS (Antigravity, Codex, Claude, Cursor, Manual)
BRAIN      = PRIVATE OBSIDIAN VAULT + KARPATHY WIKI
REGISTRY   = CURATED RESOURCE & MODEL KNOWLEDGE (290 resources, 114 skills, 42 routes)
```

This repository holds the method and Go runtime. Product code, API credentials, and personal taste stay in your private workspace (`workspace-template/` and `ORCHESTRA_VAULT`).

---

## Why Teams Use Orchestra

Most multi-tool AI coding setups stack prompts, slash commands, MCP plugins, and autonomous loops together until every chat starts with conflicting rules:

- **Context bloat on prompt 1:** Global adapters pull design, mobile, security, and testing instructions into simple bug fixes.
- **Unapproved guesswork on UI:** Agents write hundreds of lines of generic cards and CSS gradients before locking layout, typography, or golden stills.
- **Cross-host friction:** Moving between Antigravity, Codex CLI, and Cursor forces copy-pasting entire chat histories and risks overlapping edits.
- **Amnesia and false done claims:** Lessons evaporate between sessions, and `"FIXED"` gets printed without executing tests or browser checks.

Orchestra keeps **one conductor**: every prompt passes through [`docs/ROUTING.md`](docs/ROUTING.md) (`L0–L4` progressive disclosure), `PREMIUM` frontends stop at a **Design Lab** gate (`DESIGN.md` + desktop/mobile stills) before production UI edits, cross-host workers run with explicit file ownership in isolated git worktrees, and no completion claim stands without an actual command or browser check.

---

## What Changed in `6.0.0` (On Top of `5.5.1`–`5.7.0`)

`6.0.0` completes the adaptive multi-model architecture and operational tooling planned across the `5.x` cycle:

- **Subscription-Aware Allocation (`orchestra executors --advise`):** Inspects your active local subscriptions (`Antigravity`, `Codex`, `Claude`, `Manual`) cleanly via [`runtime/internal/dispatch/advise.go`](runtime/internal/dispatch/advise.go), assigns specialized planner/builder/judge stages (`Research`, `Creative Direction`, `Architecture`, `Core Implementation`, `Rapid Execution`, `Visual QA`, `Independent Audit`) without vendor lock-in, and attaches an `ow-forge` prompt-shaping checklist.
- **Isolated Paired Benchmark CLI (`orchestra eval`):** Added [`runtime/internal/benchmark/eval_runner.go`](runtime/internal/benchmark/eval_runner.go) with alternating `A-then-C`/`C-then-A` ordering, clean per-arm `HOME`/`ORCHESTRA_HOME` isolation, git snapshot verification, non-interactive Codex & Antigravity subprocess flags, and strict zero-pass refusal in `PromoteSkill`.
- **Full Domain & Writing Coverage (`114` canonical skills / `42` routes / `37` capabilities):** Closed non-code gaps with first-principles tutoring (`ow-teach`) and narrative/video scripting (`ow-storytelling` paired with `humanizer`) alongside research papers, anatomy SVG diagrams, 3D WebGL, mobile, security pentesting, and rendered video.
- **Cross-Host Session Hook Parity:** [`kit/hooks/guard.mjs`](kit/hooks/guard.mjs) now emits `UserPromptSubmit` `hookSpecificOutput` payloads for Codex alongside Cursor/Claude session checks, reminding every turn to classify via [`docs/ROUTING.md`](docs/ROUTING.md) and hold Design Lab gates on UI work.
- **Foundation From `5.6.0` & `5.7.0` Included:** Unified selector (`orchestra compile --unified`), Plan-to-DAG cross-host dispatch (`orchestra dispatch` / `resume` / `run --dag`), git worktree writer isolation (`internal/worktree`), post-judge SHA-256 mutation guards, deterministic backpressure verifiers, and automated Obsidian Brain CLI (`orchestra vault status|init|ingest|lint` with `.base` + `.canvas` starters).

---

## System Architecture

### Control Plane & Progressive Disclosure (`L0`–`L4`)

`AGENTS.md` stays compact (`2,047` bytes measured across adapters). `orchestra compile --unified` selects a single scored route row and loads files strictly in budget: **Task & Acceptance (`L0`) → Route Row (`L1`) → Selected `SKILL.md` (`L2`) → `references/` (`L3`) → Tool Output (`L4`)**.

```mermaid
flowchart TB
  human["Human Prompt"]
  forge["ow-forge Brief & Q&A"]
  advisor["Subscription Advisor (executors --advise)"]
  plane["Unified Selector (compile --unified)"]
  caps["Scoped Skills Slice (L0-L4)"]
  reg["Curated Graph (290 Resources, 37 Capabilities)"]
  brain["Private Obsidian Vault & WIKI"]

  human --> forge --> plane
  forge --> advisor
  plane --> caps
  plane --> reg
  brain --> plane
```

### Multi-Model DAG Execution & Design Gate

`Research`, `Creative Direction`, `Architecture`, `Core Implementation`, `Visual QA`, and `Independent Audit` map onto base permission roles (`planner`, `builder`, `judge`). Concurrent writers get disjoint git worktrees (`max_concurrent_writers: 2`). Read-only judges cannot own files, backed by a post-judge workspace SHA-256 mutation check.

```mermaid
flowchart TD
  brief["Approved Brief + Acceptance (AC-01..N)"]
  gate{"Premium UI or Visual App"}
  design["Creative Director: DESIGN.md + Desktop & Mobile Golden Stills"]
  humanGate["Human Approves Visual Contract"]
  arch["Technical Architect (Read-Only Spec & Task DAG)"]
  worktrees["Parallel Builders in Disjoint Git Worktrees"]
  verify["CompositeVerifier (Tests + Secret Guard + Static Audit)"]
  visual["Visual QA vs Stills (Playwright 375px / 768px / 1440px)"]
  judge["Independent Read-Only Auditor (Correctness -> Simplify)"]
  distill["Distill Lesson via orchestra vault ingest"]

  brief --> gate
  gate -->|yes| design --> humanGate --> arch
  gate -->|no| arch
  arch --> worktrees --> verify
  verify --> visual
  visual -->|defect routed to owner| worktrees
  verify --> judge
  judge -->|defect routed to owner| worktrees
  judge -->|clean ledger| distill
```

### Obsidian Brain v2 Learning Loop (`orchestra vault`)

```mermaid
flowchart LR
  run["Real Task Outcome (Pass or Failure)"]
  ingest["orchestra vault ingest (Secret & PII Gate)"]
  wiki["Private WIKI/ (concepts, patterns, postmortems)"]
  views["knowledge.base + architecture.canvas + index.md"]
  lint["orchestra vault lint (Links, Secrets, Orphans)"]
  nextRun["Future Mission Recall (L3 Distilled Facts)"]

  run --> ingest --> wiki --> views --> lint --> nextRun
```

---

## CLI Command Reference

| Command | Purpose |
| --- | --- |
| `orchestra init` | Initialize `.orchestra/`, `WIKI/`, `templates/`, and memory scaffolding cleanly |
| `orchestra doctor` | Check Git, Node, Go, Playwright, registries, quarantine, host parity, and Obsidian Brain (`-Private`) |
| `orchestra classify "<task>"` | Inspect matched capability archetype, quality bar, intensity, and Design Lab requirement |
| `orchestra compile --unified --json` | Merge route table, capability graph, and `model-profiles.json` into one selection receipt |
| `orchestra executors --advise --task "..." --bar PREMIUM` | Recommend model/host stage split across authenticated local subscriptions |
| `orchestra dispatch --task "..." --bar STANDARD\|PREMIUM` | Build and execute a dependency-aware DAG across `antigravity`, `codex`, and `manual` hosts |
| `orchestra resume --mission <id>` | Approve a paused Design Lab or human gate and resume the checkpointed DAG |
| `orchestra verify` | Exercise build/tests, multi-viewport screenshots, secret scan, and static checks |
| `orchestra vault status\|init\|ingest\|lint` | Manage private Obsidian `WIKI/`, ingest secret-checked notes, and lint wikilinks/orphans |
| `orchestra eval --fixture t3-debug --trials 3 --live` | Run isolated alternating Raw vs Orchestra comparison trials under the `PromoteSkill` gate |
| `orchestra memory list\|stats\|scrub` | Inspect hashed execution ledger or scrub raw legacy strings |

---

## Version History & Verification Ledger (`4.2.0` -> `6.0.0`)

| Version | Key Changes | Verification Status |
| --- | --- | --- |
| **6.0.0** | `orchestra executors --advise`, `orchestra eval` paired isolated harness, `ow-teach` & `ow-storytelling` (`114` skills / `42` routes / `37` capabilities), Codex `UserPromptSubmit` hook fix, `dispatch/codex.go` non-interactive `approval_policy` fix | `30` Go packages (`821` passed, `0` failed, `6` opt-in skips), `33/33` Node tests, `13/13` checks & `orchestra-doctor -Private` clean; live Codex trial [`runtime/benchmarks/t3-debug-codex-v6.json`](runtime/benchmarks/t3-debug-codex-v6.json) logged quota block (`claim: none`) |
| **5.7.0** (`8294e0b`) | `CompileUnified` (`compile --unified`), `runtime/internal/vault` (`orchestra vault status\|init\|ingest\|lint`), `.base` & `.canvas` starters | `30` Go packages (`818` passed, `6` opt-in skips), `32/32` Node tests, CI & Hygiene workflows passed |
| **5.6.0** (`df94148`) | `orchestra dispatch`, `resume`, `run --dag`, Plan-to-DAG (`AC-01..N`), isolated `internal/worktree` sync-back, `CompositeVerifier`, post-judge mutation SHA-256 guard | `29` Go packages (`813` passed, `6` opt-in skips), `32/32` Node tests, CI & Hygiene workflows passed |
| **5.5.1** (`1eb3df6`) | `TaskID`/`WorkerID`/`Specialization`, strict read-only `RoleJudge`, `dispatch` & `scheduler`, `model-profiles.json`, Codex `--host codex` hooks/TOML MCPs, `0` stubs (`112` skills), MIT Obsidian skills, `290` curated resources (`RESOURCES_INDEX.md`) | `28` Go packages (`802` passed, `6` opt-in skips), `32/32` Node tests, `13/13` checks & doctor clean |
| **5.5.0** (`f13f17e`) | Miss confidence `0`, `NOT_RUN` explicit status, SHA-256 memory ledger, Codex default map, `ow-qa`, 30 license resolutions | `795` Go tests in `26` packages; paired eval `not_run` (`claim: none`) |
| **5.0.0** (`24ad53c`) | Recon, scrape, UI assembly, waves, author routes, experimental `orchestra mcp-serve` | Fixtures `not_run` (`claim: none`) |
| **4.6.0–4.7.0** | `docs/ROUTING.md` split, adapter `3 KB` cap, EGM 3-pass spec review, hash-safe sync & backup restore | C1 landing rerun (`claim: none`) |

> [!NOTE]
> Live benchmark fairness policy: Orchestra never ships self-graded win claims. `PromoteSkill` requires `trials >= 3`, `success_delta >= 0`, `0 < cost_ratio <= 1.10`, and `orchestra_passes > 0`. When a host hits a quota cap (as in [`t3-debug-codex-v6.json`](runtime/benchmarks/t3-debug-codex-v6.json)), the harness leaves `"claim": "none"` and records the raw error transparently.

---

## Competitor & Harness Comparison

Architectural comparison below comes from reading each upstream repository directly (notes in [`docs/evaluations/harnesses.md`](docs/evaluations/harnesses.md) and [`docs/audit/COMPETITOR-MATRIX-5.5.md`](docs/audit/COMPETITOR-MATRIX-5.5.md)) rather than synthetic scoring:

| Dimension | Orchestra `6.0.0` | Superpowers (`obra`) | Matt Pocock (`skills`) | ECC (`affaan-m`) | GStack (`garrytan`) | GSD Core (`open-gsd`) | Karpathy (`llm-wiki` / `autoresearch`) | Spec Kit / BMAD |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| **Control Plane Scope** | Single provider-neutral Go runtime + markdown contract across 6 hosts (`skip orchestra` opt-out) | Session-start skill loop & TDD discipline | Curated workflow skills | Multi-host pack & instincts overlay | Slash-command personas editing `CLAUDE.md` | Standalone phase loop (`/gsd-*`) | Research loop + plain markdown wiki discipline | Spec & role prompt scaffolders |
| **Token & Context Hygiene** | Unified `compile --unified`, `42`-job scored route table, progressive `L0–L4`, `AGENTS.md` `2,047` bytes | Triggered from frontmatter | Explicit invocation per skill | Large multi-skill install surface | Role prompts loaded per slash call | Multi-file `.planning/` state | Minimal single-script loop | Multi-role spec templates |
| **Multi-Subscription Orchestration** | `orchestra executors --advise` + `dispatch` DAG + `worktree` isolation across Antigravity, Codex, Claude, Manual | Claude-centered subagents | Host-agnostic skill markdown | Host folders without shared DAG scheduler | Claude Code centered | Node harness CLI loops | Standalone Python loop | Agent prompt packs |
| **Pre-Code UI Design Gate** | Mandatory `DESIGN.md` + Desktop/Mobile Golden Stills before `PREMIUM` UI build (`taste-design`, `impeccable`, `unslop`, `anatomy`) | Absent | Absent | Absent | Design review pass after implementation | Absent | Absent | Absent |
| **Durable Second Brain** | Zero-database `orchestra vault init\|ingest\|lint`, Obsidian `.base` + `.canvas`, secret guard + hashed execution ledger | Absent | Absent | Instinct markdown guides | `gbrain` (requires Postgres + pgvector) | `.planning/STATE.md` | Manual `llm-wiki` conventions | Static project specs |
| **Security & Judge Isolation** | Read-only `judge` role with zero `OwnedFiles`, post-judge SHA-256 mutation check, `guard.mjs`, Strix/Semgrep/Cloudflare Audit catalog | Verification gate before completion (vendored) | TDD checks | Security guides | Destructive guard + browser QA | Phase verification checks | Metric assertion inside experiment loop | Separate reviewer personas |
| **Anti-Slop Benchmark Discipline** | `NOT_RUN` defaults, clean-`HOME` `orchestra eval`, `PromoteSkill` hard gate (`claim: none` until live multi-trial gate passes) | Engineering discipline | Engineering discipline | Self-reported documentation | Self-reported documentation | Self-reported benchmark framing | Strict experiment metric logging | N/A |

### Ecosystem Attribution (Star Snapshot 2026-11-13)

| Repository | Stars | License | How Orchestra Builds With It |
| --- | ---: | --- | --- |
| [mattpocock/skills](https://github.com/mattpocock/skills) | 322,894 | MIT | Vendored focused skills (`grilling`, `domain-modeling`, `to-tickets`); bulk installer excluded |
| [obra/superpowers](https://github.com/obra/superpowers) | 316,701 | MIT | Vendored TDD, debugging, review, and verification discipline; competing plugin stays off |
| [affaan-m/ECC](https://github.com/affaan-m/ECC) | 301,909 | MIT | Reference patterns studied; pack stays outside default routing to prevent context bloat |
| [github/spec-kit](https://github.com/github/spec-kit) | 149,521 | MIT | Strict acceptance format folded into `ow-forge`; separate CLI skipped |
| [garrytan/gstack](https://github.com/garrytan/gstack) | 141,364 | MIT | Role isolation & QA rigor studied without rewriting global host files |
| [karpathy/autoresearch](https://github.com/karpathy/autoresearch) | 99,937 | see-upstream | Budgeted experiment loop adapted into `ow-ml-experiment`; `llm-wiki` adapted into `orchestra vault` |
| [bmad-code-org/BMAD-METHOD](https://github.com/bmad-code-org/BMAD-METHOD) | 55,304 | see-upstream | Two clean read-only reviewer role files adapted (`correctness` + `simplifier`) |
| [EveryInc/compound-engineering-plugin](https://github.com/EveryInc/compound-engineering-plugin) | 26,050 | MIT | Compounding lesson distillation unified cleanly into `ow-vault` + `WIKI/` |
| [open-gsd/gsd-core](https://github.com/open-gsd/gsd-core) | 11,486 | MIT | Crash-safe phase state adapted into `internal/scheduler` DAG checkpoints |

---

## Install & Universal Setup

Clone once and sync selectively (`ow-sync.mjs` hashes source/destination trees and backs up overwritten copies cleanly while preserving any personal skills). Never run `npx skills add --all`.

### Option A — Universal Paste-Once Setup Prompt

Paste this into **Antigravity, Cursor, Codex, Claude Code, OpenCode, or Kimi** to configure Orchestra `6.0.0`, your local CLI binary, MCPs, and private Obsidian vault:

```text
You are configuring Orchestra 6.0.0. AGENTS.md in the orchestra-workflow repo is the single control plane.
1. If not already cloned, clone https://github.com/mahik504/orchestra-workflow.git (never run `npx skills add --all` or install competing session-start plugins).
2. Inspect active hosts (Antigravity, Cursor, Codex, Claude Code, OpenCode, Kimi) and show the dry-run sync plan first using `kit/bootstrap.ps1` (Windows) or `./kit/bootstrap.sh` (macOS/Linux), plus `node runtime/tools/ow-sync.mjs`.
3. After approval, apply sync (`node runtime/tools/ow-sync.mjs --apply` + `kit/sync-mcp.ps1` where applicable), install the Go CLI (`kit/install-local-engine.ps1` or `.sh`), and run `orchestra doctor` + `orchestra executors`.
4. Provision a private Obsidian vault from `workspace-template/` via `orchestra vault init --vault <path>` pointed at by `ORCHESTRA_VAULT`, and keep private project/personal notes out of public git commits.
5. Enforce this loop every session: classify one narrow slice via `docs/ROUTING.md` (`orchestra compile --unified`), check `orchestra executors --advise` before splitting across subscriptions, lock `DESIGN.md` + desktop/mobile golden stills before UI edits on `PREMIUM` tasks, verify on real runs, and distill lasting facts cleanly via `orchestra vault ingest`. Say `skip orchestra` to stand down.
```

### Option B — Manual CLI Setup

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
orchestra executors --advise --task "Inspect setup" --bar STANDARD
```

#### macOS / Linux

```bash
git clone https://github.com/mahik504/orchestra-workflow.git
cd orchestra-workflow
chmod +x kit/bootstrap.sh kit/sync-ides.sh kit/install-local-engine.sh
./kit/bootstrap.sh --hosts cursor,claude,antigravity,codex
./kit/sync-ides.sh
./kit/sync-ides.sh --apply
./kit/install-local-engine.sh
orchestra doctor
orchestra executors --advise --task "Inspect setup" --bar STANDARD
```

Backups go under `%LOCALAPPDATA%\orchestra\backups` (Windows) or `~/.local/state/orchestra/backups` (Unix) unless `OW_BACKUP_ROOT` is set.

### Option C — Native Host Plugin Install

Use plugin manifests **only** on machines not already running `ow-sync` (running both duplicates every skill directory):

- **Claude Code:** `claude plugin marketplace add mahik504/orchestra-workflow` then `claude plugin install orchestra@orchestra`
- **Cursor:** Install `mahik504/orchestra-workflow` from the plugin panel ([`.cursor-plugin/marketplace.json`](.cursor-plugin/marketplace.json))
- **Codex / Antigravity:** [`.codex-plugin/plugin.json`](.codex-plugin/plugin.json), [`.plugin/plugin.json`](.plugin/plugin.json), and [`.agents/plugins/marketplace.json`](.agents/plugins/marketplace.json)

---

## Documentation Map

| Guide | What It Covers |
| --- | --- |
| [`docs/ROUTING.md`](docs/ROUTING.md) | 42-job scored routing table & explicit unloaded exclusions |
| [`docs/RESOURCES_INDEX.md`](docs/RESOURCES_INDEX.md) | Directory of `290` curated UI kits, 3D/shader packages, voice/SFX/video APIs, and rejected packs |
| [`docs/skills.md`](docs/skills.md) | Full catalog of `114` canonical skills (`ow-*` + curated MIT/Apache skills) |
| [`ARCHITECTURE.md`](ARCHITECTURE.md) | Eight-stage control plane, worker capsules, worktrees, advisory & paired eval architecture |
| [`WORKFLOW.md`](WORKFLOW.md) | Day-to-day operator guide (`init` -> `Design Lab` -> `verify` -> `vault ingest`) |
| [`docs/SHIP_POSTS.md`](docs/SHIP_POSTS.md) | Launch announcement threads & release summary templates grounded in verified numbers |
| [`workspace-template/`](workspace-template/START.md) | Portable Obsidian vault starter (`WIKI/`, `knowledge.base`, `architecture.canvas`, templates) |
| [`docs/getting-started.md`](docs/getting-started.md) & [`docs/hosts.md`](docs/hosts.md) | Per-host sync mechanics, hooks, MCP wiring, and rollback pins |

---

## Uninstall

1. Delete only the skill directories recorded in `.ow-manifest.json` inside each host skills directory (personal custom skills stay untouched).
2. Remove the block bounded by `<!-- orchestra:start -->` and `<!-- orchestra:end -->` in `AGENTS.md`, `CLAUDE.md`, `GEMINI.md`, or `.cursorrules`.

## License & Credits

Created and maintained by **Mahaveer Singh Gehlot** under the **MIT License** ([`LICENSE`](LICENSE)). Upstream vendored skill licenses, pinned commits, and notices live in [`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md) and [`docs/evaluations/upstream.md`](docs/evaluations/upstream.md).
