package dashboard

import (
	"math"
	"sort"
	"strings"

	"github.com/muhammadbadar1998/als-sim/internal/bio"
	"github.com/muhammadbadar1998/als-sim/internal/engine"
	"github.com/muhammadbadar1998/als-sim/internal/sim"
)

const (
	sensitivityMaxSeeds    = 4
	sensitivityMinSeeds    = 1
	sensitivityDurationMax = 600.0
)

// SensitivityEffect is one Morris-style one-at-a-time effect for a live parameter.
type SensitivityEffect struct {
	Key            string  `json:"key"`
	Label          string  `json:"label"`
	Unit           string  `json:"unit,omitempty"`
	EvidenceClass  string  `json:"evidence_class"`
	Base           float64 `json:"base"`
	Low            float64 `json:"low"`
	High           float64 `json:"high"`
	N              int     `json:"n"`
	MeanLow        float64 `json:"mean_low"`
	MeanBase       float64 `json:"mean_base"`
	MeanHigh       float64 `json:"mean_high"`
	SurvivalLow    float64 `json:"survival_low"`
	SurvivalBase   float64 `json:"survival_base"`
	SurvivalHigh   float64 `json:"survival_high"`
	Effect         float64 `json:"effect"`
	PerUnit        float64 `json:"per_unit"`
	AbsoluteEffect float64 `json:"absolute_effect"`
}

// SensitivityResult is the ranked one-at-a-time sensitivity summary.
type SensitivityResult struct {
	Method    string              `json:"method"`
	Preset    string              `json:"preset"`
	Seeds     int                 `json:"seeds"`
	Runs      int                 `json:"runs"`
	Threshold float64             `json:"threshold"`
	Effects   []SensitivityEffect `json:"effects"`
}

func sensitivityLevels(s engine.ParamSpec, base float64) (low, high float64) {
	span := s.Max - s.Min
	if span <= 0 {
		return base, base
	}
	if base > 0 {
		low = math.Max(s.Min, base/2)
		high = math.Min(s.Max, base*2)
		if low == base {
			low = math.Max(s.Min, base-0.1*span)
		}
		if high == base {
			high = math.Min(s.Max, base+0.1*span)
		}
	} else {
		step := span * 0.25
		low = math.Max(s.Min, base-step)
		high = math.Min(s.Max, base+step)
	}
	if low >= high {
		step := span * 0.25
		low = math.Max(s.Min, base-step)
		high = math.Min(s.Max, base+step)
	}
	return low, high
}

// sensitivitySpecs returns live parameters in dashboard order with low/base/high values.
func sensitivitySpecs() []engine.ParamSpec {
	mod := bio.New()
	specs := mod.ParamSpecs()
	defaults := mod.DefaultParams()
	out := make([]engine.ParamSpec, 0, len(specs))
	for _, s := range specs {
		if s.Apply != engine.ApplyLive {
			continue
		}
		if s.Max-s.Min <= 0 {
			continue
		}
		base := defaults[s.Key]
		low, high := sensitivityLevels(s, base)
		if low >= high {
			continue
		}
		s.Min = low
		s.Max = high
		s.Default = base
		out = append(out, s)
	}
	return out
}

// SensitivityRequest builds a Morris-style OAT job over live parameters.
func SensitivityRequest(seeds int, baseSeed int64, durationS float64) DemoRequest {
	if seeds < sensitivityMinSeeds {
		seeds = sensitivityMinSeeds
	}
	if seeds > sensitivityMaxSeeds {
		seeds = sensitivityMaxSeeds
	}
	if baseSeed <= 0 {
		baseSeed = 1
	}
	if durationS <= 0 {
		durationS = 120
	}
	if durationS > sensitivityDurationMax {
		durationS = sensitivityDurationMax
	}
	specs := sensitivitySpecs()
	steps := make([]DemoStep, 0, len(specs)*3*seeds)
	for _, spec := range specs {
		levels := []struct {
			name  string
			value float64
		}{
			{"low", spec.Min},
			{"base", spec.Default},
			{"high", spec.Max},
		}
		for _, level := range levels {
			for k := 0; k < seeds; k++ {
				steps = append(steps, DemoStep{
					Label:     spec.Label + " " + level.name,
					Preset:    "baseline",
					Seed:      baseSeed + int64(k),
					DurationS: durationS,
					Pace:      0,
					Config:    spec.Key + "|" + level.name,
					Overrides: engine.Params{spec.Key: level.value},
				})
			}
		}
	}
	return DemoRequest{Label: "sensitivity", Steps: steps}
}

