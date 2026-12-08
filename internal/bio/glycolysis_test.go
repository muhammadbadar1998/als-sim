package bio_test

import (
	"testing"

	"github.com/muhammadbadar1998/als-sim/internal/bio"
	"github.com/muhammadbadar1998/als-sim/internal/engine"
)

func TestGlycolysisOffByDefault(t *testing.T) {
	m := bio.New()
	p := m.DefaultParams()
	if p[bio.KeyGlycolysisRate] != 0 {
		t.Fatalf("glycolysis must default off: %v", p[bio.KeyGlycolysisRate])
	}
	rng := engine.NewRNG(1)
	st := m.NewState()
	m.Init(st, rng)
	for i := 0; i < 100; i++ {
		m.Step(st, rng, 0.01)
	}
	if st.GlycolysisATP != 0 {
		t.Fatalf("glycolysis ATP with pathway off: %v", st.GlycolysisATP)
	}
	for _, v := range st.Fields.Lactate {
		if v != 0 {
			t.Fatalf("lactate with pathway off: %v", v)
		}
	}
}

func TestGlycolysisProducesATPAndLactate(t *testing.T) {
	m := bio.New()
	p := m.DefaultParams()
	p[bio.KeyGlycolysisRate] = 5
	p[bio.KeySpawnRate] = 0
	p[bio.KeyMitoCount] = 50
	if err := m.SetParams(p); err != nil {
		t.Fatalf("SetParams: %v", err)
	}
	rng := engine.NewRNG(2)
	st := m.NewState()
	m.Init(st, rng)
	for i := 0; i < 200; i++ {
		m.Step(st, rng, 0.01)
	}
	if st.GlycolysisATP <= 0 {
		t.Fatalf("glycolysis ATP not produced: %v", st.GlycolysisATP)
	}
	mean := 0.0
	for _, v := range st.Fields.Lactate {
		mean += float64(v)
	}
	if mean <= 0 {
		t.Fatalf("lactate not produced: %v", mean)
	}
}

func TestGlycolysisDeterminism(t *testing.T) {
	run := func() [32]byte {
		m := bio.New()
		p := m.DefaultParams()
		p[bio.KeyGlycolysisRate] = 5
		p[bio.KeyMitoCount] = 80
		if err := m.SetParams(p); err != nil {
			t.Fatalf("SetParams: %v", err)
		}
		rng := engine.NewRNG(9)
		st := m.NewState()
		m.Init(st, rng)
		for i := 0; i < 500; i++ {
			m.Step(st, rng, 0.01)
		}
		return st.Signature()
	}
	if a, b := run(), run(); a != b {
		t.Fatalf("glycolysis not deterministic")
	}
}
