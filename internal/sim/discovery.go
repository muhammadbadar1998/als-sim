package sim

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/muhammadbadar1998/als-sim/internal/bio"
	"github.com/muhammadbadar1998/als-sim/internal/engine"
)

// DiscoveryConfig describes a generalized 1D or 2D sweep with optional
// intervention schedule, longitudinal checkpoints, Kaplan-Meier survival, and
// Bliss independence synergy analysis.
type DiscoveryConfig struct {
	AxisXParam         string                     `json:"axis_x_param"`
	XMin               float64                    `json:"x_min"`
	XMax               float64                    `json:"x_max"`
	XSteps             int                        `json:"x_steps"`
	AxisYParam         string                     `json:"axis_y_param,omitempty"`
	YMin               float64                    `json:"y_min,omitempty"`
	YMax               float64                    `json:"y_max,omitempty"`
	YSteps             int                        `json:"y_steps,omitempty"`
	BasePreset         string                     `json:"base_preset,omitempty"`
	BaseOverrides      engine.Params              `json:"base_overrides,omitempty"`
	Schedule           []engine.InterventionEvent `json:"schedule,omitempty"`
	DurationS          float64                    `json:"duration_s"`
	Replicates         int                        `json:"replicates"`
	Seed               int64                      `json:"seed"`
	CheckpointsS       []float64                  `json:"checkpoints_s,omitempty"`
	Threshold          float64                    `json:"threshold"`
	NMJHealthThreshold float64                    `json:"nmj_health_threshold"`
}

// Normalize clamps and populates safe defaults.
func (c DiscoveryConfig) Normalize() DiscoveryConfig {
	if strings.TrimSpace(c.AxisXParam) == "" {
		c.AxisXParam = "snph_coupled"
	}
	if c.XSteps < 1 {
		c.XSteps = 1
	}
	if c.XSteps > 25 {
		c.XSteps = 25
	}
	if strings.TrimSpace(c.AxisYParam) == "" {
		c.YSteps = 1
	} else {
		if c.YSteps < 1 {
			c.YSteps = 1
		}
		if c.YSteps > 25 {
			c.YSteps = 25
		}
	}
	if c.DurationS < 1 {
		c.DurationS = 1
	}
	if c.DurationS > 1200 {
		c.DurationS = 1200
	}
	if c.Replicates < 1 {
		c.Replicates = 1
	}
	if c.Replicates > SweepMaxReplicates {
		c.Replicates = SweepMaxReplicates
	}
	if c.Seed == 0 {
		c.Seed = 1
	}
	if c.Threshold <= 0 {
		c.Threshold = SweepDefaultThreshold
	}
	if c.NMJHealthThreshold <= 0 {
		c.NMJHealthThreshold = SweepDefaultNMJThreshold
	}
	if len(c.CheckpointsS) > 0 {
		cps := make([]float64, 0, len(c.CheckpointsS))
		for _, t := range c.CheckpointsS {
			if t > 0 && t <= c.DurationS {
				cps = append(cps, t)
			}
		}
		sort.Float64s(cps)
		uniq := cps[:0]
		for _, t := range cps {
			if len(uniq) == 0 || math.Abs(t-uniq[len(uniq)-1]) > 1e-6 {
				uniq = append(uniq, t)
			}
		}
		c.CheckpointsS = uniq
	}
	return c
}

// CheckpointSnap is one replicate's state at a requested checkpoint time.
type CheckpointSnap struct {
	TimeS          float64 `json:"time_s"`
	DistalATP      float64 `json:"distal_atp"`
	NMJHealth      float64 `json:"nmj_health"`
	TrackIntegrity float64 `json:"track_integrity"`
	TrueJam        float64 `json:"true_jam_fraction"`
	MeanROS        float64 `json:"mean_ros"`
	DistalCa       float64 `json:"distal_ca"`
	RetractedUM    float64 `json:"retracted_um"`
	Survived       bool    `json:"survived"`
}

// CheckpointSummary aggregates replicates at one checkpoint time.
type CheckpointSummary struct {
	TimeS         float64 `json:"time_s"`
	ATPMean       float64 `json:"atp_mean"`
	ATPCILow      float64 `json:"atp_ci95_low"`
	ATPCIHigh     float64 `json:"atp_ci95_high"`
	NMJMean       float64 `json:"nmj_mean"`
	TrackMean     float64 `json:"track_mean"`
	TrueJamMean   float64 `json:"true_jam_mean"`
	ROSMean       float64 `json:"ros_mean"`
	CaMean        float64 `json:"ca_mean"`
	RetractedMean float64 `json:"retracted_mean"`
	SurvivalFrac  float64 `json:"survival_fraction"`
	SurvivalCount int     `json:"survival_count"`
}

