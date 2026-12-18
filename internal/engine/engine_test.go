package engine_test

import (
	"math"
	"testing"

	"github.com/muhammadbadar1998/als-sim/internal/engine"
)

func TestRNGDeterministic(t *testing.T) {
	a := engine.NewRNG(12345)
	b := engine.NewRNG(12345)
	for i := 0; i < 64; i++ {
		if av, bv := a.Float64(), b.Float64(); av != bv {
			t.Fatalf("step %d: same seed diverged: %v != %v", i, av, bv)
		}
		if av, bv := a.IntN(97), b.IntN(97); av != bv {
			t.Fatalf("step %d: IntN diverged: %d != %d", i, av, bv)
		}
	}
	c := engine.NewRNG(54321)
	if a.Float64() == c.Float64() {
		t.Fatal("different seeds produced the same next value")
	}
}

func TestRNGRestoreResumes(t *testing.T) {
	rng := engine.NewRNG(7)
	for i := 0; i < 100; i++ {
		_ = rng.Float64()
	}
	snap := rng.Bytes()
	if len(snap) == 0 {
		t.Fatal("Bytes returned empty state")
	}
	want := make([]float64, 8)
	for i := range want {
		want[i] = rng.Float64()
	}
	if err := rng.Restore(snap); err != nil {
		t.Fatalf("Restore: %v", err)
	}
	for i := range want {
		if got := rng.Float64(); got != want[i] {
			t.Fatalf("step %d after restore: got %v want %v", i, got, want[i])
		}
	}
}

func TestRNGCloneIndependent(t *testing.T) {
	rng := engine.NewRNG(99)
	_ = rng.Float64()
	clone := rng.Clone()
	want := rng.Float64()
	if got := clone.Float64(); got != want {
		t.Fatalf("clone diverged: got %v want %v", got, want)
	}
	_ = clone.Float64()
	if rng.Float64() == clone.Float64() {
		t.Fatal("clone shares state with the original")
	}
}

func TestRNGRestoreRejectsEmpty(t *testing.T) {
	rng := engine.NewRNG(1)
	if err := rng.Restore(nil); err == nil {
		t.Fatal("Restore(nil) should fail")
	}
}

func sampleState() *engine.State {
	g := engine.NormalizeGeometry(engine.Geometry{LengthUM: 100, Lanes: 2, BinUM: 5})
	s := engine.NewState(g, 4)
	s.Time = 1.5
	s.Step = 150
	s.AddCargo(engine.Cargo{X: 10, Lane: 0, Health: 0.9, State: engine.CargoAnterograde, Vel: 0.5, SNPH: 0.6, Motor: engine.MotorKinesin, Timer: 0.2})
	s.AddCargo(engine.Cargo{X: 55, Lane: 1, Health: 0.4, State: engine.CargoRetrograde, Vel: 0.3, SNPH: 0.2, Motor: engine.MotorDynein, Timer: 0.1})
	s.Tracks.Integrity[3] = 0.5
	s.Fields.ATP[1] = 2.25
	return s
}

func TestStateCloneIsIndependent(t *testing.T) {
	orig := sampleState()
	clone := orig.Clone()
	if len(clone.Cargo.X) != len(orig.Cargo.X) {
		t.Fatalf("cargo count: got %d want %d", len(clone.Cargo.X), len(orig.Cargo.X))
	}
	orig.Cargo.X[0] = 999
	orig.Tracks.Integrity[3] = 0.1
	orig.Fields.ATP[1] = 0
	if clone.Cargo.X[0] != 10 {
		t.Fatalf("clone cargo aliased: %v", clone.Cargo.X[0])
	}
	if clone.Tracks.Integrity[3] != 0.5 {
		t.Fatalf("clone tracks aliased: %v", clone.Tracks.Integrity[3])
	}
	if clone.Fields.ATP[1] != 2.25 {
		t.Fatalf("clone ATP aliased: %v", clone.Fields.ATP[1])
	}
}

func TestSignatureDeterministicAndSensitive(t *testing.T) {
	a := sampleState()
	b := sampleState()
	if a.Signature() != b.Signature() {
		t.Fatal("identical states produced different signatures")
	}
	b.Cargo.Health[0] = 0.11
	if a.Signature() == b.Signature() {
		t.Fatal("signature ignored a cargo health change")
	}
}

