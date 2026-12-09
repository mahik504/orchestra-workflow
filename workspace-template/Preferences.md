# Preferences

Record durable taste, anti-patterns, and engineering conventions here so future tasks follow them automatically without re-explaining.

## Visual & UI Taste
- Palette, typography, and reference constraints per app (never default to generic purple/indigo SaaS slop).
- Motion library preference per project (one engine per surface; GSAP owns scroll).

## Engineering Defaults
- Package manager, runtime, test runner, and git worktree habits.
- Strict security boundary: no plaintext secrets in configs or logs; validate inputs at boundaries.

Never put secrets, API keys, or MCP credentials in this file.
