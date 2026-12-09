---
name: ow-component-discovery
description: Find an existing component before building one. Search the product, then shadcn, Magic UI, React Bits, or cataloged UI kits. Adapt tokens cleanly.
---

# Component discovery

Use this when building or replacing UI primitives, cards, heroes, cursors, or SVG icons.

## Preconditions

- Design tokens (`DESIGN.md`) or an existing app theme are already settled.

## Procedure

1. Inspect the product repo first (`components/`, `ui/`) so duplicate primitives are never created.
2. Check existing active registries for that stack:
   - App UI & forms: `shadcn` (`shadcn mcp`) + `keylineicons` / `thesvg`.
   - Motion/React effects: pick **one** runtime (`Magic UI`, `React Bits`, `planes`, `skecher-ui`, `morphicons`, `animateicons`, or `itshover`).
   - 3D/shaders: `threeui` / `shaders.com` (`ow-3d-engineering` governs frame budget).
   - Reference inspection: `Mobbin` / `Refero` for real UX patterns; `cursor-lab` for fine-pointer cursors.
3. Strip template placeholder fonts, glows, and hardcoded palettes; re-bind imported components strictly to the product's tokens.
4. Record the source registry and MIT/license notice in the component brief.

## Output

Exact component source, destination path, and token mapping without stacking conflicting kits.

## Verify

Built page compiles cleanly (`npm run build`) and passes Playwright layout/contrast checks with zero purple-slop leakage.

## Skip

Never stack Aceternity, Magic UI, React Bits, and custom CSS motion together on the same surface. Skip global installs.
