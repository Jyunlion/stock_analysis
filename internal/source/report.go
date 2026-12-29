package source

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"

	"github.com/extrame/xls"
)

const (
	reportColumnCode    = 0
	reportColumnAmount  = 2
	reportColumnYearAgo = 4
	reportHeaderRows    = 12
	reportMinCompanies  = 500
)

var (
	reportCompany = regexp.MustCompile(`^(\d{4})\s+\S`)
	reportFile    = regexp.MustCompile(`url=(/staticFiles/[\w./]+\.zip)`)
)

func ParseReportIndex(body []byte) (map[int]string, error) {
	parsed, err := decodeTable(body, "報表名稱")
	if err != nil {
		return nil, err
	}
	for _, row := range parsed.Data {
		if text(row, 0) != "國內上市公司營業收入彙總表" {
			continue
		}
		paths := map[int]string{}
		for month := 1; month <= 12; month++ {
			if match := reportFile.FindStringSubmatch(text(row, month)); match != nil {
				paths[month] = match[1]
			}
		}
		return paths, nil
	}
	return nil, fmt.Errorf("%w: revenue report missing from index", ErrNoData)
}

func ParseRevenueReport(body []byte, month int) (rows []RevenueRow, err error) {
	defer func() {
		if cause := recover(); cause != nil {
			rows, err = nil, fmt.Errorf("read spreadsheet: %v", cause)
		}
	}()
	sheet, err := openReport(body)
	if err != nil {
		return nil, err
	}
	title := time.Date(month/100, time.Month(month%100), 1, 0, 0, 0, 0, time.UTC).Format("January 2006")
	titled := false
	for index := 0; index <= int(sheet.MaxRow); index++ {
		row := sheet.Row(index)
		if row == nil {
			continue
		}
		if index < reportHeaderRows {
			for column := 0; column <= row.LastCol(); column++ {
				titled = titled || strings.EqualFold(strings.Join(strings.Fields(row.Col(column)), " "), title)
			}
		}
		match := reportCompany.FindStringSubmatch(strings.TrimSpace(row.Col(reportColumnCode)))
		if match == nil {
			continue
		}
		amount, amountErr := reportNumber(row.Col(reportColumnAmount))
		yearAgo, yearAgoErr := reportNumber(row.Col(reportColumnYearAgo))
		if err := errors.Join(amountErr, yearAgoErr); err != nil {
			return nil, fmt.Errorf("row %d: %w", index, err)
		}
		rows = append(rows, RevenueRow{match[1], amount * 1000, yearAgo * 1000})
	}
	if !titled {
		return nil, fmt.Errorf("spreadsheet is not the %s report", title)
	}
	if len(rows) < reportMinCompanies {
		return nil, fmt.Errorf("only %d companies in %s report", len(rows), title)
	}
	return rows, nil
}

func openReport(body []byte) (*xls.WorkSheet, error) {
	archive, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		return nil, fmt.Errorf("open report archive: %w", err)
	}
	for _, entry := range archive.File {
		if !strings.EqualFold(entry.Name[max(0, len(entry.Name)-4):], ".xls") {
			continue
		}
		file, err := entry.Open()
		if err != nil {
			return nil, err
		}
		content, err := io.ReadAll(file)
		if closeErr := file.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			return nil, err
		}
		book, err := xls.OpenReader(bytes.NewReader(content), "utf-8")
		if err != nil {
			return nil, fmt.Errorf("open spreadsheet: %w", err)
		}
		if sheet := book.GetSheet(0); sheet != nil {
			return sheet, nil
		}
	}
	return nil, errors.New("no spreadsheet in report archive")
}

func reportNumber(raw string) (float64, error) {
	clean := strings.TrimSpace(raw)
	if strings.Contains(clean, "不適用") || strings.EqualFold(clean, "N/A") {
		return 0, nil
	}
	if strings.HasPrefix(clean, "(") && strings.HasSuffix(clean, ")") {
		value, err := number(clean[1 : len(clean)-1])
		return -value, err
	}
	return number(clean)
}