func TestRemoveCargoSwapAndPop(t *testing.T) {
	s := engine.NewState(engine.NormalizeGeometry(engine.Geometry{LengthUM: 100, Lanes: 3, BinUM: 5}), 3)
	s.AddCargo(engine.Cargo{X: 10, Lane: 0, Health: 1})
	s.AddCargo(engine.Cargo{X: 20, Lane: 1, Health: 1})
	s.AddCargo(engine.Cargo{X: 30, Lane: 2, Health: 1})
	s.RemoveCargo(1)
	if s.CargoCount() != 2 {
		t.Fatalf("count: got %d want 2", s.CargoCount())
	}
	if s.Cargo.X[1] != 30 || s.Cargo.Lane[1] != 2 {
		t.Fatalf("swap-and-pop moved wrong entry: x=%v lane=%v", s.Cargo.X[1], s.Cargo.Lane[1])
	}
	s.RemoveCargo(99)
	s.RemoveCargo(-1)
	if s.CargoCount() != 2 {
		t.Fatal("out-of-range removal mutated the state")
	}
}

func TestNormalizeGeometryDefaults(t *testing.T) {
	g := engine.NormalizeGeometry(engine.Geometry{})
	if g.LengthUM != 2000 || g.Lanes != 1 || g.BinUM != 5 {
		t.Fatalf("defaults wrong: %+v", g)
	}
	if g.Bins != 400 {
		t.Fatalf("bins: got %d want 400", g.Bins)
	}
}

func TestBinOfAndTrackIndexClamp(t *testing.T) {
	g := engine.NormalizeGeometry(engine.Geometry{LengthUM: 100, Lanes: 2, BinUM: 5})
	s := engine.NewState(g, 0)
	if got := s.BinOf(-5); got != 0 {
		t.Fatalf("BinOf(-5): got %d want 0", got)
	}
	if got := s.BinOf(1000); got != g.Bins-1 {
		t.Fatalf("BinOf(1000): got %d want %d", got, g.Bins-1)
	}
	if got := s.TrackIndex(-1, -1); got != 0 {
		t.Fatalf("TrackIndex clamp low: got %d", got)
	}
	if got := s.TrackIndex(99, 99); got != (g.Lanes-1)*g.Bins+g.Bins-1 {
		t.Fatalf("TrackIndex clamp high: got %d", got)
	}
}

func TestValidateParams(t *testing.T) {
	specs := []engine.ParamSpec{
		{Key: "a", Kind: engine.ParamFloat, Min: 0, Max: 1},
		{Key: "b", Kind: engine.ParamInt, Min: 0, Max: 10},
		{Key: "c", Kind: engine.ParamBool, Min: 0, Max: 1},
	}
	valid := engine.Params{"a": 0.5, "b": 3, "c": 1}
	if err := engine.ValidateParams(specs, valid); err != nil {
		t.Fatalf("valid params rejected: %v", err)
	}
	cases := []struct {
		name string
		p    engine.Params
	}{
		{"unknown", engine.Params{"a": 0.5, "b": 3, "c": 1, "z": 1}},
		{"missing", engine.Params{"a": 0.5, "c": 1}},
		{"out of range", engine.Params{"a": 2, "b": 3, "c": 1}},
		{"non-integer", engine.Params{"a": 0.5, "b": 1.5, "c": 1}},
		{"bad bool", engine.Params{"a": 0.5, "b": 3, "c": 2}},
		{"nan", engine.Params{"a": math.NaN(), "b": 3, "c": 1}},
	}
	for _, tc := range cases {
		if err := engine.ValidateParams(specs, tc.p); err == nil {
			t.Errorf("%s: expected error", tc.name)
		}
	}
}

func TestDefaultAndCloneParams(t *testing.T) {
	specs := []engine.ParamSpec{{Key: "a", Default: 0.25}, {Key: "b", Default: 7}}
	p := engine.DefaultParams(specs)
	if p["a"] != 0.25 || p["b"] != 7 {
		t.Fatalf("defaults wrong: %+v", p)
	}
	c := engine.CloneParams(p)
	c["a"] = 9
	if p["a"] != 0.25 {
		t.Fatal("CloneParams aliased the source map")
	}
	if engine.ParamValue(p, "missing", 3) != 3 {
		t.Fatal("ParamValue fallback failed")
	}
}

