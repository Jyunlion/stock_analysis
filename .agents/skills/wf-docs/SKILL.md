---
name: wf-docs
description: Keep project docs (AGENTS.md, README, docs/, plans) accurate, non-duplicated and short. Use before planning (mode A), after every finished item before shipping (mode B), and for a pass over the whole project's docs when the owner asks (mode C), e.g. 「整理目前所有文件」「精簡專案文件」「檢查文件和程式碼有沒有一致」.
---

# Docs

Goal: documentation that is correct, has one source of truth per fact, and is as short as it can be while staying useful. Stale or bloated docs mislead both the owner and AI agents.

## Scope

- `AGENTS.md` (Project section only; never edit between `ai-workflow:core` markers), `CLAUDE.md`, `GEMINI.md`
- `README.md` and other human-facing docs (`docs/**`, `CONTRIBUTING.md`, API docs)
- `docs/plans/*.md`
- `docs/README.md`, the index: one line per doc with its purpose. Add, rename or remove entries whenever docs change.
- Not code, not code comments, not generated files (regenerate them instead of editing them), not `CHANGELOG` history entries.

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
2. Find the related docs: go through `docs/README.md` and the docs it lists, plus `README.md`, the `AGENTS.md` Project section (commands, layout, rules), `docs/product.md` (when a choice recorded in it changed), `docs/design.md` (new screens or components), `docs/architecture.md` (new directories, modules, tables or conventions) and API docs.
3. Assess each related doc: is it now wrong or missing something (update), duplicated or stale (tidy), or longer than it needs to be, such as a description an established term can replace (condense)? If none applies, leave it alone. Leave unrelated docs alone.
4. Make the changes the assessment found (see Rules). Add docs only where a reader would otherwise be stuck; prefer editing existing sections over new files. Keep `docs/README.md` in sync with any doc added, renamed or removed.
5. Update the plan in `docs/plans/`, if any: set 狀態 to 完成, tick finished steps (`wf-ship` adds the PR link), and record deviations from the original plan in one or two lines. Remove exploratory notes that no longer matter; keep decisions and their reasons.
6. Include the doc changes in the same commit as the code they describe. In the briefing, list them, or say in one line that no doc needed changes.

## Mode C: the whole project

Run when the owner asks to tidy, condense or check the project's docs. It covers every doc in Scope, not only those a task touches, and changes docs only: report code problems, never fix them here or change code to make a doc true. If the owner asks only to check, report and change nothing. With many docs, split step 2 by doc among parallel read-only subagents and make the edits yourself.

1. **List and sort.** List every tracked doc (`git ls-files`), including ones missing from `docs/README.md`, and sort each into:
   - **Living:** describes how things are now (README, `AGENTS.md`, `docs/product.md`, `docs/design.md`, `docs/architecture.md`, guides). Must match the code.
   - **Record:** what was decided or done at a point in time (finished plans, decision entries, research and feedback logs, changelogs). See "Never rewrite history".
   - **Generated:** has a generator or says not to edit it. Run its generator. If the generator itself is wrong, report that as a code problem.
2. **Check each living doc against the code**, statement by statement (see "Check the claim, not the name").
3. **Look for what is missing.** List the commands, required env vars, API routes, main features and top-level directories from the code, and check that each one a reader needs is documented somewhere. Fill a gap in an existing doc; start a new one only when you can name who would read it.
4. **Compare the docs with each other:** the same fact kept in two places (a one-line summary that links to the source is fine), two docs that disagree, one term used for two things, relative links and anchors that lead nowhere (check them all with a throwaway script outside the repo), index entries without a file and files without an entry.
5. **Edit** following the Rules. When two docs disagree, the code decides how things work now, but not what was intended: if the code may be the one that is wrong, keep both and list it under 待確認. Do the same when one doc promises something the code does not do: keep the sentence, add 「（待確認：目前程式沒有這樣做）」 after it so that nobody relies on it, and report the code problem. Remove a link or index entry whose doc never existed, and list the missing doc under 待確認 if a reader would need it.
6. **Check your own edits.** Run every command you wrote or changed that is safe to run, rerun the link check, and read the diff for changed meaning (see "Condense without changing meaning").
7. **Ship** through `wf-ship` as one docs-only PR, and report in zh-TW with the list from mode A plus 「補上」 (was missing) and 「移除」, the number of docs checked, the line count before and after, what you could not verify, and a 待確認 section. That report is the briefing, and this pass counts as mode B; do not run either again. Leave a doc that is already good alone, and say so instead of finding something to change.

## Rules

- **Check the claim, not the name.** 「重複的付款通知會被擋下」 is true only if you find the code that rejects the duplicate on the path that really runs; a function with a fitting name proves nothing. Not finding something does not prove it was removed: check Git history (`git log -S'<name>'`) for a rename first.
- **Never rewrite history.** Finished plans, decision entries, research and feedback logs are records of their time and may differ from today's code. Fix only typos and broken links in them. When one no longer applies, keep its text and mark it 「已被 <連結> 取代」 or 「已不適用（YYYY-MM-DD）：<原因>」: one line at the top of a file, or at the end of a list entry. A decision entry needs no mark when a later entry in the same list already states the change.
- **Condense without changing meaning.** After shortening or rewording, compare each changed sentence with the original. Restore it if it lost a condition, number, exception or qualifier (「正式環境中」「最多」), turned 「可以」 into 「必須」 or the reverse, became more certain, or now names a cause or actor the original did not.
- **Write for a named reader.** Open with what they get or can do, not with how it works inside. Order steps as they do them, and troubleshooting by the symptom they see. After writing a new human-facing doc or largely rewriting one, have a subagent that sees only that doc try the reader's task, and fix where it gets stuck.
- **Leave out what goes stale by itself:** code line numbers, file counts, copies of lists a command can print.

- **One source of truth.** Each fact lives in one place; elsewhere, link to it. AI-facing rules belong in `AGENTS.md`; human-facing explanations in `README.md` / `docs/`.
- **Short beats complete.** Delete what a reader can learn faster from the code, the CLI `--help`, or a linked page. Prefer tables and lists over prose. No filler, no marketing tone, no restating headings.
- **Use the established term.** When a passage describes something that has an exact, widely used technical name, rewrite it with that name instead of spelling the idea out: 「重複送出也只會處理一次」 → 「冪等（idempotent）」, 「合併前先確認能啟動、主要功能正常」 → 「smoke test」. Use it only when the meaning matches exactly, keep the project's own conditions, numbers and exceptions, and use one term for one concept across all docs. In human-facing docs, gloss an uncommon term in a few words at its first use. Never invent a term, and leave product UI text and the business rules in `wf-explain` briefings in the readers' own words.
- **`AGENTS.md` only holds what an agent cannot infer** from the repo and needs in most sessions; what only one kind of task needs goes in a skill. Keep it well under 200 lines.
- **Accuracy first.** Never document behavior you did not verify. When unsure whether something is still true, do not delete it: in Involved mode ask; otherwise keep it, and list it under 待確認 in the plan and briefing (no need to stop).
- **Respect the owner's words.** Never delete owner-written rules, decisions or warnings: in Involved mode ask first; otherwise keep them and list the suggestion under 待確認. Condensing wording is fine if the meaning is unchanged.
- **Language policy still applies:** human-facing docs in zh-TW (Taiwan usage), AI-facing docs in English.
- Keep doc diffs separate in intent from code diffs: no drive-by reformatting of files you are not otherwise improving.
