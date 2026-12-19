package engine

import (
	"errors"
	"sync"
)

// SimModule is the contract implemented by a simulation module.
type SimModule interface {
	ID() ModuleID
	Info() ModuleInfo
	ParamSpecs() []ParamSpec
	DefaultParams() Params
	Params() Params
	SetParams(Params) error
	NewState() *State
	Init(*State, *RNG)
	Step(*State, *RNG, float64)
	Observe(*State) Telemetry
	Snapshot(*State) Snapshot
	Restore(*State, Snapshot) error
}

// Config controls the runner clocks and history sizes.
type Config struct {
	Seed                int64
	Dt                  float64
	TelemetryEveryTicks int
	KymoSampleTicks     int
	HistoryLimit        int
	KymoLimit           int
	StartPlaying        bool
}

// DefaultConfig returns the fixed-step defaults.
func DefaultConfig(seed int64) Config {
	return Config{
		Seed:                seed,
		Dt:                  0.01,
		TelemetryEveryTicks: 10,
		KymoSampleTicks:     20,
		HistoryLimit:        4000,
		KymoLimit:           1800,
		StartPlaying:        true,
	}
}

// StatusView is a JSON-safe runner status snapshot.
type StatusView struct {
	Time     float64  `json:"time"`
	Step     int64    `json:"step"`
	Playing  bool     `json:"playing"`
	Speed    float64  `json:"speed"`
	Dt       float64  `json:"dt"`
	Seed     int64    `json:"seed"`
	Module   string   `json:"module"`
	Geometry Geometry `json:"geometry"`
}

// StateView is a JSON-safe live state snapshot for the dashboard.
type StateView struct {
	Status    StatusView     `json:"status"`
	Telemetry Telemetry      `json:"telemetry"`
	Codes     []uint8        `json:"codes"`
	Tracks    []uint8        `json:"tracks"`
	Profile   SpatialProfile `json:"profile"`
	Markers   []EventMarker  `json:"markers,omitempty"`
}

// Runner owns the mutable state, the RNG, the clock, the telemetry history, and
// the kymograph ring. It is the only mutation path for the simulation.
type Runner struct {
	mu      sync.RWMutex
	cfg     Config
	module  SimModule
	state   *State
	rng     *RNG
	playing bool
	speed   float64
	acc     float64

	history []Telemetry
	kymo    *KymoRing
	markers []EventMarker

	maxTicksPerCall int
}

// NewRunner initializes the module, the state, the RNG, and the first samples.
func NewRunner(module SimModule, cfg Config) (*Runner, error) {
	if module == nil {
		return nil, errors.New("engine: nil module")
	}
	if cfg.Dt <= 0 {
		cfg.Dt = 0.01
	}
	if cfg.TelemetryEveryTicks <= 0 {
		cfg.TelemetryEveryTicks = 10
	}
	if cfg.KymoSampleTicks <= 0 {
		cfg.KymoSampleTicks = 20
	}
	if cfg.HistoryLimit <= 0 {
		cfg.HistoryLimit = 4000
	}
	if cfg.KymoLimit <= 0 {
		cfg.KymoLimit = 1800
	}
	r := &Runner{
		cfg:             cfg,
		module:          module,
		playing:         cfg.StartPlaying,
		speed:           1,
		kymo:            NewKymoRing(cfg.KymoLimit),
		maxTicksPerCall: 2000,
	}
	r.resetLocked(false)
	r.playing = cfg.StartPlaying
	return r, nil
}

func (r *Runner) resetLocked(pause bool) {
	r.rng = NewRNG(r.cfg.Seed)
	r.state = r.module.NewState()
	r.state.Seed = r.cfg.Seed
	r.module.Init(r.state, r.rng)
	r.history = make([]Telemetry, 0, 256)
	r.kymo = NewKymoRing(r.cfg.KymoLimit)
	r.markers = nil
	r.acc = 0
	if pause {
		r.playing = false
	}
	r.sampleLocked()
}