func TestKymoRing(t *testing.T) {
	ring := engine.NewKymoRing(2)
	ring.Add(engine.KymoFrame{Step: 1, Codes: []uint8{1}})
	ring.Add(engine.KymoFrame{Step: 2, Codes: []uint8{2}})
	ring.Add(engine.KymoFrame{Step: 3, Codes: []uint8{3}})
	if ring.Len() != 2 {
		t.Fatalf("len: got %d want 2", ring.Len())
	}
	recent := ring.Recent(10)
	if len(recent) != 2 || recent[0].Step != 2 || recent[1].Step != 3 {
		t.Fatalf("Recent order wrong: %+v", recent)
	}
	since := ring.Since(2)
	if len(since) != 1 || since[0].Step != 3 {
		t.Fatalf("Since wrong: %+v", since)
	}
	recent[0].Codes[0] = 99
	if ring.Recent(1)[0].Codes[0] != 3 {
		t.Fatal("Recent returned aliased slice data")
	}
}

func TestCaptureKymo(t *testing.T) {
	g := engine.NormalizeGeometry(engine.Geometry{LengthUM: 50, Lanes: 2, BinUM: 5})
	s := engine.NewState(g, 1)
	s.Tracks.Integrity[0] = 0.5
	s.AddCargo(engine.Cargo{X: 12, Lane: 1, State: engine.CargoAnchored})
	frame := engine.CaptureKymo(s)
	lane, bin := 1, s.BinOf(12)
	idx := lane*g.Bins + bin
	if frame.Codes[idx] != 4 {
		t.Fatalf("anchored cargo code: got %d want 4", frame.Codes[idx])
	}
	if frame.Tracks[0] != 128 {
		t.Fatalf("track quantization: got %d want 128", frame.Tracks[0])
	}
	if frame.Step != s.Step {
		t.Fatalf("frame step: got %d want %d", frame.Step, s.Step)
	}
}

func TestCaptureKymoDirectionalAndProfile(t *testing.T) {
	g := engine.NormalizeGeometry(engine.Geometry{LengthUM: 1000, Lanes: 4, BinUM: 5})
	s := engine.NewState(g, 8)
	for i := range s.Tracks.Integrity {
		s.Tracks.Integrity[i] = 1
	}
	s.Tracks.Broken[0] = 1
	s.Tracks.Integrity[0] = 0.15

	for i := range s.Fields.ATP {
		s.Fields.ATP[i] = float32(i) * 0.1
		s.Fields.PCr[i] = 5.0
		s.Fields.Stress[i] = 0.25
		s.Fields.Lactate[i] = 0.5
	}

	s.AddCargo(engine.Cargo{X: 12, Lane: 0, State: engine.CargoAnterograde})
	s.AddCargo(engine.Cargo{X: 22, Lane: 0, State: engine.CargoRetrograde})
	s.AddCargo(engine.Cargo{X: 32, Lane: 0, State: engine.CargoDemand})
	s.AddCargo(engine.Cargo{X: 42, Lane: 0, State: engine.CargoAnchored})
	s.AddCargo(engine.Cargo{X: 52, Lane: 0, State: engine.CargoJammed})

	frame := engine.CaptureKymo(s)
	want := []struct {
		x    float32
		code uint8
	}{
		{12, 1}, {22, 2}, {32, 3}, {42, 4}, {52, 5},
	}
	for _, w := range want {
		idx := s.BinOf(w.x)
		if frame.Codes[idx] != w.code {
			t.Fatalf("x=%v code: got %d want %d", w.x, frame.Codes[idx], w.code)
		}
	}
	if frame.Tracks[0] != 0 {
		t.Fatalf("broken track must encode 0, got %d", frame.Tracks[0])
	}
	if frame.Tracks[1] < 1 {
		t.Fatalf("intact track must encode >= 1, got %d", frame.Tracks[1])
	}
	if frame.Profile.Bins <= 0 || frame.Profile.Bins > 100 {
		t.Fatalf("profile bins out of bounds: %d", frame.Profile.Bins)
	}
	if len(frame.Profile.ATP) != frame.Profile.Bins ||
		len(frame.Profile.PCr) != frame.Profile.Bins ||
		len(frame.Profile.Stress) != frame.Profile.Bins ||
		len(frame.Profile.Lactate) != frame.Profile.Bins ||
		len(frame.Profile.BrokenFrac) != frame.Profile.Bins {
		t.Fatalf("profile slice lengths do not match bins=%d", frame.Profile.Bins)
	}
	if frame.Profile.BrokenFrac[0] <= 0 {
		t.Fatalf("expected non-zero broken_frac in first bucket, got %v", frame.Profile.BrokenFrac[0])
	}
}

