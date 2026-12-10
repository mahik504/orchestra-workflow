# Workflow — Orchestra 6.0.0

The contract is `AGENTS.md`. This is the operator's walkthrough. The pin is the VERSION file. The eight stages did not change.

**ORCHESTRA = CONTROL PLANE. SKILLS / MCPs / PLUGINS / LIBRARIES = CAPABILITIES. AGENTS = EXECUTORS. BRAIN = MEMORY. REGISTRY = RESOURCE KNOWLEDGE.**

## 0. Mount

```
orchestra init      # create a local workspace next to this repo
orchestra doctor    # environment and host parity check
```

`init` writes a **local** workspace. It never points at someone else's vault.

## 1. Understand and re-brief

Paste the PRD, plan, bug, or idea. Orchestra restates it in one paragraph: archetype, quality bar, platform, hard constraints.

If two archetypes genuinely fit, you get **one** question. In an autonomous run with no answer, Orchestra picks the lower-risk archetype and logs `assumed <archetype>, no response`.

Correct the re-brief now. It is cheaper than correcting a build.

## 2. Classify

```
orchestra classify "<description>"
```

Produces task type, product archetype, quality bar, platform, visual importance, security level, research depth, and the verification set.

A restaurant site, a school management SaaS, and a 3D portfolio must not resolve to the same route.

Cheap matching: capability `trigger_conditions` / `skip_conditions`, then catalog/overlay triggers. Optional telemetry fields on a row do not auto-install it.

## 3. Search the capability graph

```
orchestra plan --task "<description>"
```

Discover broadly, activate selectively. The chosen route loads fully — references, design skills, typography, motion, optional 3D. Other routes stay closed. Bulk vendor skill libraries stay quarantined.

If the graph has no strong match, Orchestra researches with Scrapling/web, proposes **one** named capability, and **waits for update**. Optional `templates/custom-skill.md` after you approve. It does not force a wrong archetype and does not auto-install a pack.

## 4. Design Lab (visual work)

`PREMIUM` and `EXPERIMENTAL` stop here. **A DESIGN.md is not visual evidence.**

- Open-ended: **23 short direction cards**, then **one** full `DESIGN.md`.
- Named visual references or `REFERENCE_BENCHMARK.md`: **exactly 3** translations, then one locked contract, then golden stills.
- Pasted `DESIGN.md` (or a named skill/MCP/pack that *is* the contract): skip the survey. Stills still owed.

Contract approval unlocks notes, `DESIGN.md`, and `.orchestra/design-lab/golden-stills/` only. Product UI waits for desktop + mobile stills the human passes.

Tint: keep structure, swap one token, extend the same system. That is `reverse-engineering`, not a skip to implementation.

**Source tiers** (name them on the card, do not load all):

| Tier | When |
| --- | --- |
| shadcn | Foundation only if the plan names it. Never on an operator HUD. |
| React Bits | Motion primitives when the route needs them |
| GetLayers MCP | `PURCHASE_PENDING` until you buy Full Stack lifetime and say **update**. Then one section or scene, then tint. Never mirror. |
| Aceternity / Cult / 21st | **One** named echo. Always-on MCP stays refused. |

Approve, edit, reject, or combine. Rejected directions are logged with your reason so the next pass does not re-offer them.

`STANDARD` skips the lab unless you ask for it. Say **skip the lab** to bypass it for one task.

## 5. Implement

```
orchestra run --task "<description>"
```

Only the approved direction gets built. Implementation libraries install **project-scoped**. References are fetched on demand. Global installs are blocked.

After the gate: Taste → `DESIGN.md` → implement.

## 6. Verify on the real app

```
orchestra verify
```

Launch the application and exercise it. For UI: screenshots at 2–3 viewports, zero console errors, no horizontal overflow on mobile, contrast as a number. Impeccable on a keepable still. Designer SOS six-pass. Fill the verification ledger. **One** consultant packet if the bar needs it.

For backend: tests and static analysis.

A description of a passing test is not a passing test.

## 7. Review twice

**Correctness** — bugs, missing behavior, security holes.
**Simplify** — duplication, needless abstraction, dead complexity.

These are separate passes with different questions. Running them together produces neither.

## 8. Remember

Durable outcomes go to your private workspace: which resource combinations improved the result, what failed, what you liked and hated. Transcripts and repository facts do not.

Only real executed jobs write resource memory. Synthetic rows are not learning.

## Multi-Subscription Division (`orchestra executors --advise`)

Before executing multi-stage work across active subscriptions (for example Antigravity Pro + ChatGPT/Codex), run:

```bash
orchestra executors --advise --task "<task>" --bar PREMIUM
```

Use the generated `PromptChecklist` to turn loose ideas into an `ow-forge` 5-field brief, split read-only research/architecture/audit lanes onto isolated judges (`--sandbox read-only`), keep `PREMIUM` UI code behind `DESIGN.md` + desktop/mobile golden stills, and never run concurrent writers without disjoint git worktrees (`--worktrees`).

## Domain Coverage Beyond App Code

Orchestra routes first-principles tutoring (`ow-teach`), launch narratives/scripts (`ow-storytelling` + `humanizer`), papers (`ow-research-paper`), presentations (`ow-presentation`), ML experiments (`ow-ml-experiment`), isometric diagrams (`anatomy`), and rendered video (`ow-video`) using the same narrow-load `L0–L4` table.

## Paired Benchmark Verification (`orchestra eval`)

Before claiming any workflow or skill improvement outperforms an unaided host baseline, run an isolated alternating comparison:

```bash
orchestra eval --fixture t3-debug --trials 3 --host codex --live --out runtime/benchmarks/t3-debug.json
```

If an external host is quota-blocked or fails cleanly, the report keeps `"claim": "none"`.

## Ingest on update

A new URL is inspect → overlay or catalog → delta. Presence is not a Cursor install. Say **update** before promoting a custom skill or connecting Serena / GetLayers / Typefully as always-available.

## Overrides

| Say | Effect |
| --- | --- |
| `skip orchestra` | Stand down for the session |
| `skip the lab` | Bypass the Design Lab for one task |
| `ORCHESTRA_CONTRACT=<version>` | Pin a previous contract if a rollout misbehaves |

The graph recommends. You decide. Replacing the stack, framework, or agent mid-flight is expected, not a fight with a lock. jcode is an optional executor, not a second brain.
