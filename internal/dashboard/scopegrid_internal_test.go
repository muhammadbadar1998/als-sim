package dashboard

import (
	"testing"

	"github.com/muhammadbadar1998/als-sim/internal/sim"
)

func TestScopeOutcomeZeroVarianceIsNotApplicable(t *testing.T) {
	e := ScopeEffect{Family: "F6", N: 2, SD: 0, MeanDiff: 10, CI95LowAdj: 9, CI95HighAdj: 11}
	if got := scopeOutcome(e, 1); got != "not applicable" {
		t.Fatalf("zero-variance outcome: %q", got)
	}
}

func TestScopeMDEUsesFamilySD(t *testing.T) {
	effects := []ScopeEffect{
		{Family: "F6", N: 64, SD: 2},
		{Family: "F6", N: 64, SD: 4},
		{Family: "F7", N: 64, SD: 6},
	}
	mde := scopeMDE(effects)
	if len(mde) != 2 {
		t.Fatalf("mde families: %d", len(mde))
	}
	want := sim.MinimumDetectableDifference(4, 64)
	if diff := mde[0].MDE - want; diff > 1e-9 || diff < -1e-9 {
		t.Fatalf("F6 mde: %v want %v", mde[0].MDE, want)
	}
}
