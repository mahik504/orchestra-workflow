# Orchestra Vault (`workspace-template`)

This private Obsidian vault is your single persistent engineering & design memory (`Brain`).
Public workflow code lives in `orchestra-workflow`; private project notes, preferences, ADRs, postmortems, and wiki knowledge stay **here** on a private remote.

## Daily Flow

1. Jump `routes.md` — open at most one project file (`projects/<slug>/idea.md`) or `WIKI/index.md`.
2. In your coding repo, let Orchestra (`AGENTS.md`) classify the route (`docs/ROUTING.md`) and consult [`docs/RESOURCES_INDEX.md`](../docs/RESOURCES_INDEX.md) when looking up vetted UI kits, 3D, icons, audio/voice/video, security, or research tools.
3. Protocols copy from Orchestra `protocols/`. Passports copy from `templates/passport/project.json` -> `.orchestra/project.json`.
4. Use official Obsidian skills (`obsidian-markdown`, `obsidian-cli`, `obsidian-bases`, `json-canvas`) + `ow-vault` to keep notes linked, queryable, and clean.
5. After every non-trivial fix, architecture decision, or design gate approval, append one distilled entry using `templates/` (`ADR.md`, `LESSON.md`, `SESSION_HANDOFF.md`) and update `WIKI/index.md`.
6. When scaffolding a new app repo, pick a baseline from `gitignore-presets.md`.

Never store API keys, `.env` secrets, auth cookies, or plaintext MCP tokens in this vault.