// KMPoint is one step on a Kaplan-Meier survival curve.
type KMPoint struct {
	TimeS        float64 `json:"time_s"`
	SurvivalProb float64 `json:"survival_prob"`
	AtRisk       int     `json:"at_risk"`
	Events       int     `json:"events"`
}

// DiscoveryRun holds one replicate's raw outputs.
type DiscoveryRun struct {
	Cell            int              `json:"cell"`
	XI              int              `json:"xi"`
	YI              int              `json:"yi"`
	XVal            float64          `json:"x_val"`
	YVal            float64          `json:"y_val"`
	Rep             int              `json:"rep"`
	Seed            int64            `json:"seed"`
	DistalATP       float64          `json:"distal_atp"`
	NMJHealth       float64          `json:"nmj_health"`
	DyingBack       float64          `json:"dying_back"`
	TrackIntegrity  float64          `json:"track_integrity"`
	TrueJamFraction float64          `json:"true_jam_fraction"`
	StationaryFrac  float64          `json:"stationary_fraction"`
	MeanROS         float64          `json:"mean_ros"`
	DistalCa        float64          `json:"distal_ca"`
	RetractedUM     float64          `json:"retracted_um"`
	Survived        bool             `json:"survived"`
	TimeToCollapse  float64          `json:"time_to_collapse"`
	Collapsed       bool             `json:"collapsed"`
	Checkpoints     []CheckpointSnap `json:"checkpoints,omitempty"`
}

// DiscoveryCell summarizes replicates at one (X, Y) coordinate.
type DiscoveryCell struct {
	XI              int                 `json:"xi"`
	YI              int                 `json:"yi"`
	XVal            float64             `json:"x_val"`
	YVal            float64             `json:"y_val"`
	N               int                 `json:"n"`
	ATPMean         float64             `json:"atp_mean"`
	ATPCILow        float64             `json:"atp_ci95_low"`
	ATPCIHigh       float64             `json:"atp_ci95_high"`
	NMJMean         float64             `json:"nmj_mean"`
	TrackMean       float64             `json:"track_mean"`
	TrueJamMean     float64             `json:"true_jam_mean"`
	StationaryMean  float64             `json:"stationary_mean"`
	ROSMean         float64             `json:"ros_mean"`
	CaMean          float64             `json:"ca_mean"`
	RetractedMean   float64             `json:"retracted_mean"`
	SurvivalCount   int                 `json:"survival_count"`
	SurvivalFrac    float64             `json:"survival_fraction"`
	MedianSurvivalS float64             `json:"median_survival_s"`
	KM              []KMPoint           `json:"km"`
	Checkpoints     []CheckpointSummary `json:"checkpoints,omitempty"`
}

// BlissCell quantifies interaction synergy relative to corner (0, 0).
type BlissCell struct {
	XI           int     `json:"xi"`
	YI           int     `json:"yi"`
	XVal         float64 `json:"x_val"`
	YVal         float64 `json:"y_val"`
	ExpectedSurv float64 `json:"expected_surv"`
	ObservedSurv float64 `json:"observed_surv"`
	SynergySurv  float64 `json:"synergy_surv"`
	ExpectedATP  float64 `json:"expected_atp"`
	ObservedATP  float64 `json:"observed_atp"`
	ExcessATP    float64 `json:"excess_atp"`
}

// RegimeFinding flags a statistically supported non-monotonic peak or temporal reversal.
type RegimeFinding struct {
	Kind    string `json:"kind"` // "non_monotonic_peak", "temporal_reversal"
	Summary string `json:"summary"`
	Metric  string `json:"metric"`
	Detail  string `json:"detail"`
}

// PairwiseContrast summarizes one cell compared against the reference cell (index 0)
// on matched common random numbers, with Student t, BCa bootstrap CI, Cohen's d,
// and Holm-Bonferroni family-adjusted p-values.
type PairwiseContrast struct {
	CellIndex   int     `json:"cell_index"`
	XVal        float64 `json:"x_val"`
	YVal        float64 `json:"y_val"`
	RefXVal     float64 `json:"ref_x_val"`
	RefYVal     float64 `json:"ref_y_val"`
	N           int     `json:"n"`
	MeanDiff    float64 `json:"mean_diff"`
	CI95Low     float64 `json:"ci95_low"`
	CI95High    float64 `json:"ci95_high"`
	BCaLow      float64 `json:"bca_low"`
	BCaHigh     float64 `json:"bca_high"`
	CohensD     float64 `json:"cohens_d"`
	PValue      float64 `json:"p_value"`
	PAdjHolm    float64 `json:"p_adj_holm"`
	Significant bool    `json:"significant"`
}