// SummarizeSensitivity groups sensitivity results by parameter and level.
func SummarizeSensitivity(results []DemoResult) SensitivityResult {
	out := SensitivityResult{
		Method:    "Morris one-at-a-time elementary effect over live parameters (bounded multiplicative steps)",
		Preset:    "baseline",
		Runs:      len(results),
		Threshold: sim.SweepDefaultThreshold,
	}
	if len(results) > 0 && results[0].Threshold > 0 {
		out.Threshold = results[0].Threshold
	}
	specs := sensitivitySpecs()
	byKey := make(map[string][]DemoResult)
	order := make([]string, 0, len(specs))
	seen := make(map[string]bool)
	for _, r := range results {
		parts := strings.Split(r.Config, "|")
		if len(parts) != 2 {
			continue
		}
		key := parts[0]
		if !seen[key] {
			seen[key] = true
			order = append(order, key)
		}
		byKey[key] = append(byKey[key], r)
	}
	nmj := sim.SweepDefaultNMJThreshold
	for _, spec := range specs {
		group := byKey[spec.Key]
		if len(group) == 0 {
			continue
		}
		levels := make(map[string][]DemoResult)
		for _, r := range group {
			parts := strings.Split(r.Config, "|")
			if len(parts) == 2 {
				levels[parts[1]] = append(levels[parts[1]], r)
			}
		}
		statsFor := func(rs []DemoResult) sim.CellStats {
			samples := make([]sim.Sample, len(rs))
			for i, r := range rs {
				samples[i] = demoResultSample(r)
			}
			return sim.SummarizeSamples(samples, out.Threshold, nmj)
		}
		low := statsFor(levels["low"])
		base := statsFor(levels["base"])
		high := statsFor(levels["high"])
		effect := high.DistalATPMean - low.DistalATPMean
		span := spec.Max - spec.Min
		perUnit := 0.0
		if span > 0 {
			perUnit = effect / span
		}
		n := base.N
		if low.N < n {
			n = low.N
		}
		if high.N < n {
			n = high.N
		}
		out.Effects = append(out.Effects, SensitivityEffect{
			Key:            spec.Key,
			Label:          spec.Label,
			Unit:           spec.Unit,
			EvidenceClass:  evidenceClassFor(spec.Key),
			Base:           spec.Default,
			Low:            spec.Min,
			High:           spec.Max,
			N:              n,
			MeanLow:        low.DistalATPMean,
			MeanBase:       base.DistalATPMean,
			MeanHigh:       high.DistalATPMean,
			SurvivalLow:    low.SurvivalFraction,
			SurvivalBase:   base.SurvivalFraction,
			SurvivalHigh:   high.SurvivalFraction,
			Effect:         effect,
			PerUnit:        perUnit,
			AbsoluteEffect: math.Abs(effect),
		})
	}
	sort.Slice(out.Effects, func(i, j int) bool {
		if out.Effects[i].AbsoluteEffect != out.Effects[j].AbsoluteEffect {
			return out.Effects[i].AbsoluteEffect > out.Effects[j].AbsoluteEffect
		}
		return out.Effects[i].Key < out.Effects[j].Key
	})
	if len(out.Effects) > 0 && out.Effects[0].N > 0 {
		out.Seeds = out.Effects[0].N
	}
	return out
}

func evidenceClassFor(key string) string {
	for _, e := range bio.CalibrationEntries() {
		if e.Key == key {
			return e.EvidenceClass
		}
	}
	return ""
}

const (
	globalSensitivityMaxSamples  = 128
	globalSensitivityMinSamples  = 16
	globalSensitivityDurationMax = 600.0
)

// GlobalSensitivityEffect is one rank correlation over LHS samples.
type GlobalSensitivityEffect struct {
	Key              string  `json:"key"`
	Label            string  `json:"label"`
	Unit             string  `json:"unit,omitempty"`
	EvidenceClass    string  `json:"evidence_class"`
	Pearson          float64 `json:"pearson"`
	Spearman         float64 `json:"spearman"`
	AbsoluteSpearman float64 `json:"absolute_spearman"`
}

// GlobalSensitivityResult is the LHS global sensitivity summary.
type GlobalSensitivityResult struct {
	Method    string                    `json:"method"`
	Samples   int                       `json:"samples"`
	Runs      int                       `json:"runs"`
	Threshold float64                   `json:"threshold"`
	Effects   []GlobalSensitivityEffect `json:"effects"`
}

type splitmix64 struct{ state uint64 }

func (r *splitmix64) next() uint64 {
	r.state += 0x9e3779b97f4a7c15
	z := r.state
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return z ^ (z >> 31)
}

