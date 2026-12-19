package engine

import (
	"crypto/sha256"
	"encoding/binary"
	"math"
)

// NewState allocates a flat SoA state for the given geometry.
func NewState(g Geometry, capacity int) *State {
	g = NormalizeGeometry(g)
	if capacity < 0 {
		capacity = 0
	}
	cells := g.Lanes * g.Bins
	return &State{
		Geometry: g,
		Cargo: CargoSoA{
			X:        make([]float32, 0, capacity),
			Lane:     make([]uint8, 0, capacity),
			Health:   make([]float32, 0, capacity),
			State:    make([]uint8, 0, capacity),
			Vel:      make([]float32, 0, capacity),
			SNPH:     make([]float32, 0, capacity),
			Motor:    make([]uint8, 0, capacity),
			Timer:    make([]float32, 0, capacity),
			Attached: make([]uint8, 0, capacity),
			Size:     make([]float32, 0, capacity),
		},
		Tracks: TrackSoA{
			Integrity: make([]float32, cells),
			Broken:    make([]uint8, cells),
			Repair:    make([]float32, cells),
		},
		Fields: FieldSoA{
			ATP:        make([]float32, g.Bins),
			ATPTemp:    make([]float32, g.Bins),
			PCr:        make([]float32, g.Bins),
			PCrTemp:    make([]float32, g.Bins),
			Lactate:    make([]float32, g.Bins),
			Stress:     make([]float32, g.Bins),
			StressTemp: make([]float32, g.Bins),
			Ca:         make([]float32, g.Bins),
			CaTemp:     make([]float32, g.Bins),
			ROS:        make([]float32, g.Bins),
			ROSTemp:    make([]float32, g.Bins),
			Occupancy:  make([]int16, cells),
		},
	}
}

// NormalizeGeometry applies safe defaults and clamps.
func NormalizeGeometry(g Geometry) Geometry {
	if g.LengthUM <= 0 {
		g.LengthUM = 2000
	}
	if g.Lanes < 1 {
		g.Lanes = 1
	}
	if g.BinUM <= 0 {
		g.BinUM = 5
	}
	if g.Bins < 2 {
		g.Bins = int(math.Floor(float64(g.LengthUM / g.BinUM)))
	}
	if g.Bins < 2 {
		g.Bins = 2
	}
	return g
}

// CargoCount returns the number of live cargo entries.
func (s *State) CargoCount() int { return len(s.Cargo.X) }

// BinOf maps a position in micrometres to a clamped bin index.
func (s *State) BinOf(x float32) int {
	if s.Geometry.Bins <= 0 {
		return 0
	}
	i := int(x / s.Geometry.BinUM)
	if i < 0 {
		return 0
	}
	if i >= s.Geometry.Bins {
		return s.Geometry.Bins - 1
	}
	return i
}

// TrackIndex maps a lane and bin to the flat track index.
func (s *State) TrackIndex(lane int, bin int) int {
	if lane < 0 {
		lane = 0
	}
	if lane >= s.Geometry.Lanes {
		lane = s.Geometry.Lanes - 1
	}
	if bin < 0 {
		bin = 0
	}
	if bin >= s.Geometry.Bins {
		bin = s.Geometry.Bins - 1
	}
	return lane*s.Geometry.Bins + bin
}

// AddCargo appends one mitochondrion and returns its index.
func (s *State) AddCargo(c Cargo) int {
	s.Cargo.X = append(s.Cargo.X, c.X)
	s.Cargo.Lane = append(s.Cargo.Lane, c.Lane)
	s.Cargo.Health = append(s.Cargo.Health, c.Health)
	s.Cargo.State = append(s.Cargo.State, uint8(c.State))
	s.Cargo.Vel = append(s.Cargo.Vel, c.Vel)
	s.Cargo.SNPH = append(s.Cargo.SNPH, c.SNPH)
	s.Cargo.Motor = append(s.Cargo.Motor, uint8(c.Motor))
	s.Cargo.Timer = append(s.Cargo.Timer, c.Timer)
	s.Cargo.Attached = append(s.Cargo.Attached, c.Attached)
	s.Cargo.Size = append(s.Cargo.Size, c.Size)
	return len(s.Cargo.X) - 1
}

