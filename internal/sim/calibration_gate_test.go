//go:build probe

package sim_test

import (
	"math"
	"testing"

	"github.com/muhammadbadar1998/als-sim/internal/bio"
	"github.com/muhammadbadar1998/als-sim/internal/engine"
	"github.com/muhammadbadar1998/als-sim/internal/sim"
)

// TestStationaryPoolCalibrationGate is the Phase 25 five-scenario gate. It does
// not require a particular ordering; it checks that the model is finite, that
// the Healthy baseline stays viable, and it records the stationary fraction for
// every scenario.
func TestStationaryPoolCalibrationGate(t *testing.T) {
	names := []string{
		"baseline",
		"stmn2-loss-snph-brake",
		"stmn2-loss-snph-release",
		"stmn2-rescue-snph-brake",
		"dual-rescue",
	}
	const seeds = 10
	const duration = 120.0
	const threshold = 1.5
	const nmjThreshold = 0.5

	for _, name := range names {
		preset, ok := sim.PresetByName(name)
		if !ok {
			t.Fatalf("preset %q missing", name)
		}
		m := bio.New()
		if err := m.SetParams(preset.Params()); err != nil {
			t.Fatalf("%s params: %v", name, err)
		}
		var atpSum, stationarySum float64
		survival := 0
		for seed := 1; seed <= seeds; seed++ {
			rng := engine.NewRNG(int64(seed))
			st := m.NewState()
			st.Seed = int64(seed)
			m.Init(st, rng)
			for i := 0; i < int(duration/0.01); i++ {
				m.Step(st, rng, 0.01)
				st.Time += 0.01
				st.Step++
			}
			tel := m.Observe(st)
			if math.IsNaN(tel.DistalATP) || math.IsInf(tel.DistalATP, 0) || math.IsNaN(tel.StationaryFraction) {
				t.Fatalf("%s seed %d: non-finite telemetry", name, seed)
			}
			atpSum += tel.DistalATP
			stationarySum += tel.StationaryFraction
			if tel.DistalATP >= threshold && tel.NMJHealth >= nmjThreshold {
				survival++
			}
		}
		meanATP := atpSum / seeds
		meanStationary := stationarySum / seeds
		t.Logf("%s: mean distal ATP %.3f, survival %d/%d, stationary fraction %.3f", preset.Label, meanATP, survival, seeds, meanStationary)
		if name == "baseline" && survival < 7 {
			t.Fatalf("healthy baseline survival %d/%d below the pre-declared 7/10", survival, seeds)
		}
	}
}
