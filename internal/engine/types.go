package engine

// ModuleID identifies a simulation module.
type ModuleID string

// ModuleALS is the axonal transport and energy-starvation module.
const ModuleALS ModuleID = "als_axon"

// ModuleInfo is static module metadata shared by the registry and dashboard.
type ModuleInfo struct {
	ID          ModuleID `json:"id"`
	Name        string   `json:"name"`
	Short       string   `json:"short"`
	Description string   `json:"description"`
}

// CargoState is the lifecycle state of a mitochondrion.
type CargoState uint8

const (
	CargoIdle CargoState = iota
	CargoAnterograde
	CargoRetrograde
	CargoAnchored
	CargoJammed
	CargoDemand
)

// MotorKind identifies the active motor on a cargo.
type MotorKind uint8

const (
	MotorNone MotorKind = iota
	MotorKinesin
	MotorDynein
)

// Geometry describes the one-dimensional multi-lane axon.
type Geometry struct {
	LengthUM float32 `json:"length_um"`
	Lanes    int     `json:"lanes"`
	Bins     int     `json:"bins"`
	BinUM    float32 `json:"bin_um"`
}

// CargoSoA is the flat Struct-of-Arrays storage for mitochondria.
type CargoSoA struct {
	X        []float32
	Lane     []uint8
	Health   []float32
	State    []uint8
	Vel      []float32
	SNPH     []float32
	Motor    []uint8
	Timer    []float32
	Attached []uint8
	Size     []float32
}

// TrackSoA is the flat per-lane, per-bin microtubule storage.
type TrackSoA struct {
	Integrity []float32
	Broken    []uint8
	Repair    []float32
}

// FieldSoA is the per-bin continuous field storage.
type FieldSoA struct {
	ATP        []float32
	ATPTemp    []float32
	PCr        []float32
	PCrTemp    []float32
	Lactate    []float32
	Stress     []float32
	StressTemp []float32
	Ca         []float32
	CaTemp     []float32
	ROS        []float32
	ROSTemp    []float32
	Occupancy  []int16
}

// Observables are the dashboard-facing scalar readouts.
type Observables struct {
	DistalATP          float32 `json:"distal_atp"`
	NMJHealth          float32 `json:"nmj_health"`
	DyingBack          float32 `json:"dying_back"`
	MeanTrackIntegrity float32 `json:"mean_track_integrity"`
	BreakFraction      float32 `json:"break_fraction"`
	JamDensity         float32 `json:"jam_density"`
	TrueJamFraction    float32 `json:"true_jam_fraction"`
	MeanMitoHealth     float32 `json:"mean_mito_health"`
	MotorATP           float64 `json:"motor_atp"`
	AttachedFraction   float32 `json:"attached_fraction"`
	MeanStress         float32 `json:"mean_stress"`
	MeanCa             float32 `json:"mean_ca"`
	DistalCa           float32 `json:"distal_ca"`
	MeanROS            float32 `json:"mean_ros"`
	RetractedUM        float32 `json:"retracted_um"`
	EffectiveLengthUM  float32 `json:"effective_length_um"`
	ActiveSTMN2        float32 `json:"active_stmn2"`
	ActiveSNPHAnchor   float32 `json:"active_snph_anchor"`
	ActiveSNPHRelease  float32 `json:"active_snph_release"`
	MeanSize           float32 `json:"mean_size"`
	Fused              int32   `json:"fused"`
	Fissioned          int32   `json:"fissioned"`
	Recycled           int32   `json:"recycled"`
	MitophagyCleared   int32   `json:"mitophagy_cleared"`
	Spawned            int32   `json:"spawned"`
	BreakEvents        int32   `json:"break_events"`
	ActivityState      float32 `json:"activity_state"`
	DockedCount        int32   `json:"docked_count"`
}

// State is the complete mutable simulation state.
type State struct {
	Time          float64     `json:"time"`
	Step          int64       `json:"step"`
	Geometry      Geometry    `json:"geometry"`
	Cargo         CargoSoA    `json:"-"`
	Tracks        TrackSoA    `json:"-"`
	Fields        FieldSoA    `json:"-"`
	Obs           Observables `json:"observables"`
	Seed          int64       `json:"seed"`
	GlycolysisATP float32     `json:"-"`
	Activity      float32     `json:"-"`
}

// Cargo is a value used to append a new mitochondrion to the SoA state.
type Cargo struct {
	X        float32
	Lane     uint8
	Health   float32
	State    CargoState
	Vel      float32
	SNPH     float32
	Motor    MotorKind
	Timer    float32
	Attached uint8
	Size     float32
}

// Snapshot is a deep copy of state plus the RNG bytes.
type Snapshot struct {
	State *State
	RNG   []byte
}

// Metric is one named telemetry value.
type Metric struct {
	Key   string  `json:"key"`
	Label string  `json:"label"`
	Unit  string  `json:"unit"`
	Value float64 `json:"value"`
}

// Telemetry is one sampled set of observables for charts and CSV.
type Telemetry struct {
	Time               float64  `json:"time"`
	Step               int64    `json:"step"`
	DistalATP          float64  `json:"distal_atp"`
	NMJHealth          float64  `json:"nmj_health"`
	DyingBack          float64  `json:"dying_back"`
	MeanTrackIntegrity float64  `json:"mean_track_integrity"`
	BreakFraction      float64  `json:"break_fraction"`
	JamDensity         float64  `json:"jam_density"`
	TrueJamFraction    float64  `json:"true_jam_fraction"`
	StationaryFraction float64  `json:"stationary_fraction"`
	MotileFraction     float64  `json:"motile_fraction"`
	DetachedFraction   float64  `json:"detached_fraction"`
	DemandFraction     float64  `json:"demand_fraction"`
	MeanMitoHealth     float64  `json:"mean_mito_health"`
	MotorATP           float64  `json:"motor_atp"`
	AttachedFraction   float64  `json:"attached_fraction"`
	MeanStress         float64  `json:"mean_stress"`
	MeanCa             float64  `json:"mean_ca"`
	DistalCa           float64  `json:"distal_ca"`
	MeanROS            float64  `json:"mean_ros"`
	RetractedUM        float64  `json:"retracted_um"`
	EffectiveLengthUM  float64  `json:"effective_length_um"`
	ActiveSTMN2        float64  `json:"active_stmn2"`
	ActiveSNPHAnchor   float64  `json:"active_snph_anchor"`
	ActiveSNPHRelease  float64  `json:"active_snph_release"`
	MeanSize           float64  `json:"mean_size"`
	DemandStopped      int      `json:"demand_stopped"`
	GlycolysisATP      float64  `json:"glycolysis_atp"`
	MeanLactate        float64  `json:"mean_lactate"`
	Fused              int      `json:"fused"`
	Fissioned          int      `json:"fissioned"`
	MitoCount          int      `json:"mito_count"`
	Recycled           int      `json:"recycled"`
	MitophagyCleared   int      `json:"mitophagy_cleared"`
	Spawned            int      `json:"spawned"`
	BreakEvents        int      `json:"break_events"`
	ActivityState      float64  `json:"activity_state"`
	DockedCount        int      `json:"docked_count"`
	Metrics            []Metric `json:"metrics,omitempty"`
}
