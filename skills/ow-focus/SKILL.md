---
name: ow-focus
description: Start of a job alongside ow-forge. Restates one clear objective, preserves technical invariants, avoids re-asking answered questions.
---

# Focus

Companion to `ow-forge` before classifying or editing code. Prevents scattered exploration while preserving every security, data, and design requirement.

## Preconditions

- User issued a task prompt starting work or switching phases.

## Procedure

1. State the exact task goal in one sentence plus the immediate first step.
2. Check existing conversation/vault decisions so answered constraints are never re-asked.
3. Isolate scope to one active task capsule or file ownership slice (`runtime/internal/mission`).
4. Keep full engineering rigor (strict TypeScript, Zod validation, security, contrast) — conciseness never means cutting safety.

## Output

A compact 3-line focus anchor (Objective, Active Capsule/Scope, Immediate Next Check).

## Verify

Scope matches user intent with zero unrequested side-quests or dropped constraints.

## Skip

Skip for trivial one-line lookups; never skip `ow-forge` acceptance checks on multi-file changes.
