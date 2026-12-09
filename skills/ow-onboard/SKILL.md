---
name: ow-onboard
description: Open a product repo onto Orchestra. Stamp marked adapters, sync canonical skills cleanly, add stack .gitignore, and initialize the project passport.
---

# Onboard

Safely wires any new or existing product repository into Orchestra without overwriting personal rules or global configurations.

## Preconditions

- Target repository path is open and git-initialized (or approved to initialize).
- Target host directories (`cursor`, `claude`, `antigravity`, `codex`, `agents`, `jcode`) are verified locally.

## Procedure

1. Detect stack (`Node/Next`, `Go`, `Python`, `Expo/Android`, `Swift/iOS`) and ensure stack-appropriate `.gitignore` entries exist so secrets, build artifacts, and `.orchestra/handoff/` scratch never leak.
2. Run dry-run sync first (`node runtime/tools/ow-sync.mjs`) and inspect unmarked adapter files; stamp Orchestra contracts strictly between `<!-- orchestra:start -->` and `<!-- orchestra:end -->`.
3. Verify host MCP parity (JSON hosts + Codex `config.toml`) via `kit/sync-mcp.ps1` without echoing API keys.
4. Initialize `.orchestra/project.json` from `templates/passport/project.json` defining owner lane, writable `owned_files`, and test command.
5. Run `kit/orchestra-doctor.ps1` (pass `-Private` when vault exists) and confirm zero unresolved conflicts.

## Output

Marked repo adapter, `.orchestra/project.json`, stack `.gitignore`, and doctor parity receipt.

## Verify

`node runtime/tools/ow-sync.mjs` shows `unchanged` and `orchestra doctor` passes on active hosts (`missing=0`).

## Skip

Never run `npx skills add --all`, overwrite unmarked `AGENTS.md`, or copy `skills-local` proprietary files into public git repos.
