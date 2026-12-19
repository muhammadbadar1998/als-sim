package bio_test

import (
	"math"
	"testing"

	"github.com/muhammadbadar1998/als-sim/internal/bio"
	"github.com/muhammadbadar1998/als-sim/internal/engine"
)

func TestMitophagyAndAsymmetricFission(t *testing.T) {
	// 1. Asymmetric fission conserves mean health across parent and daughter.
	m := bio.New()
	p := m.DefaultParams()
	p[bio.KeyFissionRate] = 1.0
	p[bio.KeyFusionRate] = 0
	p[bio.KeyFissionHealth] = 0.9
	p[bio.KeyFissionAsymmetry] = 0.15
	p[bio.KeyHealthDecay] = 0
	p[bio.KeyStressMitoDamage] = 0
	p[bio.KeySpawnRate] = 0
	p[bio.KeyMitoCount] = 100
	if err := m.SetParams(p); err != nil {
		t.Fatalf("SetParams: %v", err)
	}
	rng := engine.NewRNG(42)
	s := m.NewState()
	s.Seed = 42
	m.Init(s, rng)
	// Place one healthy-below-threshold mitochondrion to guarantee asymmetric split.
	s.Cargo.X = s.Cargo.X[:1]
	s.Cargo.Lane = s.Cargo.Lane[:1]
	s.Cargo.Health = s.Cargo.Health[:1]
	s.Cargo.State = s.Cargo.State[:1]
	s.Cargo.Vel = s.Cargo.Vel[:1]
	s.Cargo.SNPH = s.Cargo.SNPH[:1]
	s.Cargo.Motor = s.Cargo.Motor[:1]
	s.Cargo.Timer = s.Cargo.Timer[:1]
	s.Cargo.Attached = s.Cargo.Attached[:1]
	s.Cargo.Size = s.Cargo.Size[:1]
	s.Cargo.X[0] = 500
	s.Cargo.Health[0] = 0.60
	s.Cargo.Size[0] = 1.0
	s.Cargo.State[0] = uint8(engine.CargoAnchored)

	for i := 0; i < 2000 && len(s.Cargo.X) == 1; i++ {
		m.Step(s, rng, 0.01)
		s.Time += 0.01
		s.Step++
	}
	if len(s.Cargo.X) != 2 {
		t.Fatalf("expected fission into 2 organelles, got %d", len(s.Cargo.X))
	}
	meanH := 0.5 * (float64(s.Cargo.Health[0]) + float64(s.Cargo.Health[1]))
	if math.Abs(meanH-0.60) > 1e-4 {
		t.Fatalf("asymmetric fission did not conserve mean health: got %.5f want 0.60000", meanH)
	}
	if math.Abs(float64(s.Cargo.Health[0])-float64(s.Cargo.Health[1])) < 0.25 {
		t.Fatalf("expected asymmetric daughter healths, got %.3f and %.3f", s.Cargo.Health[0], s.Cargo.Health[1])
	}

	// 2. Axonal mitophagy clears damaged mitochondria below recycle_threshold.
	p2 := m.DefaultParams()
	p2[bio.KeyMitophagyRate] = 0.2
	p2[bio.KeyRecycleThreshold] = 0.4
	p2[bio.KeySpawnRate] = 0
	p2[bio.KeyMitoCount] = 100
	if err := m.SetParams(p2); err != nil {
		t.Fatalf("SetParams p2: %v", err)
	}
	rng2 := engine.NewRNG(7)
	s2 := m.NewState()
	m.Init(s2, rng2)
	for i := range s2.Cargo.Health {
		s2.Cargo.Health[i] = 0.15
	}
	for i := 0; i < 500; i++ {
		m.Step(s2, rng2, 0.01)
		s2.Time += 0.01
		s2.Step++
	}
	tel := m.Observe(s2)
	if tel.MitophagyCleared <= 0 {
		t.Fatalf("expected mitophagy_cleared > 0, got %d", tel.MitophagyCleared)
	}
	if tel.MitoCount >= 100 {
		t.Fatalf("expected mitophagy to reduce population below 100, got %d", tel.MitoCount)
	}
}

