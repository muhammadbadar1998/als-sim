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
	sobolMaxSteps       = 800
	sobolMaxBudgetLimit = 4000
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

func roundForKind(v float64, s engine.ParamSpec) float64 {
	if s.Kind != engine.ParamInt {
		return v
	}
	v = math.Round(v)
	if v < s.Min {
		v = s.Min
	}
	if v > s.Max {
		v = s.Max
	}
	return v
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
	return roundForKind(low, s), roundForKind(high, s)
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
			overrides[i][spec.Key] = roundForKind(spec.Min+u*(spec.Max-spec.Min), spec)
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

const (
	sobolMaxBaseSamples = 64
	sobolMinBaseSamples = 16
	sobolMaxRepeats     = 4
	sobolDurationMax    = 600.0
)

var sobolKeys = []string{
	bio.KeySTMN2,
	bio.KeySNPHAnchor,
	bio.KeySNPHRelease,
	bio.KeyTrackCatastrophe,
	bio.KeyTrackRepair,
	bio.KeyStressProduction,
	bio.KeyFissionRate,
	bio.KeyFusionRate,
}

var sobolEnergyKeys = []string{
	bio.KeyPCrShuttle,
	bio.KeyPCrDiffusion,
	bio.KeyPCrCapacity,
	bio.KeyPCrDecay,
	bio.KeyGlycolysisRate,
	bio.KeyGlucoseSupply,
	bio.KeyLactateClearance,
}

var sobolFullExtraKeys = []string{
	bio.KeyBreakThreshold,
	bio.KeyActivityRate,
	bio.KeyActivityDecay,
	bio.KeyActivityStopProb,
	bio.KeyActivityAnchorBonus,
}

// sobolGroupKeys returns the parameter keys for a Sobol group. Mechanics is the
// default mechanism set; energy covers the buffer and metabolism parameters; all
// unions mechanics and energy, deduplicated; full unions all of those plus the
// Phase 22-23 breakage and activity parameters.
func sobolGroupKeys(group string) []string {
	switch group {
	case "energy":
		return sobolEnergyKeys
	case "all":
		seen := make(map[string]bool, len(sobolKeys)+len(sobolEnergyKeys))
		out := make([]string, 0, len(sobolKeys)+len(sobolEnergyKeys))
		for _, key := range sobolKeys {
			seen[key] = true
			out = append(out, key)
		}
		for _, key := range sobolEnergyKeys {
			if !seen[key] {
				seen[key] = true
				out = append(out, key)
			}
		}
		return out
	case "full":
		out := sobolGroupKeys("all")
		seen := make(map[string]bool, len(out))
		for _, key := range out {
			seen[key] = true
		}
		for _, key := range sobolFullExtraKeys {
			if !seen[key] {
				seen[key] = true
				out = append(out, key)
			}
		}
		return out
	default:
		return sobolKeys
	}
}

// SobolEffect is one variance-based sensitivity index. With repeats above one the
// headline values are medians across independent shifts, with observed ranges.
type SobolEffect struct {
	Key           string  `json:"key"`
	Label         string  `json:"label"`
	Unit          string  `json:"unit,omitempty"`
	EvidenceClass string  `json:"evidence_class"`
	FirstOrder    float64 `json:"first_order"`
	TotalEffect   float64 `json:"total_effect"`
	AbsoluteTotal float64 `json:"absolute_total"`
	FirstOrderMin float64 `json:"first_order_min"`
	FirstOrderMax float64 `json:"first_order_max"`
	TotalMin      float64 `json:"total_min"`
	TotalMax      float64 `json:"total_max"`
	Unconverged   bool    `json:"unconverged,omitempty"`
}

// SobolResult is the Saltelli sampling sensitivity summary.
type SobolResult struct {
	Method      string        `json:"method"`
	Group       string        `json:"group"`
	BaseSamples int           `json:"base_samples"`
	Repeats     int           `json:"repeats"`
	Runs        int           `json:"runs"`
	Threshold   float64       `json:"threshold"`
	Effects     []SobolEffect `json:"effects"`
}

func sobolSpecs(group string) []engine.ParamSpec {
	all := sensitivitySpecs()
	byKey := make(map[string]engine.ParamSpec, len(all))
	for _, s := range all {
		byKey[s.Key] = s
	}
	keys := sobolGroupKeys(group)
	out := make([]engine.ParamSpec, 0, len(keys))
	for _, key := range keys {
		if s, ok := byKey[key]; ok {
			out = append(out, s)
		}
	}
	return out
}

var haltonPrimes = []int{2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47, 53, 59, 61, 67, 71, 73, 79, 83, 89}

func halton(index, base int) float64 {
	f := 1.0
	r := 0.0
	for index > 0 {
		f /= float64(base)
		r += f * float64(index%base)
		index /= base
	}
	return r
}

func qmcMatrix(seed uint64, start, n, dims int, specs []engine.ParamSpec) [][]float64 {
	out := make([][]float64, n)
	for i := 0; i < n; i++ {
		out[i] = make([]float64, dims)
		for j := 0; j < dims; j++ {
			shift := float64((seed+uint64(j+1)*0x9e3779b97f4a7c15)%1000003) / 1000003.0
			u := halton(start+i, haltonPrimes[j]) + shift
			u -= math.Floor(u)
			out[i][j] = roundForKind(specs[j].Min+u*(specs[j].Max-specs[j].Min), specs[j])
		}
	}
	return out
}

func sobolIndices(ya, yb []float64, yab [][]float64) (first, total []float64) {
	n := len(ya)
	p := len(yab)
	first = make([]float64, p)
	total = make([]float64, p)
	if n < 2 || p == 0 {
		return first, total
	}
	combined := append(append([]float64(nil), ya...), yb...)
	variance := varianceValues(combined)
	if variance <= 0 {
		return first, total
	}
	f0 := meanValues(ya)
	f0sq := f0 * f0
	for j := 0; j < p; j++ {
		sumAC := 0.0
		sumDiffSq := 0.0
		for i := 0; i < n; i++ {
			sumAC += ya[i] * yab[j][i]
			d := yb[i] - yab[j][i]
			sumDiffSq += d * d
		}
		// yab[j] is B with column j taken from A. The Saltelli first-order
		// estimator pairs A with this hybrid; the Jansen total-effect estimator
		// pairs B with it (complementary hybrid). Both are non-negative.
		first[j] = (sumAC/float64(n) - f0sq) / variance
		total[j] = (sumDiffSq / (2 * float64(n))) / variance
	}
	return first, total
}

// SobolRequest builds one Saltelli A/B/AB screen over the mechanics parameter set.
func SobolRequest(baseSamples int, baseSeed int64, durationS float64) DemoRequest {
	return SobolRequestRepeats(baseSamples, baseSeed, durationS, 1, "mechanics")
}

// SobolRequestRepeats builds repeats independent Saltelli screens over the given
// group. Base samples are reduced when the repeat count would exceed the job step
// cap.
func SobolRequestRepeats(baseSamples int, baseSeed int64, durationS float64, repeats int, group string) DemoRequest {
	return SobolRequestWithBudget(baseSamples, baseSeed, durationS, repeats, group, sobolMaxSteps)
}

// SobolRequestWithBudget builds repeats independent Saltelli screens with a
// configurable step budget (capped at sobolMaxBudgetLimit).
func SobolRequestWithBudget(baseSamples int, baseSeed int64, durationS float64, repeats int, group string, maxSteps int) DemoRequest {
	if maxSteps <= 0 {
		maxSteps = sobolMaxSteps
	}
	if maxSteps > sobolMaxBudgetLimit {
		maxSteps = sobolMaxBudgetLimit
	}
	if repeats < 1 {
		repeats = 1
	}
	if repeats > sobolMaxRepeats {
		repeats = sobolMaxRepeats
	}
	if baseSamples < sobolMinBaseSamples {
		baseSamples = sobolMinBaseSamples
	}
	if baseSamples > sobolMaxBaseSamples {
		baseSamples = sobolMaxBaseSamples
	}
	if baseSeed <= 0 {
		baseSeed = 1
	}
	if durationS <= 0 {
		durationS = 120
	}
	if durationS > sobolDurationMax {
		durationS = sobolDurationMax
	}
	if group != "energy" && group != "all" && group != "full" {
		group = "mechanics"
	}
	specs := sobolSpecs(group)
	p := len(specs)
	if p == 0 {
		return DemoRequest{Label: "sensitivity-sobol"}
	}
	if maxN := maxSteps / (repeats * (p + 2)); baseSamples > maxN {
		baseSamples = maxN
	}
	if baseSamples < 8 {
		baseSamples = 8
	}
	seed := uint64(baseSeed) * 0x2545f4914f6cdd1d
	steps := make([]DemoStep, 0, repeats*baseSamples*(p+2))
	appendSample := func(label, config string, values []float64) {
		overrides := engine.Params{}
		for j, spec := range specs {
			overrides[spec.Key] = values[j]
		}
		steps = append(steps, DemoStep{
			Label:     label,
			Preset:    "baseline",
			Seed:      baseSeed,
			DurationS: durationS,
			Pace:      0,
			Config:    config,
			Overrides: overrides,
		})
	}
	for r := 0; r < repeats; r++ {
		rseed := seed + uint64(r+1)*0x9e3779b97f4a7c15
		a := qmcMatrix(rseed, 1, baseSamples, p, specs)
		b := qmcMatrix(rseed+0x5f3759df, baseSamples+1, baseSamples, p, specs)
		tag := "sobol:" + group + ":" + itoa(r) + ":"
		for i := 0; i < baseSamples; i++ {
			appendSample("Sobol A "+itoa(i+1), tag+"A:"+itoa(i+1), a[i])
		}
		for i := 0; i < baseSamples; i++ {
			appendSample("Sobol B "+itoa(i+1), tag+"B:"+itoa(i+1), b[i])
		}
		for j, spec := range specs {
			for i := 0; i < baseSamples; i++ {
				values := append([]float64(nil), b[i]...)
				values[j] = a[i][j]
				appendSample("Sobol AB "+spec.Key+" "+itoa(i+1), tag+"AB:"+spec.Key+":"+itoa(i+1), values)
			}
		}
	}
	return DemoRequest{Label: "sensitivity-sobol", Steps: steps}
}

func medianValues(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sorted := append([]float64(nil), values...)
	sort.Float64s(sorted)
	mid := len(sorted) / 2
	if len(sorted)%2 == 1 {
		return sorted[mid]
	}
	return (sorted[mid-1] + sorted[mid]) / 2
}

func minMax(values []float64) (float64, float64) {
	if len(values) == 0 {
		return 0, 0
	}
	lo, hi := values[0], values[0]
	for _, v := range values[1:] {
		if v < lo {
			lo = v
		}
		if v > hi {
			hi = v
		}
	}
	return lo, hi
}

func meanValues(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range values {
		sum += v
	}
	return sum / float64(len(values))
}

func varianceValues(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	mean := meanValues(values)
	sum := 0.0
	for _, v := range values {
		sum += (v - mean) * (v - mean)
	}
	return sum / float64(len(values))
}

func sobolRepeats(steps []DemoStep) int {
	maxRepeat := 0
	seen := false
	for _, s := range steps {
		parts := strings.Split(s.Config, ":")
		if len(parts) < 4 || parts[0] != "sobol" {
			continue
		}
		r := 0
		for _, ch := range parts[2] {
			if ch < '0' || ch > '9' {
				r = -1
				break
			}
			r = r*10 + int(ch-'0')
		}
		if r < 0 {
			continue
		}
		if !seen || r > maxRepeat {
			maxRepeat = r
			seen = true
		}
	}
	if !seen {
		return 1
	}
	return maxRepeat + 1
}

func sobolGroupOf(steps []DemoStep) string {
	for _, s := range steps {
		parts := strings.Split(s.Config, ":")
		if len(parts) < 3 || parts[0] != "sobol" {
			continue
		}
		if parts[1] == "energy" || parts[1] == "all" || parts[1] == "full" {
			return parts[1]
		}
		return "mechanics"
	}
	return "mechanics"
}

// SummarizeSobol computes Saltelli first-order and total-effect indices. Multi-repeat
// screens report the median index across repeats and the observed range.
func SummarizeSobol(steps []DemoStep, results []DemoResult) SobolResult {
	group := sobolGroupOf(steps)
	out := SobolResult{
		Method:    "Saltelli variance-based Sobol indices with scrambled Halton quasi-random samples",
		Group:     group,
		Runs:      len(results),
		Threshold: sim.SweepDefaultThreshold,
	}
	if len(results) == 0 {
		return out
	}
	if results[0].Threshold > 0 {
		out.Threshold = results[0].Threshold
	}
	specs := sobolSpecs(group)
	p := len(specs)
	if p == 0 {
		return out
	}
	repeats := sobolRepeats(steps)
	block := p + 2
	n := len(results) / (repeats * block)
	if n < 2 || len(results) < repeats*block*n {
		n = len(results) / (repeats * block)
		if n < 2 {
			return out
		}
	}
	out.BaseSamples = n
	out.Repeats = repeats
	y := make([]float64, repeats*block*n)
	for i := 0; i < len(y) && i < len(results); i++ {
		y[i] = results[i].DistalATP
	}
	firsts := make([][]float64, repeats)
	totals := make([][]float64, repeats)
	for r := 0; r < repeats; r++ {
		off := r * block * n
		a := y[off : off+n]
		b := y[off+n : off+2*n]
		yab := make([][]float64, p)
		for j := 0; j < p; j++ {
			yab[j] = y[off+(2+j)*n : off+(3+j)*n]
		}
		firsts[r], totals[r] = sobolIndices(a, b, yab)
	}
	for j, spec := range specs {
		fv := make([]float64, repeats)
		tv := make([]float64, repeats)
		for r := 0; r < repeats; r++ {
			fv[r] = firsts[r][j]
			tv[r] = totals[r][j]
		}
		fmin, fmax := minMax(fv)
		tmin, tmax := minMax(tv)
		medianFirst := medianValues(fv)
		medianTotal := medianValues(tv)
		out.Effects = append(out.Effects, SobolEffect{
			Key:           spec.Key,
			Label:         spec.Label,
			Unit:          spec.Unit,
			EvidenceClass: evidenceClassFor(spec.Key),
			FirstOrder:    medianFirst,
			TotalEffect:   medianTotal,
			AbsoluteTotal: math.Abs(medianTotal),
			FirstOrderMin: fmin,
			FirstOrderMax: fmax,
			TotalMin:      tmin,
			TotalMax:      tmax,
			Unconverged:   medianFirst < -0.05 || medianTotal < -0.05,
		})
	}
	sort.Slice(out.Effects, func(i, j int) bool {
		if out.Effects[i].AbsoluteTotal != out.Effects[j].AbsoluteTotal {
			return out.Effects[i].AbsoluteTotal > out.Effects[j].AbsoluteTotal
		}
		return out.Effects[i].Key < out.Effects[j].Key
	})
	return out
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
