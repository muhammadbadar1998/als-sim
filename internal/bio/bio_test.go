package bio_test

import (
	"testing"

	"github.com/muhammadbadar1998/als-sim/internal/bio"
	"github.com/muhammadbadar1998/als-sim/internal/engine"
)

func newModule(t *testing.T, overrides map[string]float64) *bio.Module {
	t.Helper()
	m := bio.New()
	p := m.DefaultParams()
	for k, v := range overrides {
		p[k] = v
	}
	if err := m.SetParams(p); err != nil {
		t.Fatalf("SetParams: %v", err)
	}
	return m
}

func run(m *bio.Module, ticks int, seed int64) *engine.State {
	rng := engine.NewRNG(seed)
	state := m.NewState()
	state.Seed = seed
	m.Init(state, rng)
	stepDirect(m, state, rng, ticks)
	m.Observe(state)
	return state
}

func stepDirect(m *bio.Module, state *engine.State, rng *engine.RNG, ticks int) {
	for i := 0; i < ticks; i++ {
		m.Step(state, rng, 0.01)
		state.Time += 0.01
		state.Step++
	}
}

func TestParamSpecsComplete(t *testing.T) {
	specs := bio.New().ParamSpecs()
	if len(specs) != 24 {
		t.Fatalf("spec count: got %d want 24", len(specs))
	}
	seen := make(map[string]bool, len(specs))
	for _, s := range specs {
		if seen[s.Key] {
			t.Fatalf("duplicate spec key %q", s.Key)
		}
		seen[s.Key] = true
		if s.Default < s.Min || s.Default > s.Max {
			t.Errorf("spec %q default %v outside [%v,%v]", s.Key, s.Default, s.Min, s.Max)
		}
	}
	for _, key := range []string{bio.KeySTMN2, bio.KeySNPHAnchor, bio.KeyMitoCount, bio.KeyTrackCatastrophe} {
		if !seen[key] {
			t.Errorf("missing spec %q", key)
		}
	}
}

func TestSetParamsRejectsInvalid(t *testing.T) {
	m := bio.New()
	p := m.DefaultParams()
	p[bio.KeySTMN2] = 2
	if err := m.SetParams(p); err == nil {
		t.Fatal("STMN2 above range should fail")
	}
	p = m.DefaultParams()
	p["not_a_key"] = 1
	if err := m.SetParams(p); err == nil {
		t.Fatal("unknown key should fail")
	}
}

func TestInitInvariants(t *testing.T) {
	m := bio.New()
	p := m.DefaultParams()
	p[bio.KeyMitoCount] = 120
	p[bio.KeyLanes] = 4
	if err := m.SetParams(p); err != nil {
		t.Fatalf("SetParams: %v", err)
	}
	state := run(m, 0, 3)

	if got := state.CargoCount(); got != 120 {
		t.Fatalf("cargo count: got %d want 120", got)
	}
	if len(state.Tracks.Integrity) != state.Geometry.Lanes*state.Geometry.Bins {
		t.Fatalf("track grid size mismatch: %d", len(state.Tracks.Integrity))
	}
	for i := range state.Tracks.Integrity {
		if state.Tracks.Integrity[i] != 1 {
			t.Fatalf("track %d not initialized to 1: %v", i, state.Tracks.Integrity[i])
		}
	}
	for i := range state.Cargo.X {
		if state.Cargo.X[i] < 0 || state.Cargo.X[i] > state.Geometry.LengthUM {
			t.Fatalf("cargo %d x out of bounds: %v", i, state.Cargo.X[i])
		}
		if int(state.Cargo.Lane[i]) >= state.Geometry.Lanes {
			t.Fatalf("cargo %d lane out of bounds: %d", i, state.Cargo.Lane[i])
		}
		if state.Cargo.Health[i] <= 0 || state.Cargo.Health[i] > 1 {
			t.Fatalf("cargo %d health out of range: %v", i, state.Cargo.Health[i])
		}
	}
}

