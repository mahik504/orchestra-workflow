---
name: ow-ship-safe
description: Defensive security and CI/CD baseline for the user's own apps. Use when adding auth, APIs, env vars, GitHub Actions, deploy, or when they ask to harden, scan, or ship. Not for attacking third-party systems.
---

# Ship safe

You do not know this area well. Be concrete, boring, and complete. No theater.

**Only the user's apps and repos.** If they point at a live URL they do not own, refuse.

## Before ship (minimum)

- [ ] Secrets only in env / GitHub Actions secrets, never committed
- [ ] Auth on every mutating API; IDs authorized as well as authenticated
- [ ] User input validated at the boundary; parameterized queries; no raw HTML from users
- [ ] CORS, cookies (`HttpOnly`, `Secure`, `SameSite`), and HTTPS assumed in production
- [ ] Rate limit login and other expensive routes
- [ ] Error messages do not leak stack traces to clients
- [ ] Dependency install is lockfile-based
- [ ] CI runs lint, tests, and build on every PR

## Android (Expo) extra

- [ ] Tokens in `expo-secure-store`, not plain AsyncStorage
- [ ] No API keys in the app binary; use your backend
- [ ] Auth session expires; logout actually clears storage
- [ ] Play: release signing / Play App Signing, not a debug keystore in git

Do this on every Play Store build. Strix still only on apps they own, when Docker works.

## CI/CD default (GitHub Actions)

Keep one workflow until the app needs more:

- checkout with `fetch-depth: 0` if a security scan needs diffs
- setup the real runtime (Node/Python) with cache
- `npm ci` / equivalent
- lint + test + build
- fail the job on failure

Do not add matrix pyramids, OIDC, or self-hosted runners unless they asked.

## Security scans

When they want a real scan of **their** code or **their** deployed app:

1. Run static lint + `ow-mcp-audit` + deterministic code checks (`ow-semgrep`, diff-level `CodeRabbit` triage if configured).
2. For deeper coverage-led source/diff reviews, follow the `cloudflare/security-audit` multi-phase workflow (`diff-review` / `unit-review`) inside an OS sandbox (`GOTOOLCHAIN=local`, `npm_config_offline=true`).
3. For live exploitation checks on apps you own with Docker running, run Strix (`penetration-testing-with-strix`, then `fix-security-vulnerabilities-with-strix`, or `ci-security-scanning-with-strix`).
4. Write findings into the vault at `projects/<slug>/security.md`, fix root cause, and re-verify before ship.

If Docker/Strix is not installed yet, say so and give the install steps. Do not fake a pentest.

## API connections

- One client module per external API
- Timeouts and retries with jitter
- Never log tokens
- Webhook routes verify signatures

## Vault notes & deployment

When adding security or CI, log a brief audit note in `projects/<slug>/security.md`. For deployed production apps, `ow-observability` covers error trackers, traces, and image scans alongside OWASP ASVS access-control verification. This skill never scans third-party systems the operator does not own.

## Preconditions

- The task names the files, CI workflow, or acceptance line.

## Procedure

1. Keep secrets, tokens, and signing keys strictly in env / secret stores (never client code or git).
2. Enforce auth and ownership authorization on every mutating route; validate inputs at boundaries.
3. Keep CI minimal (`lint`, `test`, `build` on lockfile installs) and verify diff/static security scans in a sandbox.

## Output

The hardened files or CI workflow, `projects/<slug>/security.md` note if applicable, and the exact check output.

## Verify

Say the work is done only after the lint, build, test, or security scan command has been run and observed clean.

## Skip

Skip when the human says skip orchestra or when modifying purely local docs/design prototypes with no auth, secrets, or deploy surface.
