package dashboard

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/muhammadbadar1998/als-sim/internal/bio"
	"github.com/muhammadbadar1998/als-sim/internal/engine"
	"github.com/muhammadbadar1998/als-sim/internal/logging"
	"github.com/muhammadbadar1998/als-sim/internal/sim"
)

const (
	demoMaxSteps    = 4000
	demoMaxDuration = 600.0
	demoMaxPace     = 16.0
	demoChunkTicks  = 100
	demoDt          = 0.01
)

// ErrDemoBusy is returned when a demo run is already active.
var ErrDemoBusy = errors.New("demo already running")

// DemoStep is one scenario in a demo request.
type DemoStep struct {
	Label     string        `json:"label"`
	Preset    string        `json:"preset"`
	Seed      int64         `json:"seed"`
	DurationS float64       `json:"duration_s"`
	Pace      float64       `json:"pace"`
	Config    string        `json:"config,omitempty"`
	Overrides engine.Params `json:"overrides,omitempty"`
}

// DemoRequest is a request to run one or more demo scenarios.
type DemoRequest struct {
	Label string     `json:"label"`
	Steps []DemoStep `json:"steps"`
}

func (r DemoRequest) normalize() (DemoRequest, error) {
	if len(r.Steps) == 0 {
		return r, errors.New("demo requires at least one step")
	}
	if len(r.Steps) > demoMaxSteps {
		r.Steps = r.Steps[:demoMaxSteps]
	}
	for i := range r.Steps {
		s := &r.Steps[i]
		s.Preset = strings.TrimSpace(s.Preset)
		if s.Preset == "" {
			return r, fmt.Errorf("step %d needs a preset", i+1)
		}
		preset, ok := sim.PresetByName(s.Preset)
		if !ok {
			return r, fmt.Errorf("step %d has unknown preset %q", i+1, s.Preset)
		}
		if s.DurationS <= 0 {
			s.DurationS = 120
		}
		if s.DurationS < 1 {
			s.DurationS = 1
		}
		if s.DurationS > demoMaxDuration {
			s.DurationS = demoMaxDuration
		}
		if s.Pace < 0 {
			s.Pace = 0
		}
		if s.Pace > demoMaxPace {
			s.Pace = demoMaxPace
		}
		if s.Seed <= 0 {
			s.Seed = 1
		}
		s.Config = strings.TrimSpace(s.Config)
		if strings.TrimSpace(s.Label) == "" {
			s.Label = preset.Label
		}
	}
	if strings.TrimSpace(r.Label) == "" {
		r.Label = "demo"
	}
	return r, nil
}

// DemoResult is the final telemetry for one demo step.
type DemoResult struct {
	Label              string  `json:"label"`
	Preset             string  `json:"preset"`
	Config             string  `json:"config,omitempty"`
	Seed               int64   `json:"seed"`
	DurationS          float64 `json:"duration_s"`
	DistalATP          float64 `json:"distal_atp"`
	NMJHealth          float64 `json:"nmj_health"`
	DyingBack          float64 `json:"dying_back"`
	MeanTrackIntegrity float64 `json:"mean_track_integrity"`
	BreakFraction      float64 `json:"break_fraction"`
	BreakEvents        int     `json:"break_events"`
	ActivityState      float64 `json:"activity_state"`
	DockedCount        int     `json:"docked_count"`
	JamDensity         float64 `json:"jam_density"`
	TrueJamFraction    float64 `json:"true_jam_fraction"`
	StationaryFraction float64 `json:"stationary_fraction"`
	MeanMitoHealth     float64 `json:"mean_mito_health"`
	MitoCount          int     `json:"mito_count"`
	MotorATP           float64 `json:"motor_atp"`
	AttachedFraction   float64 `json:"attached_fraction"`
	MeanStress         float64 `json:"mean_stress"`
	MeanSize           float64 `json:"mean_size"`
	DemandStopped      int     `json:"demand_stopped"`
	Fused              int     `json:"fused"`
	Fissioned          int     `json:"fissioned"`
	Threshold          float64 `json:"threshold"`
	TimeToThreshold    float64 `json:"time_to_threshold"`
	CrossedThreshold   bool    `json:"crossed_threshold"`
	Verdict            string  `json:"verdict"`
	WallMS             float64 `json:"wall_ms"`
}