func TestRunnerDeterministic(t *testing.T) {
	cfg := engine.DefaultConfig(2026)
	r1, err := engine.NewRunner(bio.New(), cfg)
	if err != nil {
		t.Fatalf("runner 1: %v", err)
	}
	r2, err := engine.NewRunner(bio.New(), cfg)
	if err != nil {
		t.Fatalf("runner 2: %v", err)
	}
	r1.StepTicks(300)
	r2.StepTicks(300)

	var sig1, sig2 [32]byte
	r1.View(func(s *engine.State, _ engine.Telemetry) { sig1 = s.Signature() })
	r2.View(func(s *engine.State, _ engine.Telemetry) { sig2 = s.Signature() })
	if sig1 != sig2 {
		t.Fatal("same seed produced different state signatures")
	}

	cfgOther := engine.DefaultConfig(2027)
	r3, err := engine.NewRunner(bio.New(), cfgOther)
	if err != nil {
		t.Fatalf("runner 3: %v", err)
	}
	r3.StepTicks(300)
	var sig3 [32]byte
	r3.View(func(s *engine.State, _ engine.Telemetry) { sig3 = s.Signature() })
	if sig1 == sig3 {
		t.Fatal("different seeds produced identical signatures")
	}
}

func TestSnapshotRestoreContinues(t *testing.T) {
	r, err := engine.NewRunner(bio.New(), engine.DefaultConfig(11))
	if err != nil {
		t.Fatalf("runner: %v", err)
	}
	r.StepTicks(120)
	snap := r.Snapshot()
	if snap.State == nil || len(snap.RNG) == 0 {
		t.Fatal("snapshot incomplete")
	}
	r.StepTicks(80)
	var after [32]byte
	r.View(func(s *engine.State, _ engine.Telemetry) { after = s.Signature() })

	if err := r.Restore(snap); err != nil {
		t.Fatalf("Restore: %v", err)
	}
	r.StepTicks(80)
	var resumed [32]byte
	r.View(func(s *engine.State, _ engine.Telemetry) { resumed = s.Signature() })
	if after != resumed {
		t.Fatal("restore plus replay diverged from the original run")
	}
}

func TestTrackCatastropheScalesWithSTMN2(t *testing.T) {
	low := run(newModule(t, map[string]float64{
		bio.KeySTMN2:     0,
		bio.KeyMitoCount: 80,
	}), 1200, 5)
	high := run(newModule(t, map[string]float64{
		bio.KeySTMN2:     1,
		bio.KeyMitoCount: 80,
	}), 1200, 5)

	lowBroken, highBroken := 0, 0
	for i := range low.Tracks.Broken {
		lowBroken += int(low.Tracks.Broken[i])
		highBroken += int(high.Tracks.Broken[i])
	}
	if lowBroken <= highBroken {
		t.Fatalf("STMN2 loss should raise broken bins: low=%d high=%d", lowBroken, highBroken)
	}
}

func TestBrokenTrackStaysBrokenWithoutSTMN2(t *testing.T) {
	m := newModule(t, map[string]float64{bio.KeySTMN2: 0, bio.KeyMitoCount: 60})
	rng := engine.NewRNG(9)
	state := m.NewState()
	m.Init(state, rng)
	state.Tracks.Broken[0] = 1
	state.Tracks.Integrity[0] = 0.15
	stepDirect(m, state, rng, 500)
	if state.Tracks.Broken[0] != 1 {
		t.Fatal("broken bin repaired at STMN2=0")
	}
	if state.Tracks.Integrity[0] > 0.15 {
		t.Fatalf("broken integrity rose without repair: %v", state.Tracks.Integrity[0])
	}
}

func TestBrokenTrackRepairsWithSTMN2(t *testing.T) {
	m := newModule(t, map[string]float64{
		bio.KeySTMN2:       1,
		bio.KeyTrackRepair: 0.1,
		bio.KeyMitoCount:   60,
	})
	rng := engine.NewRNG(13)
	state := m.NewState()
	m.Init(state, rng)
	state.Tracks.Broken[0] = 1
	state.Tracks.Integrity[0] = 0.15

	repaired := false
	for i := 0; i < 20000; i++ {
		m.Step(state, rng, 0.01)
		state.Step++
		if state.Tracks.Broken[0] == 0 {
			repaired = true
			break
		}
	}
	if !repaired {
		t.Fatal("healthy STMN2 did not repair a broken bin")
	}
}

