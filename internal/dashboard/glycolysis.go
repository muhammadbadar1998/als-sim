package dashboard

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"sort"
	"strings"

	"github.com/muhammadbadar1998/als-sim/internal/bio"
	"github.com/muhammadbadar1998/als-sim/internal/engine"
	"github.com/muhammadbadar1998/als-sim/internal/sim"
)

const (
	glycolysisLabel    = "glycolysis-2x2"
	glycolysisMaxSeeds = 10
	glycolysisDurMax   = 600.0
	glycolysisRateOn   = 1.5
)

var glycolysisScenarios = []GridScenario{
	{Key: "baseline", Label: "Healthy"},
	{Key: "stmn2-loss-snph-brake", Label: "ALS-like"},
}

// GlycolysisCell is one arm of the 2x2 design.
type GlycolysisCell struct {
	Glycolysis    bool          `json:"glycolysis"`
	PCr           bool          `json:"pcr"`
	Scenario      string        `json:"scenario"`
	ScenarioLabel string        `json:"scenario_label"`
	Stats         sim.CellStats `json:"stats"`
	ATP           EDAQuantiles  `json:"distal_atp_quantiles"`
	Verdict       string        `json:"verdict"`
}

// GlycolysisResult is the exploratory 2x2 glycolysis and PCr experiment.
type GlycolysisResult struct {
	Seeds     int              `json:"seeds"`
	Runs      int              `json:"runs"`
	Threshold float64          `json:"threshold"`
	Cells     []GlycolysisCell `json:"cells"`
	Effects   []PairedEffect   `json:"effects"`
}

// GlycolysisRequest builds glycolysis on/off by PCr on/off in the parking desert.
func GlycolysisRequest(seeds int, baseSeed int64, durationS float64) DemoRequest {
	if seeds < 1 {
		seeds = 1
	}
	if seeds > glycolysisMaxSeeds {
		seeds = glycolysisMaxSeeds
	}
	if baseSeed <= 0 {
		baseSeed = 1
	}
	if durationS <= 0 {
		durationS = 120
	}
	if durationS > glycolysisDurMax {
		durationS = glycolysisDurMax
	}
	steps := make([]DemoStep, 0, 2*2*len(glycolysisScenarios)*seeds)
	for _, gly := range []bool{false, true} {
		for _, pcr := range []bool{false, true} {
			for _, sc := range glycolysisScenarios {
				for k := 0; k < seeds; k++ {
					overrides := engine.Params{
						bio.KeyAxonLength:     2000,
						bio.KeyDemandStopProb: 0.30,
						bio.KeyDemandZoneUM:   100,
					}
					if gly {
						overrides[bio.KeyGlycolysisRate] = glycolysisRateOn
					}
					if pcr {
						overrides[bio.KeyPCrShuttle] = 1
						overrides[bio.KeyPCrCapacity] = 30
						overrides[bio.KeyPCrDecay] = 0.01
					}
					steps = append(steps, DemoStep{
						Label: sc.Label, Preset: sc.Key, Seed: baseSeed + int64(k), DurationS: durationS, Pace: 0,
						Config:    fmt.Sprintf("gly:on=%t:pcr=%t:%s", gly, pcr, sc.Key),
						Overrides: overrides,
					})
				}
			}
		}
	}
	return DemoRequest{Label: glycolysisLabel, Steps: steps}
}

func glycoKey(gly, pcr bool, scenario string) string {
	return fmt.Sprintf("gly:on=%t:pcr=%t:%s", gly, pcr, scenario)
}

