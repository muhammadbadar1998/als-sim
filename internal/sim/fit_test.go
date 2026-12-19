package sim_test

import (
	"testing"

	"github.com/muhammadbadar1998/als-sim/internal/bio"
	"github.com/muhammadbadar1998/als-sim/internal/sim"
)

func TestFitCalibrationReaches9Of9(t *testing.T) {
	res, err := sim.FitCalibrationTargets(bio.New().DefaultParams(), 2, 20)
	if err != nil {
		t.Fatalf("FitCalibrationTargets: %v", err)
	}
	if res.After.Passed != res.After.Total || res.After.Deviations != 0 {
		t.Fatalf("expected 9/9 passed after fit, got %d/%d (deviations=%d); rows=%+v",
			res.After.Passed, res.After.Total, res.After.Deviations, res.After.Rows)
	}
	if res.LossAfter >= res.LossBefore {
		t.Fatalf("expected loss reduction: before=%v after=%v", res.LossBefore, res.LossAfter)
	}
}

func TestCalibratedPreset9Of9(t *testing.T) {
	preset, ok := sim.PresetByName("v7-calibrated-9of9")
	if !ok {
		t.Fatal("v7-calibrated-9of9 preset missing")
	}
	card, err := sim.EvaluateValidationTargets(preset.Params(), 2, 20)
	if err != nil {
		t.Fatalf("EvaluateValidationTargets: %v", err)
	}
	if card.Passed != 9 || card.Deviations != 0 {
		t.Fatalf("v7-calibrated-9of9 scored %d/%d (deviations=%d); rows=%+v",
			card.Passed, card.Total, card.Deviations, card.Rows)
	}
}
