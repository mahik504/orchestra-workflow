---
name: ow-wave
description: Run a multi-session job as phases in worktrees. The chat stays the conductor. A failed verify writes a fix note and a reflection line.
---

# Waves

For work that does not fit one session. The conductor does not hand the plan to another framework.

## Preconditions

- The human has accepted the phase list.
- `using-git-worktrees` is how a phase gets its own tree.

## Procedure

1. Write `.orchestra/STATE.md`, `.orchestra/ROADMAP.md`, and `.orchestra/phases/NN-PLAN.md`, or generate the DAG directly via `orchestra dispatch --plan-only --worktrees`.
2. Run each ticket via bounded **Ralph iteration** in an isolated git worktree (`orchestra dispatch --worktrees --verify-cmd ...`; `orchestra resume --approve <id>` across human gates; max `2` concurrent write workers, `orchestra executors` checks live CLI hosts `agy` / `codex`).
3. Run deterministic backpressure verify (`build`, `test`, `tsc`/`fallow`, `playwright`) after each iteration; on failure log `NN-FIX.md`, feed failure output to next attempt up to `retry_budget`, and append one line to `.orchestra/reflections.jsonl`.
4. Integrate approved diffs via the single conductor and trigger `ow-vault` distillation after green verification. Do not open a second plan.

## Output

The phase files, the reflection log, and the merged diff.

## Verify

STATE.md names the phase that just finished and the one that is next.

## Skip

Do not use waves for a one-file fix. Do not install another conductor.
