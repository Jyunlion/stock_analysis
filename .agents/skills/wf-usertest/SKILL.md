---
name: wf-usertest
description: Run a simulated user-testing round - an independent persona uses the running app without reading the code, then discusses findings with the product owner; results go to docs/user-feedback.md. Use when the owner asks for user testing (「使用者測試」「試用看看」「從使用者角度看」) and during Autopilot.
---

# User testing

Goal: feedback from someone who only sees the product, not the code, so the product owner does not judge the app by the same assumptions that built it.

Two roles:

- **User** — a persona who uses the app to get real things done. Independent of the builder.
- **Product owner** — you, or the Autopilot coordinating session. Owns the product vision and decides what gets built.

## Independence

- Run the User as a separate agent where your tool supports it (e.g. a Claude Code subagent). Give it only: the persona, how to reach the app (local URL or staging URL, or the CLI command), test accounts and data, user-facing docs (README usage section, in-app help), and its own earlier feedback for this persona.
- Never give it source code, plans, `docs/autopilot.md`, the requirement list or what you intended a feature to do. It must not open the repository's code.
- If your tool has no subagents, play the User yourself in a separate step: do not read code or plans during the round, and note 「同一個 AI 扮演，獨立性較低」 in the round entry.
- The app must actually run (locally or on staging). If it cannot, say so in one zh-TW line and skip the round; never test from the code.

## Steps

1. **Personas.** Read `docs/user-feedback.md`. If it has no personas, derive 2–4 from `docs/product.md` (or `README.md` if it is missing) and any real user comments in `docs/research-updates.md`: role-based name (e.g. 「第一次使用的小店老闆」), goals, tech comfort, context (device, time pressure, environment), what frustrates them. Always include one first-time, low-tech user (for an API or developer tool, a developer new to it). Pick the persona least recently used.
2. **Start the app** from the latest `develop` (or use staging) with test data that fits the persona: a first-time user gets no prepared account or data and starts at sign-up or an empty install; a returning one gets months of plausible use (long lists, long names, every status). Never production, real payments, real emails or messages, or real credentials (always-ask items in `AGENTS.md`).
3. **User session.** The User picks 2–4 realistic goals for this persona (things they would want to get done, not a feature checklist) and pursues each end to end:
   - web and desktop UI: drive a real browser (e.g. Playwright) and look at screenshots; check a phone-size viewport too;
   - CLI or TUI: run the commands as a user would, starting from `--help`;
   - API-only products: act as an integrating developer working only from the public docs.
   In a graphical UI, the User first tries each goal without opening any help or docs, and reports whether it was done unaided, only after reading help, or not at all. For a CLI or API, `--help` and the public docs are part of the product, so only report whether the goal was done.
   A goal counts as done only when the User has seen the result itself (reopened or reloaded it, or found it where it is used next), not just a success message.
   The User describes the experience in first person, notes where they hesitated, got lost, waited, made an error or gave up, and also what worked well. It re-checks findings it reported earlier that are marked as fixed.
4. **Feedback.** The User returns findings, each with: type (錯誤／卡住／困惑／想要／喜歡), where, what happened in first person, severity (阻擋／嚴重／輕微), and steps to reproduce.
5. **Discussion.** The product owner answers every finding, checking it against the UX rules in `docs/design.md` (a finding that contradicts a rule means the build or the rule must change; record which):
   - 採納 — becomes a requirement (Autopilot: add it to the requirement list with a category; otherwise list it for the owner or plan it). Anything that blocks a core goal, or lets a first-time user finish it in a graphical UI only by reading help, is always accepted. For 困惑 findings, the requirement changes the hierarchy, signifiers, naming, layout or flow first; added explanatory text is the last resort.
   - 提案 — worthwhile but outside `docs/product.md`: in Autopilot, add it under 「提案（未實作）」 in `docs/autopilot.md`; otherwise list it for the owner. Never reject a finding just because it does not fit the direction.
   - 不採納 — with the reason (conflicts with another persona, too little value for its cost).
   - 需要釐清 — ask the User a follow-up question.
   If `develop` has moved since the tested commit, re-check a finding on the latest `develop` before deciding; drop it if it is already fixed.
   The User may answer each reply once: agree, or push back with a concrete scenario. The product owner then decides. At most two exchanges per finding. The User may also propose ideas, including a very different product; the product owner treats them like any other finding.
6. **Record** a new round at the top of `docs/user-feedback.md` (template below). Ship it: in Autopilot, the coordinating session commits it directly to `develop` with its bookkeeping; otherwise `wf-ship` on branch `docs/user-test-feedback`. Do not commit screenshots.
7. **Report** in 3–5 zh-TW lines: persona, the most important findings, and what was accepted.

## `docs/user-feedback.md` template (zh-TW)

```markdown
# 模擬使用者回饋

## 使用者角色
### <角色名稱>
- 目標：...
- 熟悉程度：...
- 使用情境：...
- 最在意：...

## YYYY-MM-DD 第 N 輪：<角色名稱>
- 測試版本：develop <commit>
- 嘗試的目標：<目標一>（不看說明就完成／看說明才完成／未完成；CLI 與 API 只寫完成／未完成）、<目標二>（…）

| # | 類型 | 位置 | 使用者說 | 嚴重度 | 結論 | 需求／PR |
|---|------|------|---------|--------|------|----------|
| 1 | 卡住 | 結帳頁 | 「我找不到…」 | 嚴重 | 採納／提案／不採納 | #12 |

### 討論
- #2：產品負責人：不採納，因為…；使用者：「如果…」；結論：…

### 先前回饋追蹤
- <第 N-1 輪 #3> — 已改善／仍有問題
```

## Rules

- The User speaks as a real user, never as an engineer: no code suggestions, no implementation details.
- Findings must come from actually using the app, with steps to reproduce.
- A simulated round shows what is broken or confusing, never that real people want or would pay for something: treat 想要 and 喜歡 as ideas, and several personas agreeing as one opinion.
- The product owner decides; the User advises. Record every decision and its reason.
