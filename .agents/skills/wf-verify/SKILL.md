---
name: wf-verify
description: Prove a change works by running the checks related to it (tests for the changed files and packages, lint, typecheck, build), fixing failures, and reporting honestly; CI on the PR runs the full suite. Use after implementing any change, and in full mode only where no CI covers the change.
---

# Verify

Goal: evidence, not claims. Nothing is "done" until the checks have actually run.

## Steps

1. **Find the commands** — Use the Commands table in `AGENTS.md`. If it still has `TODO`s, infer from `package.json` scripts, `Makefile`, `pyproject.toml`, `go.mod`, `Cargo.toml` or CI config (`.github/workflows/`), then fill the table in.
2. **Run the checks related to the change** — tests for the changed files and packages, lint and typecheck on the changed code, and the build if the change can break it. Run checks that do not depend on each other at the same time, and do not repeat one whose code has not changed since it passed. Use non-interactive flags (e.g. `CI=1`, `--run`, `--no-watch`). The full suite and the dependency audit run in CI on the PR.
   **Full mode** — every check on the whole project plus a dependency audit (`govulncheck ./...`, `cargo audit`, `npm audit --audit-level=high`, `uv run --with pip-audit pip-audit`, or the language's equivalent; install the tool if missing). Use it only where no CI covers the change (no CI workflow yet, merging without a PR) or when the owner or another skill asks; then nothing may be skipped without saying why.
3. **Fix failures caused by your change.** Do not weaken, skip or delete tests to make them pass; when the requirement itself changes the expected behavior, update the test and list it with the reason in the report. If a failure is pre-existing and unrelated, confirm that (e.g. it also fails on the base branch) and report it instead of fixing it silently.
4. **Exercise the change** where practical: run the CLI, hit the endpoint, or render the page — not just unit tests. For UI changes, walk the touched flows from `docs/design.md` in the running app (with screenshots if your environment allows) and check:
   - each screen's states, keyboard use and phone-width layout;
   - the focal point and the primary action stand out first, signifiers are clear, and the screen makes sense without its helper text;
   - anything revealed on hover is also reachable by keyboard and on a touch viewport.
5. **Report** in zh-TW:

```markdown
### 驗證結果
| 檢查 | 指令 | 結果 |
|------|------|------|
| 測試 | `npm test` | ✅ 42 通過 |
| Lint | `npm run lint` | ✅ |
| 型別檢查 | `npm run typecheck` | ❌ 1 個既有錯誤（與本次變更無關：`src/x.ts:10`） |
| 建置 | `npm run build` | ⏭️ 未執行：原因 |
| 完整測試、套件稽核 | CI | ⏭️ 交給 PR 上的 CI |
```

## Rules

- Never write "should work" or "tests pass" without having run them in this session.
- Quote the relevant failing output when something fails.
- A performance claim needs a target, and the one or two things that must not get worse (e.g. correctness, memory, bundle size), both set before the change, then several runs of the old and the new version, alternating on the same machine and data. If the gain misses the target, is no larger than the spread between runs, or one of those got worse, revert the change and report that.
