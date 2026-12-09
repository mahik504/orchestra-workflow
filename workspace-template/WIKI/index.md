# Second-Brain Wiki Index

A lightweight Karpathy-style markdown wiki maintained alongside every build: the human sets intent and reviews insights; Orchestra agents distill verified concepts, reusable patterns, and root-cause postmortems here instead of re-learning mistakes.

## Directories
- `concepts/` — Domain concepts, architecture trade-offs, design language notes, API behaviors
- `patterns/` — Proven implementation patterns, Stack + UI recipes, verification checklists
- `postmortems/` — Root-cause fixes, subtle environment gotchas, security findings resolved

## Active Index

| Note | Category | Project | Last Verified | Summary |
| --- | --- | --- | --- | --- |
| [[concepts/]] | Concepts | global | — | Add concept notes as `[[concepts/slug]]` |
| [[patterns/]] | Patterns | global | — | Add reusable recipes as `[[patterns/slug]]` |
| [[postmortems/]] | Postmortems | global | — | Add bug/outage root causes as `[[postmortems/slug]]` |

## Curation Rules
1. Add a wiki entry only when a fact or fix was directly observed in code, tests, docs, or live preview.
2. Link related project notes (`[[projects/<slug>/idea]]`) and ADRs instead of copy-pasting long prose.
3. Mark outdated approaches `status: superseded` rather than deleting history silently.