// DemoSummary is the uncertainty summary for one scenario.
type DemoSummary struct {
	Label     string        `json:"label"`
	Preset    string        `json:"preset"`
	Threshold float64       `json:"threshold"`
	Stats     sim.CellStats `json:"stats"`
	Verdict   string        `json:"verdict"`
}

// PairedEffect is the paired distal ATP difference between two scenarios.
type PairedEffect struct {
	Label            string  `json:"label"`
	A                string  `json:"a"`
	B                string  `json:"b"`
	N                int     `json:"n"`
	MeanDiff         float64 `json:"mean_diff"`
	CIDiffLow        float64 `json:"ci95_low"`
	CIDiffHigh       float64 `json:"ci95_high"`
	CohensD          float64 `json:"cohens_d,omitempty"`
	BootstrapCILow   float64 `json:"bootstrap_ci_low,omitempty"`
	BootstrapCIHigh  float64 `json:"bootstrap_ci_high,omitempty"`
	BCaCILow         float64 `json:"bca_ci95_low,omitempty"`
	BCaCIHigh        float64 `json:"bca_ci95_high,omitempty"`
	CI95LowAdj       float64 `json:"ci95_low_adj,omitempty"`
	CI95HighAdj      float64 `json:"ci95_high_adj,omitempty"`
	PositiveFraction float64 `json:"positive_fraction"`
	SD               float64 `json:"sd"`
	PValue           float64 `json:"p_value"`
	PAdjusted        float64 `json:"p_adjusted"`
	WilcoxonP        float64 `json:"wilcoxon_p,omitempty"`
	PermutationP     float64 `json:"permutation_p,omitempty"`
	Skewed           bool    `json:"skewed,omitempty"`
	Family           string  `json:"family,omitempty"`
}

// DemoProgress is one SSE or poll progress event.
type DemoProgress struct {
	ID         string  `json:"id"`
	Status     string  `json:"status"`
	Done       int     `json:"done"`
	Total      int     `json:"total"`
	Current    string  `json:"current,omitempty"`
	Phase      string  `json:"phase,omitempty"`
	Step       int     `json:"step"`
	SimSeconds float64 `json:"sim_seconds,omitempty"`
	DurationS  float64 `json:"duration_s,omitempty"`
	Error      string  `json:"error,omitempty"`
}

// DemoStatus is the full poll response for a demo job.
type DemoStatus struct {
	ID                string                   `json:"id"`
	Label             string                   `json:"label"`
	Status            string                   `json:"status"`
	Done              int                      `json:"done"`
	Total             int                      `json:"total"`
	Current           string                   `json:"current,omitempty"`
	Steps             []DemoStep               `json:"steps"`
	Results           []DemoResult             `json:"results"`
	Summaries         []DemoSummary            `json:"summaries,omitempty"`
	Paired            []PairedEffect           `json:"paired,omitempty"`
	EDA               *EDAResult               `json:"eda,omitempty"`
	Sensitivity       *SensitivityResult       `json:"sensitivity,omitempty"`
	GlobalSensitivity *GlobalSensitivityResult `json:"global_sensitivity,omitempty"`
	Sobol             *SobolResult             `json:"sobol,omitempty"`
	PCrGrid           *PCrGridResult           `json:"pcr_grid,omitempty"`
	Horizon           *HorizonResult           `json:"horizon,omitempty"`
	Confirmation      *ConfirmationResult      `json:"confirmation,omitempty"`
	Glycolysis        *GlycolysisResult        `json:"glycolysis,omitempty"`
	ScopeGrid         *ScopeResult             `json:"scope_grid,omitempty"`
	Error             string                   `json:"error,omitempty"`
	Started           string                   `json:"started"`
	Finished          string                   `json:"finished,omitempty"`
}

// DemoJob is one running or completed demo request.
type DemoJob struct {
	id      string
	label   string
	steps   []DemoStep
	started time.Time
	cancel  context.CancelFunc

	mu                sync.RWMutex
	status            string
	done              int
	total             int
	current           string
	results           []DemoResult
	summaries         []DemoSummary
	paired            []PairedEffect
	eda               *EDAResult
	sensitivity       *SensitivityResult
	globalSensitivity *GlobalSensitivityResult
	sobol             *SobolResult
	pcrGrid           *PCrGridResult
	horizon           *HorizonResult
	confirmation      *ConfirmationResult
	glycolysis        *GlycolysisResult
	scopeGrid         *ScopeResult
	err               string
	finished          time.Time
	broadcaster       *JobBroadcaster[DemoProgress]
}

