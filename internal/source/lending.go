package source

import "github.com/jyunlion/stock_analysis/internal/market"

func LendingKey(code string) string { return "borrowed/" + code }

func ParseLendings(body []byte) ([]market.Lending, error) {
	rows, err := decodeFinMind[struct {
		Date  string  `json:"date"`
		Short float64 `json:"SBLShortSalesCurrentDayBalance"`
	}](body)
	if err != nil {
		return nil, err
	}
	lendings := make([]market.Lending, 0, len(rows))
	for _, row := range rows {
		date, err := finmindDate(row.Date)
		if err != nil {
			return nil, err
		}
		lendings = append(lendings, market.Lending{Date: date, Short: row.Short})
	}
	return lendings, nil
}
