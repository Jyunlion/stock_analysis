# Sources and template for `docs/architecture.md`

Read this when creating `docs/architecture.md`.

## Sources

| Need | Sources |
|------|---------|
| Go layout and style | go.dev "Organizing a Go module", Effective Go, Go Code Review Comments, Google Go Style Guide, Uber Go Style Guide |
| Rust layout and style | Cargo Book (package layout, workspaces), Rust API Guidelines |
| Other languages | The language's official layout and style guides (Python: Python Packaging User Guide, PEP 8) |
| React structure | Bulletproof React (project structure), react.dev, Kent C. Dodds "Colocation" |
| Architecture | Martin Fowler (MonolithFirst, ParallelChange), Three Dots Labs (clean architecture and repository pattern in Go), The Twelve-Factor App (12factor.net), C4 model (c4model.com) |
| Database design | PostgreSQL docs and wiki "Don't Do This", SQL Style Guide (sqlstyle.guide), Use The Index, Luke (use-the-index-luke.com) |
| Migrations | Strong Migrations (its PostgreSQL rules apply to any stack), docs of the chosen tool (e.g. goose, Atlas, sqlx, Alembic, Drizzle) |
| API design | Google AIP (google.aip.dev), Zalando RESTful API Guidelines, Microsoft REST API Guidelines, RFC 9457, OpenAPI |
| Security | OWASP ASVS 5.0, OWASP Top 10, OWASP Cheat Sheet Series |
| Decision records | Architecture Decision Records (Michael Nygard; adr.github.io) |

## `docs/architecture.md` template

```markdown
# 架構

## 概觀
<系統由哪些部分組成、怎麼部署、和哪些外部服務互動；必要時附 mermaid 圖（C4 的系統脈絡或容器層級）>

## 參考資料
| 參考 | 連結 | 採用的做法 |
|------|------|-----------|

## 資料夾結構
（目錄樹，每個目錄附一句職責）

## 模組與依賴方向
| 模組 | 職責 | 可以依賴 | 不可依賴 |
|------|------|---------|---------|

## 資料模型
<主要實體、關聯與所屬模組；必要時附 mermaid erDiagram>

## 資料庫規範
- 資料庫：<選擇與理由>
- 命名：...
- 型別：<時間、金額、主鍵>
- 索引：...
- Migration：<工具、檔案位置、安全規則>

## API 規範
- 路由與命名：...
- 錯誤格式：...
- 分頁、篩選、排序：...
- 版本與相容性：...

## 設定、錯誤與日誌
- ...

## 測試
- <單元測試與整合測試的位置與做法>

## 本專案的架構規則
- <依專案內容訂出的規則；偏離基本規則時寫明理由>

## 決策紀錄
| 日期 | 決策 | 考慮過的選項 | 理由 | 影響 |
|------|------|-------------|------|------|
```