// RemoveCargo removes index i with swap-and-pop across every cargo slice.
func (s *State) RemoveCargo(i int) {
	last := len(s.Cargo.X) - 1
	if i < 0 || i > last {
		return
	}
	if i != last {
		s.Cargo.X[i] = s.Cargo.X[last]
		s.Cargo.Lane[i] = s.Cargo.Lane[last]
		s.Cargo.Health[i] = s.Cargo.Health[last]
		s.Cargo.State[i] = s.Cargo.State[last]
		s.Cargo.Vel[i] = s.Cargo.Vel[last]
		s.Cargo.SNPH[i] = s.Cargo.SNPH[last]
		s.Cargo.Motor[i] = s.Cargo.Motor[last]
		s.Cargo.Timer[i] = s.Cargo.Timer[last]
		s.Cargo.Attached[i] = s.Cargo.Attached[last]
		s.Cargo.Size[i] = s.Cargo.Size[last]
	}
	s.Cargo.X = s.Cargo.X[:last]
	s.Cargo.Lane = s.Cargo.Lane[:last]
	s.Cargo.Health = s.Cargo.Health[:last]
	s.Cargo.State = s.Cargo.State[:last]
	s.Cargo.Vel = s.Cargo.Vel[:last]
	s.Cargo.SNPH = s.Cargo.SNPH[:last]
	s.Cargo.Motor = s.Cargo.Motor[:last]
	s.Cargo.Timer = s.Cargo.Timer[:last]
	s.Cargo.Attached = s.Cargo.Attached[:last]
	s.Cargo.Size = s.Cargo.Size[:last]
}

// Clone deep-copies the state. Snapshots are plain struct copies plus slice
// copies; no pointer graph is serialized.
func (s *State) Clone() *State {
	out := &State{
		Time:          s.Time,
		Step:          s.Step,
		Geometry:      s.Geometry,
		Obs:           s.Obs,
		GlycolysisATP: s.GlycolysisATP,
		Activity:      s.Activity,
		Seed:          s.Seed,
		Cargo: CargoSoA{
			X:        append([]float32(nil), s.Cargo.X...),
			Lane:     append([]uint8(nil), s.Cargo.Lane...),
			Health:   append([]float32(nil), s.Cargo.Health...),
			State:    append([]uint8(nil), s.Cargo.State...),
			Vel:      append([]float32(nil), s.Cargo.Vel...),
			SNPH:     append([]float32(nil), s.Cargo.SNPH...),
			Motor:    append([]uint8(nil), s.Cargo.Motor...),
			Timer:    append([]float32(nil), s.Cargo.Timer...),
			Attached: append([]uint8(nil), s.Cargo.Attached...),
			Size:     append([]float32(nil), s.Cargo.Size...),
		},
		Tracks: TrackSoA{
			Integrity: append([]float32(nil), s.Tracks.Integrity...),
			Broken:    append([]uint8(nil), s.Tracks.Broken...),
			Repair:    append([]float32(nil), s.Tracks.Repair...),
		},
		Fields: FieldSoA{
			ATP:        append([]float32(nil), s.Fields.ATP...),
			ATPTemp:    append([]float32(nil), s.Fields.ATPTemp...),
			PCr:        append([]float32(nil), s.Fields.PCr...),
			PCrTemp:    append([]float32(nil), s.Fields.PCrTemp...),
			Lactate:    append([]float32(nil), s.Fields.Lactate...),
			Stress:     append([]float32(nil), s.Fields.Stress...),
			StressTemp: append([]float32(nil), s.Fields.StressTemp...),
			Ca:         append([]float32(nil), s.Fields.Ca...),
			CaTemp:     append([]float32(nil), s.Fields.CaTemp...),
			ROS:        append([]float32(nil), s.Fields.ROS...),
			ROSTemp:    append([]float32(nil), s.Fields.ROSTemp...),
			Occupancy:  append([]int16(nil), s.Fields.Occupancy...),
		},
	}
	return out
}

