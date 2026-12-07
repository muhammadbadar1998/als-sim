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