type noopModule struct{}

func (noopModule) ID() engine.ModuleID            { return "noop" }
func (noopModule) Info() engine.ModuleInfo        { return engine.ModuleInfo{ID: "noop"} }
func (noopModule) ParamSpecs() []engine.ParamSpec { return nil }
func (noopModule) DefaultParams() engine.Params   { return nil }
func (noopModule) Params() engine.Params          { return nil }
func (noopModule) SetParams(engine.Params) error  { return nil }
func (noopModule) NewState() *engine.State {
	return engine.NewState(engine.Geometry{LengthUM: 100, Lanes: 2, BinUM: 5}, 16)
}
func (noopModule) Init(*engine.State, *engine.RNG)          {}
func (noopModule) Step(*engine.State, *engine.RNG, float64) {}
func (noopModule) Observe(s *engine.State) engine.Telemetry { return engine.ObserveState(s) }
func (noopModule) Snapshot(s *engine.State) engine.Snapshot { return engine.Snapshot{State: s.Clone()} }
func (noopModule) Restore(s *engine.State, snap engine.Snapshot) error {
	*s = *snap.State.Clone()
	return nil
}

func TestSetSpeedUpTo64x(t *testing.T) {
	r, err := engine.NewRunner(noopModule{}, engine.DefaultConfig(1))
	if err != nil {
		t.Fatalf("NewRunner: %v", err)
	}
	r.SetSpeed(64)
	if got := r.Speed(); got != 64 {
		t.Fatalf("Speed(64): got %v want 64", got)
	}
	r.SetSpeed(200)
	if got := r.Speed(); got != 64 {
		t.Fatalf("Speed(200) clamp: got %v want 64", got)
	}
}

func TestTelemetryCargoBreakdownSums(t *testing.T) {
	g := engine.NormalizeGeometry(engine.Geometry{LengthUM: 100, Lanes: 2, BinUM: 5})
	s := engine.NewState(g, 10)
	s.AddCargo(engine.Cargo{X: 10, Lane: 0, State: engine.CargoAnterograde, Attached: 1})
	s.AddCargo(engine.Cargo{X: 20, Lane: 0, State: engine.CargoRetrograde, Attached: 1})
	s.AddCargo(engine.Cargo{X: 30, Lane: 0, State: engine.CargoAnterograde, Attached: 0})
	s.AddCargo(engine.Cargo{X: 40, Lane: 0, State: engine.CargoAnchored, Attached: 0})
	s.AddCargo(engine.Cargo{X: 50, Lane: 0, State: engine.CargoJammed, Attached: 1})
	s.AddCargo(engine.Cargo{X: 95, Lane: 0, State: engine.CargoDemand, Attached: 0})

	tel := engine.ObserveState(s)
	if math.Abs(tel.MotileFraction-2.0/6.0) > 1e-6 {
		t.Fatalf("MotileFraction: got %v want %v", tel.MotileFraction, 2.0/6.0)
	}
	if math.Abs(tel.DetachedFraction-1.0/6.0) > 1e-6 {
		t.Fatalf("DetachedFraction: got %v want %v", tel.DetachedFraction, 1.0/6.0)
	}
	if math.Abs(tel.DemandFraction-1.0/6.0) > 1e-6 {
		t.Fatalf("DemandFraction: got %v want %v", tel.DemandFraction, 1.0/6.0)
	}
	if math.Abs(tel.StationaryFraction-1.0/6.0) > 1e-6 {
		t.Fatalf("StationaryFraction: got %v want %v", tel.StationaryFraction, 1.0/6.0)
	}
	activeJammed := 1.0 / 6.0
	sum := tel.MotileFraction + tel.DetachedFraction + tel.StationaryFraction + tel.DemandFraction + activeJammed
	if math.Abs(sum-1.0) > 1e-6 {
		t.Fatalf("breakdown sum: got %v want 1.0", sum)
	}
}