// DiscoveryResult is the full output of a generalized discovery sweep.
type DiscoveryResult struct {
	Config    DiscoveryConfig    `json:"config"`
	Cells     []DiscoveryCell    `json:"cells"`
	Bliss     []BlissCell        `json:"bliss,omitempty"`
	Contrasts []PairwiseContrast `json:"contrasts,omitempty"`
	Regimes   []RegimeFinding    `json:"regimes,omitempty"`
	WallMS    float64            `json:"wall_ms"`
	Runs      []DiscoveryRun     `json:"-"`
}

// ApplyDiscoveryAxis writes one virtual or standard parameter value onto params/schedule.
func ApplyDiscoveryAxis(key string, v float64, params engine.Params, sched []engine.InterventionEvent) ([]engine.InterventionEvent, error) {
	switch key {
	case "", "none":
		return sched, nil
	case "snph_coupled":
		if v < 0 {
			v = 0
		}
		if v > 1 {
			v = 1
		}
		params[bio.KeySNPHAnchor] = v
		params[bio.KeySNPHRelease] = 0.80 + (0.02-0.80)*v
		return sched, nil
	case "intervention_time":
		out := append([]engine.InterventionEvent(nil), sched...)
		if len(out) == 0 {
			out = []engine.InterventionEvent{{
				TargetKey: bio.KeySTMN2,
				Mode:      "step",
				TimeS:     v,
				Value:     0.80,
				Label:     "rescued STMN2",
			}}
			return out, nil
		}
		idx := 0
		for i := range out {
			if out[i].Mode != "ramp" || len(out) == 1 {
				idx = i
				break
			}
		}
		dur := out[idx].EndTimeS - out[idx].TimeS
		out[idx].TimeS = v
		if out[idx].Mode == "ramp" && dur > 0 {
			out[idx].EndTimeS = v + dur
		}
		return out, nil
	case "pulse_duty":
		out := append([]engine.InterventionEvent(nil), sched...)
		if v < 0.05 {
			v = 0.05
		}
		if v > 1 {
			v = 1
		}
		for i := range out {
			if out[i].Mode == "pulse" {
				out[i].DutyCycle = v
				return out, nil
			}
		}
		return out, nil
	default:
		params[key] = v
		return sched, nil
	}
}

// ComputeKaplanMeier builds the exact product-limit survival curve from per-run collapse times.
func ComputeKaplanMeier(times []float64, events []bool, maxT float64) ([]KMPoint, float64) {
	n := len(times)
	if n == 0 {
		return nil, -1
	}
	type obs struct {
		t  float64
		ev bool
	}
	items := make([]obs, n)
	for i := 0; i < n; i++ {
		items[i] = obs{t: times[i], ev: events[i]}
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].t != items[j].t {
			return items[i].t < items[j].t
		}
		return items[i].ev && !items[j].ev
	})
	pts := []KMPoint{{TimeS: 0, SurvivalProb: 1.0, AtRisk: n, Events: 0}}
	surv := 1.0
	median := -1.0
	atRisk := n
	i := 0
	for i < n {
		t := items[i].t
		evCount := 0
		censCount := 0
		j := i
		for j < n && math.Abs(items[j].t-t) <= 1e-9 {
			if items[j].ev {
				evCount++
			} else {
				censCount++
			}
			j++
		}
		if evCount > 0 {
			surv *= float64(atRisk-evCount) / float64(atRisk)
			pts = append(pts, KMPoint{TimeS: t, SurvivalProb: surv, AtRisk: atRisk, Events: evCount})
			if median < 0 && surv <= 0.5 {
				median = t
			}
		}
		atRisk -= evCount + censCount
		i = j
	}
	if maxT > pts[len(pts)-1].TimeS {
		pts = append(pts, KMPoint{TimeS: maxT, SurvivalProb: surv, AtRisk: atRisk, Events: 0})
	}
	return pts, median
}

// ComputeBlissSynergy calculates Bliss survival excess and additive ATP excess
// relative to corner (0, 0).
func ComputeBlissSynergy(cells []DiscoveryCell, nx, ny int) []BlissCell {
	if nx < 2 || ny < 2 || len(cells) != nx*ny {
		return nil
	}
	at := func(xi, yi int) DiscoveryCell { return cells[xi*ny+yi] }
	c00 := at(0, 0)
	out := make([]BlissCell, 0, nx*ny)
	for xi := 0; xi < nx; xi++ {
		cx0 := at(xi, 0)
		for yi := 0; yi < ny; yi++ {
			c0y := at(0, yi)
			cxy := at(xi, yi)
			dX := cx0.SurvivalFrac - c00.SurvivalFrac
			dY := c0y.SurvivalFrac - c00.SurvivalFrac
			posTerm := 0.0
			if dX > 0 && dY > 0 {
				posTerm = dX * dY
			}
			expSurv := c00.SurvivalFrac + dX + dY - posTerm
			if expSurv < 0 {
				expSurv = 0
			}
			if expSurv > 1 {
				expSurv = 1
			}
			expATP := cx0.ATPMean + c0y.ATPMean - c00.ATPMean
			out = append(out, BlissCell{
				XI:           xi,
				YI:           yi,
				XVal:         cxy.XVal,
				YVal:         cxy.YVal,
				ExpectedSurv: expSurv,
				ObservedSurv: cxy.SurvivalFrac,
				SynergySurv:  cxy.SurvivalFrac - expSurv,
				ExpectedATP:  expATP,
				ObservedATP:  cxy.ATPMean,
				ExcessATP:    cxy.ATPMean - expATP,
			})
		}
	}
	return out
}