// Signature hashes the full mutable state for determinism tests.
func (s *State) Signature() [32]byte {
	h := sha256.New()
	var buf [8]byte
	u64 := func(v uint64) {
		binary.LittleEndian.PutUint64(buf[:], v)
		_, _ = h.Write(buf[:])
	}
	i64 := func(v int64) { u64(uint64(v)) }
	f32 := func(v float32) { u64(uint64(math.Float32bits(v))) }

	i64(int64(s.Time * 1e6))
	i64(s.Step)
	i64(int64(s.Geometry.LengthUM * 1000))
	i64(int64(s.Geometry.Lanes))
	i64(int64(s.Geometry.Bins))
	i64(int64(s.Geometry.BinUM * 1000))
	for i := range s.Cargo.X {
		f32(s.Cargo.X[i])
		u64(uint64(s.Cargo.Lane[i]))
		f32(s.Cargo.Health[i])
		u64(uint64(s.Cargo.State[i]))
		f32(s.Cargo.Vel[i])
		f32(s.Cargo.SNPH[i])
		u64(uint64(s.Cargo.Motor[i]))
		f32(s.Cargo.Timer[i])
		u64(uint64(s.Cargo.Attached[i]))
		f32(s.Cargo.Size[i])
	}
	for i := range s.Tracks.Integrity {
		f32(s.Tracks.Integrity[i])
		u64(uint64(s.Tracks.Broken[i]))
		f32(s.Tracks.Repair[i])
	}
	for i := range s.Fields.ATP {
		f32(s.Fields.ATP[i])
	}
	for i := range s.Fields.PCr {
		f32(s.Fields.PCr[i])
	}
	for i := range s.Fields.Lactate {
		f32(s.Fields.Lactate[i])
	}
	f32(s.GlycolysisATP)
	f32(s.Activity)
	for i := range s.Fields.Stress {
		f32(s.Fields.Stress[i])
	}
	for i := range s.Fields.Ca {
		f32(s.Fields.Ca[i])
	}
	for i := range s.Fields.ROS {
		f32(s.Fields.ROS[i])
	}
	f32(s.Obs.DistalATP)
	f32(s.Obs.NMJHealth)
	f32(s.Obs.DyingBack)
	f32(s.Obs.MeanTrackIntegrity)
	f32(s.Obs.BreakFraction)
	f32(s.Obs.JamDensity)
	f32(s.Obs.TrueJamFraction)
	f32(s.Obs.MeanMitoHealth)
	u64(math.Float64bits(s.Obs.MotorATP))
	f32(s.Obs.AttachedFraction)
	f32(s.Obs.MeanStress)
	f32(s.Obs.MeanCa)
	f32(s.Obs.DistalCa)
	f32(s.Obs.MeanROS)
	f32(s.Obs.RetractedUM)
	f32(s.Obs.EffectiveLengthUM)
	f32(s.Obs.ActiveSTMN2)
	f32(s.Obs.ActiveSNPHAnchor)
	f32(s.Obs.ActiveSNPHRelease)
	f32(s.Obs.MeanSize)
	i64(int64(s.Obs.Fused))
	i64(int64(s.Obs.Fissioned))
	i64(int64(s.Obs.Recycled))
	i64(int64(s.Obs.Spawned))
	i64(int64(s.Obs.BreakEvents))
	f32(s.Obs.ActivityState)
	i64(int64(s.Obs.DockedCount))
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}

// Clamp01 clamps a float32 to [0, 1].
func Clamp01(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
