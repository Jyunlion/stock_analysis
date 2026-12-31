---
name: wf-ship
description: Ship a finished change into develop - commit in zh-TW, open a PR, merge once CI passes, delete the branch. Use at the end of every task (after owner approval in Involved mode) and for each Autopilot batch. Never merges into main.
---

# Ship

Goal: clean, traceable history and a `develop` branch (staging) that always works. CI on the PR runs the full checks; locally you run only the checks related to the change.

In Autopilot, an item agent does only steps 1, 2 and 4 and reports its branch and last commit without pushing; the coordinating session does the rest once per batch, as described in `wf-autopilot`.

**Several owner tasks in parallel:** each subagent does only steps 1, 2 and 4, like an item agent, and updates no doc except its own plan. You then:
- make each task's doc changes on its branch from the subagent's report (`wf-docs` mode B), and open one PR per task (tiny ones share one) so their CI runs overlap;
- merge one at a time. After a merge, a remaining PR that touches the same files or depends on the merged change repeats steps 3–6; the others merge as they are;
- report all tasks together, one section each. In Involved mode, write all plans before starting the subagents and get them approved together, and ask for approval of all briefings together.

## Steps

1. **Pre-flight**
   - `git status` — only intended files; never stage `.env`, credentials, or build output.
   - You should be on your own branch created from `develop` (see Git in `AGENTS.md`). If you are on `main` or `develop`, create one now, named after what it changes.
   - If `wf-docs` (mode B) has not run for this change, run it now so any needed doc changes ship in the same commit. Never ship without it.
   - If no `wf-explain` briefing exists for this change and it is more than a typo-sized fix, run it now. In Involved mode, stop until the owner approves it.
2. **Commit** — one logical change per commit. Message format (subject in zh-TW, type/scope in English):

   ```
   <type>(<scope>): <zh-TW 摘要，祈使句，≤ 72 字元>

   <zh-TW 內文：為什麼要改、做了什麼取捨（可省略）>
   ```

   Types: `feat` `fix` `refactor` `perf` `test` `docs` `build` `ci` `chore` `style` `revert`.
   Append any attribution trailer your tool or the owner requires.
3. **Catch up with `develop`** — `git fetch`; if `origin/develop` moved since you branched (e.g. a parallel item merged first), merge it into your branch and resolve conflicts.
4. **Local checks** — the checks related to the change must have passed on the final state of the branch. Reuse the earlier `wf-verify` result if nothing changed since; run it again only after merging `develop` or editing code. Docs-only changes skip this step. Where no CI covers the PR (no CI workflow yet, or merging without a PR), run `wf-verify` in full mode instead.
5. **Push and open the PR** — `git push -u origin <branch>`, then `gh pr create --base develop`. Use the repo's PR template if one exists; otherwise the headings below (zh-TW). Fill them from the `wf-explain` briefing with `--body-file` instead of writing a second version:

   ```markdown
   ## 重大決策（已照建議處理）
   ## 需要你執行或核准
   ## 摘要
   ## 變更內容
   ## 驗證結果
   <本機相關檢查的結果；完整檢查由 CI 執行>
   ## 風險與注意事項
   ```

   Omit the first two sections when empty. Link the plan in `docs/plans/` and add this PR's link to the plan (for an Autopilot batch, `docs/autopilot.md` holds the link instead, which saves a CI run). If the work is blocked by an item the owner must handle first, open the PR as a draft, leave it unmerged, and stop here.
6. **Merge into `develop` once CI passes** — no approval needed in any mode. First check that the PR has no conflict with `develop`, because GitHub starts no `pull_request` CI on a conflicting PR and the wait would never end: `gh pr view <number> --json mergeable`, or `mergeable` from `gh api repos/{owner}/{repo}/pulls/{number}`. Ask again after a few seconds while it is `UNKNOWN` or `null`; on a conflict, repeat step 3 and push. Then wait with one command (`gh pr checks <number> --watch`), never by repeated polling. Run it in the background if your tool tells you when it ends, and start the next independent task meanwhile; block on it only when nothing else is left to do. If CI fails, fix, push and wait again. If no check has started after a few minutes, check for a conflict again. Docs-only PRs have no CI: merge right away.
   - With `gh`: `gh pr merge --squash --delete-branch`.
   - An Autopilot batch PR is merged with `--rebase` (REST: `merge_method=rebase`) to keep one commit per item. If the repository does not allow rebase merging, squash it and list the items in the commit body. If it conflicts with `develop` after it was pushed, rebase it under a new branch name and open a replacement PR.
   - If `gh pr` commands fail but the GitHub REST API works (e.g. GraphQL is blocked), do every PR step through `gh api`: create `repos/{owner}/{repo}/pulls` (`-f title= -f head= -f base= -F body=@file`), check `repos/{owner}/{repo}/commits/{sha}/check-runs`, merge with `-X PUT repos/{owner}/{repo}/pulls/{number}/merge -f merge_method=squash`.
   - Without any PR access: `git switch develop && git pull`, `git merge --squash <branch>`, commit with the same message, `git push`. For an Autopilot batch use `git merge --ff-only <integration branch>` instead, to keep one commit per item; if it refuses because `develop` moved, rebase the integration branch onto `develop` and run the full checks again first.
7. **Delete the branch** — after confirming the merge landed on `develop`, remove its worktree if it has one (`git worktree remove <path>`; git refuses to delete a branch a worktree still uses), then delete it locally (`git branch -D <branch>`) and on the remote (`git push origin --delete <branch>`) if it still exists, then `git fetch --prune`. Only delete branches you created.
8. **Report** to the owner in zh-TW: the merged PR link, that staging updates automatically (docs-only changes do not deploy), and that saying 「上線」 starts a release.

## Rules

- Never merge into `main`, never open a PR with `develop` as head, never force-push.
- `develop` must keep working. If it breaks, fixing or reverting that comes before anything else.
