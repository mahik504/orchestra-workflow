---
name: ow-vault
description: Maintain the private Orchestra workspace and its memory. Jump one note. Lasting files only. Record real outcomes, never synthetic ones. No secrets.
---

# Orchestra vault

**BRAIN = MEMORY.** The workspace is where Orchestra remembers; it is not a second control plane. Claude-Mem is not a second brain.

Root: the private vault on the operator's machine. It is not a path in this method repo. The vault MCP can read it. Do not paste that path into a public file.

## Read

Do not open the whole workspace. `routes.md` → one file → the app repo. User preferences and stack stay in that vault. Catalog files only when asked to catalog.

## Layout

| Path | What |
| --- | --- |
| `projects/<slug>/` | One product. Starts with `idea.md`. Add design, spec, progress, review, ship-post only when they exist. |
| `templates/` | Copy, then fill |
| `memory/decisions.md` | Dated architecture and product decisions |
| `memory/resource-memory.json` | Real resource outcomes only |
| `Preferences.md` | Taste, stack, how the human thinks |
| `kit/` | Host adapters and sync scripts |

## What memory is for

Three layers:

- **Global** — taste and stack in `Preferences.md`; dated yes/no in `memory/decisions.md`.
- **Project** — one product's context in `projects/<slug>/idea.md`.
- **Session** — distilled at the end. Discarded, not filed.

Record after a real job: which resource combination improved the result, what failed, what the human liked or hated, and why a route was chosen.

A durable decision uses `templates/memory/decision.md`: date, project, provenance, confidence, and whether it is global taste or one product. Technology choices, visual preferences, failed approaches, and performance lessons go there only after they happened. Skill effectiveness and tool reliability belong in `memory/resource-memory.json` when a real run wrote them. A catalog name is not a result. Do not copy a private vault path or a private note into the public method repo.

**Never** write synthetic evaluations. Generated or duplicated rows in `resource-memory.json` are not learning — they are noise that will mislead future routing. Only an executed job writes a row.

Do not file chat transcripts. Do not restate facts the repository already shows.

## Write hygiene

1. Will this matter in a month? If not, say it in chat and do not file it.
2. Prefer editing the existing note over creating a new one.
3. One idea per note, self-contained, headed so a later reader can split it.
4. A map points; it does not duplicate.
5. Delete junk the same turn you notice it.
6. Secrets never here. Never commit MCP configs, `.env`, or tokens.

## Learning

After a like, a hate, a finished task, or a genuinely useful find, update `Preferences.md` in the **same turn**. Prefer editing an existing bullet over creating a second preference file.

### Karpathy `llm-wiki` Compounding Loop (`Ingest -> Synthesize -> Lint`)

1. **Bootstrap:** Run `orchestra vault init` (idempotent; preserves personal notes while provisioning `WIKI/`, `knowledge.base`, `architecture.canvas`, and templates).
2. **Ingest:** After a milestone or root-cause bug fix, extract up to `8` verified facts (`AdmitDurable` cap) and record via `orchestra vault ingest --category pattern|concept|postmortem --title "..." --fact "..." --source "..."`.
3. **Synthesize & Link:** Keep notes structured with `obsidian-markdown`, `obsidian-bases` (`knowledge.base`), `json-canvas` (`architecture.canvas`), or `obsidian-cli`.
4. **Lint:** Run `orchestra vault lint` regularly to catch broken `[[wikilinks]]`, accidental secret strings, or unindexed wiki pages. Never copy private vault data into public repos.

A new skill is a proposal, not an install. After the same lesson appears three times, and the human says yes, write `skills/_proposed/<name>/SKILL.md` from `templates/custom-skill.md`. Stop there. Do not copy it into `skills/` and do not sync it. One job. A narrow description. A way to verify.

If the human rewrites a draft and asks to keep the change, append one line to `Preferences.md` naming the concrete edit. Do not rewrite old taste. Do not train a model.

## Git

The workspace may have a **private** remote. This public template is a different repo. Do not flip a populated workspace public — its history contains personal files.


## Preconditions

- The task names the files or the acceptance line.

## Procedure

1. The task's paths and acceptance line win.
2. Open one note. Append a lesson only after the human says yes.

## Output

The change, the command that checked it, and what that command printed.

## Verify

Say the work is done only after that command has been run.

## Skip

Skip when the human says skip orchestra. Do not add a second conductor.