func TestATPStaysNonNegative(t *testing.T) {
	state := run(newModule(t, map[string]float64{bio.KeyMitoCount: 100}), 800, 21)
	for i, v := range state.Fields.ATP {
		if v < 0 {
			t.Fatalf("ATP bin %d negative: %v", i, v)
		}
	}
	if state.Obs.DistalATP < 0 {
		t.Fatalf("distal ATP negative: %v", state.Obs.DistalATP)
	}
}

func TestNMJStarvationDrivesDyingBack(t *testing.T) {
	m := newModule(t, map[string]float64{
		bio.KeyATPProduction: 0,
		bio.KeyNMJDemand:     20,
		bio.KeyMitoCount:     60,
	})
	rng := engine.NewRNG(31)
	state := m.NewState()
	m.Init(state, rng)
	stepDirect(m, state, rng, 300)

	if state.Obs.DistalATP != 0 {
		t.Fatalf("distal ATP should be depleted: %v", state.Obs.DistalATP)
	}
	if state.Obs.DyingBack <= 0 {
		t.Fatal("dying back did not accumulate under starvation")
	}
	if state.Obs.NMJHealth >= 1 {
		t.Fatalf("NMJ health did not fall: %v", state.Obs.NMJHealth)
	}
}

func TestObservablesBounded(t *testing.T) {
	state := run(newModule(t, map[string]float64{bio.KeyMitoCount: 150}), 600, 41)
	checks := []struct {
		name string
		v    float32
	}{
		{"mean track integrity", state.Obs.MeanTrackIntegrity},
		{"mean mito health", state.Obs.MeanMitoHealth},
		{"jam density", state.Obs.JamDensity},
		{"motor attachment", state.Obs.AttachedFraction},
		{"nmj health", state.Obs.NMJHealth},
		{"dying back", state.Obs.DyingBack},
	}
	for _, c := range checks {
		if c.v < 0 || c.v > 1 {
			t.Errorf("%s out of [0,1]: %v", c.name, c.v)
		}
	}
}

func TestMotorATPAccumulates(t *testing.T) {
	m := newModule(t, map[string]float64{
		bio.KeyATPProduction: 0,
		bio.KeyMotorATPCost:  1,
		bio.KeyMitoCount:     50,
		bio.KeySpawnRate:     0,
	})
	state := run(m, 200, 5)
	if state.Obs.MotorATP <= 0 {
		t.Fatalf("motor ATP did not accumulate: %v", state.Obs.MotorATP)
	}
	if state.Obs.AttachedFraction < 0 || state.Obs.AttachedFraction > 1 {
		t.Fatalf("motor attachment out of range: %v", state.Obs.AttachedFraction)
	}
}

func TestMotorDetachesAtBrokenTracks(t *testing.T) {
	m := newModule(t, map[string]float64{
		bio.KeyMitoCount:        50,
		bio.KeySpawnRate:        0,
		bio.KeyMotorAttach:      0.1,
		bio.KeyMotorDetach:      10,
		bio.KeyTrackCatastrophe: 0.1,
		bio.KeyTrackRepair:      0,
	})
	state := run(m, 1000, 7)
	if state.Obs.AttachedFraction >= 0.5 {
		t.Fatalf("motor attachment did not fall after broken tracks: %v", state.Obs.AttachedFraction)
	}
}

func TestStepAllocatesNothing(t *testing.T) {
	m := newModule(t, map[string]float64{bio.KeyMitoCount: 200})
	rng := engine.NewRNG(17)
	state := m.NewState()
	m.Init(state, rng)

	allocs := testing.AllocsPerRun(300, func() {
		m.Step(state, rng, 0.01)
		state.Step++
	})
	if allocs != 0 {
		t.Fatalf("Step allocates %.1f objects per tick, want 0", allocs)
	}
}
