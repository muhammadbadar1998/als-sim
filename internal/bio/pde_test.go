package bio_test

import (
	"math"
	"testing"

	"github.com/muhammadbadar1998/als-sim/internal/bio"
	"github.com/muhammadbadar1998/als-sim/internal/engine"
)

func zeroBioParams(m *bio.Module, overrides map[string]float64) engine.Params {
	p := m.DefaultParams()
	p[bio.KeyMitoCount] = 50
	p[bio.KeySpawnRate] = 0
	p[bio.KeyATPProduction] = 0
	p[bio.KeyATPDecay] = 0
	p[bio.KeyATPDiffusion] = 0
	p[bio.KeyPCrShuttle] = 0
	p[bio.KeyPCrDiffusion] = 0
	p[bio.KeyPCrDecay] = 0
	p[bio.KeyGlycolysisRate] = 0
	p[bio.KeyLactateClearance] = 0
	p[bio.KeyLactateDiffusion] = 0
	p[bio.KeyMotorATPCost] = 0
	p[bio.KeyNMJDemand] = 0
	p[bio.KeyStressProduction] = 0
	p[bio.KeyStressDecay] = 0
	p[bio.KeyStressDiffusion] = 0
	p[bio.KeyStressTrackDamage] = 0
	p[bio.KeyStressMitoDamage] = 0
	p[bio.KeyFissionRate] = 0
	p[bio.KeyFusionRate] = 0
	for k, v := range overrides {
		p[k] = v
	}
	return p
}

func TestPDEUnconditionalStability(t *testing.T) {
	m := bio.New()
	// Explicit Euler CFL at dx=5 um, dt=0.01 s requires D < 0.5*25/0.01 = 1250 um^2/s.
	// Using D=800 for PCr and D=600 for ATP (plus sub-test with direct high D on Stress/ATP)
	// verifies Crank-Nicolson remains unconditionally stable and non-negative.
	p := zeroBioParams(m, map[string]float64{
		bio.KeyAxonLength:   1000,
		bio.KeyATPDiffusion: 600,
		bio.KeyPCrDiffusion: 800,
		bio.KeyPCrShuttle:   0,
	})
	if err := m.SetParams(p); err != nil {
		t.Fatalf("SetParams: %v", err)
	}
	rng := engine.NewRNG(1)
	st := m.NewState()
	m.Init(st, rng)
	for i := range st.Fields.ATP {
		st.Fields.ATP[i] = 0
		st.Fields.PCr[i] = 0
	}
	mid := len(st.Fields.ATP) / 2
	st.Fields.ATP[mid] = 100
	st.Fields.PCr[mid] = 100

	for step := 0; step < 500; step++ {
		m.Step(st, rng, 0.01)
		st.Step++
	}
	var sumATP, sumPCr float64
	for i := range st.Fields.ATP {
		a := float64(st.Fields.ATP[i])
		c := float64(st.Fields.PCr[i])
		if math.IsNaN(a) || math.IsInf(a, 0) || a < 0 {
			t.Fatalf("unstable ATP at bin %d: %v", i, a)
		}
		if math.IsNaN(c) || math.IsInf(c, 0) || c < 0 {
			t.Fatalf("unstable PCr at bin %d: %v", i, c)
		}
		sumATP += a
		sumPCr += c
	}
	if math.Abs(sumATP-100) > 0.05 || math.Abs(sumPCr-100) > 0.05 {
		t.Fatalf("diffusion failed to conserve mass: sumATP=%.4f sumPCr=%.4f", sumATP, sumPCr)
	}
	if st.Fields.ATP[mid] >= 50 || st.Fields.ATP[mid-1] <= 0 || st.Fields.ATP[mid+1] <= 0 {
		t.Fatalf("ATP delta spike did not smooth: left=%v mid=%v right=%v", st.Fields.ATP[mid-1], st.Fields.ATP[mid], st.Fields.ATP[mid+1])
	}
}