func (r *Runner) sampleLocked() {
	if r.state.Step%int64(r.cfg.TelemetryEveryTicks) == 0 {
		tel := r.module.Observe(r.state)
		r.history = append(r.history, tel)
		if len(r.history) > r.cfg.HistoryLimit {
			copy(r.history, r.history[len(r.history)-r.cfg.HistoryLimit:])
			r.history = r.history[:r.cfg.HistoryLimit]
		}
	}
	if r.state.Step%int64(r.cfg.KymoSampleTicks) == 0 {
		r.kymo.Add(CaptureKymo(r.state))
	}
}

func (r *Runner) stepTicksLocked(n int) {
	if n <= 0 {
		return
	}
	for i := 0; i < n; i++ {
		r.module.Step(r.state, r.rng, r.cfg.Dt)
		r.state.Time += r.cfg.Dt
		r.state.Step++
		r.sampleLocked()
	}
}

// StepTicks advances exactly n fixed ticks.
func (r *Runner) StepTicks(n int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.stepTicksLocked(n)
}

// Advance consumes wall-clock time and runs whole fixed ticks according to the
// current speed. It returns the number of ticks executed.
func (r *Runner) Advance(dtWall float64) int {
	if dtWall <= 0 {
		return 0
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.playing {
		return 0
	}
	r.acc += dtWall * r.speed
	ticks := int(r.acc / r.cfg.Dt)
	if ticks <= 0 {
		return 0
	}
	if ticks > r.maxTicksPerCall {
		ticks = r.maxTicksPerCall
		r.acc = 0
	} else {
		r.acc -= float64(ticks) * r.cfg.Dt
	}
	r.stepTicksLocked(ticks)
	return ticks
}

// Play resumes real-time advancement.
func (r *Runner) Play() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.playing = true
}

// Pause stops real-time advancement.
func (r *Runner) Pause() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.playing = false
	r.acc = 0
}

// Playing reports whether the runner is advancing.
func (r *Runner) Playing() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.playing
}

// SetSpeed sets the wall-clock speed multiplier.
func (r *Runner) SetSpeed(s float64) {
	if s < 0.1 {
		s = 0.1
	}
	if s > 64 {
		s = 64
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.speed = s
}

// Speed returns the speed multiplier.
func (r *Runner) Speed() float64 {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.speed
}

// Reset rebuilds the state from the current parameters and seed, then pauses.
func (r *Runner) Reset() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.resetLocked(true)
}

// SetSeed changes the seed and rebuilds the state.
func (r *Runner) SetSeed(seed int64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.cfg.Seed = seed
	r.resetLocked(false)
}

// SetParams validates and applies a partial parameter update. Restart-only
// changes rebuild the state from day zero.
func (r *Runner) SetParams(p Params) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	specs := r.module.ParamSpecs()
	merged := CloneParams(r.module.Params())
	for k, v := range p {
		merged[k] = v
	}
	if err := ValidateParams(specs, merged); err != nil {
		return err
	}
	restart := false
	old := r.module.Params()
	for _, s := range specs {
		if s.Apply == ApplyRestart && old[s.Key] != merged[s.Key] {
			restart = true
			break
		}
	}
	if err := r.module.SetParams(merged); err != nil {
		return err
	}
	if restart {
		r.resetLocked(false)
	}
	return nil
}

// Params returns a copy of the current external parameter set.
func (r *Runner) Params() Params {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return CloneParams(r.module.Params())
}

// Specs returns the module parameter specs.
func (r *Runner) Specs() []ParamSpec { return r.module.ParamSpecs() }

// ModuleInfo returns static module metadata.
func (r *Runner) ModuleInfo() ModuleInfo { return r.module.Info() }

// Snapshot returns a deep state copy plus the RNG bytes.
func (r *Runner) Snapshot() Snapshot {
	r.mu.RLock()
	defer r.mu.RUnlock()
	snap := r.module.Snapshot(r.state)
	snap.RNG = r.rng.Bytes()
	return snap
}

