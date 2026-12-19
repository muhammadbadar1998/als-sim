package sim_test

import (
	"context"
	"math"
	"testing"

	"github.com/muhammadbadar1998/als-sim/internal/bio"
	"github.com/muhammadbadar1998/als-sim/internal/engine"
	"github.com/muhammadbadar1998/als-sim/internal/sim"
)

func TestComputeKaplanMeierExact(t *testing.T) {
	times := []float64{10, 20, 20, 40}
	events := []bool{true, true, false, true}
	pts, median := sim.ComputeKaplanMeier(times, events, 60)
	if len(pts) < 4 {
		t.Fatalf("expected >=4 KM points, got %+v", pts)
	}
	// t=10: 1/4 event -> S=0.75; t=20: 1/3 event (1 censored) -> S=0.50; t=40: 1/1 -> S=0.0
	if math.Abs(pts[1].SurvivalProb-0.75) > 1e-9 {
		t.Fatalf("t=10 S: got %v want 0.75", pts[1].SurvivalProb)
	}
	if math.Abs(pts[2].SurvivalProb-0.50) > 1e-9 {
		t.Fatalf("t=20 S: got %v want 0.50", pts[2].SurvivalProb)
	}
	if math.Abs(median-20.0) > 1e-9 {
		t.Fatalf("median: got %v want 20.0", median)
	}
	if pts[3].SurvivalProb != 0 {
		t.Fatalf("t=40 S: got %v want 0", pts[3].SurvivalProb)
	}
}

func TestComputeBlissSynergy(t *testing.T) {
	cells := []sim.DiscoveryCell{
		{XI: 0, YI: 0, XVal: 0, YVal: 0, SurvivalFrac: 0.2, ATPMean: 1.0},
		{XI: 0, YI: 1, XVal: 0, YVal: 1, SurvivalFrac: 0.4, ATPMean: 2.0},
		{XI: 1, YI: 0, XVal: 1, YVal: 0, SurvivalFrac: 0.5, ATPMean: 3.0},
		{XI: 1, YI: 1, XVal: 1, YVal: 1, SurvivalFrac: 0.9, ATPMean: 6.0},
	}
	bliss := sim.ComputeBlissSynergy(cells, 2, 2)
	if len(bliss) != 4 {
		t.Fatalf("len bliss: got %d want 4", len(bliss))
	}
	top := bliss[3]
	// dX=0.3, dY=0.2 -> expSurv = 0.2+0.3+0.2-0.06 = 0.64; synergy = 0.26.
	if math.Abs(top.ExpectedSurv-0.64) > 1e-9 || math.Abs(top.SynergySurv-0.26) > 1e-9 {
		t.Fatalf("bliss surv mismatch: %+v", top)
	}
	// expATP = 3+2-1 = 4.0; excess = 2.0.
	if math.Abs(top.ExpectedATP-4.0) > 1e-9 || math.Abs(top.ExcessATP-2.0) > 1e-9 {
		t.Fatalf("bliss ATP mismatch: %+v", top)
	}
}

func TestRunDiscoveryInterventionTimeDeterminism(t *testing.T) {
	cfg := sim.DiscoveryConfig{
		AxisXParam:   "intervention_time",
		XMin:         1,
		XMax:         3,
		XSteps:       3,
		BasePreset:   "stmn2-loss-snph-brake",
		Schedule:     []engine.InterventionEvent{{TargetKey: bio.KeySNPHAnchor, Mode: "step", TimeS: 1, Value: 0.2}},
		DurationS:    4,
		CheckpointsS: []float64{2, 4},
		Replicates:   2,
		Seed:         101,
	}
	a, err := sim.RunDiscovery(context.Background(), cfg, nil)
	if err != nil {
		t.Fatalf("RunDiscovery A: %v", err)
	}
	b, err := sim.RunDiscovery(context.Background(), cfg, nil)
	if err != nil {
		t.Fatalf("RunDiscovery B: %v", err)
	}
	if len(a.Cells) != 3 || len(a.Cells[0].Checkpoints) != 2 {
		t.Fatalf("unexpected cells/checkpoints: %d / %d", len(a.Cells), len(a.Cells[0].Checkpoints))
	}
	for i := range a.Cells {
		if a.Cells[i].ATPMean != b.Cells[i].ATPMean {
			t.Fatalf("non-deterministic cell %d: %v vs %v", i, a.Cells[i].ATPMean, b.Cells[i].ATPMean)
		}
	}
}

func TestDetectRegimesNonMonotonicAndReversal(t *testing.T) {
	cfg := sim.DiscoveryConfig{
		AxisXParam:   "snph_coupled",
		XSteps:       3,
		YSteps:       1,
		Replicates:   3,
		CheckpointsS: []float64{10, 60},
	}
	cells := []sim.DiscoveryCell{
		{XI: 0, XVal: 0.02, ATPMean: 10},
		{XI: 1, XVal: 0.22, ATPMean: 20},
		{XI: 2, XVal: 0.80, ATPMean: 5},
	}
	runs := []sim.DiscoveryRun{
		// cell 0: starts high (15), drops low (5)
		{Cell: 0, DistalATP: 10, Checkpoints: []sim.CheckpointSnap{{DistalATP: 15}, {DistalATP: 5}}},
		{Cell: 0, DistalATP: 10.2, Checkpoints: []sim.CheckpointSnap{{DistalATP: 15.5}, {DistalATP: 5.1}}},
		{Cell: 0, DistalATP: 9.8, Checkpoints: []sim.CheckpointSnap{{DistalATP: 14.5}, {DistalATP: 4.9}}},
		// cell 1: starts lower (10), climbs high (20)
		{Cell: 1, DistalATP: 20, Checkpoints: []sim.CheckpointSnap{{DistalATP: 10}, {DistalATP: 20}}},
		{Cell: 1, DistalATP: 20.1, Checkpoints: []sim.CheckpointSnap{{DistalATP: 9.8}, {DistalATP: 20.5}}},
		{Cell: 1, DistalATP: 19.9, Checkpoints: []sim.CheckpointSnap{{DistalATP: 10.2}, {DistalATP: 19.5}}},
		// cell 2: low
		{Cell: 2, DistalATP: 5, Checkpoints: []sim.CheckpointSnap{{DistalATP: 5}, {DistalATP: 5}}},
		{Cell: 2, DistalATP: 5.1, Checkpoints: []sim.CheckpointSnap{{DistalATP: 5.1}, {DistalATP: 5.1}}},
		{Cell: 2, DistalATP: 4.9, Checkpoints: []sim.CheckpointSnap{{DistalATP: 4.9}, {DistalATP: 4.9}}},
	}
	findings := sim.DetectRegimes(cfg, cells, runs)
	hasPeak := false
	hasRev := false
	for _, f := range findings {
		if f.Kind == "non_monotonic_peak" {
			hasPeak = true
		}
		if f.Kind == "temporal_reversal" {
			hasRev = true
		}
	}
	if !hasPeak || !hasRev {
		t.Fatalf("expected both peak and reversal, got %+v", findings)
	}
}
