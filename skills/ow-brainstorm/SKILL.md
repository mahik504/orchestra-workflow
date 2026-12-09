---
name: ow-brainstorm
description: Pressure-test one idea before building. Name the user, job, constraint, and strongest reason not to build it. File one note; never spawn four products.
---

# Brainstorm

Use this when the user proposes a new product or feature idea without requesting immediate implementation. Pairs with `grilling` to resolve ambiguities before `ow-forge` locks a build.

## Preconditions

- User presented an unshaped idea or asks whether an idea is worth building.

## Procedure

1. Run targeted `grilling` questions on ambiguous users, monetization, technical bottlenecks, and existing alternatives (`find-skills` / OSS check).
2. Search workspace vault or public repos first so existing code is reused instead of rebuilt from scratch.
3. Distill one structured evaluation table covering **User**, **Job**, **Hard Constraint**, **Why Not Build**, and **Single Next Action** (`build-prototype`, `park`, or `drop`).
4. On approval, file `projects/<slug>/idea.md` in the private Obsidian vault without placing private product data in the public method repo.

## Output

Crisp decision summary + `projects/<slug>/idea.md` (when approved).

## Verify

Idea has explicit acceptance criteria or an explicit kill/park reason; zero production files written prematurely.

## Skip

Skip when the specification is already locked or the user wants a small fix on existing code. Do not launch the Design Lab during brainstorm.
