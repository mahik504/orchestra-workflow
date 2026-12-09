---
name: ow-benchmark
description: Compare Orchestra to a raw agent on a fixture. Same model, three trials, Layer A when visual. Record measured numbers only; claims stay disabled without data.
---

# Benchmark

Use this when measuring Orchestra against a baseline arm (`runtime/internal/benchmark`). Comparison claims in `compare.go` stay off until a valid three-trial record exists.

## Preconditions

- A clean fixture exists under `runtime/benchmarks/` with deterministic verification tests.
- Arm A (baseline) uses a clean `HOME` without Orchestra instructions or global skill leakage.
- Both arms specify the exact same model label and budget.

## Procedure

1. Capture baseline hashes on protected files (`acceptance`, tests) using isolated `armCaches`.
2. Execute 3 paired trials rotating arm order (`A->B->C`: raw vs control-plane vs full route).
3. Grade build, tests, oracle behavior, scope boundary, and Playwright/axe/Lighthouse on visual fixtures.
4. Keep failed or timed-out trials in the trial artifact; set unexecuted checks to `not_run`.
5. Run `runtime/internal/benchmark` `PromoteSkill` only when `>=3` trials pass and cost growth `<= 1.10x`.

## Output

Trial JSON files under `runtime/benchmarks/<task>/` plus `claim: none` unless promotion criteria pass.

## Verify

`go test ./internal/benchmark` passes and zero fabricated tokens or baseline contamination appear in artifacts.

## Skip

Skip on normal product tasks. Never enable claim flags without executed three-trial proof.
