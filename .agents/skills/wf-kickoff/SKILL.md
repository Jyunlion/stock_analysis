---
name: wf-kickoff
description: Settle a project's direction with the owner once, before any design or code - propose directions with simple wireframes or scenarios, ask one broad multiple-choice questionnaire, and record the answers in docs/product.md. Use at the start of every new project (from wf-init), at the first Autopilot run without docs/product.md, or when the owner asks to choose or change the direction (「重新確認專案方向」).
---

# Kickoff

Goal: the owner chooses the direction by looking at concrete options, before anything is built on it. After this, work continues without questions.

## When

- **Every new project**, before design, architecture or code, in every mode and however clear the request is. A clear request changes the options, not whether you ask.
- **The first Autopilot run** in a project without `docs/product.md`. If the product already exists, describe it as it is and make "keep this" the recommended option.
- **Not** for ordinary work in a project that already has code, and never a second time: once `docs/product.md` exists, follow it. If `docs/autopilot.md` still has a 「產品願景」 section from an older kit, move it into `docs/product.md` without asking.
- **When the owner brings up a change of direction:** ask only about what it changes, then update `docs/product.md`.

## Steps

1. **Prepare** — read the request, and any code and docs. Look briefly at 3–5 comparable products, enough to make the options realistic; `wf-design` and `wf-architecture` do the deep research later. If you cannot browse, use your knowledge.
2. **Round 1: directions.** Offer 2–3 directions and recommend one. For each: who it is for, the problem it solves, what the first version does, the main trade-off, and an illustration.
   - Vague request: the directions differ in who they serve or which problem they solve, never only in the number of features.
   - Clear request: keep the owner's idea and vary its focus, such as which task comes first or how it is used.
3. **Round 2: questionnaire.** Follow directly with every area below that applies to the chosen direction, typically 8–15 questions. When round 1 has an obvious answer, send both rounds together.
4. **Record** the result in `docs/product.md` (template below) and list the file in `docs/README.md`. In a new project it ships with the skeleton from `wf-init`; otherwise ship it with `wf-ship` as a docs-only change.
5. **Continue without asking.** Decide everything else yourself from `docs/product.md`. Only the always-ask items in `AGENTS.md`, and the approvals of Involved mode if the owner chose it, still stop for the owner.
6. **Build the first version as one core journey** that really works, before other features. As soon as it runs, tell the owner in one or two lines how to try it, and that a change of direction is still cheap before more is built. Do not wait for a reply.

## Illustrations

- **With a screen:** one black-and-white wireframe of the main screen per direction, with realistic zh-TW labels and no color, styling or detail, so the owner judges what the product does and not how it looks. Use an image or HTML page where the owner can see one, otherwise ASCII. Add a small one to any later question whose options would look different on screen.
- **Without a screen** (API, CLI, library, automation): a short scenario instead: who, in what situation, what they do, and what they get back, with a sample command or a request and its result.

## Questionnaire

Ask about the big picture only, in the owner's words rather than technical terms:

| Area | What to settle |
|------|----------------|
| Users | who uses it; only the owner, a team, or the public; rough scale |
| Core task | the one thing the first version must do well |
| Scope | which features come first, which wait until later, and what it should never do |
| Usage | where and when it is used; phone, computer or both; web, app or other |
| Accounts | sign-in or not; different roles or not |
| Data | what it stores, whether that is personal or sensitive, shared or private |
| Money | free, paid, ads or internal; whether paid services are acceptable |
| Connections | existing systems, files or services it must work with |
| Look and feel | overall impression, density, products the owner likes or dislikes |
| Language and region | languages, countries, rules that apply |
| Priority | launch speed, polish, performance or low cost, when they conflict |
| Growth | where it should be in a year, if that changes how it starts |

- Every question has 2–4 concrete options, one marked 「建議」 with a short reason, and room for the owner's own answer.
- Do not ask again what the owner already said: list it at the top as 「我理解的需求」 for correction.
- Do not ask about details or technology: languages, databases, architecture, libraries, exact colors, fields, edge cases. Decide those later and record them.
- Number the questions and letter the options so the owner can answer 「1A 2C，其他照建議」, or 「照建議」 for all. If your tool has a multiple-choice prompt (e.g. Claude Code's AskUserQuestion), use it, as many times in a row as needed, and put the illustration in the option itself.
- Wait for the answers. Anything left unanswered takes the recommended option and is recorded as an assumption; do not ask a follow-up round.
- Choosing a paid option is a direction, not approval to spend.

## `docs/product.md` template (zh-TW)

```markdown
# 產品方向

- 確認日期：YYYY-MM-DD

## 產品願景
- 目標使用者：...
- 要解決的問題：...
- 核心價值：...
- 主要使用情境：...

## 第一版
- 核心流程：<唯一一條要先做好的流程>
- 包含：...
- 第一版先不做：<第一版完成後可以再做>

## 不要做
- <擁有者明確排除、之後也不做的事；沒有就寫「無」>

## 選擇結果
| 項目 | 選擇 | 來源 |
|------|------|------|
| <使用範圍、裝置、帳號、資料、收費、串接、風格、地區、優先考量…> | ... | 擁有者選擇／照建議／假設 |

## 畫面示意或情境
<選定方向的線框圖或使用情境>

## 沒選的方向
- <方向>：<一句話說明與沒選的原因>
```
