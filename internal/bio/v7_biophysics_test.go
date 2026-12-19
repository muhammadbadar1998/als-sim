package bio_test

import (
	"testing"

	"github.com/muhammadbadar1998/als-sim/internal/bio"
	"github.com/muhammadbadar1998/als-sim/internal/engine"
)

func TestROSZombieCascade(t *testing.T) {
	runArm := func(leak, trackDmg, mitoDmg float64) (meanROS, trackInt, mitoHealth float64) {
		m := newModule(t, map[string]float64{
			bio.KeyMitoCount:      120,
			bio.KeySTMN2:          0.15,
			bio.KeySNPHAnchor:     0.95,
			bio.KeySNPHRelease:    0.01,
			bio.KeyROSDamageLeak:  leak,
			bio.KeyROSTrackDamage: trackDmg,
			bio.KeyROSMitoDamage:  mitoDmg,
		})
		rng := engine.NewRNG(41)
		s := m.NewState()
		m.Init(s, rng)
		for i := range s.Cargo.Health {
			s.Cargo.Health[i] = 0.15
		}
		for i := 0; i < 600; i++ {
			m.Step(s, rng, 0.01)
			s.Time += 0.01
			s.Step++
		}
		tel := m.Observe(s)
		return tel.MeanROS, tel.MeanTrackIntegrity, tel.MeanMitoHealth
	}

	rosOff, trOff, mhOff := runArm(0, 0, 0)
	rosOn, trOn, mhOn := runArm(0.8, 0.08, 0.08)
	if rosOff != 0 {
		t.Fatalf("expected 0 ROS with leak off, got %v", rosOff)
	}
	if rosOn <= 0.05 {
		t.Fatalf("expected significant ROS buildup from damaged mitochondria, got %v", rosOn)
	}
	if trOn >= trOff {
		t.Fatalf("expected ROS to degrade track integrity: on=%v off=%v", trOn, trOff)
	}
	if mhOn >= mhOff {
		t.Fatalf("expected ROS to degrade bystander mito health: on=%v off=%v", mhOn, mhOff)
	}
}

func TestCaMiro1ArrestAndExcitotoxicity(t *testing.T) {
	m := newModule(t, map[string]float64{
		bio.KeyMitoCount:         80,
		bio.KeyCaInfluxRate:      3.0,
		bio.KeyCaMitoBuffer:      0.5,
		bio.KeyMiroCaArrest:      1.5,
		bio.KeyCaExcitotoxDamage: 0.1,
		bio.KeyActivityRate:      10.0,
	})
	rng := engine.NewRNG(13)
	s := m.NewState()
	m.Init(s, rng)
	// Inject distal Ca2+ spike and position a motile mitochondrion there.
	last := s.Geometry.Bins - 1
	s.Fields.Ca[last] = 4.0
	s.Cargo.X[0] = s.Geometry.LengthUM - 2
	s.Cargo.State[0] = uint8(engine.CargoAnterograde)
	s.Cargo.Health[0] = 0.9

	// Test healthy buffering + excitotoxicity + Miro1 arrest.
	caStart := s.Fields.Ca[last]
	arrested := false
	for i := 0; i < 150; i++ {
		m.Step(s, rng, 0.01)
		s.Time += 0.01
		s.Step++
		if engine.CargoState(s.Cargo.State[0]) == engine.CargoDemand {
			arrested = true
		}
	}
	if !arrested {
		t.Fatalf("expected Miro1 Ca2+ arrest to halt motile mitochondrion in high Ca2+")
	}
	if s.Fields.Ca[last] >= caStart {
		t.Fatalf("expected mitochondrial buffering/decay to lower spiked Ca2+: start=%v end=%v", caStart, s.Fields.Ca[last])
	}
	detail, ok := engine.InspectCargoByIndex(s, 0)
	if !ok || detail.Index != 0 {
		t.Fatalf("InspectCargoByIndex failed: %+v %v", detail, ok)
	}
}

