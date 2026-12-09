---
name: ow-fresh-review
description: Independent review of a completed milestone from a clean context. Hunts blind spots in read-only mode before shipping.
---

# Fresh-context review

Role critic (never a builder). Must run with read-only sandbox boundaries (`RoleJudge` / `codex exec --sandbox read-only` or fresh session without builder bias).

## Preconditions

- Implementation milestone is marked feature-complete by the builder.
- Clean context / isolated subagent or cross-host judge (`codex`, `claude`, `agy --mode plan`) is available.

## Procedure

1. Compile a read-only judge capsule containing ONLY `DESIGN.md`/`SPEC.md`, changed file paths, and verification outputs (no builder persuasions).
2. Inspect code against security trust boundaries, data integrity, error handling, edge cases, and requirement compliance.
3. For UI work, inspect live screenshots across desktop and mobile against approved golden stills.
4. Classify each finding with exact `file:line`, concrete failure mode, and **Verdict** (`Keep`, `Rework`, `Kill`, or `Park`).
5. Route `Rework` defects back to the responsible builder; the judge never edits product code itself.

## Output

Verification ledger + itemized defects with file/line citations and binary Keep/Rework verdict.

## Verify

Zero source edits made by reviewer (`git status` clean from judge side) and every finding grounded in inspected code/artifacts.

## Skip

Skip when building from scratch or when the builder has not yet finished self-checks.
