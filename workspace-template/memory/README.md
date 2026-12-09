# Memory Protocol

Lasting distilled knowledge only. Never dump raw chat logs, secrets, or generated dumps into this vault.

Every durable fact names:
- **Source** (commit, command, doc URL, or user decision)
- **Date** (ISO `YYYY-MM-DD`)
- **Project** (`projects/<slug>/...` or `global`)
- **Confidence** (`high` | `medium` | `tentative`)
- **Status** (`active` | `historical` | `superseded`)

Where things go:
- Global taste & defaults -> `Preferences.md`
- Binary yes/no rules -> `memory/decisions.md`
- Active project briefs, ADRs, lessons, handoffs -> `projects/<slug>/` using `templates/`
- Cross-project concepts, reusable patterns, postmortems -> `WIKI/` (`concepts/`, `patterns/`, `postmortems/`) linked from `WIKI/index.md`

Optional Obsidian tools: use `obsidian-cli` to search/update properties, `obsidian-bases` for `.base` project dashboards, and `json-canvas` for spatial architecture boards.
