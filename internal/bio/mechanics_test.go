package bio_test

import (
	"testing"

	"github.com/muhammadbadar1998/als-sim/internal/bio"
	"github.com/muhammadbadar1998/als-sim/internal/engine"
)

func TestSTMN2SpontaneousCatastropheAndRepair(t *testing.T) {
	m := bio.New()
	p := zeroBioParams(m, map[string]float64{
		bio.KeyAxonLength:       1000,
		bio.KeyLanes:            4,
		bio.KeyMitoCount:        50,
		bio.KeySTMN2:            0.05,
		bio.KeyTrackCatastrophe: 0.05,
		bio.KeyTrackRepair:      0,
		bio.KeyBreakThreshold:   10,
	})
	if err := m.SetParams(p); err != nil {
		t.Fatalf("SetParams: %v", err)
	}
	rng := engine.NewRNG(11)
	st := m.NewState()
	m.Init(st, rng)

	for step := 0; step < 500; step++ {
		m.Step(st, rng, 0.01)
		st.Step++
	}
	tel := m.Observe(st)
	if tel.BreakEvents == 0 || tel.BreakFraction == 0 {
		t.Fatalf("expected spontaneous STMN2-depleted breaks even below load threshold: events=%d frac=%v", tel.BreakEvents, tel.BreakFraction)
	}
	brokenBefore := tel.BreakFraction

	p[bio.KeySTMN2] = 0.9
	p[bio.KeyTrackCatastrophe] = 0
	p[bio.KeyTrackRepair] = 0.1
	if err := m.SetParams(p); err != nil {
		t.Fatalf("SetParams repair: %v", err)
	}
	for step := 0; step < 1500; step++ {
		m.Step(st, rng, 0.01)
		st.Step++
	}
	telAfter := m.Observe(st)
	if telAfter.BreakFraction >= brokenBefore {
		t.Fatalf("expected STMN2-gated repair to reduce broken bins: before=%v after=%v", brokenBefore, telAfter.BreakFraction)
	}
}

func TestLateralLaneSwitchingBypassesIsolatedBlock(t *testing.T) {
	m := bio.New()
	p := zeroBioParams(m, map[string]float64{
		bio.KeyAxonLength:       1000,
		bio.KeyLanes:            4,
		bio.KeyMitoCount:        50,
		bio.KeySNPHAnchor:       0,
		bio.KeySNPHDockRate:     0,
		bio.KeySNPHRelease:      0,
		bio.KeyLaneSwitchRate:   5.0,
		bio.KeyKinesinFast:      1.0,
		bio.KeyKinesinSlow:      1.0,
		bio.KeyTrackCatastrophe: 0,
	})
	if err := m.SetParams(p); err != nil {
		t.Fatalf("SetParams: %v", err)
	}
	rng := engine.NewRNG(12)
	st := m.NewState()
	m.Init(st, rng)
	// Replace cargo with 1 mobile cargo in lane 1 at x=99 (bin 19) and an anchored blocker at x=101 (bin 20).
	st.Cargo.X = st.Cargo.X[:0]
	st.Cargo.Lane = st.Cargo.Lane[:0]
	st.Cargo.Health = st.Cargo.Health[:0]
	st.Cargo.State = st.Cargo.State[:0]
	st.Cargo.Vel = st.Cargo.Vel[:0]
	st.Cargo.SNPH = st.Cargo.SNPH[:0]
	st.Cargo.Motor = st.Cargo.Motor[:0]
	st.Cargo.Timer = st.Cargo.Timer[:0]
	st.Cargo.Attached = st.Cargo.Attached[:0]
	st.Cargo.Size = st.Cargo.Size[:0]

	st.AddCargo(engine.Cargo{
		X: 99.9, Lane: 1, Health: 1, State: engine.CargoAnterograde,
		Vel: 1.0, SNPH: 0, Motor: engine.MotorKinesin, Attached: 1, Size: 1,
	})
	st.AddCargo(engine.Cargo{
		X: 101.0, Lane: 1, Health: 1, State: engine.CargoAnchored,
		Vel: 0, SNPH: 1, Motor: engine.MotorNone, Timer: 100, Attached: 0, Size: 1,
	})

	for step := 0; step < 1200; step++ {
		m.Step(st, rng, 0.01)
		st.Step++
	}
	if st.Cargo.Lane[0] == 1 {
		t.Fatalf("expected cargo to laterally switch out of blocked lane 1, stayed in lane %d at x=%v", st.Cargo.Lane[0], st.Cargo.X[0])
	}
	if st.Cargo.X[0] <= 105.0 {
		t.Fatalf("expected cargo to advance past roadblock bin after lane switch, x=%v", st.Cargo.X[0])
	}

	// Now block lanes 0, 1, and 2 at bin 30 (x=151) with LaneSwitchRate=0 and place cargo in lane 1 at x=149.9.
	p[bio.KeyLaneSwitchRate] = 0
	if err := m.SetParams(p); err != nil {
		t.Fatalf("SetParams jam: %v", err)
	}
	st.Cargo.X[0] = 149.995
	st.Cargo.Lane[0] = 1
	st.Cargo.State[0] = uint8(engine.CargoAnterograde)
	st.Cargo.Motor[0] = uint8(engine.MotorKinesin)
	st.Cargo.Vel[0] = 1.0
	st.Cargo.Timer[0] = 5.0
	st.Cargo.Attached[0] = 1
	for ln := uint8(0); ln <= 2; ln++ {
		st.AddCargo(engine.Cargo{
			X: 151.0, Lane: ln, Health: 1, State: engine.CargoAnchored,
			Vel: 0, SNPH: 1, Motor: engine.MotorNone, Timer: 100, Attached: 0, Size: 1,
		})
	}
	m.Step(st, rng, 0.01)
	if engine.CargoState(st.Cargo.State[0]) != engine.CargoJammed {
		t.Fatalf("expected blocked cargo to enter CargoJammed state, got %v", engine.CargoState(st.Cargo.State[0]))
	}
	tel := m.Observe(st)
	if tel.TrueJamFraction <= 0 {
		t.Fatalf("expected TrueJamFraction > 0 when cargo is jammed, got %v", tel.TrueJamFraction)
	}
}

