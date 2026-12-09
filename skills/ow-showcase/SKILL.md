---
name: ow-showcase
description: Record walkthrough and launch assets strictly after human approval, production readiness, and a green verification ledger. Never shapes UI implementation.
---

# Final showcase

Post-ship presentation generator only. Produces walkthrough videos, cropped viewport stills, or release media without altering product behavior or styles.

## Preconditions

- Human confirmed production readiness and visual sign-off on the running app.
- Build, tests, accessibility (`axe`), and verification ledger (`ow-qa`) are 100% green.

## Procedure

1. Select lightweight capture mode (`Playwright` multi-viewport stills, code-rendered demo via `ow-video` / `onetake` / `lemo-opuscar`, or project-scoped `brag` / `reelfolio` reel).
2. Capture clean light/dark, desktop (`1440px`), tablet, and mobile (`390px`) walkthrough sequences from real running URLs.
3. Add voiceover or UI SFX captions strictly when requested (`VoiceStudio` or explicit narration track), verified against real build output.
4. Save ship assets under `dist/showcase/` or the project showcase folder without touching product `src/`.

## Output

Verified screenshots, video MP4/WebM paths, and concise launch asset manifest.

## Verify

All output media files exist on disk, `git diff src/` is empty, and all metrics/captions match real measured behavior.

## Skip

Skip during active development or whenever visual QA / verification ledger has unresolved failures.