// Restore installs a snapshot and pauses.
func (r *Runner) Restore(snap Snapshot) error {
	if snap.State == nil {
		return errors.New("engine: empty snapshot")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.module.Restore(r.state, snap); err != nil {
		return err
	}
	if len(snap.RNG) > 0 {
		if err := r.rng.Restore(snap.RNG); err != nil {
			return err
		}
	}
	r.history = make([]Telemetry, 0, 256)
	r.kymo = NewKymoRing(r.cfg.KymoLimit)
	r.markers = nil
	r.sampleLocked()
	r.playing = false
	return nil
}

// Status returns a JSON-safe status snapshot.
func (r *Runner) Status() StatusView {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.statusLocked()
}

func (r *Runner) statusLocked() StatusView {
	return StatusView{
		Time:     r.state.Time,
		Step:     r.state.Step,
		Playing:  r.playing,
		Speed:    r.speed,
		Dt:       r.cfg.Dt,
		Seed:     r.cfg.Seed,
		Module:   string(r.module.ID()),
		Geometry: r.state.Geometry,
	}
}

// Telemetry returns the latest sampled telemetry.
func (r *Runner) Telemetry() Telemetry {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.latestLocked()
}

func (r *Runner) latestLocked() Telemetry {
	if n := len(r.history); n > 0 {
		return r.history[n-1]
	}
	return Telemetry{}
}

// History returns a copy of the telemetry history.
func (r *Runner) History() []Telemetry {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return append([]Telemetry(nil), r.history...)
}

// KymoRecent returns up to limit recent frames, oldest first.
func (r *Runner) KymoRecent(limit int) []KymoFrame {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.kymo.Recent(limit)
}

// KymoSince returns frames newer than step.
func (r *Runner) KymoSince(step int64) []KymoFrame {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.kymo.Since(step)
}

// StateView returns the status, latest telemetry, and current kymograph row.
func (r *Runner) StateView() StateView {
	r.mu.RLock()
	defer r.mu.RUnlock()
	frame := CaptureKymo(r.state)
	return StateView{
		Status:    r.statusLocked(),
		Telemetry: r.latestLocked(),
		Codes:     frame.Codes,
		Tracks:    frame.Tracks,
		Profile:   frame.Profile,
		Markers:   append([]EventMarker(nil), r.markers...),
	}
}

// CargoWindow returns cargo and field data inside [xMin, xMax].
func (r *Runner) CargoWindow(xMin, xMax float32) CargoWindow {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return InspectCargoWindow(r.state, xMin, xMax)
}

// CargoDetail returns causal details for one mitochondrion index.
func (r *Runner) CargoDetail(idx int) (CargoDetail, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return InspectCargoByIndex(r.state, idx)
}

// Markers returns a copy of timeline event markers.
func (r *Runner) Markers() []EventMarker {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return append([]EventMarker(nil), r.markers...)
}

// AddMarker appends an event marker (capped at 64 entries).
func (r *Runner) AddMarker(label, kind string) EventMarker {
	r.mu.Lock()
	defer r.mu.Unlock()
	m := EventMarker{Time: r.state.Time, Step: r.state.Step, Label: label, Kind: kind}
	r.markers = append(r.markers, m)
	if len(r.markers) > 64 {
		copy(r.markers, r.markers[len(r.markers)-64:])
		r.markers = r.markers[:64]
	}
	return m
}

// LaserSever breaks microtubule lanes inside [xMinUM, xMaxUM].
func (r *Runner) LaserSever(xMinUM, xMaxUM float32) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.module.(Perturbable)
	if !ok {
		return 0, errors.New("engine: module does not support perturbations")
	}
	broken := p.LaserSever(r.state, xMinUM, xMaxUM)
	r.sampleLocked()
	return broken, nil
}

// TetanicBurst injects a high-frequency synaptic burst at the active NMJ.
func (r *Runner) TetanicBurst(intensity float32) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.module.(Perturbable)
	if !ok {
		return errors.New("engine: module does not support perturbations")
	}
	p.TetanicBurst(r.state, intensity)
	r.sampleLocked()
	return nil
}

// SetSchedule installs a deterministic intervention timeline on the module.
func (r *Runner) SetSchedule(events []InterventionEvent) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.module.(Perturbable)
	if !ok {
		return errors.New("engine: module does not support schedules")
	}
	return p.SetSchedule(events)
}

// Schedule returns the installed intervention timeline.
func (r *Runner) Schedule() []InterventionEvent {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.module.(Perturbable)
	if !ok {
		return nil
	}
	return p.Schedule()
}

// View calls fn with the live state under a read lock.
func (r *Runner) View(fn func(*State, Telemetry)) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	fn(r.state, r.latestLocked())
}
