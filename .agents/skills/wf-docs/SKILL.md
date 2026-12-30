---
name: wf-docs
description: Keep project docs (AGENTS.md, README, docs/, plans) accurate, non-duplicated and short. Use before planning (mode A), after every finished item before shipping (mode B), and when the owner asks to clean up docs.
---

# Docs

Goal: documentation that is correct, has one source of truth per fact, and is as short as it can be while staying useful. Stale or bloated docs mislead both the owner and AI agents.

## Scope

- `AGENTS.md` (Project section only; never edit between `ai-workflow:core` markers), `CLAUDE.md`, `GEMINI.md`
- `README.md` and other human-facing docs (`docs/**`, `CONTRIBUTING.md`, API docs)
- `docs/plans/*.md`
- `docs/README.md`, the index: one line per doc with its purpose. Add, rename or remove entries whenever docs change.
- Not code, not code comments, not generated files, not `CHANGELOG` history entries.

## Mode A: before planning

Run after exploring, before the `wf-plan` step.

1. Read the docs relevant to the task, plus the `AGENTS.md` Project section.
2. Check the statements the task relies on against the code: commands, paths, versions, env vars, API shapes, architecture descriptions. Run or open things instead of assuming.
3. Fix what is wrong or stale, remove duplication, condense (see Rules). Docs only; do not touch code in this step.
4. Fill any `TODO` placeholders in the `AGENTS.md` Project section that the repo already answers.
5. Report in zh-TW in one short list, and copy it into the plan's 「文件整理」 section:

```markdown
### 文件整理
- 修正：`README.md` 啟動指令 `npm start` → `go run ./cmd/server`（舊指令已不存在）
- 精簡：`docs/setup.md` 與 README 重複的安裝步驟，改為連結
- 待確認：`docs/deploy.md` 描述的部署流程找不到對應設定，是否刪除？
```

If nothing needs changing, say so in one line and move on.

## Mode B: before shipping

Run after `wf-review`, before `wf-ship`, for every finished item, however small. Never skip the assessment; change docs only where it finds a need. In Autopilot, item agents update only their own plan and report the rest; the coordinating session runs this mode once per batch, as its own commit in the batch PR. Subagents working on parallel owner tasks do the same, and the main session runs this mode per task.

1. List what the change affects: new or changed commands, config, env vars, API routes, directories, dependencies, user-visible behavior.
2. Find the related docs: go through `docs/README.md` and the docs it lists, plus `README.md`, the `AGENTS.md` Project section (commands, layout, rules), `docs/product.md` (only when the owner changed the direction), `docs/design.md` (new screens or components), `docs/architecture.md` (new directories, modules, tables or conventions) and API docs.
3. Assess each related doc: is it now wrong or missing something (update), duplicated or stale (tidy), or longer than it needs to be, such as a description an established term can replace (condense)? If none applies, leave it alone. Leave unrelated docs alone.
4. Make the changes the assessment found (see Rules). Add docs only where a reader would otherwise be stuck; prefer editing existing sections over new files. Keep `docs/README.md` in sync with any doc added, renamed or removed.
5. Update the plan in `docs/plans/`, if any: set 狀態 to 完成, tick finished steps (`wf-ship` adds the PR link), and record deviations from the original plan in one or two lines. Remove exploratory notes that no longer matter; keep decisions and their reasons.
6. Include the doc changes in the same commit as the code they describe. In the briefing, list them, or say in one line that no doc needed changes.

## Rules

- **One source of truth.** Each fact lives in one place; elsewhere, link to it. AI-facing rules belong in `AGENTS.md`; human-facing explanations in `README.md` / `docs/`.
- **Short beats complete.** Delete what a reader can learn faster from the code, the CLI `--help`, or a linked page. Prefer tables and lists over prose. No filler, no marketing tone, no restating headings.
- **Use the established term.** When a passage describes something that has an exact, widely used technical name, rewrite it with that name instead of spelling the idea out: 「重複送出也只會處理一次」 → 「冪等（idempotent）」, 「合併前先確認能啟動、主要功能正常」 → 「smoke test」. Use it only when the meaning matches exactly, keep the project's own conditions, numbers and exceptions, and use one term for one concept across all docs. In human-facing docs, gloss an uncommon term in a few words at its first use. Never invent a term, and leave product UI text and the business rules in `wf-explain` briefings in the readers' own words.
- **`AGENTS.md` only holds what an agent cannot infer** from the repo and needs in most sessions; what only one kind of task needs goes in a skill. Keep it well under 200 lines.
- **Accuracy first.** Never document behavior you did not verify. When unsure whether something is still true, do not delete it: in Involved mode ask; otherwise keep it, and list it under 待確認 in the plan and briefing (no need to stop).
- **Respect the owner's words.** Never delete owner-written rules, decisions or warnings: in Involved mode ask first; otherwise keep them and list the suggestion under 待確認. Condensing wording is fine if the meaning is unchanged.
- **Language policy still applies:** human-facing docs in zh-TW (Taiwan usage), AI-facing docs in English.
- Keep doc diffs separate in intent from code diffs: no drive-by reformatting of files you are not otherwise improving.
