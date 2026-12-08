package dashboard

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/muhammadbadar1998/als-sim/internal/bio"
	"github.com/muhammadbadar1998/als-sim/internal/engine"
	"github.com/muhammadbadar1998/als-sim/internal/sim"
)

const (
	EDAConfigAll             = "all"
	EDAConfigNoStress        = "no-stress"
	EDAConfigNoFissionFusion = "no-fission-fusion"
	EDAConfigNoMotor         = "no-motor"
	EDAConfigCore            = "core"

	edaMaxSeeds    = 20
	edaMinSeeds    = 1
	edaDurationMax = 600.0
)

// EDAConfig is one mechanism-ablation configuration. Overrides apply on top of
// the scenario preset.
type EDAConfig struct {
	Key         string        `json:"key"`
	Label       string        `json:"label"`
	Description string        `json:"description"`
	Overrides   engine.Params `json:"overrides"`
}

// AblationConfigs returns the five Phase 13 mechanism configurations in order.
func AblationConfigs() []EDAConfig {
	noStress := engine.Params{
		bio.KeyStressProduction:  0,
		bio.KeyStressTrackDamage: 0,
		bio.KeyStressMitoDamage:  0,
	}
	noFissionFusion := engine.Params{
		bio.KeyFissionRate: 0,
		bio.KeyFusionRate:  0,
	}
	noMotor := engine.Params{
		bio.KeyMotorATPCost: 0,
		bio.KeyMotorDetach:  0,
		bio.KeyMotorAttach:  10,
	}
	core := engine.CloneParams(noStress)
	for k, v := range noFissionFusion {
		core[k] = v
	}
	for k, v := range noMotor {
		core[k] = v
	}
	return []EDAConfig{
		{
			Key:         EDAConfigAll,
			Label:       "All mechanisms",
			Description: "Stress, fission and fusion, and motor kinetics at their defaults.",
			Overrides:   engine.Params{},
		},
		{
			Key:         EDAConfigNoStress,
			Label:       "No stress field",
			Description: "Stress production, track damage, and mitochondrial damage at zero.",
			Overrides:   noStress,
		},
		{
			Key:         EDAConfigNoFissionFusion,
			Label:       "No fission or fusion",
			Description: "Fission and fusion rates at zero.",
			Overrides:   noFissionFusion,
		},
		{
			Key:         EDAConfigNoMotor,
			Label:       "No motor cost",
			Description: "Motor ATP cost and detachment at zero and attachment at the maximum.",
			Overrides:   noMotor,
		},
		{
			Key:         EDAConfigCore,
			Label:       "Core model",
			Description: "All three mechanism overrides at once.",
			Overrides:   core,
		},
	}
}

type edaScenario struct {
	preset string
	label  string
}

var edaScenarios = []edaScenario{
	{preset: "baseline", label: "Healthy"},
	{preset: "stmn2-loss-snph-brake", label: "ALS-like"},
	{preset: "stmn2-loss-snph-release", label: "Release the brake"},
	{preset: "dual-rescue", label: "Dual rescue"},
}

// AblationRequest builds the 5-config by 4-scenario by seeds demo job.
func AblationRequest(seeds int, baseSeed int64, durationS float64) DemoRequest {
	if seeds < edaMinSeeds {
		seeds = edaMinSeeds
	}
	if seeds > edaMaxSeeds {
		seeds = edaMaxSeeds
	}
	if baseSeed <= 0 {
		baseSeed = 1
	}
	if durationS <= 0 {
		durationS = 120
	}
	if durationS > edaDurationMax {
		durationS = edaDurationMax
	}
	configs := AblationConfigs()
	steps := make([]DemoStep, 0, len(configs)*len(edaScenarios)*seeds)
	for _, cfg := range configs {
		for _, scenario := range edaScenarios {
			for k := 0; k < seeds; k++ {
				steps = append(steps, DemoStep{
					Label:     scenario.label,
					Preset:    scenario.preset,
					Seed:      baseSeed + int64(k),
					DurationS: durationS,
					Pace:      0,
					Config:    cfg.Key,
					Overrides: engine.CloneParams(cfg.Overrides),
				})
			}
		}
	}
	return DemoRequest{Label: "ablation", Steps: steps}
}

// EDAQuantiles are the p10, p50, and p90 of a per-run distribution.
type EDAQuantiles struct {
	P10 float64 `json:"p10"`
	P50 float64 `json:"p50"`
	P90 float64 `json:"p90"`
}

