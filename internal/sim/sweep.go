package sim

import (
	"context"
	"runtime"
	"sync"
	"sync/atomic"

	"github.com/muhammadbadar1998/als-sim/internal/bio"
	"github.com/muhammadbadar1998/als-sim/internal/engine"
)

const (
	// SweepMaxReplicates caps uncertainty sweeps. The validation phase uses 10.
	SweepMaxReplicates = 20
	// SweepDefaultThreshold is the distal ATP survival threshold.
	SweepDefaultThreshold = 1.5
	// SweepDefaultNMJThreshold is the NMJ health survival threshold.
	SweepDefaultNMJThreshold = 0.5
)

// SweepConfig is a STMN2 x SNPH grid sweep request.
type SweepConfig struct {
	STMN2Min           float64 `json:"stmn2_min"`
	STMN2Max           float64 `json:"stmn2_max"`
	STMN2Steps         int     `json:"stmn2_steps"`
	SNPHMin            float64 `json:"snph_min"`
	SNPHMax            float64 `json:"snph_max"`
	SNPHSteps          int     `json:"snph_steps"`
	DurationS          float64 `json:"duration_s"`
	Seed               int64   `json:"seed"`
	MitoCount          int     `json:"mito_count"`
	Replicates         int     `json:"replicates"`
	Threshold          float64 `json:"threshold"`
	NMJHealthThreshold float64 `json:"nmj_health_threshold"`
}

// Normalize applies safe defaults and clamps.
func (c SweepConfig) Normalize() SweepConfig {
	if c.STMN2Min < 0 {
		c.STMN2Min = 0
	}
	if c.STMN2Max > 1 || c.STMN2Max <= c.STMN2Min {
		c.STMN2Max = 1
	}
	if c.SNPHMin < 0 {
		c.SNPHMin = 0
	}
	if c.SNPHMax > 1 || c.SNPHMax <= c.SNPHMin {
		c.SNPHMax = 1
	}
	if c.STMN2Steps < 2 {
		c.STMN2Steps = 2
	}
	if c.STMN2Steps > 25 {
		c.STMN2Steps = 25
	}
	if c.SNPHSteps < 2 {
		c.SNPHSteps = 2
	}
	if c.SNPHSteps > 25 {
		c.SNPHSteps = 25
	}
	if c.DurationS < 1 {
		c.DurationS = 1
	}
	if c.DurationS > 600 {
		c.DurationS = 600
	}
	if c.Seed == 0 {
		c.Seed = 1
	}
	if c.MitoCount <= 0 {
		c.MitoCount = 800
	}
	if c.MitoCount < 50 {
		c.MitoCount = 50
	}
	if c.MitoCount > 5000 {
		c.MitoCount = 5000
	}
	if c.Replicates < 1 {
		c.Replicates = 1
	}
	if c.Replicates > SweepMaxReplicates {
		c.Replicates = SweepMaxReplicates
	}
	if c.Threshold <= 0 {
		c.Threshold = SweepDefaultThreshold
	}
	if c.Threshold > 10 {
		c.Threshold = 10
	}
	if c.NMJHealthThreshold <= 0 {
		c.NMJHealthThreshold = SweepDefaultNMJThreshold
	}
	if c.NMJHealthThreshold > 1 {
		c.NMJHealthThreshold = 1
	}
	return c
}

// SweepCell is one point in the phase diagram with its uncertainty summary.
type SweepCell struct {
	STMN2              float64   `json:"stmn2"`
	SNPH               float64   `json:"snph"`
	DistalATP          float64   `json:"distal_atp"`
	TrackIntegrity     float64   `json:"track_integrity"`
	BreakFraction      float64   `json:"break_fraction"`
	ActivityState      float64   `json:"activity_state"`
	DockedCount        float64   `json:"docked_count"`
	JamDensity         float64   `json:"jam_density"`
	TrueJamFraction    float64   `json:"true_jam_fraction"`
	StationaryFraction float64   `json:"stationary_fraction"`
	NMJHealth          float64   `json:"nmj_health"`
	DyingBack          float64   `json:"dying_back"`
	MotorATP           float64   `json:"motor_atp"`
	AttachedFraction   float64   `json:"attached_fraction"`
	MeanStress         float64   `json:"mean_stress"`
	MeanSize           float64   `json:"mean_size"`
	Fused              float64   `json:"fused"`
	Fissioned          float64   `json:"fissioned"`
	Replicates         int       `json:"replicates"`
	Stats              CellStats `json:"stats"`
}