func TestPerCargoSNPHDamageShedding(t *testing.T) {
	run := func(anchor float64) float32 {
		m := bio.New()
		p := zeroBioParams(m, map[string]float64{
			bio.KeyAxonLength:       1000,
			bio.KeyMitoCount:        50,
			bio.KeySNPHAnchor:       anchor,
			bio.KeySNPHDamageShed:   0.8,
			bio.KeyRecycleThreshold: 0.25,
			bio.KeyHealthDecay:      0,
		})
		if err := m.SetParams(p); err != nil {
			t.Fatalf("SetParams: %v", err)
		}
		rng := engine.NewRNG(13)
		st := m.NewState()
		m.Init(st, rng)
		st.Cargo.Health[0] = 0.1
		st.Cargo.SNPH[0] = float32(anchor)
		for step := 0; step < 500; step++ {
			m.Step(st, rng, 0.01)
			st.Step++
		}
		return st.Cargo.SNPH[0]
	}

	healthyShed := run(0.50)
	alsLocked := run(0.95)
	if healthyShed >= 0.45 {
		t.Fatalf("expected damaged cargo at moderate SNPHAnchor to shed SNPH below 0.45, got %v", healthyShed)
	}
	if 0.95-alsLocked >= 0.50-healthyShed {
		t.Fatalf("expected ALS lock-in (0.95) to suppress SNPH shedding compared to 0.50: locked=%v moderate=%v", alsLocked, healthyShed)
	}
}

func TestNMJBoundaryNoForcedAnchorAtZeroSNPH(t *testing.T) {
	m := bio.New()
	p := zeroBioParams(m, map[string]float64{
		bio.KeyAxonLength:       1000,
		bio.KeyLanes:            2,
		bio.KeyMitoCount:        50,
		bio.KeySNPHAnchor:       0,
		bio.KeySNPHDockRate:     0,
		bio.KeyActivityRate:     0,
		bio.KeyDemandStopProb:   0,
		bio.KeyRecycleThreshold: 0.25,
		bio.KeyKinesinFast:      1.0,
		bio.KeyKinesinSlow:      1.0,
	})
	if err := m.SetParams(p); err != nil {
		t.Fatalf("SetParams: %v", err)
	}
	rng := engine.NewRNG(14)
	st := m.NewState()
	m.Init(st, rng)
	st.Cargo.X = st.Cargo.X[:0]
	st.Cargo.Lane = st.Cargo.Lane[:0]
	st.Cargo.Health = st.Cargo.Health[:0]
	st.Cargo.State = st.Cargo.State[:0]
	st.Cargo.Vel = st.Cargo.Vel[:0]
	st.Cargo.SNPH = st.Cargo.SNPH[:0]
	st.Cargo.Motor = st.Cargo.Motor[:0]
	st.Cargo.Timer = st.Cargo.Timer[:0]
	st.Cargo.Attached = st.Cargo.Attached[:0]
	st.Cargo.Size = st.Cargo.Size[:0]

	// Cargo 0: healthy arriving at x=L with SNPH=0 -> should NOT be forced into CargoAnchored.
	st.AddCargo(engine.Cargo{
		X: 999.99, Lane: 0, Health: 0.9, State: engine.CargoAnterograde,
		Vel: 1.0, SNPH: 0, Motor: engine.MotorKinesin, Attached: 1, Size: 1,
	})
	// Cargo 1: damaged arriving at x=L -> should turn CargoRetrograde with MotorDynein.
	st.AddCargo(engine.Cargo{
		X: 999.99, Lane: 1, Health: 0.1, State: engine.CargoAnterograde,
		Vel: 1.0, SNPH: 0, Motor: engine.MotorKinesin, Attached: 1, Size: 1,
	})

	m.Step(st, rng, 0.01)
	if engine.CargoState(st.Cargo.State[0]) == engine.CargoAnchored {
		t.Fatalf("healthy cargo with zero SNPH must not forcibly anchor at x=L")
	}
	if engine.CargoState(st.Cargo.State[1]) != engine.CargoRetrograde || engine.MotorKind(st.Cargo.Motor[1]) != engine.MotorDynein {
		t.Fatalf("damaged cargo at x=L must turn retrograde on dynein: state=%v motor=%v", st.Cargo.State[1], st.Cargo.Motor[1])
	}
}

