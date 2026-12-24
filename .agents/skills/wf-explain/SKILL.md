---
name: wf-explain
description: Brief the owner in zh-TW before shipping - what changed, the end-to-end flow, every business rule, verification results and risks; in Involved mode, wait for approval. Use after wf-docs mode B and before wf-ship, or when the owner asks how a change or feature works.
---

# Explain

Goal: the owner fully understands what will be shipped, how it flows and which business rules it enforces, and can catch a wrong assumption before it reaches `main`. Write for the owner, not for another engineer reading the diff.

## Steps

1. **Gather facts** from the actual code, tests, plan and `wf-verify` / `wf-review` results. Do not describe intended behavior that the code does not implement; if code and plan differ, say so.
2. **Write the briefing** in zh-TW (Taiwan usage) using the template below. Reference code as `path:line`. Keep identifiers, routes and commands in their original form.
3. **Post it** in chat, and reuse the same text for the PR. Do not append it to the plan in `docs/plans/`; decisions worth keeping go into the plan through `wf-docs` mode B.
4. **Involved mode — stop.** Ask the owner to confirm. Do not commit, push or open a PR until they approve; once they do, `wf-ship` merges into `develop` without asking again. If they correct a business rule, fix the code, re-run `wf-verify`, and brief again on what changed.
   **Otherwise — continue** to `wf-ship`.

## Template

```markdown
## 交付說明

### 重大決策（已照建議處理）
<全授權與自主開發模式：每項重大決策、考慮過的選項、選擇理由；沒有就寫「無」>

### 需要你執行或核准
<全授權與自主開發模式：AI 不能自行執行的動作（上線、正式資料或金鑰、會花錢的事）與阻礙；沒有就寫「無」>

### 一、摘要
<2–3 句：解決了什麼問題、結果是什麼、使用者感受到的差異>

### 二、流程
<端到端流程，依實際執行順序編號。Web 專案從使用者操作開始，經過前端、API、後端服務、資料儲存，再回到畫面。>
1. 使用者在 <畫面> 執行 <操作>
2. 前端 `frontend/...` 呼叫 `POST /api/...`，送出 <欄位>
3. 後端 `backend/...:42` 驗證 <條件>，失敗時回傳 <狀態碼與訊息>
4. ...

<流程有分支、非同步或狀態轉換時，加一張 mermaid 圖（sequenceDiagram 或 stateDiagram）>

### 三、商業邏輯
| # | 規則 | 實作位置 | 測試 |
|---|------|----------|------|
| 1 | <規則，用業務語言描述，例如「同一使用者每分鐘最多建立 10 個短網址」> | `path:line` | `test_name` / 無 |

- **邊界情況**：<空值、重複、超過上限、併發、時區、權限不足⋯⋯各自如何處理>
- **我自行決定的預設值或假設**：<計畫中沒有、實作時才決定的事項，逐條列出>

### 四、變更內容
- 新增：`path` — 用途
- 修改：`path` — 改了什麼
- 刪除：`path` — 原因
- 新增套件：`name` — 用途與理由
- 文件：<wf-docs 模式 B 更新的文件>
- 分支：`branch` — 用途、PR 連結

### 五、驗證與審查
<wf-verify 的結果表格，以及 wf-review 的剩餘發現；沒跑的項目與原因>

### 六、風險與限制
- <已知限制、效能或資安疑慮、尚未處理的情境、上線注意事項>

### 七、下一步
- 參與模式：<需要擁有者拍板的事項>；確認無誤請回覆「可以交付」，我會合併進 `develop`。
- 全授權模式：CI 通過後會自動合併進 `develop` 並更新測試站。要上線時請說「上線」。
```

## Rules

- **Complete over brief** for flow and business rules: every rule the code enforces must appear in section 三, including validations, limits, defaults, calculations, permissions and state transitions. Other sections stay concise.
- Scale to the change: typo-sized fixes skip this skill (see Workflow in `AGENTS.md`). For other small changes (copy text, a config value), a 2–4 line briefing without the template is enough; in Involved mode still wait for approval.
- Never claim a rule is tested unless a test actually covers it.
- Use business language first and code references second, so the owner can judge correctness without reading code.