// DemoManager owns demo jobs for one runner.
type DemoManager struct {
	mu     sync.Mutex
	jobs   map[string]*DemoJob
	active *DemoJob
	next   atomic.Uint64
	wg     sync.WaitGroup
	runner *engine.Runner
	store  *RunStore
	log    *slog.Logger
}

// NewDemoManager creates an empty manager bound to a runner.
func NewDemoManager(store *RunStore, runner *engine.Runner, logger *slog.Logger) *DemoManager {
	if logger == nil {
		logger = logging.Discard()
	}
	return &DemoManager{
		jobs:   make(map[string]*DemoJob),
		runner: runner,
		store:  store,
		log:    logger,
	}
}

func (m *DemoManager) validateStepOverrides(steps []DemoStep) error {
	if m.runner == nil {
		return nil
	}
	specs := m.runner.Specs()
	for i, s := range steps {
		if len(s.Overrides) == 0 {
			continue
		}
		preset, ok := sim.PresetByName(s.Preset)
		if !ok {
			return fmt.Errorf("step %d has unknown preset %q", i+1, s.Preset)
		}
		p := preset.Params()
		for k, v := range s.Overrides {
			p[k] = v
		}
		if err := engine.ValidateParams(specs, p); err != nil {
			return fmt.Errorf("step %d: %w", i+1, err)
		}
	}
	return nil
}

// Start validates a request, starts a background job, and returns it.
func (m *DemoManager) Start(req DemoRequest) (*DemoJob, error) {
	req, err := req.normalize()
	if err != nil {
		return nil, err
	}
	if err := m.validateStepOverrides(req.Steps); err != nil {
		return nil, err
	}
	m.mu.Lock()
	if m.active != nil && m.active.progress().Status == "running" {
		m.mu.Unlock()
		return nil, ErrDemoBusy
	}
	id := fmt.Sprintf("demo-%d", m.next.Add(1))
	ctx, cancel := context.WithCancel(context.Background())
	job := &DemoJob{
		id:          id,
		label:       req.Label,
		steps:       append([]DemoStep(nil), req.Steps...),
		started:     time.Now().UTC(),
		cancel:      cancel,
		status:      "running",
		total:       len(req.Steps),
		broadcaster: NewJobBroadcaster[DemoProgress](),
	}
	m.jobs[id] = job
	m.active = job
	m.wg.Add(1)
	m.mu.Unlock()

	m.log.Info("demo started",
		"component", "demo",
		"event", "demo_start",
		"demo_id", id,
		"label", req.Label,
		"steps", len(req.Steps),
	)

	go func() {
		defer m.wg.Done()
		if ok := job.run(ctx, m.runner, m.log); ok {
			if m.store != nil {
				st := job.Snapshot()
				if len(st.Results) > 0 {
					var err error
					switch st.Label {
					case "ablation":
						_, err = m.store.SaveAblation(id, st)
					case pcrGridLabel:
						_, err = m.store.SavePCrGrid(id, st)
					case horizonLabel:
						_, err = m.store.SaveHorizon(id, st)
					case confirmationLabel:
						_, err = m.store.SaveConfirmation(id, st)
					case glycolysisLabel:
						_, err = m.store.SaveGlycolysis(id, st)
					case scopeGridLabel:
						_, err = m.store.SaveScopeGrid(id, st)
					case "comparison", "validation":
						_, err = m.store.SaveDemo(id, st)
					}
					if err != nil {
						m.log.Warn("run save failed",
							"component", "demo",
							"event", "run_save_error",
							"demo_id", id,
							"err", err,
						)
					}
				}
			}
			job.markDone(m.log)
		}
		m.mu.Lock()
		if m.active == job {
			m.active = nil
		}
		m.mu.Unlock()
	}()
	return job, nil
}

// Get returns a job by id.
func (m *DemoManager) Get(id string) (*DemoJob, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	j, ok := m.jobs[id]
	return j, ok
}

