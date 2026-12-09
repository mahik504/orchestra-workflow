---
name: ow-deploy
description: Ship an already-built app cleanly. Pick the host from project notes, run preview verification first, then production. Secrets stay in host env.
---

# Deploy

Pair with `ow-ship-safe` before exposing any build publicly. Never add unapproved hosting platforms or leak secrets into git.

## Preconditions

- Build, typecheck, tests, and Playwright/`ow-qa` checks pass locally on clean code.
- Target host (Vercel, Cloudflare Workers/Pages, Expo EAS, or VPS) is confirmed in the project brief or `.orchestra/project.json`.

## Procedure

1. Read the project's exact build command, output folder, and required environment variables from repo config.
2. Run pre-deploy safety scan (`ow-ship-safe` + secret check on tracked diffs).
3. Trigger a **preview** deployment first using the verified host CLI or GitHub Action without mutating secrets in git.
4. Smoke-test the preview URL (`HTTP 200`, console errors `0`, critical routes/auth checks).
5. Promote to production only after preview verification passes and the human confirms release.
6. Log the real deployed URL and timestamp in the project release note or Obsidian Vault.

## Output

Preview/production URLs, exit status of pre-flight build/security checks, and confirmation that secrets stay host-side.

## Verify

Live URL inspected (`NOT_RUN` if network/CLI blocked); zero invented live URLs.

## Skip

Skip deploying broken builds, skipping preview verification, or writing tokens into `.env`/git.
