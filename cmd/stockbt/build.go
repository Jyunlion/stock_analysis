package main

import (
	"flag"
	"fmt"
	"time"

	"github.com/jyunlion/stock_analysis/internal/archive"
	"github.com/jyunlion/stock_analysis/internal/market"
	"github.com/jyunlion/stock_analysis/internal/source"
)

const defaultDataset = "data/dataset.gob"

func build(args []string) error {
	flags := flag.NewFlagSet("build", flag.ContinueOnError)
	raw := flags.String("raw", "data/raw", "原始資料資料夾")
	output := flags.String("out", defaultDataset, "輸出的資料檔")
	fromText := flags.String("from", firstDate, "起始日期")
	toText := flags.String("to", latestCompleteDay(time.Now()).String(), "結束日期，預設是資料已經完整的最近一天")
	partial := flags.Bool("allow-missing", false, "資料沒下載完也照樣建立")
	otc := flags.Bool("otc", false, "加入上櫃股票，要先執行 stockbt fetch -only otc")
	valuation := flags.Bool("valuation", false, "加入淨值與獲利，要先執行 stockbt fetch -only valuation")
	margin := flags.Bool("margin", false, "加入融資融券，要先執行 stockbt fetch -only margin")
	verbose := flags.Bool("v", false, "列出每一筆異常")
	if err := parseFlags(flags, args); err != nil {
		return err
	}
	from, to, err := parseRange(*fromText, *toText)
	if err != nil {
		return err
	}
	reader := source.NewClient(*raw, 0)
	ds, coverage, err := archive.Build(reader, from, to)
	if err != nil {
		return err
	}
	fmt.Printf("缺少的檔案：每日行情 %d、發行股數 %d、三大法人 %d、月營收 %d\n",
		len(coverage.MissingQuotes), len(coverage.MissingIssued), len(coverage.MissingFlows), len(coverage.MissingRevenues))
	if len(coverage.FilledQuotes)+len(coverage.MissingHistories) > 0 {
		fmt.Printf("每日行情改用 FinMind 逐檔資料補上：%d 天，還沒下載的股票 %d 檔\n", len(coverage.FilledQuotes), len(coverage.MissingHistories))
	}
	if len(coverage.FilledIssued) > 0 {
		fmt.Printf("發行股數改用 FinMind 逐檔資料補上：%d 週\n", len(coverage.FilledIssued))
	}
	if !coverage.Complete() && !*partial {
		return fmt.Errorf("資料還沒下載完，請先執行 stockbt fetch，或加上 --allow-missing")
	}
	if *otc {
		if err := addOTC(ds, reader, *partial); err != nil {
			return err
		}
	}
	if *valuation {
		missing, err := archive.AddValuations(ds, reader)
		if err != nil {
			return err
		}
		fmt.Printf("淨值與獲利：還沒下載的股票 %d 檔\n", len(missing))
		if len(missing) > 0 && !*partial {
			return fmt.Errorf("淨值與獲利還沒下載完，請先執行 stockbt fetch -only valuation，或加上 --allow-missing")
		}
	}
	if *margin {
		missing, err := archive.AddMargins(ds, reader)
		if err != nil {
			return err
		}
		fmt.Printf("融資融券：還沒下載的股票 %d 檔\n", len(missing))
		if len(missing) > 0 && !*partial {
			return fmt.Errorf("融資融券還沒下載完，請先執行 stockbt fetch -only margin，或加上 --allow-missing")
		}
	}
	printAudit(archive.Inspect(ds), ds, *verbose)
	return archive.Save(*output, ds)
}

func printAudit(audit archive.Audit, ds *market.Dataset, verbose bool) {
	fmt.Printf("期間：%s ～ %s，共 %d 個交易日\n", ds.Days[0], ds.Days[len(ds.Days)-1], len(ds.Days))
	fmt.Printf("股票：%d 檔，其中 %d 檔已下市\n", audit.Instruments, audit.Delisted)
	fmt.Printf("超過漲跌幅限制且沒有除權息或減資紀錄：%d 筆\n", len(audit.UnexplainedJumps))
	fmt.Printf("停牌或無成交後跳空：%d 筆\n", len(audit.JumpsAfterHalt))
	fmt.Printf("除權息前收盤價與行情不符：%d 筆\n", len(audit.MismatchedActions))
	fmt.Printf("沒有發行股數：%d 檔\n", len(audit.MissingShareCounts))
	if !verbose {
		return
	}
	for _, item := range audit.UnexplainedJumps {
		fmt.Printf("  漲跌異常 %s %s：%.2f → %.2f\n", item.Date, item.Code, item.Expected, item.Actual)
	}
	for _, item := range audit.JumpsAfterHalt {
		fmt.Printf("  停牌後跳空 %s %s：%.2f → %.2f\n", item.Date, item.Code, item.Expected, item.Actual)
	}
	for _, item := range audit.MismatchedActions {
		fmt.Printf("  參考價不符 %s %s：行情 %.2f，除權息表 %.2f\n", item.Date, item.Code, item.Expected, item.Actual)
	}
}
