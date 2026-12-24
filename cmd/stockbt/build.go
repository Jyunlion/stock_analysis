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
	toText := flags.String("to", time.Now().AddDate(0, 0, -1).Format("2006-01-02"), "結束日期")
	partial := flags.Bool("allow-missing", false, "資料沒下載完也照樣建立")
	verbose := flags.Bool("v", false, "列出每一筆異常")
	if err := flags.Parse(args); err != nil {
		return err
	}
	from, err := market.ParseDate(*fromText)
	if err != nil {
		return err
	}
	to, err := market.ParseDate(*toText)
	if err != nil {
		return err
	}
	ds, coverage, err := archive.Build(source.NewClient(*raw, 0), from, to)
	if err != nil {
		return err
	}
	fmt.Printf("缺少的檔案：每日行情 %d、發行股數 %d、三大法人 %d、月營收 %d\n",
		len(coverage.MissingQuotes), len(coverage.MissingIssued), len(coverage.MissingFlows), len(coverage.MissingRevenues))
	if !coverage.Complete() && !*partial {
		return fmt.Errorf("資料還沒下載完，請先執行 stockbt fetch，或加上 --allow-missing")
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