// DetectRegimes flags statistically supported non-monotonic peaks and temporal reversals.
func DetectRegimes(cfg DiscoveryConfig, cells []DiscoveryCell, runs []DiscoveryRun) []RegimeFinding {
	var out []RegimeFinding
	nx := cfg.XSteps
	ny := cfg.YSteps
	if nx >= 3 {
		// Check each Y slice for an interior X peak over both endpoints via paired t.
		reps := cfg.Replicates
		for yi := 0; yi < ny; yi++ {
			bestXI := 0
			bestMean := -math.MaxFloat64
			for xi := 0; xi < nx; xi++ {
				m := cells[xi*ny+yi].ATPMean
				if m > bestMean {
					bestMean = m
					bestXI = xi
				}
			}
			if bestXI == 0 || bestXI == nx-1 {
				continue
			}
			cBest := cells[bestXI*ny+yi]
			cLo := cells[0*ny+yi]
			cHi := cells[(nx-1)*ny+yi]
			if reps >= 2 {
				dLo := pairedATPStats(runs, bestXI*ny+yi, 0*ny+yi, reps)
				dHi := pairedATPStats(runs, bestXI*ny+yi, (nx-1)*ny+yi, reps)
				if dLo.mean > 0 && dHi.mean > 0 && dLo.t >= 2.0 && dHi.t >= 2.0 {
					psLo := cellSamples(runs, bestXI*ny+yi, reps)
					psMin := cellSamples(runs, 0*ny+yi, reps)
					psMax := cellSamples(runs, (nx-1)*ny+yi, reps)
					sLo := PairedDiff(psLo, psMin)
					sHi := PairedDiff(psLo, psMax)
					out = append(out, RegimeFinding{
						Kind:    "non_monotonic_peak",
						Metric:  "distal_atp",
						Summary: fmt.Sprintf("Interior optimum at %s=%.3f (Y=%.3f): %.2f mM exceeds both endpoints (%.2f, %.2f)", cfg.AxisXParam, cBest.XVal, cBest.YVal, cBest.ATPMean, cLo.ATPMean, cHi.ATPMean),
						Detail:  fmt.Sprintf("Paired vs min: +%.2f mM (d=%.2f, p=%.4g); vs max: +%.2f mM (d=%.2f, p=%.4g), n=%d", sLo.MeanDiff, sLo.CohensD, sLo.PValue, sHi.MeanDiff, sHi.CohensD, sHi.PValue, reps),
					})
				}
			}
		}
	}

	// Check temporal rank reversals between first and last checkpoint.
	if len(cfg.CheckpointsS) >= 2 && cfg.Replicates >= 2 && len(cells) >= 2 {
		lastCP := len(cfg.CheckpointsS) - 1
		for a := 0; a < len(cells); a++ {
			for b := a + 1; b < len(cells); b++ {
				early := pairedCheckpointATPStats(runs, a, b, 0, cfg.Replicates)
				late := pairedCheckpointATPStats(runs, a, b, lastCP, cfg.Replicates)
				if (early.mean > 0 && early.t >= 2.0 && late.mean < 0 && late.t <= -2.0) ||
					(early.mean < 0 && early.t <= -2.0 && late.mean > 0 && late.t >= 2.0) {
					out = append(out, RegimeFinding{
						Kind:    "temporal_reversal",
						Metric:  "distal_atp",
						Summary: fmt.Sprintf("Rank reversal between (%.2f, %.2f) and (%.2f, %.2f) from t=%.0fs to t=%.0fs", cells[a].XVal, cells[a].YVal, cells[b].XVal, cells[b].YVal, cfg.CheckpointsS[0], cfg.CheckpointsS[lastCP]),
						Detail:  fmt.Sprintf("Early diff: %.2f mM (t=%.2f); late diff: %.2f mM (t=%.2f), n=%d", early.mean, early.t, late.mean, late.t, cfg.Replicates),
					})
				}
			}
		}
	}
	return out
}

type simpleT struct {
	mean float64
	t    float64
}