func TestFissionFusionSpatialHashDeterministicAndLinear(t *testing.T) {
	setup := func(seed int64) [32]byte {
		m := bio.New()
		p := zeroBioParams(m, map[string]float64{
			bio.KeyAxonLength:     1000,
			bio.KeyLanes:          2,
			bio.KeyMitoCount:      50,
			bio.KeyFissionRate:    0,
			bio.KeyFusionRate:     1.0,
			bio.KeyFusionDistance: 5.0,
			bio.KeyMitoSizeMax:    4.0,
			bio.KeyKinesinFast:    0.1,
			bio.KeyKinesinSlow:    0.1,
		})
		if err := m.SetParams(p); err != nil {
			t.Fatalf("SetParams: %v", err)
		}
		rng := engine.NewRNG(seed)
		st := m.NewState()
		m.Init(st, rng)
		st.Cargo.X = st.Cargo.X[:0]
		st.Cargo.Lane = st.Cargo.Lane[:0]
		st.Cargo.Health = st.Cargo.Health[:0]
		st.Cargo.State = st.Cargo.State[:0]
		st.Cargo.Vel = st.Cargo.Vel[:0]
		st.Cargo.SNPH = st.Cargo.SNPH[:0]
		st.Cargo.Motor = st.Cargo.Motor[:0]
		st.Cargo.Timer = st.Cargo.Timer[:0]
		st.Cargo.Attached = st.Cargo.Attached[:0]
		st.Cargo.Size = st.Cargo.Size[:0]

		// Cargo 0 at 100.0, Cargo 1 at 104.0 (farther), Cargo 2 at 100.5 (nearest).
		// Deterministic (distance, index) tie-breaking must fuse 0 with 2, leaving Cargo 1 (x=104) intact.
		for _, c := range []engine.Cargo{
			{X: 100.0, Lane: 0, Health: 0.8, State: engine.CargoAnchored, SNPH: 1, Timer: 50, Size: 1},
			{X: 104.0, Lane: 0, Health: 0.8, State: engine.CargoAnchored, SNPH: 1, Timer: 50, Size: 1},
			{X: 100.5, Lane: 0, Health: 0.8, State: engine.CargoAnchored, SNPH: 1, Timer: 50, Size: 1},
		} {
			st.AddCargo(c)
		}
		for step := 0; step < 2000 && len(st.Cargo.X) == 3; step++ {
			m.Step(st, rng, 0.01)
			st.Step++
		}
		if len(st.Cargo.X) != 2 {
			t.Fatalf("expected 1 fusion leaving 2 cargo, got %d", len(st.Cargo.X))
		}
		// Remaining two cargo should be the merged (~100.25) and untouched (104.0).
		found104 := false
		for _, x := range st.Cargo.X {
			if x > 103.5 && x < 104.5 {
				found104 = true
			}
		}
		if !found104 {
			t.Fatalf("expected nearest-neighbor fusion (100+100.5) leaving x=104 intact; got positions %v", st.Cargo.X)
		}
		return st.Signature()
	}

	if sigA, sigB := setup(21), setup(21); sigA != sigB {
		t.Fatalf("spatial-hash fusion not deterministic")
	}
}

func TestBurnInAdvancesToEquilibrium(t *testing.T) {
	m := bio.New()
	p := m.DefaultParams()
	p[bio.KeyBurnInS] = 20.0
	if err := m.SetParams(p); err != nil {
		t.Fatalf("SetParams: %v", err)
	}
	rng := engine.NewRNG(31)
	st := m.NewState()
	m.Init(st, rng)

	if st.Step != 0 || st.Time != 0 {
		t.Fatalf("expected Step=0 and Time=0 after burn-in reset, got step=%d time=%v", st.Step, st.Time)
	}
	if st.Obs.Fused != 0 || st.Obs.Fissioned != 0 || st.Obs.MotorATP != 0 || st.Obs.BreakEvents != 0 {
		t.Fatalf("expected cumulative counters reset to 0 after burn-in, got fused=%d fissioned=%d motorATP=%v breaks=%d",
			st.Obs.Fused, st.Obs.Fissioned, st.Obs.MotorATP, st.Obs.BreakEvents)
	}
	tel := m.Observe(st)
	if tel.StationaryFraction < 0.40 {
		t.Fatalf("expected stationary fraction equilibrated after 20s burn-in (>= 0.40), got %v", tel.StationaryFraction)
	}
}
