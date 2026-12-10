# Changelog

## [6.0.0]

The pin in `VERSION` is 6.0.0. Completed the Orchestra 6.0.0 multi-model control plane, domain completeness, session hook parity, and isolated paired evaluation milestone:
- **Subscription-Aware Task Division & Prompt Checklist (`runtime/internal/dispatch/advise.go`):** Added `BuildAllocationAdvisory` and `orchestra executors --advise --task "..." --bar STANDARD|PREMIUM` (`--json` supported), dividing active subscriptions (`Antigravity`, `Codex`, `Claude`, `Manual`) across `Research`, `Creative Direction`, `Architecture`, `Core Implementation`, `Rapid Execution`, `Visual QA`, and read-only `Independent Audit`, plus updating `ow-forge` to emit `PromptChecklist` guidance before heavy builds.
- **Isolated Paired Evaluation Harness (`runtime/internal/benchmark/eval_runner.go` + `orchestra eval`):** Added `RunPairedEval` and `orchestra eval --fixture <id> --trials N --host codex|antigravity [--live|--dry-run]` featuring alternating `A-then-C`/`C-then-A` ordering, clean per-arm `HOME`/`ORCHESTRA_HOME` isolation, git snapshot verification, non-interactive `codex exec -c approval_policy="never"` stdin piping & JSONL error parsing (matching fix applied to `dispatch/codex.go`), Antigravity JSON token extraction, and strict zero-pass refusal in `PromoteSkill` gating. Recorded honest live quota check in `runtime/benchmarks/t3-debug-codex-v6.json` (`claim: none`, usage limit logged cleanly).
- **Domain Skill & Route Parity (`114` skills / `42` routes / `37` capabilities):** Added first-principles tutoring (`skills/ow-teach/SKILL.md` -> `teach-concept`) and humanized storytelling/scripts (`skills/ow-storytelling/SKILL.md` -> `creative-writing`), rebuilt `registries/skills.json`, `docs/ROUTING.md`, `docs/RESOURCES_INDEX.md` (`290` curated resources), and `docs/CONTEXT-BUDGET.md` (`AGENTS.md` `2047` bytes).
- **Hook Parity & Cleanup:** Updated `kit/hooks/guard.mjs` (`sessionNote` routing + Design Lab reminder and Codex `UserPromptSubmit` `hookSpecificOutput` wrapper), cleaned stale duplicate `docs/EVAL-5.5.md` and leftover `runtime/benchmarks/benchmarks/`, and shipped flagship `6.0.0` `README.md` + `docs/SHIP_POSTS.md`.
- **Verification Ledger:** Verified across `30` Go packages (`821` passed, `0` failed, `6` opt-in live-host skips), `33/33` Node tests (`15` hook + `18` sync tests), `13/13` hygiene/schema/registry/Mermaid/context checks, `7/7` host syncs, `orchestra-doctor -Private` (`0` errors, `0` warnings), and live private Obsidian vault `orchestra vault lint` (`0` broken links/secrets/orphans).

## [5.7.0]

The pin in `VERSION` is 5.7.0. Added `runtime/internal/compile.CompileUnified` (`orchestra compile --unified`) unifying `routing.json` route scoring, `design-resource-graph.json` archetype/bar classification, and `model-profiles.json` executor recommendations cleanly into `orchestra dispatch`. Added `runtime/internal/vault` (`orchestra vault status|init|ingest|lint`) managing non-destructive `WIKI/` (`knowledge.base`, `architecture.canvas`, `concepts/`, `patterns/`, `postmortems/`), secret-guarded distilled note ingestion, and broken-wikilink / orphan linting across private Obsidian vaults. Verified across 30 Go packages (`818` tests passing, `6` opt-in live-host skips), `32/32` Node tests, `13/13` checks, and `orchestra-doctor -Private`.

## [5.6.0]

The pin in `VERSION` is 5.6.0. Wired cross-host DAG execution (`orchestra dispatch`, `orchestra resume`, `orchestra run --dag`), adaptive Plan-to-DAG generation (`internal/scheduler/plan.go` with `AC-01..AC-N`), isolated git worktree creation and `OwnedFiles` sync-back (`internal/worktree`), deterministic backpressure verifiers (`CompositeVerifier` supporting `--verify-cmd`, secret artifact rejection, and optional `fallow`), and post-judge `WorkspaceSnapshot` mutation detection. Verified across 29 Go packages (`813` tests passing, `6` opt-in live-host pilots skipped), `32/32` Node tests, `13/13` repo/hygiene/schema/Mermaid checks, and `orchestra-doctor -Private`.

