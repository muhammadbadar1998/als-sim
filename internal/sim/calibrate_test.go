package sim_test

import (
	"testing"

	"github.com/muhammadbadar1998/als-sim/internal/bio"
	"github.com/muhammadbadar1998/als-sim/internal/sim"
)

func TestCalibrationScorecardEvaluatesAllTargets(t *testing.T) {
	targets, err := bio.ValidationTargets()
	if err != nil {
		t.Fatalf("ValidationTargets: %v", err)
	}
	card, err := sim.EvaluateValidationTargets(bio.New().DefaultParams(), 2, 10)
	if err != nil {
		t.Fatalf("EvaluateValidationTargets: %v", err)
	}
	if card.Total != len(targets) || len(card.Rows) != len(targets) {
		t.Fatalf("scorecard rows: got total=%d rows=%d want %d", card.Total, len(card.Rows), len(targets))
	}
	var stmn2Recovery *sim.ScorecardRow
	for i := range card.Rows {
		r := &card.Rows[i]
		if !r.HasObserved {
			t.Fatalf("target %q missing observed value", r.Target.ID)
		}
		switch r.Status {
		case "pass", "deviation", "info":
		default:
			t.Fatalf("target %q has invalid status %q", r.Target.ID, r.Status)
		}
		if r.Target.ID == "stmn2_recovery" {
			stmn2Recovery = r
		}
	}
	if stmn2Recovery == nil || stmn2Recovery.Status != "pass" {
		t.Fatalf("expected stmn2_recovery directional target to pass, got %+v", stmn2Recovery)
	}
}
