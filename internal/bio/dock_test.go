package bio_test

import (
	"testing"

	"github.com/muhammadbadar1998/als-sim/internal/bio"
	"github.com/muhammadbadar1998/als-sim/internal/engine"
)

// dockOverrides isolates the docking mechanism from ATP, track, fission, and
// demand mechanics so a state change can only come from mid-axon docking.
func dockOverrides() map[string]float64 {
	return map[string]float64{
		bio.KeyMitoCount:        50,
		bio.KeySNPHAnchor:       1,
		bio.KeySNPHRelease:      0,
		bio.KeyActivityRate:     0,
		bio.KeyDemandStopProb:   0,
		bio.KeySpawnRate:        0,
		bio.KeyFissionRate:      0,
		bio.KeyFusionRate:       0,
		bio.KeyMotorATPCost:     0,
		bio.KeyTrackCatastrophe: 0,
		bio.KeyTrackRepair:      0,
		bio.KeyHealthDecay:      0,
		bio.KeyDemandZoneUM:     100,
	}
}

func singleCargo(t *testing.T, overrides map[string]float64, x float32) (*bio.Module, *engine.State, *engine.RNG) {
	t.Helper()
	m := newModule(t, overrides)
	rng := engine.NewRNG(7)
	st := m.NewState()
	st.Seed = 7
	m.Init(st, rng)
	for len(st.Cargo.X) > 1 {
		st.RemoveCargo(len(st.Cargo.X) - 1)
	}
	if len(st.Cargo.X) == 0 {
		t.Fatal("no cargo allocated")
	}
	st.Cargo.X[0] = x
	st.Cargo.Lane[0] = 0
	st.Cargo.State[0] = uint8(engine.CargoAnterograde)
	st.Cargo.Motor[0] = uint8(engine.MotorKinesin)
	st.Cargo.Vel[0] = 0
	st.Cargo.Timer[0] = 0
	st.Cargo.Attached[0] = 1
	st.Cargo.Size[0] = 1
	st.Cargo.Health[0] = 1
	return m, st, rng
}

func TestDockInShaftNotInDemandZone(t *testing.T) {
	overrides := dockOverrides()
	overrides[bio.KeySNPHDockRate] = 2
	m, shaft, rng := singleCargo(t, overrides, 1000)
	stepDirect(m, shaft, rng, 500)
	if got := engine.CargoState(shaft.Cargo.State[0]); got != engine.CargoAnchored {
		t.Fatalf("shaft cargo state %v, want anchored after 5 s at 2/s docking", got)
	}

	m2, zone, rng2 := singleCargo(t, overrides, 1950)
	stepDirect(m2, zone, rng2, 500)
	if got := engine.CargoState(zone.Cargo.State[0]); got == engine.CargoAnchored {
		t.Fatal("cargo docked inside the demand zone; mid-axon docking must stop at the zone boundary")
	}
}

func TestDockDisabledLeavesNoPool(t *testing.T) {
	overrides := dockOverrides()
	overrides[bio.KeySNPHDockRate] = 0
	overrides[bio.KeySNPHAnchor] = 0
	overrides[bio.KeyMitoCount] = 50
	m := newModule(t, overrides)
	rng := engine.NewRNG(11)
	st := m.NewState()
	st.Seed = 11
	m.Init(st, rng)
	stepDirect(m, st, rng, 4000)
	tel := m.Observe(st)
	if tel.StationaryFraction > 0.20 {
		t.Fatalf("stationary fraction %.3f with docking off; the pool should be near zero", tel.StationaryFraction)
	}
}

func TestAnchoredNotDisplacedByFusion(t *testing.T) {
	overrides := dockOverrides()
	overrides[bio.KeySNPHDockRate] = 0
	overrides[bio.KeyMitoCount] = 50
	overrides[bio.KeyFusionRate] = 1
	overrides[bio.KeyFusionDistance] = 5
	overrides[bio.KeyMitoSizeMax] = 2
	m := newModule(t, overrides)
	rng := engine.NewRNG(3)
	st := m.NewState()
	st.Seed = 3
	m.Init(st, rng)
	for len(st.Cargo.X) > 2 {
		st.RemoveCargo(len(st.Cargo.X) - 1)
	}
	if len(st.Cargo.X) != 2 {
		t.Fatalf("cargo count %d, want 2", len(st.Cargo.X))
	}
	st.Cargo.X[0], st.Cargo.Lane[0] = 1000, 0
	st.Cargo.State[0], st.Cargo.Motor[0] = uint8(engine.CargoAnchored), uint8(engine.MotorNone)
	st.Cargo.Vel[0], st.Cargo.Timer[0], st.Cargo.Attached[0], st.Cargo.Size[0], st.Cargo.Health[0] = 0, 0, 0, 1, 1
	st.Cargo.X[1], st.Cargo.Lane[1] = 1002, 0
	st.Cargo.State[1], st.Cargo.Motor[1] = uint8(engine.CargoAnterograde), uint8(engine.MotorKinesin)
	st.Cargo.Vel[1], st.Cargo.Timer[1], st.Cargo.Attached[1], st.Cargo.Size[1], st.Cargo.Health[1] = 0, 0, 1, 1, 1
	stepDirect(m, st, rng, 1000)
	if len(st.Cargo.X) != 1 {
		t.Fatalf("cargo count %d after fusion, want 1", len(st.Cargo.X))
	}
	if engine.CargoState(st.Cargo.State[0]) != engine.CargoAnchored {
		t.Fatalf("merged cargo state %v, want anchored", engine.CargoState(st.Cargo.State[0]))
	}
	if st.Cargo.X[0] != 1000 {
		t.Fatalf("merged cargo moved to %.2f, want anchored position 1000", st.Cargo.X[0])
	}
}

func TestDockDeterminism(t *testing.T) {
	m := newModule(t, nil)
	rngA := engine.NewRNG(42)
	a := m.NewState()
	a.Seed = 42
	m.Init(a, rngA)
	stepDirect(m, a, rngA, 2000)

	rngB := engine.NewRNG(42)
	b := m.NewState()
	b.Seed = 42
	m.Init(b, rngB)
	stepDirect(m, b, rngB, 2000)

	if a.Signature() != b.Signature() {
		t.Fatal("docking made the same seed produce different state signatures")
	}
}
