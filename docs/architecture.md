# 架構

## 概觀

單一 Go 命令列程式 `stockbt`，在本機執行。它從證交所與公開資訊觀測站下載原始資料（證交所缺的行情與上櫃股票來自 FinMind），整理成一個資料檔，再用這個檔案訓練模型與回測。沒有伺服器、資料庫、API 或使用者介面。

```mermaid
flowchart LR
  A[證交所／公開資訊觀測站／FinMind] -->|fetch| B[data/raw 原始回應]
  B -->|build| C[data/dataset.gob]
  C -->|train| M[data/models.gob]
  C -->|benchmark、backtest、robustness、compare、paper、daily| D[回測報告]
  M --> D
```

## 模組與依賴方向

依 [Go 的模組配置建議](https://go.dev/doc/modules/layout)，`cmd/` 只組裝相依，邏輯放 `internal/`。

| 模組 | 職責 | 可以依賴 |
|------|------|---------|
| `cmd/stockbt` | 指令、參數與報告輸出 | 全部 |
| `internal/market` | 行情、除權息、選股範圍，以及只看得到當天以前資料的 `View` | 無 |
| `internal/source` | 下載與解析各網站的資料 | `market` |
| `internal/archive` | 把原始資料組成資料集、檢查品質、存取資料檔 | `market`、`source` |
| `internal/backtest` | 撮合、成本、績效與過關判定 | `market` |
| `internal/trading` | 真錢下單：把目標比重換成整股與零股限價單，檢查金額上限與不合理的輸入。只算委託，不連券商 | `market`、`backtest` |
| `internal/strategy` | 0050 買進持有與動能規則 | `market` |
| `internal/gbdt` | 梯度提升樹的訓練與預測 | 無 |
| `internal/model` | 特徵、逐年訓練、排名與投組規則 | `market`、`gbdt` |

## 本專案的架構規則

- 策略只能透過 `market.View` 取得資料，不可以直接讀 `Dataset`，避免用到未來資料。唯一例外：`internal/model` 計算訓練標籤，只能用到預測年份開始以前的價格。
- 新資料必須帶有「什麼時候可以得知」的日期，並在 `View` 過濾。
- `data/` 不進版本控制。原始回應原樣保存，資料檔隨時可以重建。

## 決策紀錄

| 日期 | 決策 | 考慮過的選項 | 理由 |
|------|------|-------------|------|
| 2026-12-24 | 整理後的資料存成單一 gob 檔，不用資料庫 | SQLite、PostgreSQL | 資料只由單一程式整批讀取，也能從原始回應重建，不需要查詢與 migration |
| 2026-12-24 | 直接使用官方網站資料 | FinMind、Yahoo Finance | 免費，且保留當時仍上市、後來下市的股票 |
| 2026-12-31 | 每次決策封存成 JSON，目錄以前一筆的指紋串接，並推到 GitHub 分支 | 只存評分、用公開的時間戳服務 | 事後看得出有沒有改過，不增加外部服務 |
| 2026-12-24 | 價格與金額使用浮點數 | 整數分 | 用於模擬與統計，不是記帳；接上真實下單時要重新評估 |
| 2026-12-24 | 以 Go 自行實作梯度提升樹 | LightGBM（C++／Python）、只能預測的 Go 套件 | 當時規定只用 Go／Rust，Go 沒有成熟的訓練套件；程式約 300 行且可重現 |
| 2026-12-25 | 早年缺漏的行情與上櫃股票改用 FinMind | 等證交所解除限速、請擁有者允許櫃買中心網站 | 一個來源補齊兩者，含已下市股票；重疊期間抽查與證交所一致。官方資料仍優先 |
| 2026-12-26 | 證交所擋下 `weekly` 時，最近幾天改用 FinMind 逐檔補 | 等證交所解除限速 | 當週報告不會中斷；備援資料另存 `recent-*`，`build` 不讀，證交所恢復後以官方資料重算 |
