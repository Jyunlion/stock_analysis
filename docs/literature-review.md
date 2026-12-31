# 文獻回顧：哪些策略能用在台股

2026-12-25 整理並用本專案的資料檢驗，2026-12-27 補上第二輪。多數只讀了摘要或網頁整理。檢驗條件與完整數字見[計畫](plans/2026-12-25-literature-signals.md)。

## 結論
- **沒有一個文獻做法通過全部檢驗，模型維持不變。** 測了 7 個訊號與 4 種融合方式，之後補測的隔夜報酬、淨值市值比、產業、融資融券與同月份季節性也沒過。
- 台股最可靠的文獻訊號是月營收驚奇，但現有模型已經學到了，再加一次沒有好處。
- 依持股波動減碼在 2016～2021 年大幅變好（兩批模型年化都多 4.7 個百分點、最大回撤少 4.3 個百分點），但 2022～2024 年年化只有 6.7%，0050 是 13.6%。這正是文獻警告的樣本外失效。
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
| 拉長預測天數 | 機器學習策略用 3～12 個月預測，扣成本後較好（[2023](https://www.robeco.com/en-au/insights/2023/07/the-term-structure-of-machine-learning-alpha)） | 試過 40～120 天，[不採用](plans/2026-12-29-longer-horizons-core.md) |
| 法人買超 | 投信與外資每季買超前十名有超額報酬，投信較好（[臺大論文，2001～2014 年](https://scholars.lib.ntu.edu.tw/entities/publication/6244d381-06c2-44d7-ab24-6e319455f50d/details)） | 模型已使用 |

## 對後續開發的意義
1. 不要再從股價與營收衍生新特徵，可用的資訊大致已被模型用掉。
2. 公開的規律會變弱。歷史新高與同月份季節性都是 2015 年以前明顯、2016 年以後大幅縮小，只看整段平均會高估。
3. 門檻要維持嚴格。研究指出新因子的 t 值應達 3 左右（[Harvey 等](https://nber.org/papers/w20592)），已發表策略之後平均衰退約 35%（[McLean、Pontiff 工作論文](https://ivey.uwo.ca/media/3775549/pontiff.pdf)），而機器學習策略扣除成本、排除難交易的股票後獲利明顯下降（[Avramov 等](https://papers.ssrn.com/abstract=3450322)）。

## 第二輪（2026-12-27）：怎麼把模型做好
這次看的是方法，也納入開源專案、量化社群與台股部落格；網路上的績效沒有獨立驗證，只當成線索。主要出處與三個整合設計見[整合設計](plans/2026-12-27-integrated-portfolio.md)。不建議做的：

| 做法 | 為什麼不做 |
|---|---|
| 每輪加強訓練表現最差的時期（[Numerai](https://forum.numer.ai/t/era-boosted-models/189)） | 訓練成績大幅變好，但社群重做後，驗證成績反而略差 |
| 更常更新或只重視近期資料（[DoubleAdapt](https://arxiv.org/pdf/2306.09862) 等） | 我們每季重訓與只用近年資料都變差；跨 1,056 種設定的研究也發現，累積全部歷史比只用近年好（[整理](https://quantpedia.com/design-choices-in-ml-and-the-cross-section-of-stock-returns/)） |
| Qlib 的 158 個價量特徵（[FinLab 台股範例](https://finlab.finance/blog/qlib-finlab-ai-stock-selection)） | 仍是同一份股價資料，我們加價量特徵已多次無效。範例也沒有列出和 0050 的比較 |
| 用股價圖影像訓練（[論文](https://papers.ssrn.com/abstract=3756587)） | 後來測過[直接看線圖的神經網路](plans/2026-12-28-price-chart-network.md)，合併後沒有多賺 |
| 用決策樹找出容易虧損的進場條件（[FinLab](https://finlab.tw/low_volatility_stratgy_by_mae_mfe_ml)） | 門檻用整段資料挑選，最大回撤 -17% 可能偏樂觀；低波動與融資使用率我們都測過 |

沒能讀到：`qlib-tw` 等 GitHub 專案頁面，〈Label alchemy〉全文。

## 第三輪（2026-12-31）：重新找新題目
搜尋 18 次，打開 20 多頁。標準：沒做過、資料免費且含已下市公司、2009～2015 年可以挑選而 2016～2021 年可以確認、投組一年可能多 1 個百分點以上。

| 來源 | 內容 | 判斷 |
|---|---|---|
| [0056 換股](https://thesis.lib.nycu.edu.tw/items/747f27e4-5e08-4b6d-ac1d-e22b725f1a3e)（陽明交大 2024） | 新增的 145 檔，公布隔天到生效前平均多漲約 3.4%，生效後回吐 | 已檢驗，2021 年以前有效、2022 年起反轉，[不採用](plans/2026-12-31-high-dividend-index-adds.md)。第二輪說「歷史太短」是錯的，2008 年就有 |
| [同月份的盤中報酬](https://www.impactio.com/publication-attachments/2075/832163694.pdf)（2025） | 每月差 0.83%，扣完整手續費後不顯著 | 已檢驗，[不採用](plans/2026-12-31-intraday-signals.md) |
| [開高走低的次數](https://ideas.repec.org/a/eee/jfinec/v145y2022i3p850-875.html)（2022，美國） | 次數變多的之後較好 | 已檢驗，台股相反 |
| [過去 12 個月的盤中報酬](https://www.sciencedirect.com/science/article/abs/pii/S0927538X23002226)（2023，台股） | 高減低每月 0.91%，未扣成本 | 做過：[隔夜報酬](plans/2026-12-27-overnight-returns.md)與[弱訊號平均](plans/2026-12-29-weak-signal-average.md)已包含 |
| [Beta 在隔夜與盤中相反](https://www.sciencedirect.com/science/article/abs/pii/S0927538X25003403)（台股） | 要每天買賣兩次 | 不做，成本太高 |
| [52 週新高與動能](https://business.scu.edu.tw/sites/default/files/2026-06/IO-01.PDF)（2026，台股） | 未扣成本每月 0.8～1.2% | 模型已使用 |
| [對美國科技股敏感的台股](https://www.sciencedirect.com/science/article/abs/pii/S1544612318306330)（2020） | 越敏感報酬越高 | 做過類似的（美國產業強弱、美日股一起訓練、溢價） |
| [處置股](https://www.airitilibrary.com/Article/Detail/U0001-0212260707453047)（臺大 2026） | 第 4 天買最好 | 和我們的結果一致，但 2026-08 的新制已讓優勢消失 |
| [內部人轉讓申報](https://www.sciencedirect.com/science/article/abs/pii/S1566014113000381)（台股） | 小公司公告後兩三天下跌 | 不做：只適合放空，天數太短 |
| [跟著主動式 ETF 買](https://www.ctee.com.tw/news/20261218700287-430202)（2026） | 隔天有超額報酬 | 不做：2025 年才有，落在不能用的期間 |
| [散戶買賣失衡](https://www.sciencedirect.com/science/article/abs/pii/S1042443125001490)（中國） | 要逐筆委託資料 | 拿不到 |
| [券商分點](https://ethesys.lis.nsysu.edu.tw/ETD-db/ETD-search-c/view_etd?URN=etd-0419123-082434) | 預測買賣訊號 | 免費會員不能下載，實際查過 |
| [用波動預測大盤](https://mdpi-res.com/d_attachment/jrfm/jrfm-19-00508/article_deploy/jrfm-19-00508.pdf)（2026，台股） | 只比預測誤差，讀到的部分沒有交易報酬 | 不做：市況方向已關閉 |
| [AI 自動產生特徵](https://arxiv.org/pdf/2602.00196)（2026，美國） | 有用的部分來自分析師預估與選擇權資料 | 不做：我們沒有這兩種資料 |
| [公開訊號大多已失效](https://arxiv.org/pdf/2607.06502)（2026，美國） | 2006 年後大型股的公開訊號每月只剩約 0.07% | 支持「少找公開的股價規律」 |
| [40 多個台股策略](https://vocus.cc/article/6b2d44e1fd897800011f4c36)（部落格） | 2004～2025 年扣成本後沒有一個穩定贏過 0050 | 支持現在的嚴格標準 |
| [四因子選股](https://finlab.finance/blog/multi-factor-stock-selection-beat-0050)（FinLab） | 年化 29%，自己註明沒做樣本外 | 不做：營收、動能、低波動、獲利都已測過 |

沒能讀到：股價操縱偵測（[2026](https://link.springer.com/article/10.1007/s11156-026-01553-2)）、散戶成本的論文（[草稿](https://chingtsechen.com/papers/JMP_draft.pdf)）、現金減資（[2024](https://www.researchgate.net/publication/378425527_Exploring_cash_refund_capital_reduction_in_Taiwan_Empirical_insights_from_bull_and_bear_markets)），以及國圖要輸入驗證碼的碩博士論文。多數只讀到摘要。

第三輪之後又拿學術界整理的約 200 種訊號[逐項對照](plans/2026-12-31-published-signals.md)，補測 28 種，都不採用。

### 補充（2026-12-31 晚上，重新開始自主開發後）
又搜尋 10 多次，找前面沒碰過的方向。只讀到摘要。

| 來源 | 內容 | 判斷 |
|---|---|---|
| [董監改選](https://tdr.lib.ntu.edu.tw/handle/123456789/16731)（臺大，2011～2013 年） | 最後過戶日前 45 個交易日有正的異常報酬，小公司較明顯（[成大](https://thesis.lib.ncku.edu.tw/thesis/detail/45a3afc84e253ff4d8a2448dc7e822f7)也是） | 不做：各公司哪年改選只有公開資訊觀測站有，網站拒絕連線；一年只有一次，就算每檔多 2%，扣掉換股成本也不到 1 個百分點 |
| [訊息面暫停交易](https://nccur.lib.nccu.edu.tw/handle/140.119/119282)（政大，2016～2017 年） | 恢復交易後 2 天內就反應完 | 不做：太短，而且 2016 年才有這個制度 |
| [鎖漲停後的隔日沖](https://tdr.lib.ntu.edu.tw/retrieve/641179a0-5bd4-498d-b692-b713a33ab599/ntu-114-1.pdf)（臺大 2026，2024 年資料） | 漲停後第 1～5 天常回跌 | 不做：可以用來晚幾天買，但決策日剛好漲停的入選股估計只有幾個百分點，一年省不到 0.5 個百分點 |
| 專利：[同技術公司的領先](https://alphaarchitect.com/2019/09/technological-links-and-predictable-returns/)（美國）、[創新效率](https://ir.lib.ncu.edu.tw/handle/987654321/92804)（台灣電子業） | 美國每月 0.7～1.2%（未扣成本） | 先不做：資料網站連不到、要登入；[中國的類似效果](https://www.nsd.pku.edu.cn/pub/chnsd/docs/2026-05/e33303fe754647f08528e3e233bcfe9c.pdf)逐年縮小，同類公司的訊號在台股也多次無效 |
| [政府標案](https://ideas.repec.org/a/eee/ecolet/v252y2025ics0165176525001727.html)（2025） | 得標公司之後較好，主要是大公司 | 先不做：連不到，而且只影響少數公司 |
| [零股成交量](https://ir.lib.ncu.edu.tw/bitstream/987654321/92139/1/index.html)（中央，4 檔 ETF） | 散戶零股買得多時，之後較差 | 不做：2020-10 有盤中零股後習慣改變，抓資料也太慢，理由在[盤後零股](plans/2026-12-31-after-hours-execution.md) |
| 公募基金持股：[反推經理人看好的股票](https://thesis.lib.nccu.edu.tw/detail/2efb2103aca5ffe1769c428efce21da8/)（政大 2026） | 最好的一成年化 19.7%，0050 是 12.2% | 用投信累積買超先試，[不採用](plans/2026-12-31-fund-holdings.md) |
| [集團股的動能](https://sciedupress.com/journal/index.php/ijfr/article/view/9793)（台灣，2016） | 集團與非集團公司沒有差別 | 不做 |
| [公開異常報酬的時機](https://thesis.lib.ncku.edu.tw/thesis/detail/3140b03264087d4832650eb1e57e8152)（成大 2025） | 財報因子在公布後約兩個月再換股較好 | 不做：財報訊號已測過，加進評分後一年最多約 0.3 個百分點 |
| [散戶反著做的異常報酬撐得比較久](https://www.aeaweb.org/conference/2024/program/paper/YeBbitSk)（美國，2023） | 前後兩年仍有超額報酬 | 不做：要散戶逐筆資料；預測 60～240 天也已測過 |
| [供應鏈上下游的領先](https://www.nber.org/system/files/working_papers/w25201/w25201.pdf)（美國） | 有關聯的公司之間股價會慢慢傳過去 | 不做：台灣的供應鏈資料要付費；走勢最像的 15 檔與產業特徵都測過，沒有用 |
| [零股開盤和整股的價差](https://tdr.lib.ntu.edu.tw/handle/123456789/89899)（臺大 2023，2020～2022 年） | 整股開高時零股折價，開低時溢價，散戶逆勢交易 | **檢驗中**：[零股開盤掛限價單](plans/2027-01-01-odd-lot-limit-open.md) |