// SweepRun is one raw simulation run. Raw runs are excluded from status JSON
// and exported through the per-run CSV.
type SweepRun struct {
	Cell  int     `json:"cell"`
	Rep   int     `json:"rep"`
	Seed  int64   `json:"seed"`
	STMN2 float64 `json:"stmn2"`
	SNPH  float64 `json:"snph"`
	Sample
}

// SweepResult is the completed grid plus its normalized request.
type SweepResult struct {
	Config             SweepConfig     `json:"config"`
	Cells              []SweepCell     `json:"cells"`
	Boundary           []BoundaryPoint `json:"boundary"`
	Threshold          float64         `json:"threshold"`
	NMJHealthThreshold float64         `json:"nmj_health_threshold"`
	Runs               []SweepRun      `json:"-"`
}

type sweepJob struct {
	cell  int
	run   int
	rep   int
	stmn2 float64
	snph  float64
}

// RunSweep runs the grid with bounded concurrency.
func RunSweep(cfg SweepConfig, progress func(done, total int)) SweepResult {
	res, _ := RunSweepContext(context.Background(), cfg, progress)
	return res
}

// RunSweepContext runs the grid with bounded concurrency and cancellation.
// Each cell runs cfg.Replicates independent simulators. Replicate r uses the
// same seed for every cell, so the grid uses common random numbers. The
// reported cell values are means over the replicates.
func RunSweepContext(ctx context.Context, cfg SweepConfig, progress func(done, total int)) (SweepResult, error) {
	cfg = cfg.Normalize()
	cellCount := cfg.STMN2Steps * cfg.SNPHSteps
	runs := cellCount * cfg.Replicates
	results := make([]SweepRun, runs)
	jobs := make(chan sweepJob)
	var done atomic.Int64
	var wg sync.WaitGroup

	workers := runtime.GOMAXPROCS(0)
	if workers > 4 {
		workers = 4
	}
	if workers < 1 {
		workers = 1
	}
	if progress != nil {
		progress(0, runs)
	}

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				if ctx.Err() != nil {
					return
				}
				results[j.run] = runCell(ctx, cfg, j)
				if ctx.Err() != nil {
					return
				}
				n := int(done.Add(1))
				if progress != nil {
					progress(n, runs)
				}
			}
		}()
	}

producer:
	for x := 0; x < cfg.STMN2Steps; x++ {
		stmn2 := lerp(cfg.STMN2Min, cfg.STMN2Max, x, cfg.STMN2Steps)
		for y := 0; y < cfg.SNPHSteps; y++ {
			snph := lerp(cfg.SNPHMin, cfg.SNPHMax, y, cfg.SNPHSteps)
			cell := x*cfg.SNPHSteps + y
			for rep := 0; rep < cfg.Replicates; rep++ {
				job := sweepJob{
					cell:  cell,
					run:   cell*cfg.Replicates + rep,
					rep:   rep,
					stmn2: stmn2,
					snph:  snph,
				}
				select {
				case jobs <- job:
				case <-ctx.Done():
					break producer
				}
			}
		}
	}
	close(jobs)
	wg.Wait()

	res := SweepResult{
		Config:             cfg,
		Threshold:          cfg.Threshold,
		NMJHealthThreshold: cfg.NMJHealthThreshold,
	}
	if err := ctx.Err(); err != nil {
		return res, err
	}

	cells := make([]SweepCell, cellCount)
	for i := 0; i < cellCount; i++ {
		cells[i] = summarizeCell(results[i*cfg.Replicates:(i+1)*cfg.Replicates], cfg)
	}
	res.Cells = cells
	res.Runs = results
	res.Boundary = PhaseBoundaryBootstrap(cells, cfg.SNPHSteps, cfg.STMN2Steps, 1000)
	return res, nil
}

