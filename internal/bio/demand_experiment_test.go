//go:build probe

package bio_test

import (
	"math"
	"testing"

	"github.com/muhammadbadar1998/als-sim/internal/bio"
	"github.com/muhammadbadar1998/als-sim/internal/engine"
	"github.com/muhammadbadar1998/als-sim/internal/sim"
)

// TestDemandEffectProbe is a calibration probe, not a pass/fail claim. It asks a
// question the model could not ask before Phase 18: does demand-site halting
// change distal ATP when SNPH anchoring is high?
func TestDemandEffectProbe(t *testing.T) {
	scenarios := []string{"baseline", "stmn2-loss-snph-brake", "dual-rescue"}
	levels := []float64{0, 0.30}
	const seeds = 5
	const seconds = 120
	for _, name := range scenarios {
		preset, ok := sim.PresetByName(name)
		if !ok {
			t.Fatalf("unknown preset %q", name)
		}
		for _, ps := range levels {
			vals := make([]float64, 0, seeds)
			survived := 0
			for seed := int64(1); seed <= seeds; seed++ {
				m := bio.New()
				p := preset.Params()
				p[bio.KeyDemandStopProb] = ps
				if err := m.SetParams(p); err != nil {
					t.Fatalf("SetParams: %v", err)
				}
				rng := engine.NewRNG(seed)
				st := m.NewState()
				st.Seed = seed
				m.Init(st, rng)
				for i := 0; i < seconds*100; i++ {
					m.Step(st, rng, 0.01)
					st.Time += 0.01
					st.Step++
				}
				m.Observe(st)
				atp := float64(st.Obs.DistalATP)
				vals = append(vals, atp)
				if atp >= 1.5 && float64(st.Obs.NMJHealth) >= 0.5 {
					survived++
				}
			}
			mean := 0.0
			for _, v := range vals {
				mean += v
			}
			mean /= float64(len(vals))
			for _, v := range vals {
				if math.IsNaN(v) || v < 0 || v > 100 {
					t.Fatalf("%s ps=%.2f produced invalid ATP %v", name, ps, v)
				}
			}
			t.Logf("scenario=%-24s ps=%.2f mean_atp=%.3f survived=%d/%d", name, ps, mean, survived, seeds)
			if ps > 0 {
				for _, zone := range []float64{5, 10, 20, 50, 100} {
					meanZone := 0.0
					for seed := int64(1); seed <= seeds; seed++ {
						m := bio.New()
						p := preset.Params()
						p[bio.KeyDemandStopProb] = ps
						p[bio.KeyDemandZoneUM] = zone
						if err := m.SetParams(p); err != nil {
							t.Fatalf("SetParams: %v", err)
						}
						rng := engine.NewRNG(seed)
						st := m.NewState()
						st.Seed = seed
						m.Init(st, rng)
						for i := 0; i < seconds*100; i++ {
							m.Step(st, rng, 0.01)
							st.Time += 0.01
							st.Step++
						}
						m.Observe(st)
						meanZone += float64(st.Obs.DistalATP)
					}
					t.Logf("scenario=%-24s ps=%.2f zone=%3.0fum mean_atp=%.3f", name, ps, zone, meanZone/float64(seeds))
				}
			}
			if ps > 0 {
				survivedNoStress := 0
				meanNoStress := 0.0
				for seed := int64(1); seed <= seeds; seed++ {
					m := bio.New()
					p := preset.Params()
					p[bio.KeyDemandStopProb] = ps
					p[bio.KeyStressProduction] = 0
					if err := m.SetParams(p); err != nil {
						t.Fatalf("SetParams: %v", err)
					}
					rng := engine.NewRNG(seed)
					st := m.NewState()
					st.Seed = seed
					m.Init(st, rng)
					for i := 0; i < seconds*100; i++ {
						m.Step(st, rng, 0.01)
						st.Time += 0.01
						st.Step++
					}
					m.Observe(st)
					atp := float64(st.Obs.DistalATP)
					meanNoStress += atp
					if atp >= 1.5 && float64(st.Obs.NMJHealth) >= 0.5 {
						survivedNoStress++
					}
				}
				meanNoStress /= float64(seeds)
				t.Logf("scenario=%-24s ps=%.2f no_stress mean_atp=%.3f survived=%d/%d", name, ps, meanNoStress, survivedNoStress, seeds)
			}
		}
	}
}