// Busy reports whether a demo is running.
func (m *DemoManager) Busy() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.active != nil && m.active.progress().Status == "running"
}

// Active returns the current demo job, if any.
func (m *DemoManager) Active() (*DemoJob, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active == nil {
		return nil, false
	}
	return m.active, true
}

// Wait blocks until all background demo jobs launched by the manager exit.
func (m *DemoManager) Wait() {
	m.wg.Wait()
}

// Shutdown cancels the active job and waits for it to stop.
func (m *DemoManager) Shutdown(ctx context.Context) error {
	m.mu.Lock()
	active := m.active
	m.mu.Unlock()
	if active != nil {
		active.Cancel()
	}
	done := make(chan struct{})
	go func() {
		m.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (j *DemoJob) run(ctx context.Context, runner *engine.Runner, log *slog.Logger) bool {
	runner.Pause()
	for i := range j.steps {
		step := j.steps[i]
		if ctx.Err() != nil {
			j.cancelled(log)
			return false
		}
		preset, ok := sim.PresetByName(step.Preset)
		if !ok {
			j.fail(fmt.Errorf("unknown preset %q", step.Preset), log)
			return false
		}
		j.stepStart(i, step, log)
		runner.Pause()
		params := preset.Params()
		for k, v := range step.Overrides {
			params[k] = v
		}
		if err := runner.SetParams(params); err != nil {
			j.fail(fmt.Errorf("apply preset %q: %w", step.Preset, err), log)
			return false
		}
		runner.SetSeed(step.Seed)
		runner.Pause()

		threshold := 1.5
		if v, ok := runner.Params()[bio.KeyNMJThreshold]; ok {
			threshold = v
		}
		totalTicks := int(math.Round(step.DurationS / demoDt))
		if totalTicks < 1 {
			totalTicks = 1
		}
		stepStart := time.Now()
		logEvery := totalTicks / 10
		if logEvery < 1 {
			logEvery = 1
		}
		nextLog := logEvery
		doneTicks := 0
		for doneTicks < totalTicks {
			if ctx.Err() != nil {
				j.cancelled(log)
				return false
			}
			n := demoChunkTicks
			if remaining := totalTicks - doneTicks; remaining < n {
				n = remaining
			}
			chunkStart := time.Now()
			runner.StepTicks(n)
			doneTicks += n
			j.progressStep(i, step, float64(doneTicks)*demoDt)
			if doneTicks >= nextLog {
				log.Info("demo progress",
					"component", "demo",
					"event", "demo_progress",
					"demo_id", j.id,
					"step", i+1,
					"total", j.total,
					"scenario", step.Label,
					"done", doneTicks,
					"ticks", totalTicks,
				)
				nextLog += logEvery
			}
			if step.Pace > 0 {
				target := time.Duration(float64(n) * demoDt / step.Pace * float64(time.Second))
				if elapsed := time.Since(chunkStart); elapsed < target {
					timer := time.NewTimer(target - elapsed)
					select {
					case <-ctx.Done():
						timer.Stop()
						j.cancelled(log)
						return false
					case <-timer.C:
					}
				}
			}
		}

		tel := runner.Telemetry()
		verdict := "Collapse"
		if tel.DistalATP >= threshold && tel.NMJHealth >= 0.5 {
			verdict = "Survives"
		}
		timeToThreshold, crossedThreshold := timeToThreshold(runner, threshold, step.DurationS)
		result := DemoResult{
			Label:              step.Label,
			Preset:             step.Preset,
			Config:             step.Config,
			Seed:               step.Seed,
			DurationS:          step.DurationS,
			DistalATP:          tel.DistalATP,
			NMJHealth:          tel.NMJHealth,
			DyingBack:          tel.DyingBack,
			MeanTrackIntegrity: tel.MeanTrackIntegrity,
			BreakFraction:      tel.BreakFraction,
			BreakEvents:        tel.BreakEvents,
			ActivityState:      tel.ActivityState,
			DockedCount:        tel.DockedCount,
			JamDensity:         tel.JamDensity,
			TrueJamFraction:    tel.TrueJamFraction,
			StationaryFraction: tel.StationaryFraction,
			MeanMitoHealth:     tel.MeanMitoHealth,
			MitoCount:          tel.MitoCount,
			MotorATP:           tel.MotorATP,
			AttachedFraction:   tel.AttachedFraction,
			MeanStress:         tel.MeanStress,
			MeanSize:           tel.MeanSize,
			DemandStopped:      tel.DemandStopped,
			Fused:              tel.Fused,
			Fissioned:          tel.Fissioned,
			Threshold:          threshold,
			TimeToThreshold:    timeToThreshold,
			CrossedThreshold:   crossedThreshold,
			Verdict:            verdict,
			WallMS:             float64(time.Since(stepStart).Microseconds()) / 1000,
		}
		j.stepDone(i, step, result, log)
	}
	j.summarize()
	return true
}

func timeToThreshold(runner *engine.Runner, threshold, duration float64) (float64, bool) {
	for _, tel := range runner.History() {
		if tel.DistalATP < threshold {
			if tel.Time < 0 {
				return 0, true
			}
			if tel.Time > duration {
				return duration, true
			}
			return tel.Time, true
		}
	}
	return duration, false
}

func demoResultSample(r DemoResult) sim.Sample {
	return sim.Sample{
		DistalATP:          r.DistalATP,
		TrackIntegrity:     r.MeanTrackIntegrity,
		BreakFraction:      r.BreakFraction,
		ActivityState:      r.ActivityState,
		DockedCount:        float64(r.DockedCount),
		JamDensity:         r.JamDensity,
		TrueJamFraction:    r.TrueJamFraction,
		StationaryFraction: r.StationaryFraction,
		NMJHealth:          r.NMJHealth,
		DyingBack:          r.DyingBack,
		MotorATP:           r.MotorATP,
		AttachedFraction:   r.AttachedFraction,
		MeanStress:         r.MeanStress,
		MeanSize:           r.MeanSize,
		DemandStopped:      float64(r.DemandStopped),
		Fused:              float64(r.Fused),
		Fissioned:          float64(r.Fissioned),
	}
}

func summarizeDemo(results []DemoResult) ([]DemoSummary, []PairedEffect) {
	if len(results) == 0 {
		return nil, nil
	}
	threshold := results[0].Threshold
	if threshold <= 0 {
		threshold = sim.SweepDefaultThreshold
	}
	nmjThreshold := sim.SweepDefaultNMJThreshold
	order := make([]string, 0, len(results))
	byPreset := make(map[string][]DemoResult)
	for _, r := range results {
		if _, ok := byPreset[r.Preset]; !ok {
			order = append(order, r.Preset)
		}
		byPreset[r.Preset] = append(byPreset[r.Preset], r)
	}

	summaries := make([]DemoSummary, 0, len(order))
	for _, preset := range order {
		group := byPreset[preset]
		sort.Slice(group, func(i, j int) bool { return group[i].Seed < group[j].Seed })
		samples := make([]sim.Sample, len(group))
		for i, r := range group {
			samples[i] = demoResultSample(r)
		}
		stats := sim.SummarizeSamples(samples, threshold, nmjThreshold)
		verdict := "Collapse"
		if stats.DistalATPMean >= threshold && stats.NMJHealthMean >= nmjThreshold {
			verdict = "Survives"
		}
		summaries = append(summaries, DemoSummary{
			Label:     group[0].Label,
			Preset:    preset,
			Threshold: threshold,
			Stats:     stats,
			Verdict:   verdict,
		})
	}

	pairs := []struct {
		label string
		a     string
		b     string
	}{
		{"Release the brake - ALS-like", "stmn2-loss-snph-release", "stmn2-loss-snph-brake"},
		{"Dual rescue - ALS-like", "dual-rescue", "stmn2-loss-snph-brake"},
		{"Healthy - ALS-like", "baseline", "stmn2-loss-snph-brake"},
		{"Dual rescue - Release the brake", "dual-rescue", "stmn2-loss-snph-release"},
	}
	paired := make([]PairedEffect, 0, len(pairs))
	for _, p := range pairs {
		a, okA := byPreset[p.a]
		b, okB := byPreset[p.b]
		if !okA || !okB {
			continue
		}
		as, bs := pairedSamples(a, b)
		if len(as) == 0 {
			continue
		}
		stats := sim.PairedDiff(as, bs)
		paired = append(paired, PairedEffect{
			Label:            p.label,
			A:                p.a,
			B:                p.b,
			N:                stats.N,
			MeanDiff:         stats.MeanDiff,
			SD:               stats.SD,
			PValue:           stats.PValue,
			WilcoxonP:        stats.WilcoxonP,
			PermutationP:     stats.PermutationP,
			CIDiffLow:        stats.CIDiffLow,
			CIDiffHigh:       stats.CIDiffHigh,
			BCaCILow:         stats.BCaCILow,
			BCaCIHigh:        stats.BCaCIHigh,
			Skewed:           stats.Skewed,
			PositiveFraction: stats.PositiveFraction,
		})
	}
	return summaries, paired
}

func pairedSamples(a, b []DemoResult) ([]sim.Sample, []sim.Sample) {
	byB := make(map[int64]DemoResult, len(b))
	for _, r := range b {
		byB[r.Seed] = r
	}
	type pair struct {
		seed int64
		a    DemoResult
		b    DemoResult
	}
	pairs := make([]pair, 0, len(a))
	for _, r := range a {
		if rb, ok := byB[r.Seed]; ok {
			pairs = append(pairs, pair{seed: r.Seed, a: r, b: rb})
		}
	}
	sort.Slice(pairs, func(i, j int) bool { return pairs[i].seed < pairs[j].seed })
	as := make([]sim.Sample, len(pairs))
	bs := make([]sim.Sample, len(pairs))
	for i, p := range pairs {
		as[i] = demoResultSample(p.a)
		bs[i] = demoResultSample(p.b)
	}
	return as, bs
}

func (j *DemoJob) progress() DemoProgress {
	j.mu.RLock()
	defer j.mu.RUnlock()
	return j.progressLocked("", -1, 0)
}

func (j *DemoJob) progressLocked(phase string, step int, simSeconds float64) DemoProgress {
	dur := 0.0
	if step >= 0 && step < len(j.steps) {
		dur = j.steps[step].DurationS
	}
	return DemoProgress{
		ID:         j.id,
		Status:     j.status,
		Done:       j.done,
		Total:      j.total,
		Current:    j.current,
		Phase:      phase,
		Step:       step,
		SimSeconds: simSeconds,
		DurationS:  dur,
		Error:      j.err,
	}
}

func (j *DemoJob) stepStart(i int, step DemoStep, log *slog.Logger) {
	j.mu.Lock()
	j.done = i
	j.current = step.Label
	ev := j.progressLocked("start", i, 0)
	j.broadcastLocked(ev)
	j.mu.Unlock()
	log.Info("demo step started",
		"component", "demo",
		"event", "demo_step_start",
		"demo_id", j.id,
		"step", i+1,
		"total", j.total,
		"scenario", step.Label,
		"preset", step.Preset,
		"seed", step.Seed,
		"duration_s", step.DurationS,
		"pace", step.Pace,
	)
}

func (j *DemoJob) progressStep(i int, step DemoStep, simSeconds float64) {
	j.mu.Lock()
	ev := j.progressLocked("run", i, simSeconds)
	j.broadcastLocked(ev)
	j.mu.Unlock()
}

func (j *DemoJob) stepDone(i int, step DemoStep, result DemoResult, log *slog.Logger) {
	j.mu.Lock()
	j.results = append(j.results, result)
	j.done = i + 1
	j.current = step.Label
	ev := j.progressLocked("step_done", i, step.DurationS)
	j.broadcastLocked(ev)
	j.mu.Unlock()
	log.Info("demo step done",
		"component", "demo",
		"event", "demo_step_done",
		"demo_id", j.id,
		"step", i+1,
		"total", j.total,
		"scenario", step.Label,
		"seed", step.Seed,
		"distal_atp", result.DistalATP,
		"verdict", result.Verdict,
		"duration_ms", result.WallMS,
	)
}

func (j *DemoJob) summarize() {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.summaries, j.paired = summarizeDemo(j.results)
	j.eda = nil
	j.sensitivity = nil
	j.globalSensitivity = nil
	j.sobol = nil
	j.pcrGrid = nil
	j.horizon = nil
	j.confirmation = nil
	j.glycolysis = nil
	j.scopeGrid = nil
	if j.label == "sensitivity" {
		sensitivity := SummarizeSensitivity(j.results)
		j.sensitivity = &sensitivity
	} else if j.label == "sensitivity-global" {
		globalSensitivity := SummarizeGlobalSensitivity(j.steps, j.results)
		j.globalSensitivity = &globalSensitivity
	} else if j.label == "sensitivity-sobol" {
		sobol := SummarizeSobol(j.steps, j.results)
		j.sobol = &sobol
	} else if j.label == pcrGridLabel {
		grid := SummarizePCrGrid(j.steps, j.results)
		j.pcrGrid = &grid
	} else if j.label == horizonLabel {
		horizon := SummarizeHorizon(j.steps, j.results)
		j.horizon = &horizon
	} else if j.label == confirmationLabel {
		confirmation := SummarizeConfirmation(j.steps, j.results)
		j.confirmation = &confirmation
	} else if j.label == glycolysisLabel {
		glycolysis := SummarizeGlycolysis(j.steps, j.results)
		j.glycolysis = &glycolysis
	} else if j.label == scopeGridLabel {
		grid := SummarizeScope(ScopeStageH5Core, j.steps, j.results)
		j.scopeGrid = &grid
	} else {
		for _, r := range j.results {
			if r.Config != "" {
				eda := SummarizeEDA(j.results)
				j.eda = &eda
				break
			}
		}
	}
}

func (j *DemoJob) markDone(log *slog.Logger) {
	j.mu.Lock()
	j.status = "done"
	j.done = j.total
	ev := j.progressLocked("done", -1, 0)
	j.broadcastLocked(ev)
	j.finished = time.Now().UTC()
	j.mu.Unlock()
	log.Info("demo done",
		"component", "demo",
		"event", "demo_done",
		"demo_id", j.id,
		"done", j.total,
		"total", j.total,
		"duration_ms", float64(time.Since(j.started).Microseconds())/1000,
	)
}

func (j *DemoJob) fail(err error, log *slog.Logger) {
	j.mu.Lock()
	j.status = "error"
	j.err = err.Error()
	j.finished = time.Now().UTC()
	ev := j.progressLocked("error", -1, 0)
	j.broadcastLocked(ev)
	j.mu.Unlock()
	log.Error("demo failed",
		"component", "demo",
		"event", "demo_error",
		"demo_id", j.id,
		"err", err,
	)
}

func (j *DemoJob) cancelled(log *slog.Logger) {
	j.mu.Lock()
	j.status = "cancelled"
	j.finished = time.Now().UTC()
	ev := j.progressLocked("cancelled", -1, 0)
	j.broadcastLocked(ev)
	j.mu.Unlock()
	log.Info("demo cancelled",
		"component", "demo",
		"event", "demo_cancel",
		"demo_id", j.id,
		"done", j.done,
		"total", j.total,
	)
}

func (j *DemoJob) broadcastLocked(ev DemoProgress) {
	if j.broadcaster != nil {
		j.broadcaster.Broadcast(ev)
	}
}

// Broadcaster returns the job's progress broadcaster.
func (j *DemoJob) Broadcaster() *JobBroadcaster[DemoProgress] {
	return j.broadcaster
}

// Cancel stops a running job. It is safe to call after completion.
func (j *DemoJob) Cancel() {
	j.mu.RLock()
	cancel := j.cancel
	j.mu.RUnlock()
	if cancel != nil {
		cancel()
	}
}

// Snapshot returns a JSON-safe job status.
func (j *DemoJob) Snapshot() DemoStatus {
	j.mu.RLock()
	defer j.mu.RUnlock()
	var eda *EDAResult
	if j.eda != nil {
		cp := *j.eda
		cp.Configs = append([]EDAConfig(nil), j.eda.Configs...)
		for i := range cp.Configs {
			cp.Configs[i].Overrides = engine.CloneParams(j.eda.Configs[i].Overrides)
		}
		cp.Groups = append([]EDAGroup(nil), j.eda.Groups...)
		cp.Deltas = append([]EDADelta(nil), j.eda.Deltas...)
		cp.Correlations = append([]EDACorrelation(nil), j.eda.Correlations...)
		eda = &cp
	}
	var sensitivity *SensitivityResult
	if j.sensitivity != nil {
		cp := *j.sensitivity
		cp.Effects = append([]SensitivityEffect(nil), j.sensitivity.Effects...)
		sensitivity = &cp
	}
	var globalSensitivity *GlobalSensitivityResult
	if j.globalSensitivity != nil {
		cp := *j.globalSensitivity
		cp.Effects = append([]GlobalSensitivityEffect(nil), j.globalSensitivity.Effects...)
		globalSensitivity = &cp
	}
	var sobol *SobolResult
	if j.sobol != nil {
		cp := *j.sobol
		cp.Effects = append([]SobolEffect(nil), j.sobol.Effects...)
		sobol = &cp
	}
	var confirmation *ConfirmationResult
	if j.confirmation != nil {
		cp := *j.confirmation
		cp.Groups = append([]ConfirmationGroup(nil), j.confirmation.Groups...)
		cp.Horizon = append([]HorizonCell(nil), j.confirmation.Horizon...)
		cp.Grid = append([]PCrGridCell(nil), j.confirmation.Grid...)
		cp.Effects = append([]PairedEffect(nil), j.confirmation.Effects...)
		cp.Decisions = append([]ConfirmationDecision(nil), j.confirmation.Decisions...)
		cp.MDE = append([]FamilyMDE(nil), j.confirmation.MDE...)
		confirmation = &cp
	}
	var glycolysis *GlycolysisResult
	if j.glycolysis != nil {
		cp := *j.glycolysis
		cp.Cells = append([]GlycolysisCell(nil), j.glycolysis.Cells...)
		cp.Effects = append([]PairedEffect(nil), j.glycolysis.Effects...)
		glycolysis = &cp
	}
	var pcrGrid *PCrGridResult
	if j.pcrGrid != nil {
		cp := *j.pcrGrid
		cp.Capacities = append([]float64(nil), j.pcrGrid.Capacities...)
		cp.ShuttleRates = append([]float64(nil), j.pcrGrid.ShuttleRates...)
		cp.Scenarios = append([]GridScenario(nil), j.pcrGrid.Scenarios...)
		cp.Cells = append([]PCrGridCell(nil), j.pcrGrid.Cells...)
		pcrGrid = &cp
	}
	var horizon *HorizonResult
	if j.horizon != nil {
		cp := *j.horizon
		cp.Lengths = append([]float64(nil), j.horizon.Lengths...)
		cp.Buffers = append([]HorizonBuffer(nil), j.horizon.Buffers...)
		cp.Cells = append([]HorizonCell(nil), j.horizon.Cells...)
		horizon = &cp
	}
	var scopeGrid *ScopeResult
	if j.scopeGrid != nil {
		cp := *j.scopeGrid
		cp.Cells = append([]ScopeCell(nil), j.scopeGrid.Cells...)
		cp.Effects = append([]ScopeEffect(nil), j.scopeGrid.Effects...)
		cp.Decisions = append([]ConfirmationDecision(nil), j.scopeGrid.Decisions...)
		cp.MDE = append([]FamilyMDE(nil), j.scopeGrid.MDE...)
		scopeGrid = &cp
	}
	out := DemoStatus{
		ID:                j.id,
		Label:             j.label,
		Status:            j.status,
		Done:              j.done,
		Total:             j.total,
		Current:           j.current,
		Steps:             append([]DemoStep(nil), j.steps...),
		Results:           append([]DemoResult(nil), j.results...),
		Summaries:         append([]DemoSummary(nil), j.summaries...),
		Paired:            append([]PairedEffect(nil), j.paired...),
		EDA:               eda,
		Sensitivity:       sensitivity,
		GlobalSensitivity: globalSensitivity,
		Sobol:             sobol,
		PCrGrid:           pcrGrid,
		Horizon:           horizon,
		Confirmation:      confirmation,
		Glycolysis:        glycolysis,
		ScopeGrid:         scopeGrid,
		Error:             j.err,
		Started:           j.started.Format(time.RFC3339),
	}
	if !j.finished.IsZero() {
		out.Finished = j.finished.Format(time.RFC3339)
	}
	return out
}

// Progress returns the current progress event.
func (j *DemoJob) Progress() DemoProgress { return j.progress() }

// Subscribe returns a progress channel and an unsubscribe function.
func (j *DemoJob) Subscribe() (chan DemoProgress, func()) {
	return j.broadcaster.Subscribe()
}
