//go:build probe

package sim_test

import (
	"testing"

	"github.com/muhammadbadar1998/als-sim/internal/bio"
	"github.com/muhammadbadar1998/als-sim/internal/engine"
	"github.com/muhammadbadar1998/als-sim/internal/sim"
)

// TestV4PowerCheck sizes the held-out confirmation block from the Phase 25
// model's between-seed paired differences. The pre-registered rule is the
// smallest block, at least 10 seeds, whose F1 MDE is at most 1.0 ATP.
func TestV4PowerCheck(t *testing.T) {
	names := []string{
		"stmn2-loss-snph-brake",
		"stmn2-loss-snph-release",
		"stmn2-rescue-snph-brake",
		"dual-rescue",
	}
	const seeds = 10
	const duration = 120.0
	atp := make(map[string][]float64, len(names))
	for _, name := range names {
		preset, ok := sim.PresetByName(name)
		if !ok {
			t.Fatalf("preset %q missing", name)
		}
		m := bio.New()
		if err := m.SetParams(preset.Params()); err != nil {
			t.Fatalf("%s params: %v", name, err)
		}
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
			atp[name] = append(atp[name], m.Observe(st).DistalATP)
		}
	}

	contrasts := []struct {
		label string
		a, b  string
	}{
		{"release minus ALS-like", "stmn2-loss-snph-release", "stmn2-loss-snph-brake"},
		{"dual minus ALS-like", "dual-rescue", "stmn2-loss-snph-brake"},
		{"dual minus release", "dual-rescue", "stmn2-loss-snph-release"},
		{"STMN2 rescue minus ALS-like", "stmn2-rescue-snph-brake", "stmn2-loss-snph-brake"},
		{"dual minus STMN2 rescue", "dual-rescue", "stmn2-rescue-snph-brake"},
	}
	maxSD := 0.0
	for _, c := range contrasts {
		sd := pairedSD(atp[c.a], atp[c.b])
		if sd > maxSD {
			maxSD = sd
		}
		t.Logf("%s: paired SD %.3f", c.label, sd)
	}
	chosen := 0
	for _, n := range []int{10, 20, 30, 40, 60, 100, 150, 200, 250, 300, 310, 320, 350} {
		mde := sim.MinimumDetectableDifference(maxSD, n)
		t.Logf("n=%d: F1 MDE %.3f ATP", n, mde)
		if chosen == 0 && mde <= 1.0 {
			chosen = n
		}
	}
	if chosen == 0 {
		t.Fatalf("no candidate block reaches MDE 1.0 ATP; max paired SD %.3f", maxSD)
	}
	t.Logf("chosen held-out block: %d seeds per cell", chosen)
}

func pairedSD(a, b []float64) float64 {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	as := make([]sim.Sample, n)
	bs := make([]sim.Sample, n)
	for i := 0; i < n; i++ {
		as[i].DistalATP = a[i]
		bs[i].DistalATP = b[i]
	}
	return sim.PairedDiff(as, bs).SD
}
