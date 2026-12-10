---
name: ow-forge
description: Turn a plain request into a short brief before any other skill runs. Use at the start of a job. Do not rewrite the user's words in secret.
---

# Prompt forge

Run this before classify, then `ow-focus`. Then do the work. Ask only when the task is truly ambiguous.

## Brief

| Field | Write |
| --- | --- |
| Intent | Structured task goal + prompt dimensions (`audience`, `platform`, `aesthetic/stack`) |
| Kind | `college`, `personal`, `hiring-cv`, or `none` |
| Route | Matched capability row from `docs/ROUTING.md` / `orchestra compile` |
| Acceptance | Machine-checkable criteria (`AC-01`, `AC-02`...) with exact verify command |
| Refs | Named files, URLs, or curated registry IDs |
| Constraints | Security, design, license, and non-duplication limits |
| Out of scope | What this pass explicitly leaves untouched |

Show the brief in a few lines. For multi-subscription projects, run `orchestra executors --advise --task "<task>" --bar STANDARD|PREMIUM` before allocating models. For multi-phase builds, materialize `.orchestra/plan/task_plan.md`, `findings.md`, and `progress.md` (`planning-with-files` recovery pattern) so progress survives context compaction. Do not wait for approval unless a product/visual requirement is ambiguous (`ow-golden-still` or `Design Lab`).

## New product

When the intent or the acceptance line is unclear and the job is a new product, run `grilling` before the brief is treated as settled. Then `domain-modeling` writes the glossary and any ADR.

For a startup idea, ask one scope question: expand, hold, or reduce. Record the answer in the brief. Do not start a second product in the same pass.

## Load line

Before a write that loads something, name only what this task uses:

```
Load: skill-a, skill-b
MCP: playwright
Libraries: gsap
```

Omit a line that would be empty. Omit the whole note when the task loads nothing new. A skill the human names wins unless it is unsafe. A missing tool stops. Do not install it.


## Preconditions

- The task names the files or the acceptance line.

## Procedure

1. The task's paths and acceptance line win.
2. Write the brief fields that are still missing. Stop when the acceptance line is clear.

## Output

The change, the command that checked it, and what that command printed.

## Verify

Say the work is done only after that command has been run.

## Skip

Skip when the human says skip orchestra. Do not add a second conductor.
