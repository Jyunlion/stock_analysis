package source

import "testing"

func TestParseIndustriesPrefersTheLatestSpecificIndustry(t *testing.T) {
	industries, err := ParseIndustries([]byte(`{"status":200,"data":[
		{"stock_id":"2330","industry_category":"半導體業","date":"2024-01-01"},
		{"stock_id":"2330","industry_category":"電子工業","date":"2026-01-01"},
		{"stock_id":"1432","industry_category":"運動休閒","date":"2026-01-01"},
		{"stock_id":"1432","industry_category":"貿易百貨","date":"2023-01-01"},
		{"stock_id":"9999","industry_category":"電子工業","date":"2026-01-01"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	for code, want := range map[string]string{"2330": "半導體業", "1432": "運動休閒", "9999": "電子工業"} {
		if industries[code] != want {
			t.Errorf("%s: got %q want %q", code, industries[code], want)
		}
	}
}

func TestIndustryFileIsRefreshedOncePerMonth(t *testing.T) {
	if got := IndustryItems(20270115)[0].Settled; got != 20261231 {
		t.Errorf("got %s", got)
	}
}
