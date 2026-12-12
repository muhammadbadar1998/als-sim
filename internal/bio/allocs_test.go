//go:build !race

package bio_test

import (
	"testing"

	"github.com/muhammadbadar1998/als-sim/internal/bio"
	"github.com/muhammadbadar1998/als-sim/internal/engine"
)

func TestStepZeroAllocs(t *testing.T) {
	for _, mito := range []int{800, 5000} {
		m := bio.New()
		p := m.DefaultParams()
		p[bio.KeyMitoCount] = float64(mito)
		if err := m.SetParams(p); err != nil {
			t.Fatalf("mito=%d SetParams: %v", mito, err)
		}
		rng := engine.NewRNG(7)
		s := m.NewState()
		m.Init(s, rng)
		for i := 0; i < 5; i++ {
			m.Step(s, rng, 0.01)
			s.Step++
		}
		allocs := testing.AllocsPerRun(20, func() {
			m.Step(s, rng, 0.01)
			s.Step++
		})
		if allocs > 0 {
			t.Fatalf("mito=%d Step allocations = %v want 0", mito, allocs)
		}
	}
}