## [5.5.1]

The pin in `VERSION` is 5.5.1. Hardened `runtime/internal/mission` with `TaskID`/`WorkerID`, orthogonal `Specialization`, separate readable/writable file scopes, strict read-only `RoleJudge` boundaries, same-mission worker ownership conflict checks, and atomic file state persistence. Added `registries/model-profiles.json`, `runtime/internal/dispatch` (`CodexExecutor`, `AntigravityExecutor`, `ManualExecutor`), `runtime/internal/scheduler` (DAG dependencies, `max_concurrent_writers: 2`, human gates, bounded retries), and `orchestra executors`. Added Codex hook (`--host codex`) and TOML MCP parity alongside Claude Desktop, Cursor, and Antigravity sync. Vendored MIT `obsidian-cli`, `obsidian-bases`, and `json-canvas`, removed all 14 `ow-*` stubs, expanded `registries/resources.json` to 290 entries (`54` verified, `236` unverified) with generated `docs/RESOURCES_INDEX.md`, added `workspace-template/WIKI/` (Karpathy-style wiki + templates + `.gitignore` presets), and updated CI/test baselines (`28` Go packages passing, `6` opt-in live-host tests skipped; paired benchmark eval disabled).

## [5.5.0]

The pin in `VERSION` is 5.5.0. The 5.0.0 tag stays on `24ad53c`. A miss scores confidence 0. Doctor and verify print NOT_RUN when the check did not run. Memory rows store a sha256, and `orchestra memory scrub` rewrites an older raw task field. Codex is a default host. The Antigravity CLI skill directory is opt-in. Browser regression loads `ow-qa`. Browserize and author stay commands. Thirty unspecified licenses were named from the file or the upstream repository. The Go suite after these edits was 795 passed in 26 packages. Route agreement reported 47 routed and 11 off the graph. The paired eval was not run. The claim stays none.

## [5.0.0]

The pin in `VERSION` is 5.0.0. Site recon, app recon, scrape, UI assembly, browserize, QA, waves, author, and MCP audit are routes. A later correction: browserize and author stay commands. Browser regression is the route that loads `ow-qa`. [`docs/audit/EVAL-5.0.md`](docs/audit/EVAL-5.0.md) records that the fixtures stayed `not_run`. No skill was promoted. `orchestra mcp-serve` is experimental. The claim stays none.

## [4.7.0]

The pin in `VERSION` is 4.7.0. A prepared handoff is not a passing build. A skipped visual check is not a pass. `orchestra verify` exits non-zero on a hard failure without `--strict`. Sync refuses a symlink, normalizes CRLF before hashing, and writes Claude Code MCP servers to `~/.claude.json`. The route table lives in `docs/ROUTING.md`. Adapters stay under 3 KB. Hooks warn before strict mode. There is no skill-count cap. No comparison claim is enabled.

## [4.6.0]

The pin in `VERSION` is 4.6.0. Spec review is `egm-draft`, `egm-review`, and `egm-resolve`. `unslop`, `build-awwwards-quality-sites`, `floorplan`, `anatomy`, `webapp-testing`, and `mcp-builder` keep their upstream names. Sync moves old skill names to a backup, replaces a tree whose hash matches `v4.0.0`, `v4.1.0`, `v4.5.0`, or commit `60cf9e7`, and writes the global adapters when the file is already Orchestra. Plugin manifests live at the repo root. Mermaid fences in the README and `docs/` are parsed in CI. The logo is gone. The landing record in `runtime/benchmarks/c1-premium-landing.json` is the 4.6 rerun: the Orchestra arm had `AGENTS.md`, and the claim stays none. `compare.go` stays disabled.

## [4.5.0] - Final release

The pin in `VERSION` is 4.5.0. Orchestra-owned skills are `ow-*`. Upstream names stayed. Sync hashes trees and leaves a local edit in place. `orchestra compile` prints a JSON manifest. `find-skills` is vendored from vercel-labs/skills at `d3701c11` (MIT). Three c1 landing trials and three c6 bugfix trials ran on `composer-2.5-fast`. The bugfix arms tied. The landing arms both built; a blind judge preferred the Orchestra page twice and called the third a tie, while Lighthouse performance averaged 98 and 97. No comparison claim is enabled.

## [4.2.0] - Five skills, one conductor

*The pin in `VERSION` is 4.2.0. CI on `65d1720` was green before this bump. The premium landing comparison was not run, so `c1-premium-landing` stays disabled.*