func TestStepZeroAllocsV8(t *testing.T) {
	m := bio.New()
	p := m.DefaultParams()
	p[bio.KeyROSDamageLeak] = 0.025
	p[bio.KeyROSTrackDamage] = 0.04
	p[bio.KeyROSMitoDamage] = 0.03
	p[bio.KeyMitophagyRate] = 0.05
	p[bio.KeyFissionAsymmetry] = 0.15
	p[bio.KeyCaInfluxRate] = 1.5
	p[bio.KeyCaMitoBuffer] = 0.6
	p[bio.KeyMiroCaArrest] = 0.35
	p[bio.KeyCaExcitotoxDamage] = 0.02
	p[bio.KeyATPRepairKm] = 1.0
	p[bio.KeyMotorATPKm] = 0.15
	p[bio.KeyNMJRetractRate] = 1.5
	if err := m.SetParams(p); err != nil {
		t.Fatalf("SetParams: %v", err)
	}
	rng := engine.NewRNG(1)
	s := m.NewState()
	m.Init(s, rng)
	// Warm up.
	for i := 0; i < 20; i++ {
		m.Step(s, rng, 0.01)
		s.Time += 0.01
		s.Step++
	}
	allocs := testing.AllocsPerRun(50, func() {
		m.Step(s, rng, 0.01)
		s.Time += 0.01
		s.Step++
	})
	if allocs != 0 {
		t.Fatalf("Step with v8 loops allocated %.1f objects/tick, want 0", allocs)
	}
}

func TestTimestepConvergence(t *testing.T) {
	runMean := func(dt float64) (atp, stat, vel float64) {
		m := bio.New()
		p := m.DefaultParams()
		if err := m.SetParams(p); err != nil {
			t.Fatalf("SetParams: %v", err)
		}
		const seeds = 5
		ticks := int(math.Round(60.0 / dt))
		for seed := 1; seed <= seeds; seed++ {
			rng := engine.NewRNG(int64(seed))
			st := m.NewState()
			st.Seed = int64(seed)
			m.Init(st, rng)
			for i := 0; i < ticks; i++ {
				m.Step(st, rng, dt)
				st.Time += dt
				st.Step++
			}
			tel := m.Observe(st)
			atp += tel.DistalATP
			stat += tel.StationaryFraction
			vs := 0.0
			vn := 0
			for i := range st.Cargo.Vel {
				if st.Cargo.Vel[i] > 0 {
					vs += float64(st.Cargo.Vel[i])
					vn++
				}
			}
			if vn > 0 {
				vel += vs / float64(vn)
			}
		}
		return atp / seeds, stat / seeds, vel / seeds
	}
	atp005, stat005, vel005 := runMean(0.005)
	atp010, stat010, vel010 := runMean(0.010)
	atp020, stat020, vel020 := runMean(0.020)
	t.Logf("dt=0.005: ATP=%.3f stat=%.3f vel=%.3f | dt=0.010: ATP=%.3f stat=%.3f vel=%.3f | dt=0.020: ATP=%.3f stat=%.3f vel=%.3f",
		atp005, stat005, vel005, atp010, stat010, vel010, atp020, stat020, vel020)
	if math.Abs(stat010-stat005) > 0.05 || math.Abs(stat020-stat010) > 0.05 {
		t.Fatalf("stationary fraction did not converge across dt: %.3f, %.3f, %.3f", stat005, stat010, stat020)
	}
	if math.Abs(vel010-vel005) > 0.06 || math.Abs(vel020-vel010) > 0.06 {
		t.Fatalf("velocity did not converge across dt: %.3f, %.3f, %.3f", vel005, vel010, vel020)
	}
	if math.Abs(atp010-atp005)/math.Max(1.0, atp005) > 0.25 || math.Abs(atp020-atp010)/math.Max(1.0, atp010) > 0.25 {
		t.Fatalf("distal ATP diverged across dt: %.3f, %.3f, %.3f", atp005, atp010, atp020)
	}
}
