package source

import "testing"

func TestParsePriceRatiosKeepsLossMakingDays(t *testing.T) {
	ratios, err := ParsePriceRatios(fixture(t, "valuation-2448.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(ratios) != 2 || ratios[0] != (PriceRatios{20120102, 23.26, 1.17}) || ratios[1] != (PriceRatios{20201223, 0, 1.06}) {
		t.Fatalf("got %+v", ratios)
	}
}
