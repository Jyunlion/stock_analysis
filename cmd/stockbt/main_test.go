package main

import (
	"strings"
	"testing"
)

func TestSealedPeriodNeedsExplicitUnseal(t *testing.T) {
	if checkSeal(20250101, false) == nil {
		t.Fatal("sealed period opened by accident")
	}
	if checkSeal(20241231, false) != nil || checkSeal(20261223, true) != nil {
		t.Fatal("allowed period rejected")
	}
}

func TestTrainRefusesSealedTrainingData(t *testing.T) {
	if err := train([]string{"-data", "missing.gob", "-to-year", "2026"}); err == nil || !strings.Contains(err.Error(), "封存") {
		t.Fatalf("training on sealed data was not refused: %v", err)
	}
	if err := train([]string{"-data", "missing.gob", "-to-year", "2025"}); err == nil || strings.Contains(err.Error(), "封存") {
		t.Fatalf("a 2025 model only needs data before 2025: %v", err)
	}
}

func TestPaperTradingRefusesSealedHistory(t *testing.T) {
	if err := paper([]string{"-data", "missing.gob", "-from", "2025-01-02"}); err == nil || !strings.Contains(err.Error(), "封存") {
		t.Fatalf("paper trading replayed sealed history: %v", err)
	}
}