// Quantiles returns linearly interpolated p10/p50/p90 values.
func Quantiles(values []float64) EDAQuantiles {
	if len(values) == 0 {
		return EDAQuantiles{}
	}
	sorted := append([]float64(nil), values...)
	sort.Float64s(sorted)
	return EDAQuantiles{
		P10: percentile(sorted, 0.10),
		P50: percentile(sorted, 0.50),
		P90: percentile(sorted, 0.90),
	}
}

func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 1 {
		return sorted[0]
	}
	pos := p * float64(len(sorted)-1)
	lo := int(math.Floor(pos))
	hi := int(math.Ceil(pos))
	if lo == hi {
		return sorted[lo]
	}
	frac := pos - float64(lo)
	return sorted[lo] + frac*(sorted[hi]-sorted[lo])
}

// Pearson returns the Pearson correlation and the number of paired points.
func Pearson(xs, ys []float64) (float64, int) {
	n := len(xs)
	if len(ys) < n {
		n = len(ys)
	}
	if n < 2 {
		return 0, 0
	}
	var mx, my float64
	for i := 0; i < n; i++ {
		mx += xs[i]
		my += ys[i]
	}
	mx /= float64(n)
	my /= float64(n)
	var sxy, sxx, syy float64
	for i := 0; i < n; i++ {
		dx := xs[i] - mx
		dy := ys[i] - my
		sxy += dx * dy
		sxx += dx * dx
		syy += dy * dy
	}
	if sxx <= 0 || syy <= 0 {
		return 0, n
	}
	r := sxy / math.Sqrt(sxx*syy)
	if r > 1 {
		r = 1
	}
	if r < -1 {
		r = -1
	}
	return r, n
}

// EDAGroup is the uncertainty summary for one configuration and scenario.
type EDAGroup struct {
	Config          string        `json:"config"`
	ConfigLabel     string        `json:"config_label"`
	Scenario        string        `json:"scenario"`
	ScenarioLabel   string        `json:"scenario_label"`
	Threshold       float64       `json:"threshold"`
	Stats           sim.CellStats `json:"stats"`
	ATP             EDAQuantiles  `json:"distal_atp_quantiles"`
	TimeToThreshold EDAQuantiles  `json:"time_to_threshold_quantiles"`
	CrossedFraction float64       `json:"crossed_fraction"`
	Verdict         string        `json:"verdict"`
}

// EDADelta is one configuration minus the all-mechanisms reference, paired by seed.
type EDADelta struct {
	Config           string  `json:"config"`
	ConfigLabel      string  `json:"config_label"`
	Scenario         string  `json:"scenario"`
	ScenarioLabel    string  `json:"scenario_label"`
	N                int     `json:"n"`
	MeanDiff         float64 `json:"mean_diff"`
	CIDiffLow        float64 `json:"ci95_low"`
	CIDiffHigh       float64 `json:"ci95_high"`
	PositiveFraction float64 `json:"positive_fraction"`
}

// EDACorrelation is one observable against distal ATP over per-run finals.
type EDACorrelation struct {
	Observable string  `json:"observable"`
	Label      string  `json:"label"`
	N          int     `json:"n"`
	R          float64 `json:"r"`
}

// EDAResult is the complete Phase 13 ablation summary.
type EDAResult struct {
	Configs      []EDAConfig      `json:"configs"`
	Groups       []EDAGroup       `json:"groups"`
	Deltas       []EDADelta       `json:"deltas"`
	Correlations []EDACorrelation `json:"correlations"`
	Runs         int              `json:"runs"`
	Threshold    float64          `json:"threshold"`
}