func pairedATPStats(runs []DiscoveryRun, cellA, cellB, reps int) simpleT {
	diffs := make([]float64, 0, reps)
	for r := 0; r < reps; r++ {
		diffs = append(diffs, runs[cellA*reps+r].DistalATP-runs[cellB*reps+r].DistalATP)
	}
	return calcT(diffs)
}

func pairedCheckpointATPStats(runs []DiscoveryRun, cellA, cellB, cpIdx, reps int) simpleT {
	diffs := make([]float64, 0, reps)
	for r := 0; r < reps; r++ {
		ra := runs[cellA*reps+r]
		rb := runs[cellB*reps+r]
		if cpIdx >= len(ra.Checkpoints) || cpIdx >= len(rb.Checkpoints) {
			return simpleT{}
		}
		diffs = append(diffs, ra.Checkpoints[cpIdx].DistalATP-rb.Checkpoints[cpIdx].DistalATP)
	}
	return calcT(diffs)
}

func calcT(xs []float64) simpleT {
	n := len(xs)
	if n == 0 {
		return simpleT{}
	}
	sum := 0.0
	for _, x := range xs {
		sum += x
	}
	mean := sum / float64(n)
	if n < 2 {
		return simpleT{mean: mean}
	}
	ss := 0.0
	for _, x := range xs {
		d := x - mean
		ss += d * d
	}
	sd := math.Sqrt(ss / float64(n-1))
	if sd <= 1e-12 {
		if mean > 0 {
			return simpleT{mean: mean, t: 99}
		}
		if mean < 0 {
			return simpleT{mean: mean, t: -99}
		}
		return simpleT{mean: 0, t: 0}
	}
	return simpleT{mean: mean, t: mean / (sd / math.Sqrt(float64(n)))}
}

// RunDiscovery executes a generalized 1D or 2D deterministic sweep with
// bounded concurrency, common random numbers, Kaplan-Meier survival curves,
// Bliss synergy, and automated regime detection.
func RunDiscovery(ctx context.Context, cfg DiscoveryConfig, progress func(done, total int)) (DiscoveryResult, error) {
	start := time.Now()
	cfg = cfg.Normalize()
	nx := cfg.XSteps
	ny := cfg.YSteps
	cellCount := nx * ny
	totalRuns := cellCount * cfg.Replicates
	runs := make([]DiscoveryRun, totalRuns)

	type jobItem struct {
		cell int
		xi   int
		yi   int
		xVal float64
		yVal float64
		rep  int
		idx  int
	}
	jobs := make(chan jobItem)
	var done atomic.Int64
	var wg sync.WaitGroup

	workers := runtime.GOMAXPROCS(0)
	if workers > 6 {
		workers = 6
	}
	if workers < 1 {
		workers = 1
	}
	if progress != nil {
		progress(0, totalRuns)
	}

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				if ctx.Err() != nil {
					return
				}
				runs[j.idx] = runDiscoveryPoint(ctx, cfg, j.cell, j.xi, j.yi, j.xVal, j.yVal, j.rep)
				if ctx.Err() != nil {
					return
				}
				n := int(done.Add(1))
				if progress != nil {
					progress(n, totalRuns)
				}
			}
		}()
	}

producer:
	for xi := 0; xi < nx; xi++ {
		xVal := cfg.XMin
		if nx > 1 {
			xVal = lerp(cfg.XMin, cfg.XMax, xi, nx)
		}
		for yi := 0; yi < ny; yi++ {
			yVal := cfg.YMin
			if ny > 1 {
				yVal = lerp(cfg.YMin, cfg.YMax, yi, ny)
			}
			cell := xi*ny + yi
			for rep := 0; rep < cfg.Replicates; rep++ {
				item := jobItem{cell: cell, xi: xi, yi: yi, xVal: xVal, yVal: yVal, rep: rep, idx: cell*cfg.Replicates + rep}
				select {
				case jobs <- item:
				case <-ctx.Done():
					break producer
				}
			}
		}
	}
	close(jobs)
	wg.Wait()

	res := DiscoveryResult{Config: cfg}
	if err := ctx.Err(); err != nil {
		return res, err
	}

	cells := make([]DiscoveryCell, cellCount)
	for c := 0; c < cellCount; c++ {
		cells[c] = summarizeDiscoveryCell(cfg, runs[c*cfg.Replicates:(c+1)*cfg.Replicates])
	}
	res.Cells = cells
	res.Runs = runs
	res.Bliss = ComputeBlissSynergy(cells, nx, ny)
	res.Contrasts = computeDiscoveryContrasts(cells, runs, cfg.Replicates)
	res.Regimes = DetectRegimes(cfg, cells, runs)
	res.WallMS = float64(time.Since(start).Microseconds()) / 1000.0
	return res, nil
}

