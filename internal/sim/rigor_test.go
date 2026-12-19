package sim_test

import (
	"context"
	"testing"

	"github.com/muhammadbadar1998/als-sim/internal/bio"
	"github.com/muhammadbadar1998/als-sim/internal/engine"
	"github.com/muhammadbadar1998/als-sim/internal/sim"
)

func TestV8CoupledHealthySurvivesAndALSCollapses(t *testing.T) {
	run := func(name string, seed int64, dur float64) engine.Telemetry {
		preset, ok := sim.PresetByName(name)
		if !ok {
			t.Fatalf("preset %q missing", name)
		}
		m := bio.New()
		if err := m.SetParams(preset.Params()); err != nil {
			t.Fatalf("%s params: %v", name, err)
		}
		rng := engine.NewRNG(seed)
		s := m.NewState()
		s.Seed = seed
		m.Init(s, rng)
		ticks := int(dur / 0.01)
		for i := 0; i < ticks; i++ {
			m.Step(s, rng, 0.01)
			s.Time += 0.01
			s.Step++
		}
		return m.Observe(s)
	}
	h := run("v7-coupled-healthy", 8001, 600)
	a := run("v7-coupled-als", 8001, 600)
	t.Logf("healthy 600s: ATP=%.2f NMJ=%.3f ret=%.1f mitoH=%.3f mitoClear=%d ros=%.3f",
		h.DistalATP, h.NMJHealth, h.RetractedUM, h.MeanMitoHealth, h.MitophagyCleared, h.MeanROS)
	t.Logf("als     600s: ATP=%.2f NMJ=%.3f ret=%.1f mitoH=%.3f mitoClear=%d ros=%.3f",
		a.DistalATP, a.NMJHealth, a.RetractedUM, a.MeanMitoHealth, a.MitophagyCleared, a.MeanROS)
	if h.DistalATP <= 5.0 || h.NMJHealth <= 0.90 || h.RetractedUM > 0 {
		t.Fatalf("expected v7-coupled-healthy to survive 600s cleanly, got ATP=%.2f NMJ=%.3f ret=%.1f",
			h.DistalATP, h.NMJHealth, h.RetractedUM)
	}
	if h.MitophagyCleared <= 0 {
		t.Fatalf("expected active mitophagy clearance in healthy 600s run")
	}
	if a.DistalATP >= 1.50 {
		t.Fatalf("expected v7-coupled-als to starve (<1.50 mM) at 600s, got ATP=%.2f", a.DistalATP)
	}
}

func TestDiscoveryComputesHolmContrasts(t *testing.T) {
	res, err := sim.RunDiscovery(context.Background(), sim.DiscoveryConfig{
		AxisXParam: "snph_coupled",
		XMin:       0.05,
		XMax:       0.85,
		XSteps:     3,
		BasePreset: "baseline",
		DurationS:  2,
		Replicates: 3,
		Seed:       8001,
	}, nil)
	if err != nil {
		t.Fatalf("RunDiscovery: %v", err)
	}
	if len(res.Contrasts) != 2 {
		t.Fatalf("expected 2 Holm contrasts for 3 cells, got %d", len(res.Contrasts))
	}
	for i, c := range res.Contrasts {
		if c.PAdjHolm < c.PValue-1e-12 || c.PAdjHolm > 1.0 {
			t.Fatalf("contrast %d invalid Holm p: raw=%v adj=%v", i, c.PValue, c.PAdjHolm)
		}
	}
}
