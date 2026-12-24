# 台股投資模型

訓練台股選股模型的專案。目前完成第一步：歷史資料、回測框架與 0050 含息基準。還沒有模型，也沒有串接券商或真實資金。

過關標準有兩條，缺一不可：扣除成本後的報酬贏過 0050 含息報酬，而且最大回撤不比 0050 差。

## 使用方式

需要 Go（版本見 `go.mod`）。

```bash
go build -o bin/stockbt ./cmd/stockbt
bin/stockbt fetch       # 下載歷史資料，可中斷後續傳，第一次需要數小時
bin/stockbt build       # 整理資料並檢查品質
bin/stockbt benchmark   # 0050 含息基準
bin/stockbt backtest    # 動能規則和 0050 比較
```

每個指令加 `-h` 可以看參數。下載時請維持預設間隔，太快會被證交所暫時擋下。

2025 年起的資料是封存的測試期間，`backtest` 預設不能使用。策略定案後才能加 `--unseal` 測試一次。

## 測試

```bash
go vet ./... && go test ./...
```

資料來源、回測規則與已知限制見 [回測規則與資料](docs/backtest.md)，程式架構見 [架構](docs/architecture.md)。
