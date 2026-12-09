---
name: ow-skill-advisor
description: Decide whether a task needs a new skill. Search skills/ and registries first, check SPDX license and safety, and recommend use-existing, install-upstream, or ow-*.
---

# Skill advisor

Gatekeeper before adding or authoring any skill, MCP, or plugin. Works alongside `find-skills` and `ow-skill-security-check`.

## Preconditions

- A gap was spotted where existing `skills/` might not cover the workflow.

## Procedure

1. Search `registries/skills.json` and `registries/resources.json` first for existing overlap (`check-skills`).
2. Search upstream (`npx skills find` or `gh api` — never `npx skills add --all` or `-y`).
3. Verify SPDX license, last commit activity, and run `ow-skill-security-check` on candidates.
4. Choose one exact decision:
   - **`use-existing`**: an active canonical skill already handles it.
   - **`install-upstream`**: MIT/Apache-2.0, zero prompt injection/exfil, fits context budget (<300 char `ow-*` desc), human approves.
   - **`write ow-*`**: gap involves Orchestra routing/gates or upstream has `NOASSERTION` / incompatible license (`CC-BY-SA` / `AGPL`).
   - **`install-anyway`**: human overrides advisory for one named package; log cleanly in `.orchestra/user-installed.json`.

## Output

Decision classification, upstream SPDX license, overlap analysis, and install/author recommendation.

## Verify

No unauthorized `skills add --all`, global package pollution, or license mismatch entered `skills/`.

## Skip

Skip when an active `docs/ROUTING.md` skill already covers the exact task.
