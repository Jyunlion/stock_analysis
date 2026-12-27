# 文獻回顧：哪些策略能用在台股

2026-12-25 整理並用本專案的資料檢驗，2026-12-27 補上第二輪。多數文獻只讀了摘要或網頁整理，沒有逐篇讀全文。檢驗條件與完整數字見[計畫](plans/2026-12-25-literature-signals.md)。

## 結論
- **沒有一個文獻做法通過全部檢驗，模型維持不變。** 2026-12-25 測了 7 個訊號與 4 種融合方式，之後補測的也沒有通過。
- 台股最可靠的文獻訊號是月營收驚奇，但現有模型已經學到了，再加一次沒有好處。
- 依持股波動減碼在 2016～2021 年大幅變好（兩批模型年化都多 4.7 個百分點、最大回撤少 4.3 個百分點），但 2022～2024 年年化只有 6.7%，0050 是 13.6%。這正是文獻警告的「樣本外失效」。
- 有統計顯著的訊號，不等於只買 10 檔時賺得到。漲跌停差的 t 值高達 6.3，用來避開股票後投組反而少賺約 1 個百分點。

## 各類策略的判斷
| 策略 | 文獻怎麼說 | 在本專案的結果 |
|---|---|---|
| 價格動能 | 台股傳統動能很弱，因為贏家與輸家換得太快；只買持續的贏家才有效（[2023](https://ideas.repec.org/a/eee/pacfin/v78y2023ics0927538x23000094.html)）。放進機器學習模型後仍有用（[2023](https://ideas.repec.org/a/eee/pacfin/v82y2023ics0927538x23002494.html)） | 模型已使用。「贏家持續性」沒有過第一關 |
| 52 週新高 | 1982～2012 年台股動能的主要來源（[2016](https://econpapers.repec.org/RePEc:eee:reveco:v:43:y:2016:i:c:p:121-138)） | 模型已使用 |
| 歷史新高 | 散戶為主的台股在突破歷史新高後繼續上漲，小型股更明顯（[2025](https://ideas.repec.org/a/eee/pacfin/v93y2025ics0927538x25001908.html)） | 方向一致，但 t 值只有 2.0，[沒有過第一關](plans/2026-12-27-historical-highs.md) |
| 同月份季節性 | 過去幾年同月份表現好的股票，今年同月份也較好，證據來自加拿大、日本與歐洲（[2010](https://ideas.repec.org/a/cup/jfinqa/v45y2010i05p1133-1160_00.html)） | 2015 年以前明顯，之後幾乎消失，[沒有過第一關](plans/2026-12-27-same-month-seasonality.md) |
| 殘差動能 | 扣掉大盤影響後的動能，在成熟與新興市場都穩定（[2020](https://econpapers.repec.org/RePEc:eee:reveco:v:69:y:2020:i:c:p:932-957)） | 排名相關幾乎是 0，沒有過第一關 |
| 路徑平滑 | 慢慢漲上來的股票，動能比突然大漲的更持久（[2014](https://ideas.repec.org/a/oup/rfinst/v27y2014i7p2171-2218..html)） | 排名有效（t 值 3.9），但最好的五分之一不夠強，沒有過第一關 |
| 月營收驚奇 | 台股股價會朝營收意外的方向繼續走，直到季報公布前（[2022](https://link.springer.com/10.1007/s11156-021-00994-1)） | 唯一通過第一關（t 值 5.0），但模型已涵蓋，加入後兩批模型結果不一致 |
| 公布期報酬 | 市場對獲利消息反應緩慢（[1996](https://ideas.repec.org/a/bla/jfinan/v51y1996i5p1681-1713.html)） | 沒有過第一關 |
| 漲停彩券效應 | 台股常漲停的股票，之後報酬較低（[2022](https://link.springer.com/10.1007/s11156-022-01051-1)） | 方向一致、t 值最高（6.3），但避開後投組報酬變差 |
| 低波動加動能 | 低波動、動能、股利三者合併，美國長期年化 15.1%，其他市場也有效（[2018](https://alphaarchitect.com/the-conservative-formula-quantitative-investing-made-easy/)） | 只測前兩者，沒有過第一關。配息率之前試過無效 |
| 依波動調整部位 | 動能策略可減少崩跌、Sharpe 接近倍增（[2015](https://econpapers.repec.org/RePEc:eee:jfinec:v:116:y:2015:i:1:p:111-120)）；但 103 種策略的樣本外結果多半沒有變好（[2021 整理](https://alphaarchitect.com/the-performance-of-volatility-managed-portfolios/)） | 前兩關通過，2022～2024 年失敗 |
| 買進嚴、賣出寬 | 降低成本最有效的簡單做法（[2016](https://www.nber.org/papers/w20721)） | 已使用：前 10 名買、跌出 60 名才賣 |
| 拉長預測天數 | 機器學習策略用 3～12 個月預測，扣成本後較好（[2023](https://www.robeco.com/en-au/insights/2023/07/the-term-structure-of-machine-learning-alpha)） | 之前試過 40～120 天，等 2008～2012 年再判定 |
| 法人買超 | 投信與外資每季買超前十名有超額報酬，投信較好（[臺大論文，2001～2014 年](https://scholars.lib.ntu.edu.tw/entities/publication/6244d381-06c2-44d7-ab24-6e319455f50d/details)） | 模型已使用 |

當時沒有測的隔夜報酬、淨值市值比、產業、融資融券與同月份季節性，之後都已補測，也都不採用，見[試過的做法](experiments.md)。

## 對後續開發的意義
1. 不要再從股價與營收衍生新特徵。這次 7 個加上之前三輪都沒有改善，可用的資訊大致已被模型用掉。
2. 公開的規律會變弱。歷史新高與同月份季節性都是 2015 年以前明顯、2016 年以後大幅縮小，只看整段平均會高估。
3. 門檻要維持嚴格。研究指出新因子的 t 值應達 3 左右（[Harvey 等](https://nber.org/papers/w20592)），已發表策略之後平均衰退約 35%（[McLean、Pontiff 工作論文](https://ivey.uwo.ca/media/3775549/pontiff.pdf)），而機器學習策略扣除成本、排除難交易的股票後獲利明顯下降（[Avramov 等](https://papers.ssrn.com/abstract=3450322)）。

## 第二輪（2026-12-27）：怎麼把模型做好
這次看的是方法，不是新訊號，也納入開源專案、量化社群與台股部落格。網路上的績效都沒有獨立驗證，只當成線索。主要出處、為什麼有效與三個整合設計，見[整合設計](plans/2026-12-27-integrated-portfolio.md)。

值得測的已排進[待研究清單](autopilot.md)。看過但不建議現在做的：

| 做法 | 為什麼先不做 |
|---|---|
| 每輪加強訓練表現最差的時期（[Numerai](https://forum.numer.ai/t/era-boosted-models/189)） | 訓練成績大幅變好，但社群重做後，驗證成績反而略差 |
| 更常更新或只重視近期資料（[DoubleAdapt](https://arxiv.org/pdf/2306.09862) 等） | 我們每季重訓與只用近年資料都變差；跨 1,056 種設定的研究也發現，累積全部歷史比只用近年好（[整理](https://quantpedia.com/design-choices-in-ml-and-the-cross-section-of-stock-returns/)） |
| Qlib 的 158 個價量特徵（[FinLab 台股範例](https://finlab.finance/blog/qlib-finlab-ai-stock-selection)） | 仍是同一份股價資料，我們加價量特徵已多次無效。範例也沒有列出和 0050 的比較 |
| 用股價圖影像訓練（[論文](https://papers.ssrn.com/abstract=3756587)） | 同樣只用股價，而目前流失優勢的地方是投組，不是訊號 |
| 用決策樹找出容易虧損的進場條件（[FinLab](https://finlab.tw/low_volatility_stratgy_by_mae_mfe_ml)） | 門檻用整段資料挑選，最大回撤 -17% 可能偏樂觀；低波動與融資使用率我們都測過 |
| 高股息 ETF 換股前先買 | 主要是近幾年才有的規模，歷史太短；類似的臺灣 50 換股已測過，不穩定 |

沒能讀到：`qlib-tw` 等 GitHub 專案頁面（讀取服務額度已滿），〈Label alchemy〉全文。
