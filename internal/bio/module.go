package bio

import (
	"math"

	"github.com/muhammadbadar1998/als-sim/internal/engine"
)

const basalATP = float32(3.0)

// Module implements the ALS axonal transport and energy-starvation model.
type Module struct {
	p             BioParams
	raw           engine.Params
	load          []int16
	pdeCPrime     []float64
	pdeDPrime     []float64
	cellHead      []int32
	cargoNext     []int32
	removed       []uint8
	rawSchedule   []engine.InterventionEvent
	compiledSched []compiledEvent
}

// New constructs the module with default parameters.
func New() *Module {
	m := &Module{}
	_ = m.SetParams(m.DefaultParams())
	return m
}

// ID returns the module identifier.
func (m *Module) ID() engine.ModuleID { return engine.ModuleALS }

// Info returns static module metadata.
func (m *Module) Info() engine.ModuleInfo {
	return engine.ModuleInfo{
		ID:          engine.ModuleALS,
		Name:        "Axonal Transport and Energy Starvation",
		Short:       "ALS axon",
		Description: "STMN2-mediated microtubule integrity and SNPH-mediated mitochondrial anchoring govern distal NMJ ATP survival.",
	}
}

// NewState allocates the SoA state for the current geometry and population.
func (m *Module) NewState() *engine.State {
	binUM := float32(5.0)
	bins := int(math.Floor(m.p.AxonLength / float64(binUM)))
	if bins < 2 {
		bins = 2
	}
	g := engine.Geometry{
		LengthUM: float32(m.p.AxonLength),
		Lanes:    m.p.Lanes,
		Bins:     bins,
		BinUM:    binUM,
	}
	return engine.NewState(g, 2*m.p.MitoCount)
}

// Init seeds tracks, ATP, and a spatially distributed mitochondrial population.
func (m *Module) Init(s *engine.State, rng *engine.RNG) {
	if m.load == nil || len(m.load) < len(s.Tracks.Integrity) {
		m.load = make([]int16, len(s.Tracks.Integrity))
	}
	if len(m.pdeCPrime) < s.Geometry.Bins {
		m.pdeCPrime = make([]float64, s.Geometry.Bins)
	}
	if len(m.pdeDPrime) < s.Geometry.Bins {
		m.pdeDPrime = make([]float64, s.Geometry.Bins)
	}
	cells := s.Geometry.Lanes * s.Geometry.Bins
	if len(m.cellHead) < cells {
		m.cellHead = make([]int32, cells)
	}
	maxCargo := 2*m.p.MitoCount + 16
	if len(m.cargoNext) < maxCargo {
		m.cargoNext = make([]int32, maxCargo)
	}
	if len(m.removed) < maxCargo {
		m.removed = make([]uint8, maxCargo)
	}
	for i := range s.Tracks.Integrity {
		s.Tracks.Integrity[i] = 1
		s.Tracks.Broken[i] = 0
		s.Tracks.Repair[i] = 0
	}
	for i := range s.Fields.ATP {
		s.Fields.ATP[i] = basalATP
		s.Fields.ATPTemp[i] = basalATP
	}
	for i := range s.Fields.Occupancy {
		s.Fields.Occupancy[i] = 0
	}
	for i := range s.Fields.Stress {
		s.Fields.Stress[i] = 0
		s.Fields.StressTemp[i] = 0
	}
	for i := range s.Fields.Ca {
		s.Fields.Ca[i] = 0
		s.Fields.CaTemp[i] = 0
	}
	for i := range s.Fields.ROS {
		s.Fields.ROS[i] = 0
		s.Fields.ROSTemp[i] = 0
	}
	m.resetScheduleTriggers()

	s.Obs.NMJHealth = 1
	s.Obs.DyingBack = 0
	s.Obs.RetractedUM = 0
	s.Obs.EffectiveLengthUM = s.Geometry.LengthUM
	s.Obs.MeanCa = 0
	s.Obs.DistalCa = 0
	s.Obs.MeanROS = 0
	s.Obs.ActiveSTMN2 = float32(m.p.STMN2)
	s.Obs.ActiveSNPHAnchor = float32(m.p.SNPHAnchor)
	s.Obs.ActiveSNPHRelease = float32(m.p.SNPHRelease)
	s.Obs.Recycled = 0
	s.Obs.MitophagyCleared = 0
	s.Obs.Spawned = int32(m.p.MitoCount)
	s.Obs.DockedCount = 0
	s.Activity = 0

	for i := 0; i < m.p.MitoCount; i++ {
		lane := uint8(rng.IntN(s.Geometry.Lanes))
		x := rng.Float32() * s.Geometry.LengthUM * 0.98
		health := 0.65 + 0.35*rng.Float32()
		state := engine.CargoAnterograde
		motor := engine.MotorKinesin
		attached := uint8(1)
		if rng.Float64() < 0.45 {
			state = engine.CargoRetrograde
			motor = engine.MotorDynein
		}
		timer := float32(0)
		if rng.Float64() < m.p.SNPHAnchor*0.18 {
			state = engine.CargoAnchored
			motor = engine.MotorNone
			timer = float32(0.5 + 4*rng.Float64())
			attached = 0
		}
		s.AddCargo(engine.Cargo{
			X:        x,
			Lane:     lane,
			Health:   health,
			State:    state,
			Vel:      0,
			SNPH:     float32(m.p.SNPHAnchor),
			Motor:    motor,
			Timer:    timer,
			Attached: attached,
			Size:     1,
		})
	}
	s.Obs.DistalATP = s.Fields.ATP[s.Geometry.Bins-1]
	s.Obs.MeanTrackIntegrity = 1
	s.Obs.MeanMitoHealth = 0.82
	s.Obs.MotorATP = 0
	s.Obs.AttachedFraction = 0.9
	s.Obs.MeanStress = 0
	s.Obs.MeanSize = 1
	s.Obs.Fused = 0
	s.Obs.Fissioned = 0

	if m.p.BurnInS > 0 {
		ticks := int(math.Round(m.p.BurnInS / 0.01))
		for tick := 0; tick < ticks; tick++ {
			m.Step(s, rng, 0.01)
			s.Time += 0.01
			s.Step++
		}
		s.Time = 0
		s.Step = 0
		m.resetScheduleTriggers()
		s.Obs.Fused = 0
		s.Obs.Fissioned = 0
		s.Obs.Recycled = 0
		s.Obs.MitophagyCleared = 0
		s.Obs.BreakEvents = 0
		s.Obs.MotorATP = 0
		s.Obs.Spawned = int32(len(s.Cargo.X))
		m.Observe(s)
	}
}

// Snapshot returns a deep state copy.
func (m *Module) Snapshot(s *engine.State) engine.Snapshot {
	return engine.Snapshot{State: s.Clone()}
}

// Restore copies a snapshot back into the live state pointer.
func (m *Module) Restore(s *engine.State, snap engine.Snapshot) error {
	if snap.State == nil {
		return nil
	}
	*s = *snap.State.Clone()
	return nil
}

// Observe returns the current telemetry.
func (m *Module) Observe(s *engine.State) engine.Telemetry {
	return engine.ObserveState(s)
}