func TestATPCoupledRepairAndMichaelisMentenMotors(t *testing.T) {
	// Zero ATP must halt track repair when atp_repair_km > 0.
	mRep := newModule(t, map[string]float64{
		bio.KeySTMN2:         1.0,
		bio.KeyTrackRepair:   0.1,
		bio.KeyATPRepairKm:   1.0,
		bio.KeyMitoCount:     50,
		bio.KeyATPProduction: 0,
	})
	rng := engine.NewRNG(5)
	s := mRep.NewState()
	mRep.Init(s, rng)
	for i := range s.Fields.ATP {
		s.Fields.ATP[i] = 0
	}
	s.Tracks.Broken[0] = 1
	s.Tracks.Integrity[0] = 0.15
	s.Tracks.Repair[0] = 0
	for i := 0; i < 100; i++ {
		mRep.Step(s, rng, 0.01)
		s.Step++
	}
	if s.Tracks.Broken[0] == 0 || s.Tracks.Repair[0] != 0 {
		t.Fatalf("expected zero ATP to stall repair when atp_repair_km > 0, broken=%d repair=%v", s.Tracks.Broken[0], s.Tracks.Repair[0])
	}

	// Michaelis-Menten velocity slows smoothly at low ATP.
	mVel := newModule(t, map[string]float64{
		bio.KeyMitoCount:     50,
		bio.KeyMotorATPKm:    1.0,
		bio.KeyMotorATPCost:  0,
		bio.KeyATPProduction: 0,
		bio.KeyATPDecay:      0,
		bio.KeyATPDiffusion:  0,
		bio.KeySNPHDockRate:  0,
	})
	runVel := func(atp float32) float32 {
		r := engine.NewRNG(9)
		st := mVel.NewState()
		mVel.Init(st, r)
		for i := range st.Fields.ATP {
			st.Fields.ATP[i] = atp
		}
		st.Cargo.X[0] = 500
		st.Cargo.State[0] = uint8(engine.CargoAnterograde)
		st.Cargo.Motor[0] = uint8(engine.MotorKinesin)
		st.Cargo.Attached[0] = 1
		st.Cargo.Vel[0] = 0.8
		st.Cargo.Timer[0] = 2.0
		mVel.Step(st, r, 0.01)
		return st.Cargo.X[0] - 500
	}
	dxLow := runVel(0.25)
	dxHigh := runVel(5.0)
	if dxLow <= 0 || dxHigh <= dxLow {
		t.Fatalf("expected smooth Michaelis-Menten speed scaling: dxLow=%v dxHigh=%v", dxLow, dxHigh)
	}
}

func TestNMJPhysicalRetractionIrreversibility(t *testing.T) {
	m := newModule(t, map[string]float64{
		bio.KeyAxonLength:     1000,
		bio.KeyMitoCount:      50,
		bio.KeyNMJRetractRate: 40,
		bio.KeyDyingBackRate:  1.0,
		bio.KeyATPProduction:  0,
		bio.KeyNMJDemand:      5.0,
	})
	rng := engine.NewRNG(7)
	s := m.NewState()
	m.Init(s, rng)
	for i := 0; i < 1200; i++ {
		m.Step(s, rng, 0.01)
		s.Time += 0.01
		s.Step++
	}
	retracted := s.Obs.RetractedUM
	if retracted < 350 {
		t.Fatalf("expected retraction past 35%% (350 um), got %v", retracted)
	}
	// Restore full health & ATP: past 35% retraction must stay locked irreversible!
	s.Obs.DyingBack = 0
	s.Obs.NMJHealth = 1.0
	for i := range s.Fields.ATP {
		s.Fields.ATP[i] = 10.0
	}
	for i := 0; i < 200; i++ {
		m.Step(s, rng, 0.01)
		s.Time += 0.01
		s.Step++
	}
	if s.Obs.RetractedUM < retracted-1e-3 {
		t.Fatalf("expected irreversible retraction above 35%%, regrew from %v to %v", retracted, s.Obs.RetractedUM)
	}
}

