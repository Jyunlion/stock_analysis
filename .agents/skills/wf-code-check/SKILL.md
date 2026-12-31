---
name: wf-code-check
description: Check the code health of the whole project on demand, frontend and backend together, not just a diff - runs the project's own checks and scanners, then looks for authorization holes, injection, leaked secrets in the code and Git history, data-integrity risks, unreliable jobs and external calls, frontend state and request bugs, slow queries, architecture drift, duplicated and dead code, and weak tests. Reports evidence-backed findings in zh-TW, each the size of one PR, without changing code. Use only when the owner asks, e.g. 「檢查程式碼」「程式健檢」「全專案健檢」「檢查資安」「有沒有重複或沒用的程式碼」; 「完整檢查程式碼」 reads every file. For one branch or PR use wf-review; for screens use wf-ui-check.
---

# Code check

Goal: find what is really wrong in the project as it stands, with proof, and turn it into work the owner can pick from. Report only; change code when the owner picks fixes.

## Steps

1. **Scope** — the whole project, or the areas or folders the owner names. Read `AGENTS.md`, `docs/architecture.md` and `docs/product.md`: they say what is intended. List the entry points (routes, server functions the client can call such as RPC methods, GraphQL resolvers and Server Actions, jobs, webhooks, sockets, commands, uploads) and drop the areas in `references/areas.md` the project does not have. The workflow's own files (`.agents/`, `.claude/`, `.gemini/`) are not product code: scan them for secrets only.
2. **Run what can be measured** in a copy outside the repo (`git clone --no-hardlinks <repo> <temp dir>`, plus uncommitted changes if any), so that installs, builds, lockfiles and reproductions never touch the project. Run independent checks at the same time:
   - Tests, lint, typecheck, build and dependency audit, with the commands of `wf-verify` full mode but not its edits and fixes. First read what they really run: the scripts, their pre and post hooks, and the test setup, which may reset, migrate or seed a database. Run them only against a database and services that are local and disposable, such as ones you start for this check with their address set explicitly. A database the owner develops with is not disposable, `localhost` can be a tunnel, and the shell may already carry an address such as `DATABASE_URL`. If you cannot tell, do not run it.
   - Secrets in the code and in Git history, as described in `references/areas.md`. Scan the original folder, read-only: the copy lacks ignored files such as `.env`. If `git rev-parse --is-shallow-repository` prints `true`, the older history is missing and a clean scan proves nothing: scan the history of a full clone from the remote in the temp folder, or report the history as 「未檢查」.
   - Risky calls: search every file the project wrote for the list in `references/areas.md`, including files you will not read in full.
   - Duplicate, dead-code and unused-dependency tools for the language, from `references/areas.md`.
   - Hotspots: files that are both long and often changed (`git log --since=6.months --format= --name-only | sort | uniq -c | sort -rn | head -30`). Read these with the most care. Skip this in a project with little history.

   Install missing tools outside the repo. No scanner may send code to a hosted service.
3. **Read the code** against every area in `references/areas.md` that applies. First list the files the project wrote (`git ls-files`, without generated files, vendored packages, lockfiles and assets). How much to read:
   - **Normal check (default):** in full, every write endpoint, every route that takes an ID, everything about sign-in, permissions, money, personal data and jobs, the forms and screens of the main task, the hotspots, and whatever the tools pointed at. From the rest, a sample of each module.
   - **Full read**, only when the owner asks for it (「全部讀過」「完整檢查程式碼」「全讀」): every file on the list, in full. Compare the files read with the list at the end and read what is missing.

   On anything bigger than a small project, split the files by module, so callers and callees stay together, and give each part to a read-only subagent, all at the same time, with `references/areas.md` and the rules below. Each returns its findings and the files it read. Then follow what crosses modules yourself: permissions from route to query, money, jobs, and the same rule written in two places.
4. **Confirm each candidate.** A tool or search hit is a lead, not a finding. Read the code around it and its callers, then name the input or state that goes wrong and what happens. For a security, data-loss or money finding, reproduce it in the copy with a local test or request when practical, otherwise mark it 「推論，未重現」. Drop what the docs say is intended and what a caller, middleware, policy layer or the database already prevents. A check that fails only because the copy lacks a setting or service is 「未檢查」, not a finding.
5. **Merge** findings with one cause, order them by severity, and split or join them until each fits one PR.
6. **Report** with the template. A clean area is a result: say what was checked.

## Rules

- Change nothing in the repo: no fixes, formatting, lockfile updates or `audit fix`. Delete the copy at the end, because it can hold secrets from the history.
- Never touch production, staging or real data, and never try a found key against its provider.
- Never show a secret, not even part of it: give its kind and `path:line` or `commit:path`.
- What did not run is 「未檢查」 with the reason, never a pass.
- Judge against the project's own documents first, then the baseline rules in `wf-architecture`. Taste is not a finding: leave out anything whose only cost is style.

## Severity

| Level | Meaning |
|---|---|
| 🔴 嚴重 | someone can reach data or actions that are not theirs, data or money can be lost or wrong, a secret is exposed (treat a real-looking one as live until the owner says otherwise), an outsider can take the service down, or the build is broken |
| 🟠 重要 | a feature gives a wrong or missing result, always or under conditions that will happen (retries, slow services, growth, concurrent use, a later price change); or a critical path without tests |
| 🟡 建議 | makes changes slower or riskier: drift, duplication, dead code; or a flaw users hardly notice |

Rate a hole by what it allows today. If nothing reaches it yet, rate it one level lower and say which ordinary change would open it.

## Fixes

Only what the owner picks (「修正 1、3」「全部修正」), each through the normal workflow on its own branch, worst first.

- **Bug or security hole:** a failing test first, then the fix; then search for the same mistake elsewhere.
- **Leaked secret:** the owner must revoke or rotate it first, because deleting it from the code does not take it back. List that under 「需要你執行或核准」. Rewriting Git history is their decision.
- **Refactor:** never in the same PR as a fix. Before touching the code, get its tests green, and add tests that pin its current behavior through its public interface where they are missing. Then one structural change at a time, tests green after each. Responses, error types, side effects and their order, transaction scope and permission checks stay the same. A bug found on the way becomes its own item.
- **Deleting dead code:** first search for uses a tool misses: strings, config, reflection, scheduled jobs, other repos.

## Template (zh-TW)

```markdown
# 程式健檢：<專案>

**結論**：<一句話：整體狀況與最該先處理的事>
**範圍**：<一般檢查／全部讀過>，讀了 <n>／<總數> 個檔案；沒讀到的：<依模組簡述；全部讀過時逐一列出與原因>

| 領域 | 結果 | 檢查方式 |
|---|---|---|
| <權限與資安> | 🔴 1、🟠 2 | <執行了什麼、讀了什麼> |
| <效能> | ✅ 沒發現問題 | |
| <…> | 未檢查 | <原因> |

## 發現
1. 🔴 **<問題>** — `path:line`
   - 會怎樣：<什麼輸入或狀況 → 什麼結果>（<已重現／推論，未重現>）
   - 建議：<最小的修法>；工作量：<小／中／大>

## 做得好、不要改掉的地方
- <看起來多餘、其實有用的設計；沒有就刪掉這一節>

## 需要你執行或核准
- <例如更換外洩的密碼；沒有就刪掉這一節>

## 需要你確認
- <程式碼和文件都看不出答案的事，例如規則以哪一份為準、備份方式；沒有就刪掉這一節>

要修正哪幾項？
```

Give the ten most important findings in full and list the rest in one line each.
