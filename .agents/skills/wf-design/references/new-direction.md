# Sources and template for `docs/design.md`

Read this when creating `docs/design.md` or adding a UX section to an existing one.

## UX sources

| Need | Sources |
|------|---------|
| Principles and heuristics | NN/g 10 usability heuristics and articles (nngroup.com), Laws of UX (lawsofux.com) |
| Intuitive use, visual hierarchy and signifiers | NN/g articles on natural mapping, direct manipulation, visual hierarchy, signifiers and clickable elements; Don Norman, The Design of Everyday Things |
| Forms, validation, errors, question flows | GOV.UK Design System patterns and components (design-system.service.gov.uk), GOV.UK Service Manual |
| Screen states, feedback, UX writing | Carbon patterns (carbondesignsystem.com), Atlassian Design content guidelines (atlassian.design), Shopify Polaris content (polaris.shopify.com), Material Design 3 |
| Real product flows | Mobbin flows (mobbin.com), Refero (refero.design) |
| Domain research | Baymard Institute (baymard.com) for e-commerce, checkout and forms; NN/g reports for the product's domain |
| Interaction patterns | UI-Patterns.com, Smashing Magazine UX articles (smashingmagazine.com) |
| Psychology and onboarding case studies | Growth.design |
| Accessibility | WCAG 2.2 (w3.org/WAI), WebAIM (webaim.org); Taiwan government sites: MODA accessibility service and FreeGo checker |
| Mobile platform conventions | Apple Human Interface Guidelines, Material Design 3 |
| CLI and TUI | Command Line Interface Guidelines (clig.dev), Charm (charm.sh) for Go, Ratatui (ratatui.rs) for Rust |

## Visual sources

| Need | Sources |
|------|---------|
| Real product screens | Mobbin (mobbin.com), Refero (refero.design) |
| Dashboards, admin panels, SaaS | Muzli dashboard roundups (muz.li), SaaSUI (saasui.design), Dribbble dashboard collections |
| Marketing sites, landing pages, visual polish | Awwwards (awwwards.com), Siteinspire (siteinspire.com), Land-book (land-book.com), Lapa Ninja (lapa.ninja) |
| Broad visual exploration | Dribbble (dribbble.com), Behance (behance.net), Figma Community |
| Typography | Typewolf (typewolf.com); for zh-TW text, pair with Noto Sans TC / Noto Serif TC or another CJK family |
| Color | Coolors (coolors.co); verify contrast (WCAG AA) for every text/background pair |
| Component patterns (React) | shadcn/ui docs and examples (ui.shadcn.com) |

## `docs/design.md` template

```markdown
# 設計方向

## 產品與使用者
<產品是什麼、給誰用、在什麼情境下使用、最重要的任務>

## 參考資料
| 類型 | 參考 | 連結 | 借鏡 | 避免 |
|------|------|------|------|------|
| 使用體驗／視覺 | <來源、產品或頁面> | <URL> | <適用本專案的原則> | <不適合的地方> |

## 考慮過的方向
- A：<一句話，含使用體驗與視覺>
- B：<一句話>
- 選擇：<A 或 B，以及理由>

## 使用體驗
### 主要使用流程
1. <流程名稱>：<步驟 → 畫面 → 成功點／離開點>

### 資訊架構與導覽
<主要區塊、導覽方式、使用者用語>

### 畫面狀態
<載入、空資料、錯誤、部分資料、成功的處理方式>

### 互動與回饋
<回應時間、復原與確認、驗證時機、操作回饋；直接操作（行內編輯、拖曳）的範圍與即時回饋的方式>

### 表單與輸入
<欄位、預設值、錯誤訊息寫法>

### 文案語氣
<語氣、用詞原則、錯誤與空狀態的寫法>

### 響應式與無障礙
<斷點與版面變化、鍵盤操作、焦點樣式、對比、減少動態>

### 本專案的使用體驗規則
- <依專案內容與研究訂出的規則；偏離基本規則時寫明理由>

## 視覺設計
- 配色：<4–6 個具名色碼與用途，例如 `--primary #1F6FEB` 主要操作>；深色模式對應色
- 字體：<字體家族與角色（標題、內文、數字）、字級比例>；中文字體
- 視覺層次與 signifier：<每種畫面的焦點、強調的層級與手法；可點、可拖曳、可展開、可捲動的元素與各種狀態長什麼樣子>
- 版面：<版面概念、對齊方式、間距節奏、資訊密度>；必要時附 ASCII 線框
- 元件：<採用的元件庫（預設 shadcn/ui）、元件與客製方向；TUI／CLI 則為對應元件與輸出格式>
- 動態：<唯一的重點動態，以及回應使用者操作的動態>

## 原則
- <讓這個產品與眾不同的 2–4 條原則>
```