func cellSamples(runs []DiscoveryRun, cellIdx, reps int) []Sample {
	out := make([]Sample, 0, reps)
	base := cellIdx * reps
	for r := 0; r < reps && base+r < len(runs); r++ {
		out = append(out, Sample{
			DistalATP: runs[base+r].DistalATP,
			NMJHealth: runs[base+r].NMJHealth,
		})
	}
	return out
}

func computeDiscoveryContrasts(cells []DiscoveryCell, runs []DiscoveryRun, reps int) []PairwiseContrast {
	if len(cells) < 2 || reps < 2 {
		return nil
	}
	ref := cellSamples(runs, 0, reps)
	out := make([]PairwiseContrast, 0, len(cells)-1)
	rawP := make([]float64, 0, len(cells)-1)
	for c := 1; c < len(cells); c++ {
		cur := cellSamples(runs, c, reps)
		st := PairedDiff(cur, ref)
		rawP = append(rawP, st.PValue)
		out = append(out, PairwiseContrast{
			CellIndex: c,
			XVal:      cells[c].XVal,
			YVal:      cells[c].YVal,
			RefXVal:   cells[0].XVal,
			RefYVal:   cells[0].YVal,
			N:         st.N,
			MeanDiff:  st.MeanDiff,
			CI95Low:   st.CIDiffLow,
			CI95High:  st.CIDiffHigh,
			BCaLow:    st.BCaCILow,
			BCaHigh:   st.BCaCIHigh,
			CohensD:   st.CohensD,
			PValue:    st.PValue,
		})
	}
	adj := HolmAdjust(rawP)
	for i := range out {
		out[i].PAdjHolm = adj[i]
		out[i].Significant = adj[i] < 0.05 && (out[i].CI95Low > 0 || out[i].CI95High < 0)
	}
	return out
}

func runDiscoveryPoint(ctx context.Context, cfg DiscoveryConfig, cell, xi, yi int, xVal, yVal float64, rep int) DiscoveryRun {
	mod := bio.New()
	var params engine.Params
	if cfg.BasePreset != "" {
		if p, ok := PresetByName(cfg.BasePreset); ok {
			params = p.Params()
		}
	}
	if params == nil {
		params = mod.DefaultParams()
	}
	for k, v := range cfg.BaseOverrides {
		params[k] = v
	}
	sched := append([]engine.InterventionEvent(nil), cfg.Schedule...)
	sched, _ = ApplyDiscoveryAxis(cfg.AxisXParam, xVal, params, sched)
	if cfg.AxisYParam != "" {
		sched, _ = ApplyDiscoveryAxis(cfg.AxisYParam, yVal, params, sched)
	}
	_ = mod.SetParams(params)
	_ = mod.SetSchedule(sched)

	seed := cfg.Seed + int64(rep)
	rng := engine.NewRNG(seed)
	s := mod.NewState()
	s.Seed = seed
	mod.Init(s, rng)

	const dt = 0.01
	totalTicks := int(math.Round(cfg.DurationS / dt))
	if totalTicks < 1 {
		totalTicks = 1
	}

	cpTicks := make([]int, len(cfg.CheckpointsS))
	for i, t := range cfg.CheckpointsS {
		cpTicks[i] = int(math.Round(t / dt))
	}
	cpSnaps := make([]CheckpointSnap, 0, len(cpTicks))
	nextCP := 0

	timeToCollapse := cfg.DurationS
	collapsed := false
	for tick := 1; tick <= totalTicks; tick++ {
		if tick%500 == 0 && ctx.Err() != nil {
			break
		}
		mod.Step(s, rng, dt)
		s.Time += dt
		s.Step++
		if !collapsed && tick%10 == 0 && float64(s.Obs.NMJHealth) < cfg.NMJHealthThreshold {
			collapsed = true
			timeToCollapse = s.Time
		}
		if nextCP < len(cpTicks) && tick >= cpTicks[nextCP] {
			tel := mod.Observe(s)
			cpSnaps = append(cpSnaps, CheckpointSnap{
				TimeS:          cfg.CheckpointsS[nextCP],
				DistalATP:      tel.DistalATP,
				NMJHealth:      tel.NMJHealth,
				TrackIntegrity: tel.MeanTrackIntegrity,
				TrueJam:        tel.TrueJamFraction,
				MeanROS:        tel.MeanROS,
				DistalCa:       tel.DistalCa,
				RetractedUM:    tel.RetractedUM,
				Survived:       tel.DistalATP >= cfg.Threshold && tel.NMJHealth >= cfg.NMJHealthThreshold,
			})
			nextCP++
		}
	}
	tel := mod.Observe(s)
	return DiscoveryRun{
		Cell:            cell,
		XI:              xi,
		YI:              yi,
		XVal:            xVal,
		YVal:            yVal,
		Rep:             rep,
		Seed:            seed,
		DistalATP:       tel.DistalATP,
		NMJHealth:       tel.NMJHealth,
		DyingBack:       tel.DyingBack,
		TrackIntegrity:  tel.MeanTrackIntegrity,
		TrueJamFraction: tel.TrueJamFraction,
		StationaryFrac:  tel.StationaryFraction,
		MeanROS:         tel.MeanROS,
		DistalCa:        tel.DistalCa,
		RetractedUM:     tel.RetractedUM,
		Survived:        tel.DistalATP >= cfg.Threshold && tel.NMJHealth >= cfg.NMJHealthThreshold,
		TimeToCollapse:  timeToCollapse,
		Collapsed:       collapsed,
		Checkpoints:     cpSnaps,
	}
}