// TestPCrShuttleHorizon tests whether a phosphocreatine shuttle extends the
// demand-site delivery horizon found by TestDemandEffectProbe.
func TestPCrShuttleHorizon(t *testing.T) {
	preset, ok := sim.PresetByName("baseline")
	if !ok {
		t.Fatal("missing baseline preset")
	}
	const seeds = 5
	const seconds = 120
	cases := []struct {
		name string
		ps   float64
		zone float64
		pcr  float64
	}{
		{"no_parking", 0, 15, 1},
		{"park_15_no_pcr", 0.30, 15, 0},
		{"park_15_pcr", 0.30, 15, 1},
		{"park_100_no_pcr", 0.30, 100, 0},
		{"park_100_pcr", 0.30, 100, 1},
	}
	for _, c := range cases {
		mean := 0.0
		survived := 0
		for seed := int64(1); seed <= seeds; seed++ {
			m := bio.New()
			p := preset.Params()
			p[bio.KeyDemandStopProb] = c.ps
			p[bio.KeyDemandZoneUM] = c.zone
			p[bio.KeyPCrShuttle] = c.pcr
			if err := m.SetParams(p); err != nil {
				t.Fatalf("SetParams: %v", err)
			}
			rng := engine.NewRNG(seed)
			st := m.NewState()
			st.Seed = seed
			m.Init(st, rng)
			for i := 0; i < seconds*100; i++ {
				m.Step(st, rng, 0.01)
				st.Time += 0.01
				st.Step++
			}
			m.Observe(st)
			atp := float64(st.Obs.DistalATP)
			mean += atp
			if atp >= 1.5 && float64(st.Obs.NMJHealth) >= 0.5 {
				survived++
			}
		}
		t.Logf("case=%-16s mean_atp=%.3f survived=%d/%d", c.name, mean/float64(seeds), survived, seeds)
	}
}

// TestPCrFinitePool repeats the parking desert with a capped, decaying pool.
func TestPCrFinitePool(t *testing.T) {
	preset, ok := sim.PresetByName("baseline")
	if !ok {
		t.Fatal("missing baseline preset")
	}
	const seeds = 5
	const seconds = 120
	cases := []struct {
		name     string
		zone     float64
		capacity float64
		decay    float64
	}{
		{"park_100_cap30", 100, 30, 0.01},
		{"park_100_cap5", 100, 5, 0.01},
		{"park_100_cap30_fast_decay", 100, 30, 0.10},
		{"no_parking_cap30", 15, 30, 0.01},
	}
	for _, c := range cases {
		mean := 0.0
		survived := 0
		for seed := int64(1); seed <= seeds; seed++ {
			m := bio.New()
			p := preset.Params()
			p[bio.KeyPCrShuttle] = 1
			p[bio.KeyPCrCapacity] = c.capacity
			p[bio.KeyPCrDecay] = c.decay
			if c.zone > 15 {
				p[bio.KeyDemandStopProb] = 0.30
			} else {
				p[bio.KeyDemandStopProb] = 0
			}
			p[bio.KeyDemandZoneUM] = c.zone
			if err := m.SetParams(p); err != nil {
				t.Fatalf("SetParams: %v", err)
			}
			rng := engine.NewRNG(seed)
			st := m.NewState()
			st.Seed = seed
			m.Init(st, rng)
			for i := 0; i < seconds*100; i++ {
				m.Step(st, rng, 0.01)
				st.Time += 0.01
				st.Step++
			}
			m.Observe(st)
			atp := float64(st.Obs.DistalATP)
			mean += atp
			if atp >= 1.5 && float64(st.Obs.NMJHealth) >= 0.5 {
				survived++
			}
		}
		t.Logf("case=%-26s mean_atp=%.3f survived=%d/%d", c.name, mean/float64(seeds), survived, seeds)
	}
}