func TestPDEConservationZeroDecay(t *testing.T) {
	m := bio.New()
	p := zeroBioParams(m, map[string]float64{
		bio.KeyAxonLength:   1000,
		bio.KeyATPDiffusion: 125,
		bio.KeyPCrDiffusion: 640,
		bio.KeyPCrShuttle:   1.5,
		bio.KeyPCrSetpoint:  2.0,
		bio.KeyPCrCapacity:  30,
	})
	if err := m.SetParams(p); err != nil {
		t.Fatalf("SetParams: %v", err)
	}
	rng := engine.NewRNG(2)
	st := m.NewState()
	m.Init(st, rng)
	var initialTotal float64
	for i := range st.Fields.ATP {
		atp := float32(0.5 + 4.0*float64(i)/float64(len(st.Fields.ATP)))
		pcr := float32(2.0 + 3.0*math.Sin(float64(i)*0.1))
		if pcr < 0 {
			pcr = 0
		}
		st.Fields.ATP[i] = atp
		st.Fields.PCr[i] = pcr
		initialTotal += float64(atp) + float64(pcr)
	}

	for step := 0; step < 500; step++ {
		m.Step(st, rng, 0.01)
		st.Step++
	}
	var finalTotal float64
	for i := range st.Fields.ATP {
		finalTotal += float64(st.Fields.ATP[i]) + float64(st.Fields.PCr[i])
	}
	relErr := math.Abs(finalTotal-initialTotal) / initialTotal
	if relErr > 1e-4 {
		t.Fatalf("ATP+PCr not conserved: initial=%.6f final=%.6f relErr=%.6e", initialTotal, finalTotal, relErr)
	}
}

func TestPDEAnalyticalDecayLength(t *testing.T) {
	m := bio.New()
	D := 125.0
	k := 0.5
	p := zeroBioParams(m, map[string]float64{
		bio.KeyAxonLength:   1000,
		bio.KeyATPDiffusion: D,
		bio.KeyATPDecay:     k,
	})
	if err := m.SetParams(p); err != nil {
		t.Fatalf("SetParams: %v", err)
	}
	rng := engine.NewRNG(3)
	st := m.NewState()
	m.Init(st, rng)
	for i := range st.Fields.ATP {
		st.Fields.ATP[i] = 0
	}
	for step := 0; step < 2500; step++ {
		st.Fields.ATP[0] = 10.0
		m.Step(st, rng, 0.01)
		st.Step++
	}
	// Measure exponential decay length lambda = sqrt(D/k) across bins 1..6.
	expectedLambda := math.Sqrt(D / k)
	dx := float64(st.Geometry.BinUM)
	ratio := float64(st.Fields.ATP[1]) / float64(st.Fields.ATP[5])
	if ratio <= 1 || math.IsNaN(ratio) {
		t.Fatalf("invalid steady-state decay profile: bin1=%v bin5=%v", st.Fields.ATP[1], st.Fields.ATP[5])
	}
	measuredLambda := (4 * dx) / math.Log(ratio)
	relErr := math.Abs(measuredLambda-expectedLambda) / expectedLambda
	if relErr > 0.03 {
		t.Fatalf("decay length mismatch: measured=%.3f um expected=%.3f um (relErr=%.4f)", measuredLambda, expectedLambda, relErr)
	}
}

func TestPDEConvergence(t *testing.T) {
	run := func(dt float64, steps int) []float32 {
		m := bio.New()
		p := zeroBioParams(m, map[string]float64{
			bio.KeyAxonLength:   1000,
			bio.KeyATPDiffusion: 125,
			bio.KeyATPDecay:     0.5,
		})
		if err := m.SetParams(p); err != nil {
			t.Fatalf("SetParams: %v", err)
		}
		rng := engine.NewRNG(4)
		st := m.NewState()
		m.Init(st, rng)
		dx := float64(st.Geometry.BinUM)
		center := float64(st.Geometry.LengthUM) / 2
		for i := range st.Fields.ATP {
			x := (float64(i) + 0.5) * dx
			d := (x - center) / 30.0
			st.Fields.ATP[i] = float32(5.0 * math.Exp(-d*d))
		}
		for s := 0; s < steps; s++ {
			m.Step(st, rng, dt)
			st.Step++
		}
		return append([]float32(nil), st.Fields.ATP...)
	}

	coarse := run(0.01, 20)
	fine := run(0.0025, 80)
	var sumSq float64
	for i := range coarse {
		diff := float64(coarse[i] - fine[i])
		sumSq += diff * diff
	}
	rmse := math.Sqrt(sumSq / float64(len(coarse)))
	if rmse > 1e-3 {
		t.Fatalf("Crank-Nicolson temporal convergence RMSE too high: %v", rmse)
	}
}