func summarizeDiscoveryCell(cfg DiscoveryConfig, runs []DiscoveryRun) DiscoveryCell {
	n := len(runs)
	c := DiscoveryCell{N: n}
	if n == 0 {
		return c
	}
	c.XI = runs[0].XI
	c.YI = runs[0].YI
	c.XVal = runs[0].XVal
	c.YVal = runs[0].YVal
	atps := make([]float64, n)
	times := make([]float64, n)
	events := make([]bool, n)
	var nmj, tr, tj, st, ros, ca, ret float64
	surv := 0
	for i, r := range runs {
		atps[i] = r.DistalATP
		times[i] = r.TimeToCollapse
		events[i] = r.Collapsed
		nmj += r.NMJHealth
		tr += r.TrackIntegrity
		tj += r.TrueJamFraction
		st += r.StationaryFrac
		ros += r.MeanROS
		ca += r.DistalCa
		ret += r.RetractedUM
		if r.Survived {
			surv++
		}
	}
	fn := float64(n)
	mean, lo, hi := meanAndCI95(atps)
	c.ATPMean = mean
	c.ATPCILow = lo
	c.ATPCIHigh = hi
	c.NMJMean = nmj / fn
	c.TrackMean = tr / fn
	c.TrueJamMean = tj / fn
	c.StationaryMean = st / fn
	c.ROSMean = ros / fn
	c.CaMean = ca / fn
	c.RetractedMean = ret / fn
	c.SurvivalCount = surv
	c.SurvivalFrac = float64(surv) / fn
	c.KM, c.MedianSurvivalS = ComputeKaplanMeier(times, events, cfg.DurationS)

	if len(cfg.CheckpointsS) > 0 {
		c.Checkpoints = make([]CheckpointSummary, len(cfg.CheckpointsS))
		for k, t := range cfg.CheckpointsS {
			cpATPs := make([]float64, 0, n)
			var cnmj, ctr, ctj, cros, cca, cret float64
			csurv := 0
			for _, r := range runs {
				if k >= len(r.Checkpoints) {
					continue
				}
				cp := r.Checkpoints[k]
				cpATPs = append(cpATPs, cp.DistalATP)
				cnmj += cp.NMJHealth
				ctr += cp.TrackIntegrity
				ctj += cp.TrueJam
				cros += cp.MeanROS
				cca += cp.DistalCa
				cret += cp.RetractedUM
				if cp.Survived {
					csurv++
				}
			}
			cn := math.Max(1, float64(len(cpATPs)))
			cm, clo, chi := meanAndCI95(cpATPs)
			c.Checkpoints[k] = CheckpointSummary{
				TimeS:         t,
				ATPMean:       cm,
				ATPCILow:      clo,
				ATPCIHigh:     chi,
				NMJMean:       cnmj / cn,
				TrackMean:     ctr / cn,
				TrueJamMean:   ctj / cn,
				ROSMean:       cros / cn,
				CaMean:        cca / cn,
				RetractedMean: cret / cn,
				SurvivalFrac:  float64(csurv) / cn,
				SurvivalCount: csurv,
			}
		}
	}
	return c
}

func meanAndCI95(xs []float64) (mean, lo, hi float64) {
	n := len(xs)
	if n == 0 {
		return 0, 0, 0
	}
	sum := 0.0
	for _, x := range xs {
		sum += x
	}
	mean = sum / float64(n)
	if n < 2 {
		return mean, mean, mean
	}
	ss := 0.0
	for _, x := range xs {
		d := x - mean
		ss += d * d
	}
	se := math.Sqrt(ss/float64(n-1)) / math.Sqrt(float64(n))
	tCrit := tCritical95(n - 1)
	return mean, mean - tCrit*se, mean + tCrit*se
}

