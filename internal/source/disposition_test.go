package source

import (
	"slices"
	"strings"
	"testing"

	"github.com/jyunlion/stock_analysis/internal/market"
)

const dispositionPage = `{"stat":"OK","title":"公布處置有價證券資訊 (115/01/01 至 115/12/28)","fields":["編號","公布日期","證券代號","證券名稱","處置起迄時間"],"data":[
	[1,"115/12/23","1111","名稱","115/12/24～116/01/08"],
	[2,"115/12/23","068389","權證","115/12/24～116/01/08"]]}`

func TestDispositionsKeepCommonStocksAndTheQueriedPeriod(t *testing.T) {
	notices, through, err := ParseDispositions([]byte(dispositionPage))
	want := []market.Notice{{Code: "1111", Announced: 20261223, From: 20261224, To: 20270108}}
	if err != nil || through != 20261228 || !slices.Equal(notices, want) {
		t.Fatalf("%+v %v %v", notices, through, err)
	}
}

func TestUnreadableDispositionsAreRefused(t *testing.T) {
	for name, page := range map[string]string{
		"no period":      strings.Replace(dispositionPage, " 至 ", " ", 1),
		"bad row period": strings.Replace(dispositionPage, "115/12/24～116", "115/12/24-116", 1),
		"bad date":       strings.Replace(dispositionPage, `"115/12/23"`, `"--"`, 1),
	} {
		if _, _, err := ParseDispositions([]byte(page)); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestDispositionsAreRequestedOnlyForTheObservedYears(t *testing.T) {
	items := DispositionItems(20120101, 20270104)
	if len(items) != 2 || !strings.Contains(items[0].URL, "startDate=20260101&endDate=20261231") || !strings.Contains(items[1].URL, "startDate=20270101&endDate=20270104") || items[1].Settled != 20270104 {
		t.Fatalf("%+v", items)
	}
	if err := items[1].Validate([]byte(dispositionPage)); err != nil {
		t.Fatal(err)
	}
}