func TestInterventionTimelineStepRampPulseAndTrigger(t *testing.T) {
	m := newModule(t, map[string]float64{
		bio.KeyMitoCount:     50,
		bio.KeySTMN2:         0.80,
		bio.KeySNPHAnchor:    0.62,
		bio.KeyATPProduction: 0,
	})
	err := m.SetSchedule([]engine.InterventionEvent{
		{TargetKey: bio.KeySTMN2, Mode: "ramp", TimeS: 0, EndTimeS: 10, OffValue: 0.80, Value: 0.10, Label: "TDP-43 ramp"},
		{TargetKey: bio.KeySNPHAnchor, Mode: "pulse", TimeS: 0, PeriodS: 4, DutyCycle: 0.25, Value: 0.05, OffValue: 0.62, Label: "pulse"},
		{TargetKey: bio.KeySNPHRelease, Mode: "step", TimeS: 0, TriggerATPLt: 2.0, Value: 0.90, Label: "trigger"},
	})
	if err != nil {
		t.Fatalf("SetSchedule: %v", err)
	}
	rng := engine.NewRNG(3)
	s := m.NewState()
	m.Init(s, rng)
	s.Obs.DistalATP = 3.0
	s.Time = 0.5
	m.Step(s, rng, 0.01)
	if s.Obs.ActiveSNPHAnchor < 0.04 || s.Obs.ActiveSNPHAnchor > 0.06 {
		t.Fatalf("pulse ON phase expected SNPHAnchor=0.05, got %v", s.Obs.ActiveSNPHAnchor)
	}
	if s.Obs.ActiveSNPHRelease >= 0.8 {
		t.Fatalf("trigger should not fire at DistalATP=3.0, got %v", s.Obs.ActiveSNPHRelease)
	}

	s.Time = 2.5
	s.Obs.DistalATP = 1.0
	m.Step(s, rng, 0.01)
	if s.Obs.ActiveSNPHAnchor < 0.60 {
		t.Fatalf("pulse OFF phase expected SNPHAnchor=0.62, got %v", s.Obs.ActiveSNPHAnchor)
	}
	if s.Obs.ActiveSNPHRelease < 0.89 {
		t.Fatalf("trigger should latch at DistalATP=1.0, got %v", s.Obs.ActiveSNPHRelease)
	}
	if s.Obs.ActiveSTMN2 >= 0.70 || s.Obs.ActiveSTMN2 <= 0.55 {
		t.Fatalf("ramp at t=2.5s (0.80->0.10 over 10s) expected ~0.625, got %v", s.Obs.ActiveSTMN2)
	}
	// Latch must persist even if DistalATP recovers above threshold!
	s.Obs.DistalATP = 5.0
	m.Step(s, rng, 0.01)
	if s.Obs.ActiveSNPHRelease < 0.89 {
		t.Fatalf("expected trigger latch to persist, got %v", s.Obs.ActiveSNPHRelease)
	}
}

func TestStepZeroAllocsV7(t *testing.T) {
	m := newModule(t, map[string]float64{
		bio.KeyMitoCount:         200,
		bio.KeyROSDamageLeak:     0.4,
		bio.KeyROSTrackDamage:    0.04,
		bio.KeyROSMitoDamage:     0.03,
		bio.KeyCaInfluxRate:      1.5,
		bio.KeyCaMitoBuffer:      0.6,
		bio.KeyMiroCaArrest:      0.35,
		bio.KeyCaExcitotoxDamage: 0.02,
		bio.KeyATPRepairKm:       1.0,
		bio.KeyMotorATPKm:        0.15,
		bio.KeyNMJRetractRate:    1.5,
	})
	_ = m.SetSchedule([]engine.InterventionEvent{
		{TargetKey: bio.KeySTMN2, Mode: "ramp", TimeS: 0, EndTimeS: 100, OffValue: 0.8, Value: 0.1},
		{TargetKey: bio.KeySNPHAnchor, Mode: "pulse", TimeS: 0, PeriodS: 10, DutyCycle: 0.3, Value: 0.05, OffValue: 0.62},
	})
	rng := engine.NewRNG(19)
	s := m.NewState()
	m.Init(s, rng)
	for i := 0; i < 5; i++ {
		m.Step(s, rng, 0.01)
		s.Time += 0.01
		s.Step++
	}
	allocs := testing.AllocsPerRun(50, func() {
		m.Step(s, rng, 0.01)
		s.Time += 0.01
		s.Step++
	})
	if allocs > 0 {
		t.Fatalf("v7 Step allocated %.1f objects per tick, want 0", allocs)
	}
}

func TestLaserSeverAndTetanicBurst(t *testing.T) {
	m := newModule(t, map[string]float64{bio.KeyMitoCount: 80, bio.KeyCaInfluxRate: 1.0})
	rng := engine.NewRNG(2)
	s := m.NewState()
	m.Init(s, rng)
	broken := m.LaserSever(s, 500, 515)
	if broken <= 0 {
		t.Fatalf("expected LaserSever to break tracks, got %d", broken)
	}
	last := s.Geometry.Bins - 1
	s.Fields.ATP[last] = 5.0
	m.TetanicBurst(s, 1.0)
	if s.Fields.Ca[last] <= 1.0 {
		t.Fatalf("expected TetanicBurst to spike distal Ca2+, got %v", s.Fields.Ca[last])
	}
	if s.Fields.ATP[last] >= 5.0 {
		t.Fatalf("expected TetanicBurst to consume distal ATP, got %v", s.Fields.ATP[last])
	}
}
