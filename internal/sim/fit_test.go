package sim_test

import (
	"testing"

	"github.com/muhammadbadar1998/als-sim/internal/bio"
	"github.com/muhammadbadar1998/als-sim/internal/sim"
)

func TestFitCalibrationReaches10Of10(t *testing.T) {
	res, err := sim.FitCalibrationTargets(bio.New().DefaultParams(), 2, 20)
	if err != nil {
		t.Fatalf("FitCalibrationTargets: %v", err)
	}
	if res.After.Total != 10 || res.After.Passed != 10 || res.After.Deviations != 0 {
		t.Fatalf("expected 10/10 passed after fit, got %d/%d (deviations=%d); rows=%+v",
			res.After.Passed, res.After.Total, res.After.Deviations, res.After.Rows)
	}
	if res.After.AnchorsPassed != 4 || res.After.EmergentPassed != 6 {
		t.Fatalf("expected 4/4 anchors + 6/6 emergent, got %d/%d + %d/%d",
			res.After.AnchorsPassed, res.After.AnchorsTotal, res.After.EmergentPassed, res.After.EmergentTotal)
	}
	if res.LossAfter >= res.LossBefore {
		t.Fatalf("expected loss reduction: before=%v after=%v", res.LossBefore, res.LossAfter)
	}
}

func TestCalibratedPreset10Of10(t *testing.T) {
	preset, ok := sim.PresetByName("v7-calibrated-9of9")
	if !ok {
		t.Fatal("v7-calibrated-9of9 preset missing")
	}
	card, err := sim.EvaluateValidationTargets(preset.Params(), 2, 20)
	if err != nil {
		t.Fatalf("EvaluateValidationTargets: %v", err)
	}
	if card.Passed != 10 || card.Total != 10 || card.Deviations != 0 {
		t.Fatalf("v7-calibrated-9of9 scored %d/%d (deviations=%d); rows=%+v",
			card.Passed, card.Total, card.Deviations, card.Rows)
	}
	if card.AnchorsPassed != 4 || card.EmergentPassed != 6 {
		t.Fatalf("expected 4/4 anchors + 6/6 emergent, got %d/%d + %d/%d",
			card.AnchorsPassed, card.AnchorsTotal, card.EmergentPassed, card.EmergentTotal)
	}
}
