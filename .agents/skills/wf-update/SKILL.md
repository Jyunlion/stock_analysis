---
name: wf-update
description: Update this project's shared AI workflow rules and skills to the latest ai-workflow kit, keep the project's own content, and ship the sync into develop. Use only when the owner asks to update or sync the workflow (「更新 AI 工作流程」「同步 ai-workflow」).
---

# Update the workflow kit

Goal: the project runs the latest kit, nothing the project wrote itself is lost, and the owner learns what changed.

The owner's request covers the whole update, including the merge into `develop`, in every mode. Skip Plan, Review and Explain; the report in step 8 replaces them.

## Steps

1. **Get the kit** — make a full clone outside the project (the history is needed in steps 2, 3 and 5):

   ```bash
   KIT="$(mktemp -d)/ai-workflow" && git clone -q https://github.com/Jyunlion/ai-workflow.git "$KIT" && echo "$KIT"
   ```

   Use the printed path as `<kit>` below. `<old>` is the commit in `.agents/.ai-workflow-version`.
2. **See what is new** — `git -C <kit> log --oneline <old>..HEAD -- template scripts/doctor.sh`. If it lists nothing, tell the owner the project is up to date and stop. If `docs/autopilot.md` says 執行中 and items are in progress, start no new ones and close the current batch first.
3. **Branch and look for local edits** — create `chore/sync-ai-workflow` from the latest `origin/develop`; leave other branches alone. Then compare the project with the version it was synced from:

   ```bash
   mkdir <kit>.old && git -C <kit> archive <old> template | tar -x -C <kit>.old
   diff -r <kit>.old/template/.agents/skills .agents/skills
   diff <kit>.old/template/AGENTS.md AGENTS.md
   ```

   "Only in .agents/skills" entries are the project's own skills and stay untouched. In `AGENTS.md`, only differences between the `ai-workflow:core` markers matter. The update overwrites edits to kit skills and the core block, so first move each one worth keeping into "Project rules" or a skill under another name, and list it in the report.
4. **Apply** — `<kit>/scripts/bootstrap.sh .`, adding `--copy` if `.claude/skills/wf-*` are folders instead of symlinks.
5. **Update what bootstrap leaves alone** — it never changes an existing `CLAUDE.md`, Project block or file in `docs/`. Run `git -C <kit> diff <old> HEAD -- template/CLAUDE.md template/AGENTS.md template/docs` and make the same change wherever the project still has the old kit wording. Leave everything the project wrote as it is.
6. **Check** — `.agents/doctor.sh` must report no errors, and `git status` and `git diff` must show only kit files plus the edits from steps 3 and 5.
7. **Ship** — `wf-ship`, with the commit subject `chore: 同步 ai-workflow`.
8. **Report** (zh-TW, short) — what changed in how the AI works, in the owner's terms rather than file names; local edits you moved; anything the owner must do. Then re-read `AGENTS.md` so the rest of this session follows the new rules, and mention that other open sessions keep the old ones until they do the same.

## Special cases

- **First install** (no `ai-workflow:core` block in `AGENTS.md`): skip steps 2, 3's comparison and 5. After step 4, fill in the Project block from the code and the existing `AGENTS.md` without repeating what that file already says, and move shared rules from an existing `CLAUDE.md` into `AGENTS.md`.
- **`doctor.sh` warns that the Project block is missing:** copy it from the kit's `template/AGENTS.md`, place it above the core block, and fill it in the same way.
- **`.agents/.ai-workflow-version` is missing, `unknown` or not in the kit's history:** compare against the current `template/` instead, and treat any difference you cannot explain as a local edit.
