//go:build probe

package bio_test

import (
	"math"
	"testing"

	"github.com/muhammadbadar1998/als-sim/internal/bio"
	"github.com/muhammadbadar1998/als-sim/internal/engine"
)

// The behavioral suite compares corrected-model phenotypes to published
// measurements (Kang et al. 2008 Cell 132:762-773). Velocity is a hard gate.
// The stationary pool is a gate after the Phase 25 mid-axon docking mechanism,
// and the deletion perturbation checks that lowering SNPH raises the motile
// fraction the way snph deletion does in the published data.

func behaviorPhenotypes(t *testing.T, seeds int) (motileFrac, anchoredFrac, meanVel float64) {
	return behaviorPhenotypesWith(t, seeds, nil)
}

func behaviorPhenotypesWith(t *testing.T, seeds int, overrides map[string]float64) (motileFrac, anchoredFrac, meanVel float64) {
	t.Helper()
	m := bio.New()
	p := m.DefaultParams()
	for k, v := range overrides {
		p[k] = v
	}
	if err := m.SetParams(p); err != nil {
		t.Fatalf("params: %v", err)
	}
	for s := 1; s <= seeds; s++ {
		rng := engine.NewRNG(int64(s))
		st := m.NewState()
		st.Seed = int64(s)
		m.Init(st, rng)
		for i := 0; i < 12000; i++ {
			m.Step(st, rng, 0.01)
			st.Time += 0.01
			st.Step++
		}
		m.Observe(st)
		total := len(st.Cargo.X)
		if total == 0 {
			t.Fatal("empty population")
		}
		motile, anchored, velSum, velN := 0, 0, 0.0, 0
		for i := range st.Cargo.X {
			stt := engine.CargoState(st.Cargo.State[i])
			if stt == engine.CargoAnterograde || stt == engine.CargoRetrograde {
				motile++
			}
			if stt == engine.CargoAnchored {
				anchored++
			}
			if st.Cargo.Vel[i] > 0 {
				velSum += float64(st.Cargo.Vel[i])
				velN++
			}
		}
		motileFrac += float64(motile) / float64(total)
		anchoredFrac += float64(anchored) / float64(total)
		if velN > 0 {
			meanVel += velSum / float64(velN)
		}
	}
	motileFrac /= float64(seeds)
	anchoredFrac /= float64(seeds)
	meanVel /= float64(seeds)
	return motileFrac, anchoredFrac, meanVel
}

func TestBehaviorVelocity(t *testing.T) {
	_, _, meanVel := behaviorPhenotypes(t, 10)
	// Kang 2008: motile mitochondria average 0.5 +/- 0.4 um/s.
	if meanVel < 0.1 || meanVel > 0.9 {
		t.Fatalf("mean motile velocity %.3f um/s outside published 0.5 +/- 0.4 um/s band", meanVel)
	}
	t.Logf("velocity gate: %.3f um/s in [0.1, 0.9]", meanVel)
}

func TestBehaviorMotileFraction(t *testing.T) {
	motileFrac, _, _ := behaviorPhenotypes(t, 10)
	// Kang 2008: 38 +/- 16% of axonal mitochondria are motile.
	low, high := 0.22, 0.54
	if motileFrac < low || motileFrac > high {
		t.Fatalf("motile fraction %.3f outside published 38 +/- 16%% (%0.2f-%0.2f)", motileFrac, low, high)
	}
	t.Logf("motile fraction gate: %.3f in [%.2f, %.2f]", motileFrac, low, high)
}

func TestBehaviorStationaryPool(t *testing.T) {
	_, anchoredFrac, _ := behaviorPhenotypes(t, 10)
	// Kang 2008: the SNPH stationary pool is about 62% of axonal mitochondria.
	low, high := 0.46, 0.78
	if anchoredFrac < low || anchoredFrac > high {
		t.Fatalf("stationary pool %.3f outside published ~62%% (%0.2f-%0.2f); mid-axon docking must keep a persistent pool", anchoredFrac, low, high)
	}
	t.Logf("stationary pool gate: %.3f in [%.2f, %.2f]", anchoredFrac, low, high)
}

// TestBehaviorDeletionPerturbation checks the mechanism response, not only the
// default point. Kang 2008: snph deletion raises the motile fraction to
// 76 +/- 20%. Lowering snph_anchor alone (release kinetics held at default)
// must move the motile fraction into that band and above the default.
func TestBehaviorDeletionPerturbation(t *testing.T) {
	defaultMotile, _, _ := behaviorPhenotypes(t, 10)
	lowMotile, _, _ := behaviorPhenotypesWith(t, 10, map[string]float64{bio.KeySNPHAnchor: 0.05})
	low, high := 0.56, 0.96
	if lowMotile < low || lowMotile > high {
		t.Fatalf("snph-deletion motile fraction %.3f outside published 76 +/- 20%% (%.2f-%.2f)", lowMotile, low, high)
	}
	if lowMotile <= defaultMotile {
		t.Fatalf("snph deletion did not raise motile fraction: default %.3f, deletion %.3f", defaultMotile, lowMotile)
	}
	t.Logf("deletion perturbation: motile %.3f -> %.3f, published band [%.2f, %.2f]", defaultMotile, lowMotile, low, high)
}

func TestBehaviorDensityDeviation(t *testing.T) {
	m := bio.New()
	p := m.DefaultParams()
	if err := m.SetParams(p); err != nil {
		t.Fatal(err)
	}
	// Per-lane density: 800 cargo / 8 lanes over 2000 um.
	perLane := float64(p[bio.KeyMitoCount]) / float64(p[bio.KeyLanes])
	densityPer10um := perLane / 200.0 // 2000 um / 10 um
	// Kang 2008: 1.7 +/- 0.4 mitochondria per 10 um. The model's per-lane
	// density is a documented deviation; the factor must be recorded, not silent.
	factor := densityPer10um / 1.7
	if math.Abs(factor-0.29) > 0.1 {
		t.Fatalf("recorded deviation: per-lane density %.2f per 10 um is %.2fx the published 1.7 per 10 um; factor %.2f outside the recorded 0.19-0.39 range", densityPer10um, factor, factor)
	}
	t.Logf("density deviation recorded: %.2f per 10 um per lane, %.2fx published 1.7 (deviation, not a gate)", densityPer10um, factor)
}
