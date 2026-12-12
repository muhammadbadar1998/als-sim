package bio_test

import (
	"testing"

	"github.com/muhammadbadar1998/als-sim/internal/bio"
	"github.com/muhammadbadar1998/als-sim/internal/engine"
)

func benchModule(b *testing.B, mito int) (*bio.Module, *engine.State, *engine.RNG) {
	b.Helper()
	m := bio.New()
	p := m.DefaultParams()
	p[bio.KeyMitoCount] = float64(mito)
	if err := m.SetParams(p); err != nil {
		b.Fatalf("SetParams: %v", err)
	}
	rng := engine.NewRNG(7)
	s := m.NewState()
	m.Init(s, rng)
	return m, s, rng
}

func BenchmarkStep800(b *testing.B) {
	m, s, rng := benchModule(b, 800)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.Step(s, rng, 0.01)
		s.Step++
	}
}

func BenchmarkStep5000(b *testing.B) {
	m, s, rng := benchModule(b, 5000)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.Step(s, rng, 0.01)
		s.Step++
	}
}

func BenchmarkObserve800(b *testing.B) {
	_, s, _ := benchModule(b, 800)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		engine.ObserveState(s)
	}
}
