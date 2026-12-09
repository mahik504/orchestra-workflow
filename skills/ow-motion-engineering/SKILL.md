---
name: ow-motion-engineering
description: Decide whether something should move, which runtime owns it, and reduced-motion fallbacks. One motion runtime per surface; measure 60fps on running app.
---

# Motion engineering

Works with `gsap-core`, `gsap-scrolltrigger`, and `gsap-timeline` (scroll) or component motion libraries (`motion.dev`, `emil-design-eng`).

## Preconditions

- Visual direction (`DESIGN.md` / golden stills) is approved.
- Surface role and interaction budget are identified.

## Procedure

1. Justify every animation: remove motion that does not communicate state, spatial hierarchy, or tactile feedback.
2. Assign **one** motion runtime per surface (`GSAP` owns scroll pinning/timelines; never stack `Motion.dev` / `React Spring` / `Lenis` conflict loops on the same scroll target).
3. Animate GPU-composited properties only (`transform`, `opacity`, `clip-path`); avoid layout-thrashing triggers (`top`, `left`, `width`, `height`, `padding`).
4. Ensure interruptibility (hover/focus reversals settle smoothly) and fine-pointer-only optional cursors (`cursor-lab` patterns without hiding clickable hit targets).
5. Implement `prefers-reduced-motion: reduce` fallback (immediate end state or `<=200ms` crossfade, zero parallax/pin).

## Output

Clean CSS/JS motion spec and runtime implementation tuned to the approved cadence.

## Verify

Inspect live Chromium/Playwright renders at `1440px` and `390px` (normal + reduced motion); verify zero frame drops or broken scroll locks.

## Skip

Skip motion on data-entry admin forms or static documentation pages unless clarity requires state transitions.
