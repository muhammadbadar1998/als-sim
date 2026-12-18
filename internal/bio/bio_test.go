package bio_test

import (
	"sort"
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
	// The expected count is derived from the calibration registry, which the
	// calibration test locks to the same spec list. A new parameter must be
	// added to both or this test fails.
	if len(specs) != len(bio.CalibrationEntries()) {
		t.Fatalf("spec count: got %d want %d (calibration entries)", len(specs), len(bio.CalibrationEntries()))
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
		bio.KeySTMN2:          0,
		bio.KeyMitoCount:      80,
		bio.KeyBreakThreshold: 1,
	}), 1200, 5)
	high := run(newModule(t, map[string]float64{
		bio.KeySTMN2:          1,
		bio.KeyMitoCount:      80,
		bio.KeyBreakThreshold: 1,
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
	params := map[string]float64{
		bio.KeyMitoCount:        100,
		bio.KeySpawnRate:        0,
		bio.KeyMotorAttach:      0.1,
		bio.KeyMotorDetach:      10,
		bio.KeyTrackCatastrophe: 0.1,
		bio.KeyTrackRepair:      0,
	}
	broken := newModule(t, mergeParams(params, bio.KeyBreakThreshold, 1))
	state := run(broken, 1000, 7)
	if state.Obs.BreakEvents == 0 {
		t.Fatalf("no load-triggered track breaks: %v", state.Obs.BreakEvents)
	}
	clean := newModule(t, mergeParams(params, bio.KeyBreakThreshold, 64))
	cleanState := run(clean, 1000, 7)
	if cleanState.Obs.BreakEvents != 0 {
		t.Fatalf("clean run broke tracks: %v", cleanState.Obs.BreakEvents)
	}
	if state.Obs.AttachedFraction >= cleanState.Obs.AttachedFraction {
		t.Fatalf("attachment did not fall after broken tracks: %v vs %v", state.Obs.AttachedFraction, cleanState.Obs.AttachedFraction)
	}
}

func mergeParams(base map[string]float64, key string, v float64) map[string]float64 {
	out := make(map[string]float64, len(base)+1)
	for k, val := range base {
		out[k] = val
	}
	out[key] = v
	return out
}

// runAnchored builds a minimal module, parks anchored cargo per bin, and steps it.
func runAnchored(t *testing.T, threshold float64, ticks int, seed int64, placements map[int]int) *engine.State {
	t.Helper()
	m := newModule(t, map[string]float64{
		bio.KeyMitoCount:        50,
		bio.KeySpawnRate:        0,
		bio.KeyTrackCatastrophe: 0.01,
		bio.KeyTrackRepair:      0,
		bio.KeySTMN2:            0.35,
		bio.KeySNPHRelease:      0,
		bio.KeyFissionRate:      0,
		bio.KeyFusionRate:       0,
		bio.KeyBreakThreshold:   threshold,
	})
	rng := engine.NewRNG(seed)
	s := m.NewState()
	s.Seed = seed
	m.Init(s, rng)
	s.Cargo = engine.CargoSoA{}
	bins := make([]int, 0, len(placements))
	for bin := range placements {
		bins = append(bins, bin)
	}
	sort.Ints(bins)
	for _, bin := range bins {
		x := (float32(bin) + 0.5) * s.Geometry.BinUM
		for k := 0; k < placements[bin]; k++ {
			s.AddCargo(engine.Cargo{X: x, Lane: 0, Health: 1, State: engine.CargoAnchored, Size: 1})
		}
	}
	stepDirect(m, s, rng, ticks)
	m.Observe(s)
	return s
}

func TestBreakThresholdGating(t *testing.T) {
	// Four anchored cargo per bin is below the threshold of 5: nothing ever breaks.
	low := runAnchored(t, 5, 1200, 4, map[int]int{10: 4, 11: 4, 12: 4})
	if low.Obs.BreakEvents != 0 {
		t.Fatalf("breaks below threshold: %d", low.Obs.BreakEvents)
	}
	// Eight anchored cargo per bin is above the threshold: breaks must happen.
	high := runAnchored(t, 5, 1200, 4, map[int]int{10: 8, 11: 8, 12: 8})
	if high.Obs.BreakEvents == 0 {
		t.Fatalf("no breaks above threshold: %d", high.Obs.BreakEvents)
	}
}

func TestBreakExcessLoadScaling(t *testing.T) {
	// Same seed, same rate: a bin at occupancy 10 (excess 6) must break far more
	// often than a bin at occupancy 5 (excess 1).
	low := runAnchored(t, 5, 1200, 7, binsOf(30, 5))
	high := runAnchored(t, 5, 1200, 7, binsOf(30, 10))
	if high.Obs.BreakEvents <= 2*low.Obs.BreakEvents {
		t.Fatalf("excess load did not scale breaks: low=%d high=%d", low.Obs.BreakEvents, high.Obs.BreakEvents)
	}
}

func binsOf(n, count int) map[int]int {
	out := make(map[int]int, n)
	for i := 0; i < n; i++ {
		out[i] = count
	}
	return out
}

func TestBreakDeterminism(t *testing.T) {
	a := runAnchored(t, 5, 1200, 9, binsOf(20, 8))
	b := runAnchored(t, 5, 1200, 9, binsOf(20, 8))
	if a.Obs.BreakEvents != b.Obs.BreakEvents {
		t.Fatalf("break events differ on same seed: %d vs %d", a.Obs.BreakEvents, b.Obs.BreakEvents)
	}
	for i := range a.Tracks.Broken {
		if a.Tracks.Broken[i] != b.Tracks.Broken[i] {
			t.Fatalf("broken state diverged at %d", i)
		}
	}
}

func TestBreakObservables(t *testing.T) {
	loaded := runAnchored(t, 5, 1200, 2, binsOf(10, 8))
	if loaded.Obs.BreakEvents == 0 || loaded.Obs.BreakFraction <= 0 {
		t.Fatalf("break observables not set: events=%d fraction=%v", loaded.Obs.BreakEvents, loaded.Obs.BreakFraction)
	}
	empty := runAnchored(t, 5, 1200, 2, map[int]int{})
	if empty.Obs.BreakEvents != 0 || empty.Obs.BreakFraction != 0 {
		t.Fatalf("break observables on empty tracks: events=%d fraction=%v", empty.Obs.BreakEvents, empty.Obs.BreakFraction)
	}
}

func TestActivityState(t *testing.T) {
	on := run(newModule(t, map[string]float64{
		bio.KeyMitoCount:        50,
		bio.KeySpawnRate:        0,
		bio.KeyActivityRate:     2,
		bio.KeyActivityDecay:    0.5,
		bio.KeyActivityStopProb: 0,
	}), 1000, 3)
	if on.Obs.ActivityState <= 0 {
		t.Fatalf("activity state did not rise with arrivals: %v", on.Obs.ActivityState)
	}
	off := run(newModule(t, map[string]float64{
		bio.KeyMitoCount:        50,
		bio.KeySpawnRate:        0,
		bio.KeyActivityRate:     0,
		bio.KeyActivityStopProb: 0,
	}), 1000, 3)
	if off.Obs.ActivityState != 0 {
		t.Fatalf("activity state nonzero at rate 0: %v", off.Obs.ActivityState)
	}
}

func TestActivityDocking(t *testing.T) {
	// Anchored cargo strictly inside the zone (x in [1985, 1999]) are activity-
	// docked; cargo that reach x = 2000 are the axon-end pile and are excluded.
	dockedInZone := func(st *engine.State) int {
		n := 0
		for i := range st.Cargo.X {
			if engine.CargoState(st.Cargo.State[i]) == engine.CargoAnchored && st.Cargo.X[i] >= 1985 && st.Cargo.X[i] < 1999 {
				n++
			}
		}
		return n
	}
	base := map[string]float64{
		bio.KeyMitoCount:           50,
		bio.KeySpawnRate:           0,
		bio.KeyActivityRate:        20,
		bio.KeyActivityDecay:       0.1,
		bio.KeyActivityStopProb:    1,
		bio.KeyDemandStopProb:      0,
		bio.KeyActivityAnchorBonus: 0,
	}
	on := runWithParked(t, base, 5, 2000, 10)
	offBase := mergeParams(base, bio.KeyActivityRate, 0)
	off := runWithParked(t, offBase, 5, 2000, 10)
	nOn, nOff := dockedInZone(on), dockedInZone(off)
	if nOn <= nOff {
		t.Fatalf("activity did not raise zone docking: on=%d off=%d", nOn, nOff)
	}
	if on.Obs.DockedCount <= 0 {
		t.Fatalf("docked_count observable zero with activity: %d", on.Obs.DockedCount)
	}
}

func TestActivityObservables(t *testing.T) {
	state := runWithParked(t, map[string]float64{
		bio.KeyMitoCount:        50,
		bio.KeySpawnRate:        0,
		bio.KeyActivityRate:     20,
		bio.KeyActivityDecay:    0.1,
		bio.KeyActivityStopProb: 1,
		bio.KeyDemandStopProb:   0,
	}, 7, 2000, 10)
	if state.Obs.ActivityState <= 0 {
		t.Fatalf("activity_state observable not set: %v", state.Obs.ActivityState)
	}
	if state.Obs.DockedCount <= 0 {
		t.Fatalf("docked_count observable not set: %d", state.Obs.DockedCount)
	}
}

// runWithParked builds a module with no initialized cargo and parks `count`
// motile anterograde cargo just outside the distal zone, then steps `ticks`.
func runWithParked(t *testing.T, params map[string]float64, seed int64, ticks, count int) *engine.State {
	t.Helper()
	m := newModule(t, params)
	rng := engine.NewRNG(seed)
	s := m.NewState()
	s.Seed = seed
	m.Init(s, rng)
	s.Cargo = engine.CargoSoA{}
	for k := 0; k < count; k++ {
		x := float32(1955 + k*3)
		if x > 1984 {
			x = 1984
		}
		s.AddCargo(engine.Cargo{X: x, Lane: uint8(k % 8), Health: 1, State: engine.CargoAnterograde, Motor: engine.MotorKinesin, Timer: 0, Attached: 1, Size: 1})
	}
	stepDirect(m, s, rng, ticks)
	m.Observe(s)
	return s
}

func TestStressProducedAndCleared(t *testing.T) {
	m := newModule(t, map[string]float64{
		bio.KeyMitoCount:        100,
		bio.KeySpawnRate:        0,
		bio.KeyStressProduction: 0.05,
		bio.KeyStressDecay:      0,
	})
	state := run(m, 200, 3)
	if state.Obs.MeanStress <= 0 {
		t.Fatalf("stress field did not grow: %v", state.Obs.MeanStress)
	}
	zero := newModule(t, map[string]float64{
		bio.KeyMitoCount:        100,
		bio.KeySpawnRate:        0,
		bio.KeyStressProduction: 0,
	})
	clean := run(zero, 200, 3)
	if clean.Obs.MeanStress != 0 {
		t.Fatalf("zero production should keep stress at zero: %v", clean.Obs.MeanStress)
	}
}

func TestStressDamagesTracks(t *testing.T) {
	base := map[string]float64{
		bio.KeyMitoCount:         100,
		bio.KeySpawnRate:         0,
		bio.KeyTrackCatastrophe:  0,
		bio.KeyTrackRepair:       0.1,
		bio.KeyStressProduction:  0.05,
		bio.KeyStressDecay:       0,
		bio.KeyStressMitoDamage:  0,
		bio.KeyStressTrackDamage: 0,
	}
	control := newModule(t, base)
	damaged := newModule(t, map[string]float64{
		bio.KeyMitoCount:         100,
		bio.KeySpawnRate:         0,
		bio.KeyTrackCatastrophe:  0,
		bio.KeyTrackRepair:       0.1,
		bio.KeyStressProduction:  0.05,
		bio.KeyStressDecay:       0,
		bio.KeyStressMitoDamage:  0,
		bio.KeyStressTrackDamage: 0.05,
	})
	c := run(control, 300, 3)
	d := run(damaged, 300, 3)
	if d.Obs.MeanTrackIntegrity >= c.Obs.MeanTrackIntegrity {
		t.Fatalf("stress did not lower track integrity: control=%v damaged=%v", c.Obs.MeanTrackIntegrity, d.Obs.MeanTrackIntegrity)
	}
}

func TestStressDamagesMito(t *testing.T) {
	m := newModule(t, map[string]float64{
		bio.KeyMitoCount:        50,
		bio.KeySpawnRate:        0,
		bio.KeyHealthDecay:      0,
		bio.KeyStressProduction: 0,
		bio.KeyStressDecay:      0,
		bio.KeyStressDiffusion:  0,
		bio.KeyStressMitoDamage: 0.1,
	})
	rng := engine.NewRNG(3)
	state := m.NewState()
	m.Init(state, rng)
	for i := range state.Fields.Stress {
		state.Fields.Stress[i] = 1
	}
	for i := range state.Cargo.State {
		state.Cargo.State[i] = uint8(engine.CargoAnchored)
		state.Cargo.Attached[i] = 0
		state.Cargo.Timer[i] = 10
	}
	state.Step = 1
	before := state.Cargo.Health[0]
	m.Step(state, rng, 0.01)
	if state.Cargo.Health[0] >= before {
		t.Fatalf("stress did not lower mitochondrial health: before=%v after=%v", before, state.Cargo.Health[0])
	}
}

func TestStressDiffusion(t *testing.T) {
	m := newModule(t, map[string]float64{
		bio.KeyMitoCount:        50,
		bio.KeySpawnRate:        0,
		bio.KeyStressProduction: 0,
		bio.KeyStressDecay:      0,
		bio.KeyStressDiffusion:  1,
		bio.KeyStressMitoDamage: 0,
	})
	rng := engine.NewRNG(3)
	state := m.NewState()
	m.Init(state, rng)
	mid := len(state.Fields.Stress) / 2
	state.Fields.Stress[mid] = 1
	state.Step = 1
	m.Step(state, rng, 0.01)
	if state.Fields.Stress[mid] >= 1 {
		t.Fatalf("center stress did not fall: %v", state.Fields.Stress[mid])
	}
	if state.Fields.Stress[mid-1] <= 0 || state.Fields.Stress[mid+1] <= 0 {
		t.Fatalf("stress did not spread: left=%v right=%v", state.Fields.Stress[mid-1], state.Fields.Stress[mid+1])
	}
}

func TestFusionMergesCargo(t *testing.T) {
	m := newModule(t, map[string]float64{
		bio.KeyMitoCount:      50,
		bio.KeySpawnRate:      0,
		bio.KeyFissionRate:    0,
		bio.KeyFusionRate:     1,
		bio.KeyFusionDistance: 50,
		bio.KeyMitoSizeMax:    4,
		bio.KeyFusionRescue:   0.1,
	})
	rng := engine.NewRNG(3)
	state := m.NewState()
	m.Init(state, rng)
	before := len(state.Cargo.X)
	for i := 0; i < 400; i++ {
		m.Step(state, rng, 0.01)
	}
	if state.Obs.Fused <= 0 {
		t.Fatalf("no fusion events: %d", state.Obs.Fused)
	}
	if len(state.Cargo.X) >= before {
		t.Fatalf("fusion did not reduce the population: before=%d after=%d", before, len(state.Cargo.X))
	}
}

func TestFissionSplitsCargo(t *testing.T) {
	m := newModule(t, map[string]float64{
		bio.KeyMitoCount:     50,
		bio.KeySpawnRate:     0,
		bio.KeyFusionRate:    0,
		bio.KeyFissionRate:   1,
		bio.KeyFissionHealth: 0.9,
		bio.KeyMitoSizeMax:   4,
	})
	rng := engine.NewRNG(3)
	state := m.NewState()
	m.Init(state, rng)
	for i := range state.Cargo.Health {
		state.Cargo.Health[i] = 0.3
	}
	before := len(state.Cargo.X)
	for i := 0; i < 100; i++ {
		m.Step(state, rng, 0.01)
	}
	if state.Obs.Fissioned <= 0 {
		t.Fatalf("no fission events: %d", state.Obs.Fissioned)
	}
	if len(state.Cargo.X) <= before {
		t.Fatalf("fission did not grow the population: before=%d after=%d", before, len(state.Cargo.X))
	}
	if len(state.Cargo.X) > 100 {
		t.Fatalf("population exceeded the cap: %d", len(state.Cargo.X))
	}
}

func TestSizeScalesATP(t *testing.T) {
	total := func(s *engine.State) float64 {
		var sum float64
		for _, v := range s.Fields.ATP {
			sum += float64(v)
		}
		return sum
	}
	m := newModule(t, map[string]float64{bio.KeyMitoCount: 50, bio.KeySpawnRate: 0})
	small := m.NewState()
	m.Init(small, engine.NewRNG(5))
	large := m.NewState()
	m.Init(large, engine.NewRNG(5))
	for i := range large.Cargo.Size {
		large.Cargo.Size[i] = 2
	}
	smallBefore := total(small)
	largeBefore := total(large)
	m.Step(small, engine.NewRNG(9), 0.01)
	m.Step(large, engine.NewRNG(9), 0.01)
	smallGain := total(small) - smallBefore
	largeGain := total(large) - largeBefore
	if largeGain <= smallGain {
		t.Fatalf("larger mitochondria did not produce more ATP: small=%v large=%v", smallGain, largeGain)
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

func TestDemandStopOnlyInsideZone(t *testing.T) {
	m := newModule(t, map[string]float64{
		bio.KeyMitoCount:      200,
		bio.KeySpawnRate:      0,
		bio.KeyDemandStopProb: 1,
		bio.KeyDemandRestart:  0,
		bio.KeyDemandZoneUM:   50,
	})
	st := run(m, 3000, 11)
	outside := 0
	inside := 0
	for i := range st.Cargo.X {
		if engine.CargoState(st.Cargo.State[i]) != engine.CargoDemand {
			continue
		}
		if float64(st.Cargo.X[i]) >= 2000-50 {
			inside++
		} else {
			outside++
		}
	}
	if inside == 0 {
		t.Fatalf("no demand-stopped cargo inside the zone")
	}
	if outside != 0 {
		t.Fatalf("demand-stopped cargo outside the zone: %d", outside)
	}
}

func TestDemandRestartRate(t *testing.T) {
	m := newModule(t, map[string]float64{
		bio.KeyMitoCount:      50,
		bio.KeySpawnRate:      0,
		bio.KeyDemandStopProb: 0,
		bio.KeyDemandRestart:  1,
	})
	rng := engine.NewRNG(3)
	st := m.NewState()
	m.Init(st, rng)
	st.Cargo.X[0] = 1990
	for i := 1; i < len(st.Cargo.X); i++ {
		st.Cargo.State[i] = uint8(engine.CargoAnchored)
	}
	st.Cargo.State[0] = uint8(engine.CargoDemand)
	restarted := false
	for i := 0; i < 2000; i++ {
		m.Step(st, rng, 0.01)
		if engine.CargoState(st.Cargo.State[0]) != engine.CargoDemand {
			restarted = true
			break
		}
	}
	if !restarted {
		t.Fatalf("cargo did not restart at restart rate 1/s over 20 s")
	}
}

func TestDemandDeterminism(t *testing.T) {
	runOnce := func() uint64 {
		m := newModule(t, map[string]float64{
			bio.KeyMitoCount:      80,
			bio.KeyDemandStopProb: 0.6,
			bio.KeyDemandZoneUM:   100,
		})
		st := run(m, 800, 17)
		sig := st.Signature()
		return uint64(sig[0])<<56 | uint64(sig[1])<<48 | uint64(sig[2])<<40 | uint64(sig[3])<<32 | uint64(sig[4])<<24 | uint64(sig[5])<<16 | uint64(sig[6])<<8 | uint64(sig[7])
	}
	if a, b := runOnce(), runOnce(); a != b {
		t.Fatalf("demand mechanism is not deterministic: %d vs %d", a, b)
	}
}

func TestMotorATPNoFloat32Clamp(t *testing.T) {
	m := newModule(t, map[string]float64{
		bio.KeyMitoCount:    100,
		bio.KeyMotorATPCost: 0.02,
	})
	rng := engine.NewRNG(11)
	st := m.NewState()
	m.Init(st, rng)
	st.Obs.MotorATP = 4096.0
	for i := 0; i < 100; i++ {
		m.Step(st, rng, 0.01)
		st.Step++
	}
	if st.Obs.MotorATP <= 4096.0 {
		t.Fatalf("MotorATP saturated at %v (float32 ULP clamp); want > 4096.0", st.Obs.MotorATP)
	}
}
