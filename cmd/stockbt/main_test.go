package main

import "testing"

func TestSealedPeriodNeedsExplicitUnseal(t *testing.T) {
	if checkSeal(20250101, false) == nil {
		t.Fatal("sealed period opened by accident")
	}
	if checkSeal(20241231, false) != nil || checkSeal(20261223, true) != nil {
		t.Fatal("allowed period rejected")
	}
}