// SummarizeEDA groups ablation results by configuration and scenario. Results
// without a config belong to the all-mechanisms reference.
func SummarizeEDA(results []DemoResult) EDAResult {
	configs := AblationConfigs()
	labels := make(map[string]string, len(configs))
	for _, c := range configs {
		labels[c.Key] = c.Label
	}
	out := EDAResult{Configs: configs, Runs: len(results)}
	if len(results) == 0 {
		return out
	}
	threshold := results[0].Threshold
	if threshold <= 0 {
		threshold = sim.SweepDefaultThreshold
	}
	out.Threshold = threshold
	nmjThreshold := sim.SweepDefaultNMJThreshold

	type groupKey struct {
		config, preset string
	}
	order := make([]groupKey, 0)
	groups := make(map[groupKey][]DemoResult)
	for _, r := range results {
		cfg := r.Config
		if cfg == "" {
			cfg = EDAConfigAll
		}
		k := groupKey{cfg, r.Preset}
		if _, ok := groups[k]; !ok {
			order = append(order, k)
		}
		groups[k] = append(groups[k], r)
	}

	for _, k := range order {
		group := groups[k]
		sort.Slice(group, func(i, j int) bool { return group[i].Seed < group[j].Seed })
		samples := make([]sim.Sample, len(group))
		atp := make([]float64, len(group))
		ttt := make([]float64, len(group))
		crossed := 0
		for i, r := range group {
			samples[i] = demoResultSample(r)
			atp[i] = r.DistalATP
			ttt[i] = r.TimeToThreshold
			if r.CrossedThreshold {
				crossed++
			}
		}
		stats := sim.SummarizeSamples(samples, threshold, nmjThreshold)
		verdict := "Collapse"
		if stats.DistalATPMean >= threshold && stats.NMJHealthMean >= nmjThreshold {
			verdict = "Survives"
		}
		configLabel, ok := labels[k.config]
		if !ok {
			configLabel = k.config
		}
		out.Groups = append(out.Groups, EDAGroup{
			Config:          k.config,
			ConfigLabel:     configLabel,
			Scenario:        k.preset,
			ScenarioLabel:   group[0].Label,
			Threshold:       threshold,
			Stats:           stats,
			ATP:             Quantiles(atp),
			TimeToThreshold: Quantiles(ttt),
			CrossedFraction: float64(crossed) / float64(len(group)),
			Verdict:         verdict,
		})
	}

	baseByPreset := make(map[string][]DemoResult)
	baseOrder := make([]string, 0)
	for _, k := range order {
		if k.config != EDAConfigAll {
			continue
		}
		baseOrder = append(baseOrder, k.preset)
		baseByPreset[k.preset] = groups[k]
	}
	for _, cfg := range configs {
		if cfg.Key == EDAConfigAll {
			continue
		}
		for _, preset := range baseOrder {
			base := baseByPreset[preset]
			other, ok := groups[groupKey{cfg.Key, preset}]
			if !ok {
				continue
			}
			a, b := pairedSamples(other, base)
			if len(a) == 0 {
				continue
			}
			stats := sim.PairedDiff(a, b)
			scenarioLabel := base[0].Label
			out.Deltas = append(out.Deltas, EDADelta{
				Config:           cfg.Key,
				ConfigLabel:      cfg.Label,
				Scenario:         preset,
				ScenarioLabel:    scenarioLabel,
				N:                stats.N,
				MeanDiff:         stats.MeanDiff,
				CIDiffLow:        stats.CIDiffLow,
				CIDiffHigh:       stats.CIDiffHigh,
				PositiveFraction: stats.PositiveFraction,
			})
		}
	}

	observables := []struct {
		key   string
		label string
		get   func(DemoResult) float64
	}{
		{"mean_track_integrity", "Mean track integrity", func(r DemoResult) float64 { return r.MeanTrackIntegrity }},
		{"break_fraction", "Track break fraction", func(r DemoResult) float64 { return r.BreakFraction }},
		{"activity_state", "Distal activity", func(r DemoResult) float64 { return r.ActivityState }},
		{"docked_count", "Docked mitochondria", func(r DemoResult) float64 { return float64(r.DockedCount) }},
		{"jam_density", "Jam density", func(r DemoResult) float64 { return r.JamDensity }},
		{"stationary_fraction", "Stationary fraction", func(r DemoResult) float64 { return r.StationaryFraction }},
		{"mean_mito_health", "Mean mitochondrial health", func(r DemoResult) float64 { return r.MeanMitoHealth }},
		{"mean_stress", "Mean stress", func(r DemoResult) float64 { return r.MeanStress }},
		{"mean_size", "Mean mitochondrial size", func(r DemoResult) float64 { return r.MeanSize }},
		{"attached_fraction", "Attached fraction", func(r DemoResult) float64 { return r.AttachedFraction }},
	}
	for _, obs := range observables {
		xs := make([]float64, len(results))
		ys := make([]float64, len(results))
		for i, r := range results {
			xs[i] = r.DistalATP
			ys[i] = obs.get(r)
		}
		r, n := Pearson(xs, ys)
		out.Correlations = append(out.Correlations, EDACorrelation{
			Observable: obs.key,
			Label:      obs.label,
			N:          n,
			R:          r,
		})
	}
	return out
}