func (r *splitmix64) float() float64 {
	return float64(r.next()>>11) / float64(uint64(1)<<53)
}

// GlobalSensitivityRequest builds a Latin-hypercube sample over live parameters.
// All samples use the same engine seed so parameter draws, not seed noise, drive the ranking.
func GlobalSensitivityRequest(samples int, baseSeed int64, durationS float64) DemoRequest {
	if samples < globalSensitivityMinSamples {
		samples = globalSensitivityMinSamples
	}
	if samples > globalSensitivityMaxSamples {
		samples = globalSensitivityMaxSamples
	}
	if baseSeed <= 0 {
		baseSeed = 1
	}
	if durationS <= 0 {
		durationS = 120
	}
	if durationS > globalSensitivityDurationMax {
		durationS = globalSensitivityDurationMax
	}
	specs := sensitivitySpecs()
	rng := &splitmix64{state: uint64(baseSeed)*0x9e3779b97f4a7c15 + 0x1234567}
	overrides := make([]engine.Params, samples)
	for i := range overrides {
		overrides[i] = engine.Params{}
	}
	for _, spec := range specs {
		perm := make([]int, samples)
		for i := range perm {
			perm[i] = i
		}
		for i := samples - 1; i > 0; i-- {
			j := int(rng.next() % uint64(i+1))
			perm[i], perm[j] = perm[j], perm[i]
		}
		for i := 0; i < samples; i++ {
			u := (float64(perm[i]) + rng.float()) / float64(samples)
			overrides[i][spec.Key] = spec.Min + u*(spec.Max-spec.Min)
		}
	}
	steps := make([]DemoStep, samples)
	for i := 0; i < samples; i++ {
		steps[i] = DemoStep{
			Label:     "Global sample " + itoa(i+1),
			Preset:    "baseline",
			Seed:      baseSeed,
			DurationS: durationS,
			Pace:      0,
			Config:    "lhs-" + itoa(i+1),
			Overrides: engine.CloneParams(overrides[i]),
		}
	}
	return DemoRequest{Label: "sensitivity-global", Steps: steps}
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var b []byte
	for v > 0 {
		b = append([]byte{byte('0' + v%10)}, b...)
		v /= 10
	}
	if neg {
		b = append([]byte{'-'}, b...)
	}
	return string(b)
}

func rankValues(values []float64) []float64 {
	idx := make([]int, len(values))
	for i := range idx {
		idx[i] = i
	}
	for i := 1; i < len(idx); i++ {
		for j := i; j > 0 && values[idx[j]] < values[idx[j-1]]; j-- {
			idx[j], idx[j-1] = idx[j-1], idx[j]
		}
	}
	ranks := make([]float64, len(values))
	for rank, id := range idx {
		ranks[id] = float64(rank)
	}
	return ranks
}

// SummarizeGlobalSensitivity correlates each sampled parameter with distal ATP.
func SummarizeGlobalSensitivity(steps []DemoStep, results []DemoResult) GlobalSensitivityResult {
	out := GlobalSensitivityResult{
		Method:    "Latin hypercube global sensitivity with Pearson and Spearman correlations",
		Samples:   len(results),
		Runs:      len(results),
		Threshold: sim.SweepDefaultThreshold,
	}
	if len(results) == 0 {
		return out
	}
	if results[0].Threshold > 0 {
		out.Threshold = results[0].Threshold
	}
	n := len(results)
	if len(steps) < n {
		n = len(steps)
	}
	out.Samples = n
	out.Runs = n
	specs := sensitivitySpecs()
	y := make([]float64, n)
	for i := 0; i < n; i++ {
		y[i] = results[i].DistalATP
	}
	for _, spec := range specs {
		x := make([]float64, n)
		for i := 0; i < n; i++ {
			x[i] = steps[i].Overrides[spec.Key]
		}
		pearson, _ := Pearson(x, y)
		spearman, _ := Pearson(rankValues(x), rankValues(y))
		out.Effects = append(out.Effects, GlobalSensitivityEffect{
			Key:              spec.Key,
			Label:            spec.Label,
			Unit:             spec.Unit,
			EvidenceClass:    evidenceClassFor(spec.Key),
			Pearson:          pearson,
			Spearman:         spearman,
			AbsoluteSpearman: math.Abs(spearman),
		})
	}
	sort.Slice(out.Effects, func(i, j int) bool {
		if out.Effects[i].AbsoluteSpearman != out.Effects[j].AbsoluteSpearman {
			return out.Effects[i].AbsoluteSpearman > out.Effects[j].AbsoluteSpearman
		}
		return out.Effects[i].Key < out.Effects[j].Key
	})
	return out
}