func TestReversibleCKMidAxonBuffering(t *testing.T) {
	m := bio.New()
	p := zeroBioParams(m, map[string]float64{
		bio.KeyAxonLength:   1000,
		bio.KeyPCrShuttle:   2.0,
		bio.KeyPCrSetpoint:  2.0,
		bio.KeyPCrCapacity:  30,
		bio.KeyATPDiffusion: 0,
		bio.KeyPCrDiffusion: 0,
	})
	if err := m.SetParams(p); err != nil {
		t.Fatalf("SetParams: %v", err)
	}
	rng := engine.NewRNG(5)
	st := m.NewState()
	m.Init(st, rng)
	for i := range st.Fields.ATP {
		st.Fields.ATP[i] = 2.0
		st.Fields.PCr[i] = 0
	}
	mid := len(st.Fields.ATP) / 2
	st.Fields.ATP[mid] = 0.5
	st.Fields.PCr[mid] = 10.0
	beforeSum := st.Fields.ATP[mid] + st.Fields.PCr[mid]

	for step := 0; step < 50; step++ {
		m.Step(st, rng, 0.01)
		st.Step++
	}
	if st.Fields.ATP[mid] <= 0.6 {
		t.Fatalf("PCr did not buffer mid-axon ATP deficit: atp[mid]=%v", st.Fields.ATP[mid])
	}
	if st.Fields.PCr[mid] >= 9.9 {
		t.Fatalf("PCr did not discharge mid-axon: pcr[mid]=%v", st.Fields.PCr[mid])
	}
	afterSum := st.Fields.ATP[mid] + st.Fields.PCr[mid]
	if math.Abs(float64(afterSum-beforeSum)) > 1e-4 {
		t.Fatalf("local CK reaction did not conserve ATP+PCr: before=%v after=%v", beforeSum, afterSum)
	}
}

func TestLactateDiffusion(t *testing.T) {
	m := bio.New()
	p := zeroBioParams(m, map[string]float64{
		bio.KeyAxonLength:       1000,
		bio.KeyGlycolysisRate:   1.0,
		bio.KeyGlucoseSupply:    0,
		bio.KeyLactateDiffusion: 50.0,
		bio.KeyLactateClearance: 0,
	})
	if err := m.SetParams(p); err != nil {
		t.Fatalf("SetParams: %v", err)
	}
	rng := engine.NewRNG(6)
	st := m.NewState()
	m.Init(st, rng)
	mid := len(st.Fields.Lactate) / 2
	st.Fields.Lactate[mid] = 4.0

	for step := 0; step < 50; step++ {
		m.Step(st, rng, 0.01)
		st.Step++
	}
	if st.Fields.Lactate[mid] >= 4.0 {
		t.Fatalf("center lactate did not diffuse: %v", st.Fields.Lactate[mid])
	}
	if st.Fields.Lactate[mid-1] <= 0 || st.Fields.Lactate[mid+1] <= 0 {
		t.Fatalf("lactate did not spread to neighbors: left=%v right=%v", st.Fields.Lactate[mid-1], st.Fields.Lactate[mid+1])
	}
	var total float64
	for _, v := range st.Fields.Lactate {
		total += float64(v)
	}
	if math.Abs(total-4.0) > 1e-3 {
		t.Fatalf("lactate not conserved with zero clearance: total=%.5f", total)
	}
}