- `grilling`, `domain-modeling`, and `to-tickets` are copied from mattpocock/skills at `4ae2317ddb22b046e26455e4f9c9b3aaaf62212d`, with the MIT license. `to-tickets` defaults to local files. GitHub issues only when the task names GitHub.
- `constraint-driven-development` is copied from addyosmani/agent-skills at `301b02b12bff98e4688e6984af6556802322bbde`, with its references, the quality-gate script, and the MIT license. The rest of that pack stays rejected.
- `receiving-code-review` is vendored from Superpowers 6.1.1 with `LICENSE.superpowers`. The Superpowers plugin stays off.
- Canonical skill count is 78. The cap stays 80.
- `templates/contracts/DECISIONS.md` is one line per decision, linking the ADR.
- `kit/git-hooks/commit-msg` strips the Cursor co-author trailer. `orchestra plan` records a missing browser and still prints the manifest. Execute still stops.
- No ECC, oh-my-claudecode, GSD, gstack, BMAD, Spec Kit, or Agency Agents install. No new MCP.

## [4.1.0] - Selection receipt, same conductor

*Same conductor as 4.0.0. The routing note is shorter. Design domains and technology rules sit on the existing routes.*

- The routing note names the skills, MCPs, plugins, and libraries a task loads. Empty lines stay off. A named skill wins unless it is unsafe. A missing tool is reported and left uninstalled.
- Design domains annotate `premium-website`, `3d-portfolio`, `saas-dashboard`, and `operator-hud`. They do not add a capability. Responsive layout is a gate.
- Technology policy refuses a second scroll owner, a second HTTP stack, a second bundler, Redis without a requirement, and a global install. Motion for React is not Framer.
- `templates/contracts/` is the design pack. A bug, a typo, or one control does not generate it.
- Review lenses are planner, builder, visual, architecture, security, performance, and simplify. A typo stays a builder. A visual judge needs a screenshot and cannot repeat the builder.
- Cursor's routing table matches the contract again. It no longer loads `creative-3d-web` beside `r3f-shaders`, or `fullstack-mastery` beside `backend-architecture`.
- No new skill. The canonical count stays 73. The cap stays 80. No new package. No MCP install. Resource rows stay `discovered` until a run records evidence.
- Rollback of behavior is a checkout of the 4.0.0 tree. `ORCHESTRA_CONTRACT` changes the label the doctor prints.

## [4.0.0] - Routed skills, same conductor

*The pin in `VERSION` is 4.0.0. There is no study in this repository that shows Orchestra produces better pages than a raw host. The saved one-line Go pair is still the same 183-byte change, and Orchestra was slower. That pair does not score a website.*

- Eight original skills: focus, presentation, research, typescript, observability, video, marketing, career. The allowlist cap stays 80. Canonical skill count is 73.
- The Deck row stays. Deck or slides also loads `orchestra-presentation`.
- One control loads `none` and still classifies `interaction-components`. The component order is existing project components, shadcn, React Bits, Watermelon when the reference row exists, Magic UI or Aceternity, Motion Primitives, then GSAP only for scroll.
- Watermelon is a REFERENCE row. No Watermelon MCP and no Sentry MCP.
- ECC, GSD, BMAD, gstack, and Claude-Mem are not installed as systems. Methods that belonged in a file we already had were written there.
- No new packages in this method repo.
- A capability names the skill folders it loads. The classifier resolves those IDs and the MCP candidates that route already lists. A route-owned ID is kept even when the keyword filter would drop it. An unhealthy optional tool is skipped. An unhealthy required tool stops for a human. The gateway does not install or call a tool. `capability.json` records the skills, resources, and tools. A registry row is not a connected tool.

## [3.3.6] - Green release checks

*The pin in `VERSION` is 3.3.6. This is not a claim that output beats a raw host.*

