# 自主開發紀錄

- 狀態：執行中
- 優先方向：訓練第一版台股選股模型，依走動式回測結果持續改進。券商與真實資金不在這次範圍。
- 擁有者指示（2026-12-25）：做完一輪就直接接下一輪，不要停在等下載、等排程或等 CI，直到擁有者說「結束」。被卡住的需求放到背景，先做別的。

## 排程
- 自動繼續：股票模型自主開發：自動繼續（`trig_01FMCEGnguLddQU8945sB8N7`，每小時）
- 每週研究：股票模型每週研究（`trig_01PqfjZxttSZ8YXsJA5QM3Dh`，每週六 10:09）

## 產品願景
- 目標使用者：擁有者本人，想讓模型替自己操作台股。
- 核心價值：扣除成本後贏過 0050 含息報酬，最大回撤不比 0050 差。
- 主要使用情境：訓練並驗證模型 → 至少 3 個月模擬交易 → 擁有者開戶後自動下單。

## 類別
- 模型與訊號：特徵、訓練、選股
- 風險與投組：持股比重、大盤濾網、交易成本
- 驗證：回測正確性、穩健性、封存測試
- 模擬交易：每日更新資料、產生目標持股、記錄虛擬成交

## 需求清單
| # | 類別 | 類型 | 需求 | 價值 | 成本 | 狀態 | PR |
|---|------|------|------|------|------|------|----|
| 1 | 模型與訊號 | 功能 | 身為投資人，我想要用歷史資料訓練選股模型並逐年走動式驗證，以便知道它有沒有真本事 | 高 | 高 | 完成 | [#2](https://github.com/Jyunlion/stock_analysis/pull/2) |
| 2 | 風險與投組 | 功能 | 身為投資人，我想要在大盤轉弱時自動降低持股，以便最大回撤不比 0050 差 | 高 | 中 | 完成 | [#2](https://github.com/Jyunlion/stock_analysis/pull/2) |
| 3 | 驗證 | 品質 | 身為投資人，我想要看到不同起始時間、成本與亂數種子下的結果，以便確認績效不是運氣 | 高 | 中 | 完成 | [#2](https://github.com/Jyunlion/stock_analysis/pull/2) |
| 4 | 模擬交易 | 功能 | 身為投資人，我想要每週產生目標持股並記錄虛擬成交，以便開戶前先驗證 | 高 | 高 | 完成 | [#4](https://github.com/Jyunlion/stock_analysis/pull/4) |
| 5 | 模型與訊號 | 最佳化 | 身為投資人，我想要更好的特徵與更穩定的模型，以便每年明顯贏過 0050，而不是只多約 1 個百分點 | 高 | 高 | 待辦（獲利、相近股票、外資持股三類新訊號也無效，#8、#13、#20、#36、#37 的新資料也無效；目前沒有其他能取得的新資料） | [#11](https://github.com/Jyunlion/stock_analysis/pull/11) |
| 6 | 模型與訊號 | 最佳化 | 身為投資人，我想要更多模型一起評分，以便結果不受亂數種子影響 | 高 | 低 | 完成 | [#3](https://github.com/Jyunlion/stock_analysis/pull/3) |
| 7 | 風險與投組 | 最佳化 | 身為投資人，我想要降低換股成本，以便成本較高時仍贏過 0050 | 中 | 中 | 完成（降低換股頻率無效，改以閒置現金持有 0050 提高報酬） | [#5](https://github.com/Jyunlion/stock_analysis/pull/5) |
| 10 | 風險與投組 | 最佳化 | 身為投資人，我想要更大的最大回撤餘裕，以便換種子或成本提高時仍不比 0050 差 | 高 | 中 | 暫停（第一輪無效，見 `docs/model.md`；2022～2024 年不宜再看，等 #8 的新期間） | [#6](https://github.com/Jyunlion/stock_analysis/pull/6) |
| 8 | 驗證 | 功能 | 身為投資人，我想要把歷史資料往前補到 2005 年，以便用含金融海嘯的全新期間檢驗策略 | 高 | 高 | 完成（六個版本都未過關，見 `docs/plans/2026-12-25-older-history-check.md`） | [#7](https://github.com/Jyunlion/stock_analysis/pull/7)、[#48](https://github.com/Jyunlion/stock_analysis/pull/48) |
| 11 | 模型與訊號 | 最佳化 | 身為投資人，我想要模型用更多資料學習（更大的選股範圍、更常重新訓練），以便選股更準 | 高 | 中 | 完成（選股範圍不再限市值前 300 大；更常重訓無效） | [#9](https://github.com/Jyunlion/stock_analysis/pull/9) |
| 12 | 風險與投組 | 品質 | 身為投資人，我想要回測的滑價依跳動單位計算，以便成績接近實際能賺到的錢 | 高 | 低 | 完成 | [#10](https://github.com/Jyunlion/stock_analysis/pull/10) |
| 13 | 模型與訊號 | 功能 | 身為投資人，我想要把上櫃股票納入訓練與選股，以便多約 800 檔可學、可挑 | 高 | 高 | 完成（年化多約 2 個百分點，但最大回撤約 37%，不採用；只用來訓練也不採用） | [#32](https://github.com/Jyunlion/stock_analysis/pull/32)、[#65](https://github.com/Jyunlion/stock_analysis/pull/65)、[#67](https://github.com/Jyunlion/stock_analysis/pull/67) |
| 15 | 模擬交易 | 功能 | 身為投資人，我想要 `stockbt paper` 直接列出下一個交易日要買賣哪些股票、各幾股，以便照著做 | 高 | 低 | 完成 | [#15](https://github.com/Jyunlion/stock_analysis/pull/15) |
| 16 | 驗證 | 品質 | 身為投資人，我想要系統依日期套用 2027-07-05 起的新升降單位，以便模擬交易跨過那天也正確 | 高 | 低 | 完成 | [#16](https://github.com/Jyunlion/stock_analysis/pull/16) |
| 17 | 驗證 | 最佳化 | 身為投資人，我想要回測在 20 秒內跑完，以便快速比較 | 中 | 低 | 完成（57 秒 → 13 秒） | [#17](https://github.com/Jyunlion/stock_analysis/pull/17) |
| 18 | 驗證 | 功能 | 身為投資人，我想要看到未來 1 年與 3 年贏過 0050 的估計機率，以便知道要有多少耐心 | 高 | 低 | 完成（1 年約 56%、3 年約 60%） | [#18](https://github.com/Jyunlion/stock_analysis/pull/18) |
| 19 | 驗證 | 功能 | 身為投資人，我想要用 2016 年的模型回測更早的年份，以便資料一到就能照事先寫好的規則檢驗 | 高 | 低 | 完成 | [#19](https://github.com/Jyunlion/stock_analysis/pull/19) |
| 20 | 模型與訊號 | 功能 | 身為投資人，我想要模型參考融資融券餘額，以便多一種和股價不同來源的訊號 | 高 | 中 | 完成（前 30 名超額報酬與投組年化都變差，不採用） | [#62](https://github.com/Jyunlion/stock_analysis/pull/62) |
| 21 | 驗證 | 品質 | 身為第一次使用的投資人，我想要一句話結論與清楚的下一步，以便不誤判成績、不卡住 | 高 | 低 | 完成 | [#20](https://github.com/Jyunlion/stock_analysis/pull/20) |
| 22 | 模擬交易 | 品質 | 身為投資人，我想要從訓練到買賣清單的完整流程有自動測試，以便第一次模擬交易不出錯 | 高 | 低 | 完成 | [#22](https://github.com/Jyunlion/stock_analysis/pull/22) |
| 23 | 模擬交易 | 功能 | 身為投資人，我想要下載被交易所擋下後自動等待再續傳，以便不用守在電腦前 | 中 | 低 | 完成 | [#23](https://github.com/Jyunlion/stock_analysis/pull/23) |
| 24 | 模擬交易 | 錯誤 | 身為投資人，我想要當晚執行就拿到當天資料，並用一個指令完成每週步驟，以便週一就能開始模擬 | 高 | 低 | 完成（下載部分等 12-28 第一次實際執行） | [#25](https://github.com/Jyunlion/stock_analysis/pull/25) |
| 25 | 模擬交易 | 功能 | 身為投資人，我想要看到模型為什麼選這檔股票，以便判斷合不合理 | 中 | 低 | 完成 | [#27](https://github.com/Jyunlion/stock_analysis/pull/27) |
| 26 | 風險與投組 | 最佳化 | 身為投資人，我想要大盤轉弱時不必賣股票也能避險，以便少付成本、保留選股優勢 | 高 | 低 | 完成（報酬變好但最大回撤略差於 0050，不採用） | [#28](https://github.com/Jyunlion/stock_analysis/pull/28) |
| 27 | 風險與投組 | 最佳化 | 身為投資人，我想要在收盤時就成交，以便不被隔夜跳空吃掉優勢 | 高 | 中 | 完成（收盤前沒有當晚公布的資料，沒有差別，不採用） | [#29](https://github.com/Jyunlion/stock_analysis/pull/29) |
| 28 | 模型與訊號 | 最佳化 | 身為投資人，我想要模型也學過 2008～2012 年的市場，以便遇到大跌時更可靠 | 高 | 低 | 完成（不採用，多出的報酬是換股日運氣，見 `docs/plans/2026-12-25-longer-training-history.md`） | [#49](https://github.com/Jyunlion/stock_analysis/pull/49) |
| 29 | 模擬交易 | 功能 | 身為投資人，我想要報告先告訴我這週輸贏、要不要動作、下次哪天執行，並對照每週與 0050 的差距，以便下班後幾分鐘看完 | 高 | 低 | 完成 | [#37](https://github.com/Jyunlion/stock_analysis/pull/37)、[#38](https://github.com/Jyunlion/stock_analysis/pull/38) |
| 30 | 風險與投組 | 最佳化 | 身為投資人，我想要月營收一公布就換股，以便不讓最重要的訊號放到週末 | 高 | 低 | 完成（年化差距在雜訊內、最大回撤變差，不採用） | [#39](https://github.com/Jyunlion/stock_analysis/pull/39) |
| 31 | 驗證 | 品質 | 身為投資人，我想要回測計入零股比整張多付的價差，並能換成自己的資金規模，以便知道實際能賺多少 | 高 | 低 | 完成（零股每次多付約 0.04%～0.09%，滑價假設大致已涵蓋，預設不加；只抽查一天） | [#40](https://github.com/Jyunlion/stock_analysis/pull/40)、[#64](https://github.com/Jyunlion/stock_analysis/pull/64) |
| 32 | 風險與投組 | 最佳化 | 身為投資人，我想要多持有一點 0050，以便回撤更小、成本更低 | 高 | 低 | 完成（2008～2012 年也未過關，不採用） | [#41](https://github.com/Jyunlion/stock_analysis/pull/41) |
| 33 | 模型與訊號 | 最佳化 | 身為投資人，我想要把文獻中有依據的策略融進模型，以便多幾個有理論支持的優勢來源 | 高 | 中 | 進行中（由「研究文獻策略並應用到選股模型」討論串負責；第一輪依持股波動減碼在 2022～2024 年失敗，不採用） | [#43](https://github.com/Jyunlion/stock_analysis/pull/43) |
| 34 | 模型與訊號 | 功能 | 身為投資人，我想要模型參考股價淨值比與產業分類，以便多出價值與產業動能訊號 | 中 | 中 | 完成（產業特徵與每個產業最多 3 檔都不採用；股價淨值比改由 #36 處理） | [#45](https://github.com/Jyunlion/stock_analysis/pull/45) |
| 14 | 驗證 | 品質 | 身為投資人，我想要報表直接說出哪幾年輸、最近幾年如何，並在打錯參數時提醒我，以便不被「過關」兩個字誤導 | 高 | 中 | 完成 | [#12](https://github.com/Jyunlion/stock_analysis/pull/12) |
| 35 | 風險與投組 | 最佳化 | 身為投資人，我想要成績不受剛好星期幾換股影響，以便相信回測數字 | 高 | 中 | 完成（分 5 批、每天換一批，2008～2012 年也未過關，不採用；之後比較模型時用它降低雜訊，見 `docs/plans/2026-12-25-staggered-rebalance.md`） | [#47](https://github.com/Jyunlion/stock_analysis/pull/47) |
| 36 | 模型與訊號 | 功能 | 身為投資人，我想要模型參考公司淨值與獲利能力，以便多出和股價、營收不同來源的訊號 | 高 | 中 | 完成（前 30 名超額報酬與投組年化都變差，不採用） | [#56](https://github.com/Jyunlion/stock_analysis/pull/56) |
| 37 | 模型與訊號 | 功能 | 身為投資人，我想要模型參考成交筆數與收盤掛單，以便多出現有資料裡還沒用過的訊號 | 中 | 低 | 完成（選股略準，但投組報酬沒有增加，不採用） | [#53](https://github.com/Jyunlion/stock_analysis/pull/53) |
| 38 | 模擬交易 | 功能 | 身為投資人，我想要證交所擋下連線時改用 FinMind 更新，以便當週的模擬交易報告不會中斷 | 高 | 中 | 完成 | [#71](https://github.com/Jyunlion/stock_analysis/pull/71) |
| 39 | 驗證 | 品質 | 身為投資人，我想要知道模型的優勢是否只來自成交清淡的股票，以便判斷資金放大後能不能依賴它 | 高 | 低 | 完成（成交 1 億元以上的股票仍有優勢，但約少三分之一） | [#67](https://github.com/Jyunlion/stock_analysis/pull/67) |
| 40 | 驗證 | 品質 | 身為投資人，我想要用從未看過的封存期間檢驗策略一次，以便決定要不要投入真錢 | 高 | 低 | 完成（未過關：年化 23.2%、最大回撤 45.9%，0050 是 38.2%、27.5%） | [#68](https://github.com/Jyunlion/stock_analysis/pull/68)、[#70](https://github.com/Jyunlion/stock_analysis/pull/70) |
| 41 | 驗證 | 品質 | 身為投資人，我想要在報表上直接看到封存檢驗沒有過關，以便不會只看到「過關」就投入真錢 | 高 | 低 | 完成 | [#73](https://github.com/Jyunlion/stock_analysis/pull/73) |
| 42 | 風險與投組 | 功能 | 身為投資人，我想要大盤強時用正 2 ETF 放大曝險、弱時降低，以便不靠選股也能贏過 0050 | 高 | 中 | 完成（9 種都未過關，不採用） | [#74](https://github.com/Jyunlion/stock_analysis/pull/74) |
| 43 | 模型與訊號 | 功能 | 身為投資人，我想要試除息、借券賣出與處置股三種新的波段來源，以便找到成本扣掉後仍有的優勢 | 高 | 高 | 完成（都不採用；處置股差一項條件，改列觀察） | [#75](https://github.com/Jyunlion/stock_analysis/pull/75) |
| 44 | 模擬交易 | 功能 | 身為投資人，我想要每週報告另外觀察處置股做法，以便用沒看過的新資料判斷它有沒有用 | 高 | 低 | 完成（2027-06-28 以後且滿 40 次交易才判斷） | [#75](https://github.com/Jyunlion/stock_analysis/pull/75) |
| 45 | 模型與訊號 | 功能 | 身為投資人，我想要試公司宣告買回庫藏股等固定時點的波段，以便多一種和股價不同來源的訊號 | 中 | 中 | 進行中（季底作帳等 4 種不採用；庫藏股規則已寫好，等證交所恢復連線） | [#76](https://github.com/Jyunlion/stock_analysis/pull/76) |
| 46 | 驗證 | 功能 | 身為投資人，我想要用沒看過的上櫃股票以相同規則再驗一次處置股，以便知道它是不是剛好 | 高 | 低 | 完成（每次交易的優勢重現，但投組回撤略差於 0050，不採用） | [#77](https://github.com/Jyunlion/stock_analysis/pull/77) |
| 47 | 模擬交易 | 品質 | 身為第一次使用的投資人，我想要每週報告先說累計輸贏、成本對得起來、錯誤訊息能直接照做，以便第一次模擬不誤會 | 高 | 低 | 完成 | [#78](https://github.com/Jyunlion/stock_analysis/pull/78) |
| 48 | 驗證 | 品質 | 身為投資人，我想要知道模型為什麼輸給 0050、各原因占多少，以便改進有根據 | 高 | 低 | 完成（只押 10 檔同類飆股與成本吃掉選股優勢） | [#79](https://github.com/Jyunlion/stock_analysis/pull/79) |
| 49 | 風險與投組 | 功能 | 身為投資人，我想要試「分散持股、少換股」的做法，以便回應檢討找到的弱點 | 高 | 中 | 完成（年化都贏，但回撤比 0050 差，不採用） | [#80](https://github.com/Jyunlion/stock_analysis/pull/80) |
| 50 | 模型與訊號 | 功能 | 身為投資人，我想要在指數基金買進新成分股之前先買，以便賺到事先知道的買盤 | 中 | 低 | 完成（優勢不穩定，不採用） | [#81](https://github.com/Jyunlion/stock_analysis/pull/81) |
| 51 | 風險與投組 | 最佳化 | 身為投資人，我想要更好的下單時點，以便少付成本 | 中 | 低 | 完成（四種都比開盤差，不採用） | [#82](https://github.com/Jyunlion/stock_analysis/pull/82) |
| 52 | 風險與投組 | 功能 | 身為投資人，我想要依市況自動換策略，以便不是同一套用好幾年 | 高 | 中 | 完成（三套都輸給不切換，不採用） | [#83](https://github.com/Jyunlion/stock_analysis/pull/83) |
| 53 | 模型與訊號 | 功能 | 身為投資人，我想要選股模型自己看得到市況，以便不同情況挑不同的股票，又不必整批換股 | 高 | 中 | 完成（市況特徵通過再驗證，列入觀察） | [#86](https://github.com/Jyunlion/stock_analysis/pull/86) |
| 54 | 風險與投組 | 功能 | 身為投資人，我想要在台股不好時把錢移到美股、黃金等 ETF，以便不是只能減碼 | 高 | 中 | 完成（回撤小但年化輸 0050，不採用） | [#84](https://github.com/Jyunlion/stock_analysis/pull/84) |
| 55 | 模型與訊號 | 功能 | 身為投資人，我想要在不同市況換不同的選股風格，以便大盤風格改變時不會一直用同一套 | 高 | 中 | 完成（沒有風格明確勝過現行模型，不採用） | [#85](https://github.com/Jyunlion/stock_analysis/pull/85) |
| 56 | 模擬交易 | 功能 | 身為投資人，我想要每週報告並列看得到市況的新版模型，以便用新資料判斷該不該換 | 高 | 中 | 完成（2027-12 判斷） | [#87](https://github.com/Jyunlion/stock_analysis/pull/87) |
| 57 | 模型與訊號 | 功能 | 身為投資人，我想要確認新版模型在現行版失敗的 2009～2012 年是否可靠，以便知道它是不是真的比較好 | 高 | 低 | 完成（過關但回撤只贏一點；放寬到 30 檔不採用） | [#88](https://github.com/Jyunlion/stock_analysis/pull/88) |
| 58 | 回測引擎 | 修正 | 身為投資人，我想要新版模型的回測顯示自己的紀錄，以便不會看到現行版的結論 | 中 | 低 | 完成 | [#89](https://github.com/Jyunlion/stock_analysis/pull/89) |
| 59 | 驗證 | 功能 | 身為投資人，我想要用假市況對照新版模型，以便知道進步是不是真的來自市況 | 高 | 中 | 完成（19 次假市況都不如正確市況；上櫃股票也支持，但近年沒有進步） | [#94](https://github.com/Jyunlion/stock_analysis/pull/94) |
| 60 | 風險與投組 | 功能 | 身為投資人，我想要新版模型搭配處置股，以便獲利來源不只一種 | 高 | 低 | 完成（成本加倍後輸 0050，不採用） | [#90](https://github.com/Jyunlion/stock_analysis/pull/90) |
| 61 | 風險與投組 | 功能 | 身為投資人，我想要模型沒把握時少買股票，以便比重能隨情況調整 | 高 | 低 | 完成（證據不足，不採用） | [#91](https://github.com/Jyunlion/stock_analysis/pull/91) |
| 62 | 模型與訊號 | 功能 | 身為投資人，我想要新版模型多學幾種市況，以便遇到大跌時判斷更可靠 | 高 | 中 | 完成（一段變好、一段變差，不採用） | [#96](https://github.com/Jyunlion/stock_analysis/pull/96) |
| 63 | 風險與投組 | 功能 | 身為投資人，我想要避開走勢太像的股票，以便不會全部一起跌 | 高 | 低 | 完成（回撤幾乎沒變小，不採用） | [#92](https://github.com/Jyunlion/stock_analysis/pull/92) |
| 64 | 風險與投組 | 功能 | 身為投資人，我想要個股跌太多時自動停損，以便不用等到週末才處理 | 高 | 低 | 完成（報酬變少、回撤沒變小，不採用） | [#93](https://github.com/Jyunlion/stock_analysis/pull/93) |
| 65 | 模擬交易 | 功能 | 身為投資人，我想要知道怎樣才會換成新版，也能自己比較兩版，以便放心等結果 | 高 | 低 | 完成（第 5 輪使用者測試） | [#95](https://github.com/Jyunlion/stock_analysis/pull/95) |
| 66 | 模型與訊號 | 功能 | 身為投資人，我想要不同訓練年份的模型一起評分，以便不必猜該學多久 | 中 | 低 | 完成（上櫃股票沒有比較準，不採用） | [#97](https://github.com/Jyunlion/stock_analysis/pull/97) |
| 67 | 模型與訊號 | 功能 | 身為投資人，我想要模型自己決定買個股或 0050，以便大型股獨強時不會硬買個股 | 高 | 中 | 完成（事先看不出何時會輸 0050，不採用） | [#98](https://github.com/Jyunlion/stock_analysis/pull/98) |
| 68 | 模型與訊號 | 功能 | 身為投資人，我想要模型也看得到美股半導體、恐慌指數與台幣走勢，以便更早反應國際變化 | 中 | 中 | 完成（只多一點點，分不出是不是運氣，不採用） | [#99](https://github.com/Jyunlion/stock_analysis/pull/99) |
| 69 | 模擬交易 | 功能 | 身為投資人，我想要看到模型的選股能力，並用它判斷換不換版，以便少受運氣影響 | 高 | 低 | 完成 | [#100](https://github.com/Jyunlion/stock_analysis/pull/100) |
| 70 | 模型與訊號 | 功能 | 身為投資人，我想要模型看得到季報（毛利、獲利品質、獲利驚喜），以便多一種和股價、營收不同的資訊 | 高 | 高 | 進行中（先下載資料） | `docs/quarterly-reports` |
| 71 | 風險與投組 | 最佳化 | 身為投資人，我想要模型近一年失準時自動退回 0050，以便少虧 | 高 | 低 | 完成（輸了之後反而贏更多，不採用） | [#101](https://github.com/Jyunlion/stock_analysis/pull/101) |
| 72 | 風險與投組 | 最佳化 | 身為投資人，我想要預期多賺超過成本時才換股，以便少付成本 | 中 | 低 | 完成（一好一壞，不採用） | [#102](https://github.com/Jyunlion/stock_analysis/pull/102) |
| 73 | 模型與訊號 | 功能 | 身為投資人，我想要模型分得出隔夜與盤中的漲跌，以便更準 | 中 | 中 | 完成（前段變差，不採用） | [#103](https://github.com/Jyunlion/stock_analysis/pull/103) |
| 74 | 模擬交易 | 功能 | 身為投資人，我想要知道目前市況讓新版模型偏好什麼股票，以便看懂它怎麼隨市況調整 | 中 | 低 | 進行中（等 CI） | [#104](https://github.com/Jyunlion/stock_analysis/pull/104) |
| 9 | 模擬交易 | 功能 | 身為投資人，我想要每週自動更新資料並記錄模擬交易結果，以便累積至少 3 個月的紀錄 | 高 | 中 | 待辦（步驟與備援都已完成，12-28 收盤後產生第一批買進清單，12-29 成交，之後每週最後一個交易日換股） | [#8](https://github.com/Jyunlion/stock_analysis/pull/8) |

### #5 提高模型優勢
- 驗收條件：
  - [ ] 只用未看過的期間以外的資料比較，每個改動都用多組種子、起始年與換股門檻的平均判斷
  - [x] 調整期間也贏過 0050（2016～2021 年為 22.3% 對 19.6%，來自 [#5](https://github.com/Jyunlion/stock_analysis/pull/5)）
- 已試過的做法見 `docs/model.md`

### #8 補 2005～2012 年資料
- 已確認：每日行情、除權息、上市公司月報索引查得到 2005 年。三大法人從 2012-05-02 才有，減資從 2011 年才有。發行股數與面額變更查得到 2008 年，更早還沒確認。
- 注意：2026-12-25 00:50 左右，證交所對約一半請求回 HTTP 307「安全性考量」，間隔 12 秒也一樣。先停止下載數小時，再以更長間隔小量試；仍被擋就停。01:32 左右小量再試，3 次有 1 次被擋。限速期間繼續做不需要下載的需求。
- 驗收條件：
  - [ ] 先寫下要檢驗的策略版本，再看這段期間的成績
  - [ ] 沒有法人資料的年份不會被當成訊號

### #9 每週模擬交易
- 每週最後一個交易日收盤後更新資料並執行 `stockbt paper`，結果存到專案檔案。
- 模型檔備份在專案檔案的 `data/models-before-2025.gob`。

## 重大決策
| 日期 | 決策 | 理由 | PR |
|------|------|------|----|
| 2026-12-24 | 用 2016～2021 年調整模型，2022～2024 年只拿來確認；2025 年起維持封存 | 避免反覆調整後把運氣當成績 | [#2](https://github.com/Jyunlion/stock_analysis/pull/2) |
| 2026-12-24 | 以 Go 自行實作梯度提升樹，不用 LightGBM | 專案規定只用 Go／Rust，而 Go 沒有成熟的訓練套件；原理相同 | [#2](https://github.com/Jyunlion/stock_analysis/pull/2) |
| 2026-12-24 | 看過 2022～2024 年結果後加入大盤濾網 | 九年合併的最大回撤 36.6%，比 0050 差；加入後為 28.8% | [#2](https://github.com/Jyunlion/stock_analysis/pull/2) |
| 2026-12-25 | 預設改用 60 個模型，成績由 21.1% 降為 19.0% | 15 個模型的成績受種子影響太大，偏幸運 | [#3](https://github.com/Jyunlion/stock_analysis/pull/3) |
| 2026-12-25 | 模擬交易的模型只用 2025 年以前的資料訓練 | 不動到封存期間 | [#4](https://github.com/Jyunlion/stock_analysis/pull/4) |
| 2026-12-25 | 閒置的 20% 現金改持有 0050，持股上限改為 11 檔 | 只看 2016～2021 年決定，四組種子都改善；2022～2024 年確認一致 | [#5](https://github.com/Jyunlion/stock_analysis/pull/5) |
| 2026-12-25 | 取消市值前 300 大的限制，不挑成績最高的「前 600 大」；採用條件先寫好才看 2022～2024 年 | 換一批種子仍較好，且少一個可調參數 | [#9](https://github.com/Jyunlion/stock_analysis/pull/9) |
| 2026-12-25 | 滑價改為 0.1% 或一個跳動單位的較大者 | 低價股的跳動單位常超過 0.1%，原本太樂觀；年化 22.5% → 21.0% | [#10](https://github.com/Jyunlion/stock_analysis/pull/10) |
| 2026-12-25 | 不使用公開資訊觀測站的季財報彙總表 | 缺少後來下市的公司，會偷看未來 | [#11](https://github.com/Jyunlion/stock_analysis/pull/11) |
| 2026-12-25 | 拉長預測天數平均報酬較高，仍依事先寫好的條件放棄 | 2022～2024 年幾乎沒有進步，表示在同一段六年資料上繼續挑設定效果有限；之後優先取得新資料（#8、#13） | [#14](https://github.com/Jyunlion/stock_analysis/pull/14) |
| 2026-12-25 | 新增資料來源 FinMind，補早年行情與上櫃股票 | 證交所反覆限速。擁有者已核准連線；52 檔、11,021 筆重疊資料與證交所完全相同 | [#31](https://github.com/Jyunlion/stock_analysis/pull/31) |
| 2026-12-25 | 「70% 選股、30% 0050」只差一種情境未達條件，仍不採用，改在 2008～2012 年再判定 | 看過結果才放寬條件，等於挑好看的成績 | [#41](https://github.com/Jyunlion/stock_analysis/pull/41) |
| 2026-12-26 | 擁有者同意後解除封存、檢驗一次；未過關，不建議投入真錢 | 能取得的新資料都測完，策略不再改動。判定標準在看結果之前已合併 | [#70](https://github.com/Jyunlion/stock_analysis/pull/70) |

## 批次紀錄
| 批次 | 需求 | PR | 開始 | 開 PR | 合併 | CI 失敗次數 | 備註 |
|------|------|----|------|-------|------|-------------|------|
| 1 | #1、#2、#3 | [#2](https://github.com/Jyunlion/stock_analysis/pull/2) | 12-25 00:01 | 12-25 00:28 | 12-25 00:31 | 0 | 模型過關但優勢小，見 `docs/model.md` |
| 2 | #6 | [#3](https://github.com/Jyunlion/stock_analysis/pull/3) | 12-25 00:32 | 12-25 00:53 | 12-25 00:54 | 0 | #5 第一輪沒有找到穩定改善 |
| 3 | #4 | [#4](https://github.com/Jyunlion/stock_analysis/pull/4) | 12-25 00:53 | 12-25 01:00 | 12-25 01:01 | 0 | |
| 4 | #7 | [#5](https://github.com/Jyunlion/stock_analysis/pull/5) | 12-25 01:25 | 12-25 01:31 | 12-25 01:33 | 0 | 年化 19.0% → 22.2%，最大回撤 29.9% → 32.2% |
| 5 | #10 | [#6](https://github.com/Jyunlion/stock_analysis/pull/6) | 12-25 01:33 | 12-25 01:36 | 12-25 01:36 | — | 市場廣度濾網確認失敗，只合併文件 |
| 6 | #11、#9 步驟文件 | [#8](https://github.com/Jyunlion/stock_analysis/pull/8)、[#9](https://github.com/Jyunlion/stock_analysis/pull/9) | 12-25 01:40 | 12-25 02:23 | 12-25 02:24 | 0 | 最大回撤 32.2% → 27.5%，過關情境 18 → 24 種 |
| 7 | #12 | [#10](https://github.com/Jyunlion/stock_analysis/pull/10) | 12-25 02:24 | 12-25 02:28 | 12-25 02:30 | 0 | 27 種情境有 26 種過關 |
| 8 | #5 | [#11](https://github.com/Jyunlion/stock_analysis/pull/11) | 12-25 02:31 | 12-25 02:50 | 12-25 02:50 | — | 三類新訊號都無效，只合併文件 |
| 9 | #14 | [#12](https://github.com/Jyunlion/stock_analysis/pull/12) | 12-25 02:51 | 12-25 03:04 | 12-25 03:07 | 0 | 第 1 輪使用者測試的 11 個問題全部修正；發現最後三年只有 8 種情境過關 |
| 10 | #8 | [#13](https://github.com/Jyunlion/stock_analysis/pull/13) | 12-25 04:04 | 12-25 04:05 | 12-25 04:06 | 0 | 推算 2011 年以前的減資；下載被擋時自動停止 |
| 11 | #5 | [#14](https://github.com/Jyunlion/stock_analysis/pull/14) | 12-25 04:06 | 12-25 04:48 | 12-25 04:48 | — | 學習目標與預測天數都沒有達到採用條件，只合併文件 |
| 12 | #15、#16、研究 | [#15](https://github.com/Jyunlion/stock_analysis/pull/15)、[#16](https://github.com/Jyunlion/stock_analysis/pull/16) | 12-25 04:48 | 12-25 04:53 | 12-25 04:54 | 0 | 買賣清單、新升降單位、第一次上網研究 |
| 13 | #17 | [#17](https://github.com/Jyunlion/stock_analysis/pull/17) | 12-25 04:58 | 12-25 05:02 | 12-25 05:03 | 0 | 輸出與加速前完全相同 |
| 14 | #18、#19 | [#18](https://github.com/Jyunlion/stock_analysis/pull/18)、[#19](https://github.com/Jyunlion/stock_analysis/pull/19) | 12-25 05:03 | 12-25 05:06 | 12-25 05:07 | 0 | 2008～2012 年檢驗的指令已寫定，還沒看任何成績 |
| 15 | #21 | [#20](https://github.com/Jyunlion/stock_analysis/pull/20) | 12-25 05:07 | 12-25 05:12 | 12-25 05:13 | 0 | 第 2 輪使用者測試的 13 個問題修正 12 個 |
| 16 | #20 計畫、#22 | [#21](https://github.com/Jyunlion/stock_analysis/pull/21)、[#22](https://github.com/Jyunlion/stock_analysis/pull/22) | 12-25 05:13 | 12-25 05:15 | 12-25 05:16 | 0 | 更正第一次模擬交易為 12-28 晚上、12-29 成交 |
| 17 | #23 | [#23](https://github.com/Jyunlion/stock_analysis/pull/23) | 12-25 05:16 | 12-25 05:17 | 12-25 05:18 | 0 | 下載被擋後自動等待 45、90、180 分鐘 |
| 18 | #8、#24 | [#24](https://github.com/Jyunlion/stock_analysis/pull/24)、[#25](https://github.com/Jyunlion/stock_analysis/pull/25) | 12-25 05:42 | 12-25 05:54 | 12-25 05:56 | 0 | 修正當晚拿不到當天資料的錯誤；新增 `stockbt weekly` |
| 19 | #8 決策規則、#25 | [#26](https://github.com/Jyunlion/stock_analysis/pull/26)、[#27](https://github.com/Jyunlion/stock_analysis/pull/27) | 12-25 05:56 | 12-25 05:58 | 12-25 05:59 | 0 | 選股主要靠月營收，其次是股價走勢 |
| 20 | #26 | [#28](https://github.com/Jyunlion/stock_analysis/pull/28) | 12-25 05:59 | 12-25 06:13 | 12-25 06:13 | — | 選股能力穩定，優勢流失在成本與大盤濾網；只合併文件 |
| 21 | #27 | [#29](https://github.com/Jyunlion/stock_analysis/pull/29) | 12-25 07:03 | 12-25 07:08 | 12-25 07:08 | — | 只合併文件 |
| 22 | #28 計畫 | [#30](https://github.com/Jyunlion/stock_analysis/pull/30) | 12-25 08:00 | 12-25 08:04 | 12-25 08:04 | — | 只合併文件 |
| 23 | #8、#13 | [#31](https://github.com/Jyunlion/stock_analysis/pull/31)、[#32](https://github.com/Jyunlion/stock_analysis/pull/32) | 12-25 09:41 | 12-25 09:45 | 12-25 09:55 | 0 | 新資料來源 FinMind，解開早年資料與上櫃股票的卡關 |
| 24 | #13 比較基準、#8 | [#33](https://github.com/Jyunlion/stock_analysis/pull/33)、[#34](https://github.com/Jyunlion/stock_analysis/pull/34) | 12-25 09:56 | 12-25 10:05 | 12-25 10:07 | 0 | 換一批種子後最大回撤 28.9%，略差於 0050；早年發行股數改用 FinMind |
| 25 | #13、#8 | [#35](https://github.com/Jyunlion/stock_analysis/pull/35)、[#36](https://github.com/Jyunlion/stock_analysis/pull/36) | 12-25 10:16 | 12-25 10:17 | 12-25 11:34 | 0 | 減少上櫃請求數；額度用完時等待而不是略過 |
| 26 | #29 | [#37](https://github.com/Jyunlion/stock_analysis/pull/37)、[#38](https://github.com/Jyunlion/stock_analysis/pull/38) | 12-25 12:35 | 12-25 12:43 | 12-25 12:52 | 0 | 第 3 輪使用者測試的 9 個問題全部修正 |
| 27 | #30 | [#39](https://github.com/Jyunlion/stock_analysis/pull/39) | 12-25 12:55 | 12-25 13:00 | 12-25 13:00 | — | 只合併文件 |
| 28 | #31 | [#40](https://github.com/Jyunlion/stock_analysis/pull/40) | 12-25 12:59 | 12-25 13:38 | 12-25 13:40 | 0 | 零股每多付 0.1%，年化約少 0.5～1 個百分點 |
| 29 | #32 | [#41](https://github.com/Jyunlion/stock_analysis/pull/41) | 12-25 13:48 | 12-25 13:52 | 12-25 13:55 | 0 | 2016～2021 年 30 種情境全部過關，但穩健性檢查 25 種，未達 26 種 |
| 30 | #8 備份、#13 下載加速 | [#42](https://github.com/Jyunlion/stock_analysis/pull/42)、[#44](https://github.com/Jyunlion/stock_analysis/pull/44) | 12-25 14:10 | 12-25 15:11 | 12-25 16:02 | 0 | 更正備份還原順序；有 token 時每小時 600 次 |
| 31 | #34 產業分類、亂數對照組 | [#45](https://github.com/Jyunlion/stock_analysis/pull/45)、[#46](https://github.com/Jyunlion/stock_analysis/pull/46) | 12-25 16:07 | 12-25 16:26 | 12-25 16:28 | 0 | 每個產業最多 3 檔通過條件，但旁邊的設定不支持，預設不變 |
| 32 | #35 | [#47](https://github.com/Jyunlion/stock_analysis/pull/47) | 12-25 17:02 | 12-25 17:08 | 12-25 17:10 | 0 | 換股日的運氣就能讓年化差 10 個百分點 |
| 33 | #8、#28 | [#48](https://github.com/Jyunlion/stock_analysis/pull/48)、[#49](https://github.com/Jyunlion/stock_analysis/pull/49)、[#50](https://github.com/Jyunlion/stock_analysis/pull/50)、[#51](https://github.com/Jyunlion/stock_analysis/pull/51) | 12-25 18:35 | 12-25 18:41 | 12-25 19:03 | 0 | 2008～2012 年檢驗六個版本都未過關，停止微調，改測新資料 |
| 34 | #37 | [#52](https://github.com/Jyunlion/stock_analysis/pull/52)、[#53](https://github.com/Jyunlion/stock_analysis/pull/53) | 12-25 19:05 | 12-25 19:40 | 12-25 19:40 | — | 只合併文件。成交結構訊號不採用；整張的滑價假設沒有低估；FinMind token 已生效 |
| 35 | #36 | [#54](https://github.com/Jyunlion/stock_analysis/pull/54)、[#55](https://github.com/Jyunlion/stock_analysis/pull/55)、[#56](https://github.com/Jyunlion/stock_analysis/pull/56) | 12-25 21:07 | 12-25 22:25 | 12-25 22:25 | — | 只合併文件。淨值訊號不採用；採用門檻改為勝過分批換股的亂數對照組 |
| 36 | #20 | [#62](https://github.com/Jyunlion/stock_analysis/pull/62) | 12-26 00:30 | 12-26 00:50 | 12-26 00:50 | — | 只合併文件。融資融券訊號不採用；三組新訊號只有成交結構有資訊，不做合併檢驗 |
| 37 | #31、模擬對照組 | [#63](https://github.com/Jyunlion/stock_analysis/pull/63)、[#64](https://github.com/Jyunlion/stock_analysis/pull/64) | 12-26 00:55 | 12-26 06:05 | 12-26 06:05 | — | 只合併文件。登記「現行＋排序網路」當模擬對照組；零股價差比預期小 |
| 38 | #13、#39、研究 | [#65](https://github.com/Jyunlion/stock_analysis/pull/65)、[#66](https://github.com/Jyunlion/stock_analysis/pull/66)、[#67](https://github.com/Jyunlion/stock_analysis/pull/67) | 12-26 10:20 | 12-26 10:43 | 12-26 10:43 | — | 上櫃股票不採用；修正上櫃早期減資；每週研究 |
| 39 | #40 | [#68](https://github.com/Jyunlion/stock_analysis/pull/68)、[#69](https://github.com/Jyunlion/stock_analysis/pull/69)、[#70](https://github.com/Jyunlion/stock_analysis/pull/70) | 12-26 11:37 | 12-26 11:53 | 12-26 11:56 | 0 | 封存期間檢驗，未過關 |
| 40 | #38 | [#71](https://github.com/Jyunlion/stock_analysis/pull/71) | 12-26 12:06 | 12-26 13:10 | 12-26 13:10 | 0 | 證交所擋下連線時每週報告改用 FinMind；資料沒更新完就不列清單 |
| 41 | #38 補修 | [#72](https://github.com/Jyunlion/stock_analysis/pull/72) | 12-26 13:11 | 12-26 13:16 | 12-26 13:16 | 0 | 停牌中的股票不再被當成已下市；備援演練時漏看，合併後覆核才發現 |
| 42 | #41 | [#73](https://github.com/Jyunlion/stock_analysis/pull/73) | 12-26 14:03 | 12-26 14:07 | 12-26 14:07 | 0 | 報表列出沒看過的期間沒有過關；停牌持股註明沿用前次收盤價 |
| 43 | #42 | [#74](https://github.com/Jyunlion/stock_analysis/pull/74) | 12-26 14:08 | 12-26 14:17 | 12-26 14:18 | — | 只合併文件。槓桿曝險不採用 |
| 44 | #43、#44 | [#75](https://github.com/Jyunlion/stock_analysis/pull/75) | 12-26 14:20 | 12-26 16:55 | 12-26 16:57 | 0 | 除息、借券、處置股都不採用；處置股放進每週報告觀察 |
| 45 | #45 | [#76](https://github.com/Jyunlion/stock_analysis/pull/76) | 12-26 16:58 | 12-26 18:06 | 12-26 18:06 | — | 只合併文件。季底作帳、融券回補、減資恢復買賣、月底月初都不採用 |
| 46 | #46 | [#77](https://github.com/Jyunlion/stock_analysis/pull/77) | 12-26 21:08 | 12-26 21:17 | 12-26 21:17 | — | 只合併文件。上櫃處置股支持上市結果，投組不採用 |
| 47 | #47 | [#78](https://github.com/Jyunlion/stock_analysis/pull/78) | 12-26 22:04 | 12-26 22:09 | 12-26 22:12 | 0 | 第 4 輪使用者測試的 9 個問題全部處理 |
| 48 | #48 | [#79](https://github.com/Jyunlion/stock_analysis/pull/79) | 12-26 22:08 | 12-26 22:14 | 12-26 22:14 | — | 只合併文件。逐項拆解輸給 0050 的原因 |
| 49 | #49 | [#80](https://github.com/Jyunlion/stock_analysis/pull/80) | 12-26 22:15 | 12-26 22:16 | 12-26 22:16 | — | 只合併文件。規則先提交才看成績，不符合條件 |
| 50 | #50 | [#81](https://github.com/Jyunlion/stock_analysis/pull/81) | 12-26 22:17 | 12-26 22:18 | 12-26 22:18 | — | 只合併文件。規則先提交才看成績，不符合條件 |
| 51 | #51 | [#82](https://github.com/Jyunlion/stock_analysis/pull/82) | 12-27 00:01 | 12-27 00:09 | 12-27 00:09 | — | 只合併文件。中間因我停下而空了約 1 小時 40 分，自動繼續改為每小時 |
| 52 | #52 | [#83](https://github.com/Jyunlion/stock_analysis/pull/83) | 12-27 00:04 | 12-27 00:11 | 12-27 00:11 | — | 只合併文件。依擁有者「要有靈活性」的指示優先做 |
| 53 | #54 | [#84](https://github.com/Jyunlion/stock_analysis/pull/84) | 12-27 00:14 | 12-27 00:16 | 12-27 00:16 | — | 只合併文件。和 #53 的模型訓練同時進行 |
| 54 | #55 | [#85](https://github.com/Jyunlion/stock_analysis/pull/85) | 12-27 00:17 | 12-27 00:19 | 12-27 00:19 | — | 只合併文件。後半段資料依規則沒有打開 |
| 55 | #53 | [#86](https://github.com/Jyunlion/stock_analysis/pull/86) | 12-27 00:10 | 12-27 00:52 | 12-27 00:52 | — | 只合併文件。訓練 10 個模型約 25 分鐘 |
| 56 | #56 | [#87](https://github.com/Jyunlion/stock_analysis/pull/87) | 12-27 00:52 | 12-27 00:54 | 12-27 01:01 | 0 | 正式程式和實驗的模型逐一相同 |
| 57 | #57 | [#88](https://github.com/Jyunlion/stock_analysis/pull/88) | 12-27 01:02 | 12-27 01:11 | 12-27 01:11 | — | 只合併文件 |
| 58 | #58 | [#89](https://github.com/Jyunlion/stock_analysis/pull/89) | 12-27 01:11 | 12-27 01:12 | 12-27 01:14 | 0 | 修正新版模型回測時顯示現行版紀錄 |
| 59 | #60 | [#90](https://github.com/Jyunlion/stock_analysis/pull/90) | 12-27 01:18 | 12-27 01:24 | 12-27 01:24 | — | 只合併文件 |
| 60 | #61 | [#91](https://github.com/Jyunlion/stock_analysis/pull/91) | 12-27 01:25 | 12-27 01:26 | 12-27 01:26 | — | 只合併文件。第一關沒過就停止 |
| 61 | #63 | [#92](https://github.com/Jyunlion/stock_analysis/pull/92) | 12-27 01:28 | 12-27 01:35 | 12-27 01:35 | — | 只合併文件 |
| 62 | #64 | [#93](https://github.com/Jyunlion/stock_analysis/pull/93) | 12-27 01:35 | 12-27 01:42 | 12-27 01:42 | — | 只合併文件 |
| 63 | #59 | [#94](https://github.com/Jyunlion/stock_analysis/pull/94) | 12-27 01:12 | 12-27 01:53 | 12-27 01:53 | — | 只合併文件。重新訓練 21 次約 40 分鐘 |
| 64 | #65 | [#95](https://github.com/Jyunlion/stock_analysis/pull/95) | 12-27 01:59 | 12-27 02:03 | 12-27 02:05 | 0 | 第 5 輪使用者測試的 9 個問題，8 個處理、1 個部分處理 |
| 65 | #62 | [#96](https://github.com/Jyunlion/stock_analysis/pull/96) | 12-27 01:27 | 12-27 02:23 | 12-27 02:23 | — | 只合併文件。訓練 20 分鐘 |
| 66 | #66 | [#97](https://github.com/Jyunlion/stock_analysis/pull/97) | 12-27 02:24 | 12-27 02:42 | 12-27 02:42 | — | 只合併文件 |
| 67 | #67 | [#98](https://github.com/Jyunlion/stock_analysis/pull/98) | 12-27 02:05 | 12-27 02:48 | 12-27 02:48 | — | 只合併文件。訓練約 27 分鐘 |
| 68 | #68 | [#99](https://github.com/Jyunlion/stock_analysis/pull/99) | 12-27 02:48 | 12-27 03:07 | 12-27 03:07 | — | 只合併文件。第一關沒過就停止 |
| 69 | #69 | [#100](https://github.com/Jyunlion/stock_analysis/pull/100) | 12-27 03:08 | 12-27 03:14 | 12-27 03:18 | 0 | 原本的換版條件太看運氣，在新資料出現前更正 |
| 70 | #71 | [#101](https://github.com/Jyunlion/stock_analysis/pull/101) | 12-27 03:19 | 12-27 03:20 | 12-27 03:20 | — | 只合併文件。第一關沒過就停止 |
| 71 | #72 | [#102](https://github.com/Jyunlion/stock_analysis/pull/102) | 12-27 03:21 | 12-27 03:24 | 12-27 03:25 | — | 只合併文件。第一關沒過就停止 |
| 72 | #73 | [#103](https://github.com/Jyunlion/stock_analysis/pull/103) | 12-27 03:25 | 12-27 03:41 | 12-27 03:41 | — | 只合併文件。第一關沒過就停止；另記下不能用的付費資料 |

## 需要你處理
- 目前沒有。研究方向由 AI 自行決定、事後回報（擁有者 2026-12-26 表示不必再問）。
- 不急：未來開戶時，優先選電子下單折扣高、零股每筆最低 1 元的券商。手續費 2.8 折約讓年化多 1.4 個百分點，整理見 `docs/research-updates.md`。

## 提案（未實作）
- 無
