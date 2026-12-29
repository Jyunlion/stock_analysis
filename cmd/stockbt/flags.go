package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/jyunlion/stock_analysis/internal/market"
)

var invalidValue = regexp.MustCompile(`^invalid (?:boolean )?value (".*") for (?:flag )?(-[^:]+):`)

func parseFlags(flags *flag.FlagSet, args []string) error {
	flags.SetOutput(io.Discard)
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			flags.SetOutput(os.Stdout)
			fmt.Printf("%s 的參數：\n", flags.Name())
			flags.PrintDefaults()
			return err
		}
		return fmt.Errorf("%s\n用 bin/stockbt %s -h 查看可用的參數", describeFlagError(err), flags.Name())
	}
	if flags.NArg() > 0 {
		return fmt.Errorf("看不懂 %q，參數要寫成「-名稱 值」，開關要寫成「-名稱=false」\n用 bin/stockbt %s -h 查看可用的參數", flags.Arg(0), flags.Name())
	}
	return nil
}

type amount float64

func (a *amount) String() string { return strconv.FormatFloat(float64(*a), 'f', -1, 64) }

func (a *amount) Set(text string) error {
	digits, tenThousands := strings.CutSuffix(strings.ReplaceAll(text, ",", ""), "萬")
	value, err := strconv.ParseFloat(digits, 64)
	if err != nil {
		return errNotAmount
	}
	if tenThousands {
		value *= 10_000
	}
	*a = amount(value)
	return nil
}

var errNotAmount = errors.New("請寫成 300000 或 30萬 這種格式")

func cashFlag(flags *flag.FlagSet, usage string) *amount {
	cash := amount(initialCash)
	flags.Var(&cash, "cash", usage)
	return &cash
}

func describeFlagError(err error) string {
	text := err.Error()
	if name, ok := strings.CutPrefix(text, "flag provided but not defined: "); ok {
		return fmt.Sprintf("沒有 %s 這個參數", name)
	}
	if name, ok := strings.CutPrefix(text, "flag needs an argument: "); ok {
		return fmt.Sprintf("%s 後面少了值", name)
	}
	if parts := invalidValue.FindStringSubmatch(text); parts != nil {
		if strings.HasSuffix(text, errNotAmount.Error()) {
			return fmt.Sprintf("%s 的值 %s 不正確，%s", parts[2], parts[1], errNotAmount)
		}
		return fmt.Sprintf("%s 的值 %s 不正確", parts[2], parts[1])
	}
	return text
}

func unreadable(what, command string, err error) error {
	if !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("讀取%s失敗，請重新執行 %s：%w", what, command, err)
	}
	folder, _ := os.Getwd()
	return fmt.Errorf("在目前的資料夾 %s 找不到%s。\n請先用 cd 切換到專案資料夾再執行；如果還沒有建立%s，請執行 %s", folder, what, what, command)
}

func requireIndustries(ds *market.Dataset) error {
	for _, in := range ds.Instruments {
		if in.Industry != "" {
			return nil
		}
	}
	return errors.New("資料檔沒有產業分類，請執行 bin/stockbt fetch -only industry，再執行 bin/stockbt build")
}

func parseDate(text string) (market.Date, error) {
	date, err := market.ParseDate(text)
	if err != nil {
		return 0, fmt.Errorf("看不懂日期 %q，請寫成 2024-01-31 這種格式", text)
	}
	return date, nil
}

func parseRange(fromText, toText string) (from, to market.Date, err error) {
	if from, err = parseDate(fromText); err != nil {
		return 0, 0, err
	}
	if to, err = parseDate(toText); err != nil {
		return 0, 0, err
	}
	if from > to {
		return 0, 0, fmt.Errorf("起始日期 %s 比結束日期 %s 晚，請改 -from 或 -to", from, to)
	}
	return from, to, nil
}
