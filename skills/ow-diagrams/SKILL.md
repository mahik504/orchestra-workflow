---
name: ow-diagrams
description: Grounded Mermaid architecture diagrams from the real repo. Use for README and docs. Not a second orchestration system. Prefer a small diagram bundle, not one giant chart.
---

# Diagram generator (Orchestra wrapper)

Upstream: https://github.com/jovd83/ow-diagrams  

## When

README, ARCHITECTURE.md, onboarding a clone, explaining a capability graph. Skip for pixel UI and DSA homework.

## How

1. Read **this** repository (or the app repo). Do not invent boxes.
2. Pick one clear abstraction, single reading direction, stable names, and **target density <=9 nodes** per diagram (`diagram-design` / `archify` editorial clarity).
3. Use clean **Mermaid** (`pretty-mermaid`) for markdown docs/README, or **self-contained HTML + inline SVG** (editorial grid, sharp lines, single focal accent, zero drop-shadow clutter) when interactive/publication diagrams are requested.
4. Do not generate 23 diagrams inline in README; README embeds core flow while `docs/diagrams/` holds detailed sheets.

## Preconditions

- The boxes come from a repo you can open.

## Procedure

1. The task's paths and acceptance line win.
2. Read the repo. Draw one abstraction: context, containers, or one request flow.
3. Put Mermaid in markdown. Do not invent a box for a service the repo does not have.

## Output

One diagram, or a short set, with the file it was read from.

## Verify

Every node names a file, a process, or a store that exists.

## Skip

Skip for pixel UI, for homework that is not this repo, and for a second diagram system.