// EDASummaryCSV returns one row per ablation group.
func EDASummaryCSV(res EDAResult) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write([]string{
		"config", "scenario", "n", "distal_atp_mean", "distal_atp_ci95_low", "distal_atp_ci95_high",
		"survival_count", "survival_fraction", "atp_p10", "atp_p50", "atp_p90",
		"time_to_threshold_p10", "time_to_threshold_p50", "time_to_threshold_p90", "crossed_fraction", "verdict",
	}); err != nil {
		return nil, err
	}
	for _, g := range res.Groups {
		row := []string{
			g.Config,
			g.Scenario,
			fmt.Sprint(g.Stats.N),
			csvFloat(g.Stats.DistalATPMean),
			csvFloat(g.Stats.DistalATPCI95Low),
			csvFloat(g.Stats.DistalATPCI95High),
			fmt.Sprint(g.Stats.SurvivalCount),
			csvFloat(g.Stats.SurvivalFraction),
			csvFloat(g.ATP.P10),
			csvFloat(g.ATP.P50),
			csvFloat(g.ATP.P90),
			csvFloat(g.TimeToThreshold.P10),
			csvFloat(g.TimeToThreshold.P50),
			csvFloat(g.TimeToThreshold.P90),
			csvFloat(g.CrossedFraction),
			g.Verdict,
		}
		if err := w.Write(row); err != nil {
			return nil, err
		}
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}

func edaOverridesText(overrides engine.Params) string {
	if len(overrides) == 0 {
		return "none"
	}
	keys := make([]string, 0, len(overrides))
	for k := range overrides {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%g", k, overrides[k]))
	}
	return strings.Join(parts, "; ")
}

// EDAReport returns the Markdown EDA export built only from observed results.
func EDAReport(res EDAResult) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# ALS Axon Lab ablation report\n\n")
	fmt.Fprintf(&b, "Model observations, not validated biology. %d runs. Distal ATP survival threshold %.2f ATP.\n\n", res.Runs, res.Threshold)
	b.WriteString("## Configurations\n\n")
	b.WriteString("| Configuration | Key | Overrides |\n|---|---|---|\n")
	for _, c := range res.Configs {
		fmt.Fprintf(&b, "| %s | `%s` | %s |\n", c.Label, c.Key, edaOverridesText(c.Overrides))
	}
	b.WriteString("\n## Ablation groups\n\n")
	b.WriteString("| Configuration | Scenario | n | Mean ATP | 95% CI | Survival | ATP p10 | ATP p50 | ATP p90 | Time p10 | Time p50 | Time p90 | Crossed | Verdict |\n")
	b.WriteString("|---|---|---:|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---|\n")
	for _, g := range res.Groups {
		fmt.Fprintf(&b, "| %s | %s | %d | %.2f | [%.2f, %.2f] | %d/%d | %.2f | %.2f | %.2f | %.1f | %.1f | %.1f | %.0f%% | %s |\n",
			g.ConfigLabel, g.ScenarioLabel, g.Stats.N, g.Stats.DistalATPMean,
			g.Stats.DistalATPCI95Low, g.Stats.DistalATPCI95High, g.Stats.SurvivalCount, g.Stats.N,
			g.ATP.P10, g.ATP.P50, g.ATP.P90,
			g.TimeToThreshold.P10, g.TimeToThreshold.P50, g.TimeToThreshold.P90,
			g.CrossedFraction*100, g.Verdict)
	}
	b.WriteString("\n## Configuration deltas\n\n")
	b.WriteString("| Delta vs all mechanisms | Scenario | n | Mean diff | 95% CI | Positive seeds |\n")
	b.WriteString("|---|---|---:|---:|---|---:|\n")
	for _, d := range res.Deltas {
		fmt.Fprintf(&b, "| %s - all mechanisms | %s | %d | %+.2f | [%+.2f, %+.2f] | %.0f%% |\n",
			d.ConfigLabel, d.ScenarioLabel, d.N, d.MeanDiff, d.CIDiffLow, d.CIDiffHigh, d.PositiveFraction*100)
	}
	b.WriteString("\n## Correlations with distal ATP\n\n")
	b.WriteString("| Observable | n | Pearson r |\n|---|---:|---:|\n")
	for _, c := range res.Correlations {
		fmt.Fprintf(&b, "| %s | %d | %.3f |\n", c.Label, c.N, c.R)
	}
	b.WriteString("\n## Limitations\n\n")
	b.WriteString("- The model is not clinically validated.\n")
	b.WriteString("- Correlations are observational over per-run finals, not causal effects.\n")
	b.WriteString("- Deltas use common random numbers across configurations by seed.\n")
	b.WriteString("- Time to threshold uses telemetry samples every 0.10 s; a run that never crosses reports the full duration.\n")
	return b.String()
}
