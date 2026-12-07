package sim

import (
	"runtime"
	"sync"
	"sync/atomic"

	"github.com/muhammadbadar1998/als-sim/internal/bio"
	"github.com/muhammadbadar1998/als-sim/internal/engine"
)

// SweepConfig is a STMN2 x SNPH grid sweep request.
type SweepConfig struct {
	STMN2Min   float64 `json:"stmn2_min"`
	STMN2Max   float64 `json:"stmn2_max"`
	STMN2Steps int     `json:"stmn2_steps"`
	SNPHMin    float64 `json:"snph_min"`
	SNPHMax    float64 `json:"snph_max"`
	SNPHSteps  int     `json:"snph_steps"`
	DurationS  float64 `json:"duration_s"`
	Seed       int64   `json:"seed"`
	MitoCount  int     `json:"mito_count"`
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
	if c.MitoCount < 50 {
		c.MitoCount = 300
	}
	if c.MitoCount > 5000 {
		c.MitoCount = 5000
	}
	return c
}

// SweepCell is one point in the phase diagram.
type SweepCell struct {
	STMN2          float64 `json:"stmn2"`
	SNPH           float64 `json:"snph"`
	DistalATP      float64 `json:"distal_atp"`
	TrackIntegrity float64 `json:"track_integrity"`
	JamDensity     float64 `json:"jam_density"`
	NMJHealth      float64 `json:"nmj_health"`
	DyingBack      float64 `json:"dying_back"`
}

// SweepResult is the completed grid plus its normalized request.
type SweepResult struct {
	Config SweepConfig `json:"config"`
	Cells  []SweepCell `json:"cells"`
}

type sweepJob struct {
	index int
	stmn2 float64
	snph  float64
}

// RunSweep runs the grid with bounded concurrency. Each cell owns an
// independent module, state, and seeded RNG, so results do not depend on
// completion order.
func RunSweep(cfg SweepConfig, progress func(done, total int)) SweepResult {
	cfg = cfg.Normalize()
	total := cfg.STMN2Steps * cfg.SNPHSteps
	cells := make([]SweepCell, total)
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
		progress(0, total)
	}

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				cells[j.index] = runCell(cfg, j)
				n := int(done.Add(1))
				if progress != nil {
					progress(n, total)
				}
			}
		}()
	}

	for x := 0; x < cfg.STMN2Steps; x++ {
		stmn2 := lerp(cfg.STMN2Min, cfg.STMN2Max, x, cfg.STMN2Steps)
		for y := 0; y < cfg.SNPHSteps; y++ {
			snph := lerp(cfg.SNPHMin, cfg.SNPHMax, y, cfg.SNPHSteps)
			jobs <- sweepJob{index: x*cfg.SNPHSteps + y, stmn2: stmn2, snph: snph}
		}
	}
	close(jobs)
	wg.Wait()
	return SweepResult{Config: cfg, Cells: cells}
}

func lerp(min, max float64, i, steps int) float64 {
	if steps <= 1 {
		return min
	}
	return min + (max-min)*float64(i)/float64(steps-1)
}

func runCell(cfg SweepConfig, j sweepJob) SweepCell {
	m := bio.New()
	p := m.DefaultParams()
	p[bio.KeySTMN2] = j.stmn2
	p[bio.KeySNPHAnchor] = j.snph
	p[bio.KeyMitoCount] = float64(cfg.MitoCount)
	if err := m.SetParams(p); err != nil {
		return SweepCell{STMN2: j.stmn2, SNPH: j.snph}
	}
	seed := cfg.Seed + int64(j.index+1)*104729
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
		m.Step(state, rng, dt)
		state.Time += dt
		state.Step++
	}
	tel := m.Observe(state)
	return SweepCell{
		STMN2:          j.stmn2,
		SNPH:           j.snph,
		DistalATP:      tel.DistalATP,
		TrackIntegrity: tel.MeanTrackIntegrity,
		JamDensity:     tel.JamDensity,
		NMJHealth:      tel.NMJHealth,
		DyingBack:      tel.DyingBack,
	}
}