- `skills/humanizer` is files in the clone, including its MIT license. It is no longer a gitlink.
- Hygiene skips a tracked directory instead of crashing, and fails when a path is mode `160000`.
- CI runs `gofmt -l`. It does not rewrite files. `*.go` is stored with LF line endings. The T3 benchmark fixture stays CRLF so its recorded hash still matches.
- The doctor reads `ORCHESTRA_VAULT` and skips vault checks when that variable is unset. It fails on UTF-16 skill files and gitlinks.
- `v3.3.5` stays on `7543293`. That commit's CI and Hygiene runs were red.
- The routing table is copied into the host files. `Load:` and `Skip:` are printed before a write. A check fails if a named skill is missing. `docx`, `pptx`, `pdf`, and `xlsx` stay host-provided.
- Graphify, the unused GSAP catalogs, Obsidian Bases, and JSON Canvas sit in `templates/shelf/`. Skill drafts and taste edits live in the vault skill.
- `templates/starters/next-react/` is a current Next app with lint, typecheck, build, and a Lighthouse job that warns. `templates/packs/hackathon.md` is one day and one demo.
- The public page is `README.md`, with the install prompt and the comparison in behavior. Phase reports under `docs/3.3.1/`, `docs/3.3.2/`, `docs/3.3.5/`, `docs/3.3.6/`, and `docs/history/` are not in the tree.

## [3.3.5] - One contract, open skills, kind-based design bar

*The pin in `VERSION` is 3.3.5. This is not a claim that output beats a raw host. 3H has not scored a website.*

- One contract in `AGENTS.md`. Prompt-forge is step 0. Project `kind` sets the design bar.
- Skills are the folders in `skills/`. `skills-local/` stays off git. `superpowers-planning` and `unlazy` are removed from the source set.
- Engineering skills: systematic debugging, test-driven development, git worktrees, verification before completion, writing skills, Ponytail.
- Hosts sync from `kit/sync-ides.ps1`. The doctor checks version, skill presence, and the private-vault heartbeat schedule without printing secrets.
- Graphify on one local code graph scored 7 of 10 file-finding questions. It is not the code map. fallow's Windows download did not produce a runnable binary.
- Rollback tag for the pre-change tree is the local tag `pre-3.3.5`. Public rollback remains `v3.3.1` until this tag is pushed.

## [3.3.2-3g] - Mechanisms through the measurement pilot
*Prerelease. The contract pin stays 3.3.1. This is not the stable 3.3.2 release.*

- Mission, worker capsule, derived budget, failure classes, and recovery around the existing eight-stage engine.
- Layer A Playwright on a running app. Layer B only on those captures. Flagship work gets a few lightweight directions, then one contract.
- Capability selection is the minimum set the stages consume. Brain notes do not become the run source of truth.
- T1 and T3 host pairs. `claim: none`. The clean T3 pair made the same 183-byte `sum.go` change and Orchestra was slower. That fixture does not score a website.
- Phase 3H (product-class comparison) and phase 3I (`VERSION` bump and stable tag) are not done.
- Rollback to the governance release remains `v3.3.1`.

## [3.3.1] - Governance: visual evidence gate, named-reference mode, four routes
*Same OS. One conductor. Not a bigger toolbox. Version is 3.3.1.*

- Design Lab has two locks: `CONTRACT_APPROVED` (locked `DESIGN.md`) then `APPROVED` (golden stills). Product UI stays refused until stills. A `DESIGN.md` is not visual evidence.
- Named visual references take **exactly 3** evidence-backed translations. Open-ended PREMIUM still uses 23 cards. Pasted contracts may skip the survey; named sites may not.
- Four capability routes + four job-loaded skills: `visual-forensics`, `visual-golden-still`, `fresh-context-review`, `final-showcase`. Pack: `templates/packs/premium-portfolio.md`.
- Resource status enum extended (`PROJECT_ONLY`, `CATALOG`, `EXPERIMENTAL`, `PRIVILEGED`, `AUTH_REQUIRED`, `OBSOLETE`). Named candidates reclassified only. No GSD/ECC/MCP bulk install.
- Docs: `protocols/VISUAL_GOVERNANCE.md`, `docs/3.3.1/`. Keep / Rework / Kill / Park.

## [3.3.0] - Richer graph, four hosts, two-stage Design Lab, free-resource honesty
*Evolve 3.2. Same OS. Curated 40 skills. Contract stays open. Version stays 3.3.0.*