// SummarizeGlycolysis groups the 2x2 arms and reports exploratory effects.
func SummarizeGlycolysis(steps []DemoStep, results []DemoResult) GlycolysisResult {
	out := GlycolysisResult{Runs: len(results), Threshold: sim.SweepDefaultThreshold}
	if len(results) == 0 {
		return out
	}
	if results[0].Threshold > 0 {
		out.Threshold = results[0].Threshold
	}
	nmj := sim.SweepDefaultNMJThreshold
	groups := make(map[string][]DemoResult)
	n := len(steps)
	if len(results) < n {
		n = len(results)
	}
	for i := 0; i < n; i++ {
		groups[steps[i].Config] = append(groups[steps[i].Config], results[i])
	}
	for key := range groups {
		sort.Slice(groups[key], func(i, j int) bool { return groups[key][i].Seed < groups[key][j].Seed })
	}
	for _, gly := range []bool{false, true} {
		for _, pcr := range []bool{false, true} {
			for _, sc := range glycolysisScenarios {
				group := groups[glycoKey(gly, pcr, sc.Key)]
				if len(group) == 0 {
					continue
				}
				stats, atp := confirmationStats(group, out.Threshold)
				out.Cells = append(out.Cells, GlycolysisCell{
					Glycolysis: gly, PCr: pcr, Scenario: sc.Key, ScenarioLabel: sc.Label,
					Stats: stats, ATP: atp, Verdict: confirmationVerdict(stats, out.Threshold),
				})
				if out.Seeds == 0 {
					out.Seeds = stats.N
				}
			}
		}
	}
	effect := func(label string, a, b []DemoResult) {
		if len(a) == 0 || len(b) == 0 {
			return
		}
		as, bs := make([]sim.Sample, len(a)), make([]sim.Sample, len(b))
		for i := range a {
			as[i] = demoResultSample(a[i])
		}
		for i := range b {
			bs[i] = demoResultSample(b[i])
		}
		st := sim.PairedDiff(as, bs)
		out.Effects = append(out.Effects, PairedEffect{
			Label: label, N: st.N, MeanDiff: st.MeanDiff, SD: st.SD,
			CIDiffLow: st.CIDiffLow, CIDiffHigh: st.CIDiffHigh,
			PositiveFraction: st.PositiveFraction, PValue: st.PValue, Family: "exploratory",
		})
	}
	for _, sc := range glycolysisScenarios {
		effect("Glycolysis on minus off, PCr off, "+sc.Label, groups[glycoKey(true, false, sc.Key)], groups[glycoKey(false, false, sc.Key)])
		effect("Glycolysis on minus off, PCr on, "+sc.Label, groups[glycoKey(true, true, sc.Key)], groups[glycoKey(false, true, sc.Key)])
		effect("PCr on minus off, glycolysis off, "+sc.Label, groups[glycoKey(false, true, sc.Key)], groups[glycoKey(false, false, sc.Key)])
		effect("PCr on minus off, glycolysis on, "+sc.Label, groups[glycoKey(true, true, sc.Key)], groups[glycoKey(true, false, sc.Key)])
	}
	_ = nmj
	return out
}

// GlycolysisCSV returns one row per cell.
func GlycolysisCSV(res GlycolysisResult) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write([]string{"glycolysis", "pcr", "scenario", "n", "distal_atp_mean", "ci95_low", "ci95_high", "survival_count", "survival_fraction", "verdict"}); err != nil {
		return nil, err
	}
	for _, c := range res.Cells {
		if err := w.Write([]string{
			fmt.Sprint(c.Glycolysis), fmt.Sprint(c.PCr), c.Scenario, fmt.Sprint(c.Stats.N),
			csvFloat(c.Stats.DistalATPMean), csvFloat(c.Stats.DistalATPCI95Low), csvFloat(c.Stats.DistalATPCI95High),
			fmt.Sprint(c.Stats.SurvivalCount), csvFloat(c.Stats.SurvivalFraction), c.Verdict,
		}); err != nil {
			return nil, err
		}
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}

// GlycolysisReport returns the Markdown 2x2 export.
func GlycolysisReport(res GlycolysisResult) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Glycolysis and PCr 2x2\n\nExploratory. %d runs, %d seeds per cell, parking desert at 2000 um. Model observations, not validated biology.\n\n", res.Runs, res.Seeds)
	b.WriteString("| Glycolysis | PCr | Scenario | n | Mean ATP | 95% CI | Survival | Verdict |\n|---|---|---|---:|---:|---|---:|---|\n")
	for _, c := range res.Cells {
		fmt.Fprintf(&b, "| %t | %t | %s | %d | %.2f | [%.2f, %.2f] | %d/%d | %s |\n", c.Glycolysis, c.PCr, c.ScenarioLabel, c.Stats.N, c.Stats.DistalATPMean, c.Stats.DistalATPCI95Low, c.Stats.DistalATPCI95High, c.Stats.SurvivalCount, c.Stats.N, c.Verdict)
	}
	b.WriteString("\n## Exploratory effects\n\n| Effect | n | Mean diff | 95% CI | p |\n|---|---:|---:|---|---:|\n")
	for _, e := range res.Effects {
		fmt.Fprintf(&b, "| %s | %d | %+.3f | [%+.3f, %+.3f] | %.4f |\n", e.Label, e.N, e.MeanDiff, e.CIDiffLow, e.CIDiffHigh, e.PValue)
	}
	b.WriteString("\n## Limitations\n\n- Exploratory, not pre-registered. No multiplicity adjustment.\n- Glycolysis and lactate parameters are proxies, not measured kinetics.\n- One-dimensional geometry, ten seeds per cell.\n")
	return b.String()
}
