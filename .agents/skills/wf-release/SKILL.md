---
name: wf-release
description: Release develop to production through a temporary release/YYYY-MM-DD branch and a PR into main, merged by the owner or as the Project section of AGENTS.md allows, then sync main back into develop. Use only when the owner asks to go live (「上線」「發布」) or an Autopilot stop asks for a release.
---

# Release

Goal: the owner reviews one release PR with everything that is going live, merges it themselves (or has approved the merge in advance, see step 6), and `develop` stays in sync with `main` afterwards.

## Steps

1. **Check state** — `git fetch --prune`. If a release PR into `main` is already open, update it instead of cutting a new one: do step 2, merge the latest `origin/develop` into its branch, push, refresh the PR description (step 4), and go to step 5.
2. **Sync `main` into `develop`** — if `origin/main` has commits `develop` lacks, merge `origin/main` into a local `develop`, run `wf-verify` in full mode, and push `develop`.
3. **Cut the release branch** — `git switch -c release/YYYY-MM-DD origin/develop` (today's date; add `-2`, `-3` if that name is taken), then `git push -u origin <branch>`.
4. **Open the release PR** — `gh pr create --base main --head <release branch>` (or the REST API, see `wf-ship` step 6), titled `發布：YYYY-MM-DD <主要變更摘要>`. Description (zh-TW):

   ```markdown
   ## 重大決策（已照建議處理）
   <所有這次上線的 PR 中記錄的重大決策>
   ## 上線前需要你執行或核准
   <migration、環境變數、金鑰、付費服務等；沒有就寫「無」>
   ## 包含的變更
   - <PR 連結> <一行說明>
   ## 驗證
   <完整 CI 結果；測試站網址（若有）>
   ## 風險與回滾方式
   ## 合併方式
   請使用「Create a merge commit」合併。合併後刪除的是 release 分支，`develop` 會保留。
   ```

   List the changes from `git log --no-merges --first-parent origin/main..origin/develop` (PRs are squash- or rebase-merged, so each change is one ordinary commit) or the merged PRs into `develop` since the last release.

   Without any PR access, push the release branch, post the title and description in chat and ask the owner to open the PR.
5. **Get CI green** — check that the PR has no conflict (`wf-ship` step 6; a conflicting PR gets no CI), then wait for the full CI on it. On a conflict, repeat step 2 and merge the latest `origin/develop` into the release branch. If it fails, fix it with a normal branch into `develop` (`wf-ship`), then merge the latest `origin/develop` into the release branch, push, and refresh the PR description. Never force-push.
6. **Hand over** — tell the owner in zh-TW that the release PR is ready, with its link and anything under 「上線前需要你執行或核准」. Never merge it yourself, unless the Project section of `AGENTS.md` says the owner's go-live message approves the merge; then, once CI is green and nothing the owner must do first is left, merge it with a merge commit and go on to step 7.
7. **After the merge** (when you next see the PR merged, e.g. on a later task or Autopilot resume):
   - `git fetch --prune`, merge `origin/main` into a local `develop` (fast-forward when possible), and push `develop`.
   - Delete the release branch locally and on the remote if it still exists.
   - Check that the production deploy of the merge commit succeeded, if there is one, and that the public start page or health endpoint responds. Do not sign in or write anything. Only then report the release as done, in zh-TW.
   - If the deploy failed, say so first, list the rollback under 「需要你執行或核准」, fix the cause through `develop`, and prepare a new release PR.

## Rules

- At most one open release PR at a time.
- Never use `develop` as the head of a PR into `main`: merging such a PR can delete `develop` when GitHub's automatic branch deletion is on.
- Never merge into `main` except as step 6 allows. Never force-push.