- Four-host sync: Cursor, Antigravity, Claude Code, jcode (`~/.jcode/skills`). Allowlist from `registries/host-stack.json`.
- Design Lab: 23 short cards → one full `DESIGN.md`. Named override outranks the graph. Custom paste wins.
- Catalog: GetLayers `PURCHASE_PENDING`. Refero MCP AUTH_REQUIRED / PRO; Refero public pages FREE. 21st OPTIONAL_FREE_MCP (2 installs/day). Magic UI FREE MCP + OSS. Tailkit MCP PAID; public Tailkit RESOURCE.
- 13th capability `interaction-components` (one route across kits, not a skill per library). Tint/adapt on `reverse-engineering`.
- Free research: Godly, Land-book, Lapa, SaaSFrame. OSS 3D: three.js, R3F, drei, postprocessing, scroll-rig. Prompt catalogs as references. devops-skills quarantined (no 88 dump).
- Docs: RESOURCE_INVENTORY A–Q, RESOURCE_HEALTH, DESIGN_RESOURCE_ROUTING, manual-setup 9-field, eight architecture notes plus three committed README SVGs (GitHub Mermaid treats `graph` / `click` as keywords).
- Global skills added (wrappers, not dumps): refero-design, hallmark, unlazy, react-best-practices, gsap-core, supabase, postgres-best-practices, diagram-generator, pretty-mermaid, skill-security-check.
- Job packs in `templates/packs/`. README states architectural facts — no fake A/B, no invented /10 scores.
- Rollback: `v3.2.0` (`9d6900d`) and the 3.1 zip. Uncommitted 3.2 hygiene (YAML stubs, Go module rename) lands here.

## [3.2.0] - Intelligence planes on the same OS
*Evolve 3.1. Do not rebuild. Keep the 30 skills. Contract stays open.*

- Research: Scrapling is the primary public crawler; Firecrawl on-demand; Crawl4AI catalog fallback. Playwright stays on **our** app.
- Design: Designer SOS (S.A.V.E., six-pass, Keep/Kill/Park, Vault/Live/Anatomy); named source tiers; GetLayers on premium/3D/shader only.
- Quality: Unlazy-style verification ledger; Taste → DESIGN.md → Impeccable → Playwright → SOS → one consultant packet.
- Catalog (not global install): `playwright-cli`, `crawl4ai`, `serena`, `jcode`. Optional telemetry fields on rows. Cheap trigger matching in `AGENTS.md`.
- Ingest: graph miss → research → one named capability → wait for **update**. `templates/custom-skill.md`.
- Executors: jcode as a fifth host adapter under `AGENTS.md`. Does not replace Cursor / Antigravity / Claude Code.
- Taste: on-disk Stitch wrapper vs upstream v2 experimental — do not `npx skills add` the pack.
- README rewritten for the evolve story. Overlay + Antigravity adapters identify as 3.2.0.
- Post-tag hygiene (working tree after `v3.2.0` / `9d6900d`): drop duplicate YAML catalogs; rename Go module to `github.com/mahik504/orchestra-workflow/runtime`; genericize personal from-strings.
- Catalog: Soup is CURATED_OPTIONAL for ML fine-tune jobs (not a 31st skill). Anti-Slop AJ + blader/humanizer + Graphify catalogued; none dumped into the 30.
- jcode on this operator PC: OmniRoute default; `auto/best-coding` / `auto/best-reasoning` / `auto/best-fast` / `auto/best-free` aliases. Bare `jcode` is enough after PATH.

## [3.1.0] - Control plane
*One contract. Design Lab is a gate. Evidence-first completion.*

- Overlay, Cursor, Antigravity, and Claude Code share the same 3.1.0 rule.
- Public registry stripped of personal catalog rows. MCP health is explicit.
- `orchestra doctor` warns if Antigravity science or data-agent-kit plugins are Global.

**Routing.** The classifier was a keyword stub returning `task-stub-001`; it now scores every
capability row against the brief and produces a structured re-brief (type, archetype, quality bar,
platform, research depth, verify depth, hard constraints). Every row in
`design-resource-graph.json` gained `trigger_conditions`, `skip_conditions`, `quality_bar`, and
`risk_rank` — a route that can never decline itself is a default in disguise. Declined routes are
reported with the skip condition that fired. Two close routes produce exactly one question; silence
takes the lower `risk_rank` and logs `assumed <capability>, no response`.

**Design Lab is a lock, not a warning.** `verify.DesignLab` blocks writes to anything a browser
renders while the gate is `PENDING`, including on dry runs, which previously slipped past the
synthesize halt. Directions must number 2 or 3 and name a source for typography, colour, and motion.
Rejections persist to `.orchestra/design-lab/rejected-directions.json`, fingerprinted by stack, so a
renamed rejected direction cannot be re-offered. Bypass is allowed but requires a note.
See `protocols/DESIGN_LAB_PROTOCOL.md`.

**No second conductor.** Deleted the unreferenced `internal/kernel` and `internal/planner` packages,
which duplicated the pipeline's approval and execution logic.