// WriteDiscoveryCSV writes cell-level summaries as CSV.
func WriteDiscoveryCSV(w io.Writer, res DiscoveryResult) error {
	cw := csv.NewWriter(w)
	if err := cw.Write([]string{
		"xi", "yi", "axis_x", "x_val", "axis_y", "y_val", "n",
		"atp_mean", "atp_ci95_low", "atp_ci95_high", "nmj_mean",
		"track_mean", "true_jam_mean", "stationary_mean", "ros_mean",
		"ca_mean", "retracted_um_mean", "survival_count", "survival_fraction",
		"median_survival_s",
	}); err != nil {
		return err
	}
	f := func(v float64) string { return strconv.FormatFloat(v, 'f', 4, 64) }
	for _, c := range res.Cells {
		if err := cw.Write([]string{
			strconv.Itoa(c.XI), strconv.Itoa(c.YI),
			res.Config.AxisXParam, f(c.XVal),
			res.Config.AxisYParam, f(c.YVal),
			strconv.Itoa(c.N),
			f(c.ATPMean), f(c.ATPCILow), f(c.ATPCIHigh), f(c.NMJMean),
			f(c.TrackMean), f(c.TrueJamMean), f(c.StationaryMean), f(c.ROSMean),
			f(c.CaMean), f(c.RetractedMean),
			strconv.Itoa(c.SurvivalCount), f(c.SurvivalFrac),
			f(c.MedianSurvivalS),
		}); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

// WriteDiscoveryMarkdown formats a concise scientific report of a discovery run.
func WriteDiscoveryMarkdown(w io.Writer, res DiscoveryResult) error {
	var b strings.Builder
	fmt.Fprintf(&b, "# ALS Axon Lab Discovery Report\n\n")
	fmt.Fprintf(&b, "- Preset: `%s`\n", res.Config.BasePreset)
	fmt.Fprintf(&b, "- X axis: `%s` [%.3f .. %.3f] (%d steps)\n", res.Config.AxisXParam, res.Config.XMin, res.Config.XMax, res.Config.XSteps)
	if res.Config.AxisYParam != "" {
		fmt.Fprintf(&b, "- Y axis: `%s` [%.3f .. %.3f] (%d steps)\n", res.Config.AxisYParam, res.Config.YMin, res.Config.YMax, res.Config.YSteps)
	}
	fmt.Fprintf(&b, "- Duration: `%.0f s`, Replicates: `%d`, Base seed: `%d`, Wall time: `%.1f ms`\n\n", res.Config.DurationS, res.Config.Replicates, res.Config.Seed, res.WallMS)

	if len(res.Regimes) > 0 {
		b.WriteString("## Detected Regimes\n\n")
		for _, r := range res.Regimes {
			fmt.Fprintf(&b, "- **%s:** %s (%s)\n", r.Kind, r.Summary, r.Detail)
		}
		b.WriteString("\n")
	}

	if len(res.Contrasts) > 0 {
		b.WriteString("## Paired Contrasts vs Reference Cell (Holm-Bonferroni Adjusted)\n\n")
		b.WriteString("| X | Y | Ref (X,Y) | n | Mean Diff | 95% CI | BCa 95% CI | Cohen d | p | p (Holm) | Sig |\n")
		b.WriteString("|---:|---:|---|---:|---:|---|---|---:|---:|---:|---|\n")
		for _, ct := range res.Contrasts {
			sig := "no"
			if ct.Significant {
				sig = "yes"
			}
			fmt.Fprintf(&b, "| %.3f | %.3f | (%.2f, %.2f) | %d | %+.3f | [%+.2f, %+.2f] | [%+.2f, %+.2f] | %+.2f | %.4g | %.4g | %s |\n",
				ct.XVal, ct.YVal, ct.RefXVal, ct.RefYVal, ct.N,
				ct.MeanDiff, ct.CI95Low, ct.CI95High, ct.BCaLow, ct.BCaHigh,
				ct.CohensD, ct.PValue, ct.PAdjHolm, sig)
		}
		b.WriteString("\n")
	}

	b.WriteString("## Cell Summaries\n\n")
	b.WriteString("| X | Y | n | Distal ATP | 95% CI | Track | True Jam | ROS | Ca2+ | Retract (um) | Survival | Median Surv (s) |\n")
	b.WriteString("|---:|---:|---:|---:|---|---:|---:|---:|---:|---:|---:|---:|\n")
	for _, c := range res.Cells {
		fmt.Fprintf(&b, "| %.3f | %.3f | %d | %.3f | [%.2f, %.2f] | %.3f | %.3f | %.3f | %.3f | %.1f | %d/%d | %.1f |\n",
			c.XVal, c.YVal, c.N, c.ATPMean, c.ATPCILow, c.ATPCIHigh,
			c.TrackMean, c.TrueJamMean, c.ROSMean, c.CaMean, c.RetractedMean,
			c.SurvivalCount, c.N, c.MedianSurvivalS)
	}
	_, err := io.WriteString(w, b.String())
	return err
}
