package source

import (
	"testing"

	"github.com/jyunlion/stock_analysis/internal/market"
)

func TestParseMarginsReadsBothBalancesInShares(t *testing.T) {
	margins, err := ParseMargins(fixture(t, "margin-2330.json"))
	if err != nil {
		t.Fatal(err)
	}
	want := market.Margin{Date: 20080102, Long: 50_951_000, Short: 1_894_000, Limit: 6_606_766_000}
	if len(margins) != 2 || margins[0] != want {
		t.Fatalf("got %+v", margins)
	}
}