func summarizeCell(runs []SweepRun, cfg SweepConfig) SweepCell {
	out := SweepCell{Replicates: len(runs)}
	if len(runs) == 0 {
		return out
	}
	out.STMN2 = runs[0].STMN2
	out.SNPH = runs[0].SNPH
	samples := make([]Sample, len(runs))
	for i, r := range runs {
		samples[i] = r.Sample
	}
	out.Stats = SummarizeSamples(samples, cfg.Threshold, cfg.NMJHealthThreshold)
	out.DistalATP = out.Stats.DistalATPMean
	out.TrackIntegrity = out.Stats.TrackIntegrityMean
	out.BreakFraction = out.Stats.BreakFractionMean
	out.ActivityState = out.Stats.ActivityStateMean
	out.DockedCount = out.Stats.DockedCountMean
	out.JamDensity = out.Stats.JamDensityMean
	out.TrueJamFraction = out.Stats.TrueJamFractionMean
	out.StationaryFraction = out.Stats.StationaryFractionMean
	out.NMJHealth = out.Stats.NMJHealthMean
	out.DyingBack = out.Stats.DyingBackMean
	out.MotorATP = out.Stats.MotorATPMean
	out.AttachedFraction = out.Stats.AttachedFractionMean
	out.MeanStress = out.Stats.MeanStressMean
	out.MeanSize = out.Stats.MeanSizeMean
	out.Fused = out.Stats.FusedMean
	out.Fissioned = out.Stats.FissionedMean
	return out
}

func lerp(min, max float64, i, steps int) float64 {
	if steps <= 1 {
		return min
	}
	return min + (max-min)*float64(i)/float64(steps-1)
}

// snphReleaseForBrake couples the SNPH sweep axis to both anchoring and
// release. A low axis value means a released brake (weak anchoring, fast
// release); a high value means an engaged brake (strong anchoring, slow
// release).
func snphReleaseForBrake(brake float64) float64 {
	if brake < 0 {
		brake = 0
	}
	if brake > 1 {
		brake = 1
	}
	return 0.80 + (0.02-0.80)*brake
}

func runCell(ctx context.Context, cfg SweepConfig, j sweepJob) SweepRun {
	seed := cfg.Seed + int64(j.rep)*104729
	out := SweepRun{
		Cell:  j.cell,
		Rep:   j.rep,
		Seed:  seed,
		STMN2: j.stmn2,
		SNPH:  j.snph,
	}
	m := bio.New()
	p := m.DefaultParams()
	p[bio.KeySTMN2] = j.stmn2
	p[bio.KeySNPHAnchor] = j.snph
	p[bio.KeySNPHRelease] = snphReleaseForBrake(j.snph)
	p[bio.KeyMitoCount] = float64(cfg.MitoCount)
	p[bio.KeyNMJThreshold] = cfg.Threshold
	if err := m.SetParams(p); err != nil {
		return out
	}
	rng := engine.NewRNG(seed)
	state := m.NewState()
	state.Seed = seed
	m.Init(state, rng)

	dt := 0.01
	ticks := int(cfg.DurationS / dt)
	if ticks < 1 {
		ticks = 1
	}
	for i := 0; i < ticks; i++ {
		if i&63 == 0 && ctx.Err() != nil {
			return out
		}
		m.Step(state, rng, dt)
		state.Time += dt
		state.Step++
	}
	tel := m.Observe(state)
	out.Sample = Sample{
		DistalATP:          tel.DistalATP,
		TrackIntegrity:     tel.MeanTrackIntegrity,
		BreakFraction:      tel.BreakFraction,
		ActivityState:      tel.ActivityState,
		DockedCount:        float64(tel.DockedCount),
		JamDensity:         tel.JamDensity,
		TrueJamFraction:    tel.TrueJamFraction,
		StationaryFraction: tel.StationaryFraction,
		NMJHealth:          tel.NMJHealth,
		DyingBack:          tel.DyingBack,
		MotorATP:           tel.MotorATP,
		AttachedFraction:   tel.AttachedFraction,
		MeanStress:         tel.MeanStress,
		MeanSize:           tel.MeanSize,
		Fused:              float64(tel.Fused),
		Fissioned:          float64(tel.Fissioned),
	}
	return out
}