**Isolation.** A fresh clone keeps resource memory at `.orchestra/memory/resource-memory.json`.
The public method repo does not ship a live `memory/resource-memory.json`. Set `ORCHESTRA_HOME`
to a private Brain so overlay and outcomes resolve there instead of the clone.

**Phase 7 evidence.** Twelve capability rows. `research-paper` loads `orchestra-docs` and does not arm the Design Lab. Restaurant / school SaaS / 3D portfolio resolve to three different resource graphs. A premium brief that names no libraries still surfaces research, design, and motion. `pixi.js` is reported as unknown technology rather than forced into a route. References acquire `on_demand` via `web_fetch`; GSAP is `project_scoped_install`; global npm stays blocked. Live fixture screenshots at 1440×900, 768×1024, 390×844; click wrote a hold; heading contrast 14.43:1; no horizontal overflow.

**User-added resources.** `orchestra add --intent "..."` inspects a URL, infers kind
(skill / dependency / MCP / plugin / subagent / reference / adapter), and writes a Brain overlay
at `memory/added-resources.json`. It does not edit `registries/resources.json` or the capability
graph. Matching tasks activate the overlay row; non-matching tasks skip it. Recorded outcomes in
`memory/resource-memory.json` update overlay routing: last failure suppresses auto-activation.
That loop is experience → evaluation → memory → routing update → future selection. It is not
reinforcement learning. `orchestra lifecycle` prints the 15-step proof for one URL.

**README.** Rewritten against the code. The previous version cited capability and domain names that
do not exist in the graph, and described research as querying live design indexes when
`ResearchCoordinator` defaults to offline fixtures. CI and Hygiene badges sit on the README.
The eight-stage architecture diagram from `ARCHITECTURE.md` is inlined there.

**Doctor.** Playwright is checked as `npx playwright --version` (split argv). Missing Playwright
is `[OPTIONAL]` — visual jobs use a project install or the agent browser. Global npm stays blocked.

**Engine install.** `kit/install-local-engine.ps1` / `.sh` persist `ORCHESTRA_HOME` as a user env
and `go install` `orchestra` onto `~/go/bin`. Chat still uses the markdown contract without the
binary. `docs/getting-started.md` treats `classify` / `plan` as optional.

**Catalog.** `build-your-own-x` rationale is a public bookmark sentence. It does not name private notes.
`drei` (`@react-three/drei`) is a public catalog row, project-scoped npm, so a clone does not need the author's overlay.
Public catalog slimed to the named design stack plus a small refuse map. `liquid-glass` points at dashersw/liquid-glass-js. `vgpu-shaders` points at Vercel `vgpu`. `scroll-world` is optional on 3D routes. School SaaS no longer loads Awwwards or museums.

**Host stack.** `registries/host-stack.json` names the 30 skills, MCP templates, and marketplace plugins per host.
`kit/bootstrap.ps1` / `.sh` is the clone front door: pick hosts, copy skills and adapters, never overwrite a live MCP config.

## [3.0.0] - The Castle Pass Release
*Orchestra V3: Capability router and Go execution layer.*

- **Core Engine Rewrite**: Replaced V1/V2 monolithic Python scripts with a compiled, isolated Go binary (`orchestra.exe`).
- **4-Stage Capability Pipeline**: Strict `Retrieval -> Analysis -> Execution -> Verification` routing model that evaluates tasks before agent allocation.
- **Lazy Loading Context**: Reduced typical execution prompts from 40,000+ tokens to ~1,500 tokens using JIT capability injection.
- **Cryptography-Backed Handoffs**: Added `internal/handoff` system utilizing SHA256 file checksums and `state.json` versioning to prevent Cursor/Antigravity collision and silent data corruption.
- **Clean Workspace Generation**: Added `orchestra init` to template private local Brains safely isolated from the public repository.
- **Adversarial Playwright/Lighthouse Integration**: Enforced visual QA workflows directly out-of-the-box via programmatic verification steps.
- **Clean-Clone Tested**: Absolute separation between this public workflow repository and any private workspace it is pointed at.

## [2.0.0] - Orchestra Workflow v2
*Capability router release.*

- Protocols: design, typography, reverse engineering, visual QA, security, research, sensory, prompt brief
- Registries with CORE / SPECIALIST / OPTIONAL / EXPERIMENTAL / REJECTED
- Activation card before high-visual UI
- Init + skill-install scripts
- Adapters: Cursor, Antigravity, Claude, Gemini, Codex, OpenCode, Hermes

## [1.0.0] - Orchestra Workflow v1
*Jump table, dual-track import, Cursor + Antigravity packets.*
