---
name: ow-resource-scout
description: Look up one to three vetted resources for a task from registries/resources.json. Verify license and maintenance before recommending; never bulk-install.
---

# Resource scout

Discovers existing libraries, skills, UI patterns, media tools, or benchmarks before rebuilding functionality from scratch.

## Preconditions

- Task goal and platform stack are known.

## Procedure

1. Query `registries/resources.json` and `registries/design-resource-graph.json` first by matching trigger tags and archetype.
2. Return `1` to `3` highest-fit rows maximum (e.g., `shadcn`/`thesvg`/`morphicons` for React SVG UI; `threeui`/`vgpu` for 3D; `VoiceStudio`/`lemo-opuscar` for media; `fallow` for TS analysis).
3. For any candidate not in the catalog, verify SPDX license, last pushed date, and maintenance status via `gh` or web search; record admission stage (`discovered -> evaluated -> approved`), never skip straight to global install.
4. For visual inspiration when no URL is given, inspect up to 2 curated galleries (`Wall of Portfolios`, `Details.so`, `Godly`, `SiteInspire`, `Awwwards`, `Mobbin`, `Refero`).

## Output

1-3 matched resources with exact license, `runtime_method` (`project_scoped_install` / `reference_only`), and activation reason.

## Verify

Every cited URL/repo exists, conflicts with no active kit, and uses verified SPDX metadata (`registry` schema valid).

## Skip

Never dump 20 links into context or mix competing UI/motion kits on the same surface.
