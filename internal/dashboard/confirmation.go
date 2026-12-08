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
	confirmationLabel      = "confirmation"
	confirmationSeeds      = 10
	confirmationBase       = 101
	confirmationMaxSeed    = 400
	confirmationOtherSeeds = 10
	confirmationDurMax     = 600.0
	// degenerateSD marks a contrast too close to zero variance to estimate a
	// difference, an effect size, or a p-value (ATP values are order 1-15).
	degenerateSD = 1e-4
)

var confirmationScenarios = []GridScenario{
	{Key: "baseline", Label: "Healthy"},
	{Key: "stmn2-loss-snph-brake", Label: "ALS-like"},
	{Key: "stmn2-loss-snph-release", Label: "Release the brake"},
	{Key: "stmn2-rescue-snph-brake", Label: "STMN2 rescue with brake"},
	{Key: "dual-rescue", Label: "Dual rescue"},
}

var confirmationRates = []float64{0.2, 0.5}

// ConfirmationGroup is one scenario group in the confirmation run.
type ConfirmationGroup struct {
	Key     string        `json:"key"`
	Label   string        `json:"label"`
	Stats   sim.CellStats `json:"stats"`
	ATP     EDAQuantiles  `json:"distal_atp_quantiles"`
	Verdict string        `json:"verdict"`
}

// ConfirmationDecision records a pre-registered decision outcome.
type ConfirmationDecision struct {
	ID      string `json:"id"`
	Claim   string `json:"claim"`
	Outcome string `json:"outcome"`
	Reason  string `json:"reason"`
}

// ConfirmationResult is the held-out confirmation summary.
type ConfirmationResult struct {
	Seeds       int                    `json:"seeds"`
	BaseSeed    int64                  `json:"base_seed"`
	Runs        int                    `json:"runs"`
	Threshold   float64                `json:"threshold"`
	DecisionLog string                 `json:"decision_log,omitempty"`
	Groups      []ConfirmationGroup    `json:"groups"`
	Horizon     []HorizonCell          `json:"horizon_cells"`
	Grid        []PCrGridCell          `json:"grid_cells"`
	Effects     []PairedEffect         `json:"effects"`
	Decisions   []ConfirmationDecision `json:"decisions"`
	MDE         []FamilyMDE            `json:"mde"`
}

// FamilyMDE records the minimum detectable difference per declared family.
type FamilyMDE struct {
	Family string  `json:"family"`
	N      int     `json:"n"`
	MaxSD  float64 `json:"max_sd"`
	MDE    float64 `json:"mde"`
}

// ConfirmationRequest builds the held-out confirmation run on seeds 101 to 110.
func ConfirmationRequest(seeds int, baseSeed int64, durationS float64) DemoRequest {
	if seeds < 1 {
		seeds = 1
	}
	if seeds > confirmationMaxSeed {
		seeds = confirmationMaxSeed
	}
	if baseSeed <= 0 {
		baseSeed = confirmationBase
	}
	if durationS <= 0 {
		durationS = 120
	}
	if durationS > confirmationDurMax {
		durationS = durationDur(durationS)
	}
	otherSeeds := seeds
	if otherSeeds > confirmationOtherSeeds {
		otherSeeds = confirmationOtherSeeds
	}
	steps := make([]DemoStep, 0, len(confirmationScenarios)*seeds+len(horizonLengths)*len(horizonBuffers)*otherSeeds+len(confirmationScenarios)*len(confirmationRates)*otherSeeds+otherSeeds)
	for _, sc := range confirmationScenarios {
		for k := 0; k < seeds; k++ {
			steps = append(steps, DemoStep{
				Label: sc.Label, Preset: sc.Key, Seed: baseSeed + int64(k), DurationS: durationS, Pace: 0,
				Config: "conf:scenario:" + sc.Key,
			})
		}
	}
	for _, length := range horizonLengths {
		for _, buffer := range horizonBuffers {
			for k := 0; k < otherSeeds; k++ {
				steps = append(steps, DemoStep{
					Label: "Parking desert " + buffer.Label, Preset: "baseline", Seed: baseSeed + int64(k), DurationS: durationS, Pace: 0,
					Config: fmt.Sprintf("conf:horizon:len=%g:buffer=%s", length, buffer.Key),
					Overrides: engine.Params{
						bio.KeyAxonLength:     length,
						bio.KeyDemandStopProb: 0.30,
						bio.KeyDemandZoneUM:   100,
						bio.KeyPCrShuttle:     buffer.Shuttle,
						bio.KeyPCrCapacity:    buffer.Capacity,
						bio.KeyPCrDecay:       0.01,
					},
				})
			}
		}
	}
	for _, sc := range pcrGridScenarios {
		for _, rate := range confirmationRates {
			for k := 0; k < otherSeeds; k++ {
				steps = append(steps, DemoStep{
					Label: sc.Label, Preset: sc.Key, Seed: baseSeed + int64(k), DurationS: durationS, Pace: 0,
					Config: fmt.Sprintf("conf:grid:cap=30:rate=%g:scenario=%s", rate, sc.Key),
					Overrides: engine.Params{
						bio.KeyPCrCapacity: 30,
						bio.KeyPCrShuttle:  rate,
					},
				})
			}
		}
	}
	for k := 0; k < otherSeeds; k++ {
		steps = append(steps, DemoStep{
			Label: "ALS-like docking off", Preset: "stmn2-loss-snph-brake", Seed: baseSeed + int64(k), DurationS: durationS, Pace: 0,
			Config:    "conf:ablation:dock-off",
			Overrides: engine.Params{bio.KeySNPHDockRate: 0},
		})
	}
	return DemoRequest{Label: confirmationLabel, Steps: steps}
}

func durationDur(d float64) float64 {
	if d > confirmationDurMax {
		return confirmationDurMax
	}
	return d
}

func confirmationNMJ() float64 { return sim.SweepDefaultNMJThreshold }

func confirmationStats(group []DemoResult, threshold float64) (sim.CellStats, EDAQuantiles) {
	samples := make([]sim.Sample, len(group))
	atp := make([]float64, len(group))
	for i, r := range group {
		samples[i] = demoResultSample(r)
		atp[i] = r.DistalATP
	}
	return sim.SummarizeSamples(samples, threshold, confirmationNMJ()), Quantiles(atp)
}

func confirmationVerdict(stats sim.CellStats, threshold float64) string {
	if stats.N > 0 && stats.DistalATPMean >= threshold && stats.NMJHealthMean >= confirmationNMJ() {
		return "Survives"
	}
	return "Collapse"
}

func groupByConfig(steps []DemoStep, results []DemoResult, prefix string) map[string][]DemoResult {
	out := make(map[string][]DemoResult)
	n := len(steps)
	if len(results) < n {
		n = len(results)
	}
	for i := 0; i < n; i++ {
		if strings.HasPrefix(steps[i].Config, prefix) {
			out[steps[i].Config] = append(out[steps[i].Config], results[i])
		}
	}
	for key := range out {
		sort.Slice(out[key], func(i, j int) bool { return out[key][i].Seed < out[key][j].Seed })
	}
	return out
}

// SummarizeConfirmation applies the pre-registered families and decisions.
func SummarizeConfirmation(steps []DemoStep, results []DemoResult) ConfirmationResult {
	out := ConfirmationResult{Runs: len(results), Threshold: sim.SweepDefaultThreshold}
	if len(results) == 0 {
		return out
	}
	if results[0].Threshold > 0 {
		out.Threshold = results[0].Threshold
	}
	threshold := out.Threshold

	groups := groupByConfig(steps, results, "conf:scenario:")
	for _, sc := range confirmationScenarios {
		group := groups["conf:scenario:"+sc.Key]
		if len(group) == 0 {
			continue
		}
		stats, atp := confirmationStats(group, threshold)
		out.Groups = append(out.Groups, ConfirmationGroup{Key: sc.Key, Label: sc.Label, Stats: stats, ATP: atp, Verdict: confirmationVerdict(stats, threshold)})
	}

	horizonGroups := groupByConfig(steps, results, "conf:horizon:")
	for _, length := range horizonLengths {
		for _, buffer := range horizonBuffers {
			key := fmt.Sprintf("conf:horizon:len=%g:buffer=%s", length, buffer.Key)
			group := horizonGroups[key]
			if len(group) == 0 {
				continue
			}
			stats, atp := confirmationStats(group, threshold)
			out.Horizon = append(out.Horizon, HorizonCell{LengthUM: length, Buffer: buffer.Key, BufferLabel: buffer.Label, Stats: stats, ATP: atp, Verdict: confirmationVerdict(stats, threshold)})
		}
	}

	gridGroups := groupByConfig(steps, results, "conf:grid:")
	for _, sc := range pcrGridScenarios {
		for _, rate := range confirmationRates {
			key := fmt.Sprintf("conf:grid:cap=30:rate=%g:scenario=%s", rate, sc.Key)
			group := gridGroups[key]
			if len(group) == 0 {
				continue
			}
			stats, atp := confirmationStats(group, threshold)
			out.Grid = append(out.Grid, PCrGridCell{Capacity: 30, ShuttleRate: rate, Scenario: sc.Key, ScenarioLabel: sc.Label, Stats: stats, ATP: atp, Verdict: confirmationVerdict(stats, threshold)})
		}
	}

	ablationGroups := groupByConfig(steps, results, "conf:ablation:")
	ablation := ablationGroups["conf:ablation:dock-off"]
	if len(ablation) > 0 {
		stats, atp := confirmationStats(ablation, threshold)
		out.Groups = append(out.Groups, ConfirmationGroup{Key: "stmn2-loss-snph-brake-dock-off", Label: "ALS-like docking off", Stats: stats, ATP: atp, Verdict: confirmationVerdict(stats, threshold)})
	}

	// F1 scenario effects.
	f1 := make([]PairedEffect, 0, 5)
	als := groups["conf:scenario:stmn2-loss-snph-brake"]
	release := groups["conf:scenario:stmn2-loss-snph-release"]
	rescue := groups["conf:scenario:stmn2-rescue-snph-brake"]
	dual := groups["conf:scenario:dual-rescue"]
	addEffect := func(label string, a, b []DemoResult) {
		if len(a) == 0 || len(b) == 0 {
			return
		}
		f1 = append(f1, pairedEffect(label, a, b))
	}
	addEffect("Release minus ALS-like", release, als)
	addEffect("Dual rescue minus ALS-like", dual, als)
	addEffect("Dual rescue minus Release", dual, release)
	addEffect("STMN2 rescue minus ALS-like", rescue, als)
	addEffect("Dual rescue minus STMN2 rescue", dual, rescue)
	out.Effects = append(out.Effects, applyHolm("F1 scenario effects", f1)...)

	// F2 horizon supply effects, paired by seed.
	f2 := make([]PairedEffect, 0, 3)
	for _, length := range horizonLengths {
		pcr := horizonGroups[fmt.Sprintf("conf:horizon:len=%g:buffer=finite-pcr", length)]
		atpOnly := horizonGroups[fmt.Sprintf("conf:horizon:len=%g:buffer=atp-only", length)]
		addEffectPair(&f2, fmt.Sprintf("Finite PCr minus ATP only at %g um", length), pcr, atpOnly)
	}
	out.Effects = append(out.Effects, applyHolm("F2 horizon supply", f2)...)

	// F3 grid effects, paired by seed.
	f3 := make([]PairedEffect, 0, 3)
	for _, sc := range pcrGridScenarios {
		hi := gridGroups[fmt.Sprintf("conf:grid:cap=30:rate=0.5:scenario=%s", sc.Key)]
		lo := gridGroups[fmt.Sprintf("conf:grid:cap=30:rate=0.2:scenario=%s", sc.Key)]
		addEffectPair(&f3, "Shuttle 0.5 minus 0.2, "+sc.Label, hi, lo)
	}
	out.Effects = append(out.Effects, applyHolm("F3 grid shuttle", f3)...)

	f5 := make([]PairedEffect, 0, 1)
	addEffectPair(&f5, "Docking on minus off, ALS-like", als, ablation)
	out.Effects = append(out.Effects, applyHolm("F5 docking ablation", f5)...)

	out.Decisions = confirmationDecisions(out.Effects, out.Groups, out.Horizon, threshold)
	out.MDE = confirmationMDE(out.Effects)
	if len(out.Groups) > 0 && out.Groups[0].Stats.N > 0 {
		out.Seeds = out.Groups[0].Stats.N
	}
	if first := groups["conf:scenario:"+confirmationScenarios[0].Key]; len(first) > 0 {
		minSeed := first[0].Seed
		for _, r := range first[1:] {
			if r.Seed < minSeed {
				minSeed = r.Seed
			}
		}
		out.BaseSeed = minSeed
	}
	out.DecisionLog = confirmationDecisionLog(out)
	return out
}

// confirmationDecisionLog renders the pre-registered decision log for the run:
// rule, seed block, thresholds, families, and each decision with its evidence.
func confirmationDecisionLog(res ConfirmationResult) string {
	var b strings.Builder
	base := res.BaseSeed
	if base <= 0 {
		base = confirmationBase
	}
	b.WriteString("## Decision log (pre-registered)\n\n")
	b.WriteString("- Rule: analysis v2. A contrast is supported when the paired mean difference is positive, the Holm-adjusted p is below 0.05, and the adjusted interval excludes zero; zero-variance contrasts are excluded from their family and reported as not applicable.\n")
	fmt.Fprintf(&b, "- Seed block: %d to %d, %d seeds per cell. Corroborative only: Cohen's d and a seeded bootstrap 95%% CI; neither decides.\n", base, base+int64(res.Seeds)-1, res.Seeds)
	fmt.Fprintf(&b, "- Alpha: 0.05 per family, Holm within family. Type-II: MDE reported per family with n = %d; a contrast inside its MDE is unresolved, not absent.\n", res.Seeds)
	if len(res.MDE) > 0 {
		b.WriteString("\n| Family | n | MDE |\n|---|---:|---:|\n")
		for _, m := range res.MDE {
			fmt.Fprintf(&b, "| %s | %d | %.3f |\n", m.Family, m.N, m.MDE)
		}
	}
	if len(res.Decisions) > 0 {
		b.WriteString("\n| ID | Claim | Outcome | Evidence |\n|---|---|---|---|\n")
		for _, d := range res.Decisions {
			fmt.Fprintf(&b, "| %s | %s | %s | %s |\n", d.ID, d.Claim, d.Outcome, d.Reason)
		}
	}
	return b.String()
}

func addEffectPair(dst *[]PairedEffect, label string, a, b []DemoResult) {
	if len(a) == 0 || len(b) == 0 {
		return
	}
	*dst = append(*dst, pairedEffect(label, a, b))
}

// pairedEffect builds the paired effect with Cohen's d and a seeded bootstrap
// 95% CI (corroborative; never a decision input).
func pairedEffect(label string, a, b []DemoResult) PairedEffect {
	bySeed := make(map[int64]DemoResult, len(b))
	for _, r := range b {
		bySeed[r.Seed] = r
	}
	pairs := make([][2]DemoResult, 0, len(a))
	for _, ra := range a {
		if rb, ok := bySeed[ra.Seed]; ok {
			pairs = append(pairs, [2]DemoResult{ra, rb})
		}
	}
	as := make([]sim.Sample, len(pairs))
	bs := make([]sim.Sample, len(pairs))
	diffs := make([]float64, len(pairs))
	for i, pair := range pairs {
		as[i] = demoResultSample(pair[0])
		bs[i] = demoResultSample(pair[1])
		diffs[i] = pair[0].DistalATP - pair[1].DistalATP
	}
	st := sim.PairedDiff(as, bs)
	low, high := sim.SeededBootstrapCI(diffs, 0x9e3779b97f4a7c15, 10000)
	return PairedEffect{
		Label:            label,
		N:                st.N,
		MeanDiff:         st.MeanDiff,
		SD:               st.SD,
		CohensD:          st.CohensD,
		CIDiffLow:        st.CIDiffLow,
		CIDiffHigh:       st.CIDiffHigh,
		BootstrapCILow:   low,
		BootstrapCIHigh:  high,
		PositiveFraction: st.PositiveFraction,
		PValue:           st.PValue,
	}
}

func applyHolm(family string, effects []PairedEffect) []PairedEffect {
	if len(effects) == 0 {
		return effects
	}
	validIdx := make([]int, 0, len(effects))
	p := make([]float64, 0, len(effects))
	for i, e := range effects {
		effects[i].Family = family
		if e.SD > degenerateSD && e.N > 1 {
			p = append(p, e.PValue)
			validIdx = append(validIdx, i)
		}
	}
	adj := sim.HolmAdjust(p)
	alphas := sim.HolmAlphas(p)
	for k, i := range validIdx {
		effects[i].PAdjusted = adj[k]
		effects[i].CI95LowAdj, effects[i].CI95HighAdj = sim.AdjustedCI(effects[i].MeanDiff, effects[i].SD, effects[i].N, alphas[k])
	}
	return effects
}

func findEffect(effects []PairedEffect, label string) (PairedEffect, bool) {
	for _, e := range effects {
		if e.Label == label {
			return e, true
		}
	}
	return PairedEffect{}, false
}

func confirmationDecisions(effects []PairedEffect, groups []ConfirmationGroup, horizon []HorizonCell, threshold float64) []ConfirmationDecision {
	out := make([]ConfirmationDecision, 0, 3)
	positive := func(label string) (bool, string) {
		e, ok := findEffect(effects, label)
		if !ok {
			return false, "effect missing"
		}
		if e.SD < degenerateSD {
			return false, "not applicable, zero variance"
		}
		if e.MeanDiff > 0 && e.PAdjusted < 0.05 && e.CI95LowAdj > 0 {
			return true, "positive, Holm-adjusted p below 0.05, adjusted interval excludes zero"
		}
		return false, fmt.Sprintf("diff %+.3f, adjusted p %.4f, adjusted interval [%.3f, %.3f]", e.MeanDiff, e.PAdjusted, e.CI95LowAdj, e.CI95HighAdj)
	}
	_, reasonA := positive("Dual rescue minus ALS-like")
	h1b, reasonB := positive("Dual rescue minus Release")
	h1c, reasonC := positive("Dual rescue minus STMN2 rescue")
	if h1b && h1c {
		out = append(out, ConfirmationDecision{ID: "H1", Claim: "Combination beats either single intervention", Outcome: "supported", Reason: reasonA + "; " + reasonB + "; " + reasonC})
	} else {
		out = append(out, ConfirmationDecision{ID: "H1", Claim: "Combination beats either single intervention", Outcome: "unresolved", Reason: reasonA + "; " + reasonB + "; " + reasonC})
	}

	h2ok := true
	h2reason := []string{}
	for _, length := range []float64{2000, 3000} {
		atpMean, pcrMean := math.NaN(), math.NaN()
		for _, c := range horizon {
			if c.LengthUM == length && c.Buffer == "atp-only" {
				atpMean = c.Stats.DistalATPMean
			}
			if c.LengthUM == length && c.Buffer == "finite-pcr" {
				pcrMean = c.Stats.DistalATPMean
			}
		}
		if math.IsNaN(atpMean) || math.IsNaN(pcrMean) || atpMean >= threshold || pcrMean < threshold {
			h2ok = false
		}
		h2reason = append(h2reason, fmt.Sprintf("%g um: ATP-only %.2f, PCr %.2f", length, atpMean, pcrMean))
	}
	okEff, reasonEff := positive("Finite PCr minus ATP only at 3000 um")
	if h2ok && okEff {
		out = append(out, ConfirmationDecision{ID: "H2", Claim: "Finite PCr rescues long axons", Outcome: "supported", Reason: strings.Join(h2reason, "; ") + "; " + reasonEff})
	} else {
		out = append(out, ConfirmationDecision{ID: "H2", Claim: "Finite PCr rescues long axons", Outcome: "unresolved", Reason: strings.Join(h2reason, "; ") + "; " + reasonEff})
	}

	h3ok, h3reason := positive("Shuttle 0.5 minus 0.2, ALS-like")
	if h3ok {
		out = append(out, ConfirmationDecision{ID: "H3", Claim: "Shuttle rate helps impaired transport", Outcome: "supported", Reason: h3reason})
	} else {
		out = append(out, ConfirmationDecision{ID: "H3", Claim: "Shuttle rate helps impaired transport", Outcome: "unresolved", Reason: h3reason})
	}

	onGroup, onOK := findGroup(groups, "stmn2-loss-snph-brake")
	offGroup, offOK := findGroup(groups, "stmn2-loss-snph-brake-dock-off")
	atpEffect, atpOK := findEffect(effects, "Docking on minus off, ALS-like")
	if onOK && offOK && atpOK {
		jamOn := onGroup.Stats.JamDensityMean
		jamOff := offGroup.Stats.JamDensityMean
		h5a := jamOn > jamOff
		h5b := atpEffect.SD >= degenerateSD && atpEffect.PAdjusted < 0.05 && (atpEffect.CI95LowAdj > 0 || atpEffect.CI95HighAdj < 0)
		outcome := "unresolved"
		if h5a && h5b {
			outcome = "supported"
		}
		reason := fmt.Sprintf("jam density on %.3f vs off %.3f (H5a %v); ATP on minus off %+.3f, adjusted p %.4f, adjusted interval [%.3f, %.3f] (H5b %v)", jamOn, jamOff, h5a, atpEffect.MeanDiff, atpEffect.PAdjusted, atpEffect.CI95LowAdj, atpEffect.CI95HighAdj, h5b)
		out = append(out, ConfirmationDecision{ID: "H5", Claim: "Mid-axon docking raises jam density and changes distal ATP in ALS-like", Outcome: outcome, Reason: reason})
	}
	return out
}

func findGroup(groups []ConfirmationGroup, key string) (ConfirmationGroup, bool) {
	for _, g := range groups {
		if g.Key == key {
			return g, true
		}
	}
	return ConfirmationGroup{}, false
}

func confirmationMDE(effects []PairedEffect) []FamilyMDE {
	families := make(map[string][]PairedEffect)
	order := []string{}
	for _, e := range effects {
		if _, ok := families[e.Family]; !ok {
			order = append(order, e.Family)
		}
		families[e.Family] = append(families[e.Family], e)
	}
	out := make([]FamilyMDE, 0, len(order))
	for _, fam := range order {
		maxSD := 0.0
		n := 0
		for _, e := range families[fam] {
			if e.N > n {
				n = e.N
			}
			if e.SD > maxSD {
				maxSD = e.SD
			}
		}
		out = append(out, FamilyMDE{Family: fam, N: n, MaxSD: maxSD, MDE: sim.MinimumDetectableDifference(maxSD, n)})
	}
	return out
}

// ConfirmationCSV returns one row per effect with adjusted p-values and intervals.
func ConfirmationCSV(res ConfirmationResult) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write([]string{"family", "effect", "n", "mean_diff", "cohens_d", "ci95_low", "ci95_high", "ci95_low_adj", "ci95_high_adj", "bootstrap_ci_low", "bootstrap_ci_high", "positive_fraction", "p_value", "p_adjusted", "p_note"}); err != nil {
		return nil, err
	}
	for _, e := range res.Effects {
		d, bLow, bHigh := csvFloat(e.CohensD), csvFloat(e.BootstrapCILow), csvFloat(e.BootstrapCIHigh)
		pRaw, pAdj := csvFloat(e.PValue), csvFloat(e.PAdjusted)
		lowAdj, highAdj := csvFloat(e.CI95LowAdj), csvFloat(e.CI95HighAdj)
		note := ""
		if e.SD < degenerateSD {
			d, bLow, bHigh = "", "", ""
			pRaw, pAdj, lowAdj, highAdj = "", "", "", ""
			note = "not applicable, zero variance"
		}
		if err := w.Write([]string{
			e.Family, e.Label, fmt.Sprint(e.N), csvFloat(e.MeanDiff), d, csvFloat(e.CIDiffLow),
			csvFloat(e.CIDiffHigh), lowAdj, highAdj, bLow, bHigh, csvFloat(e.PositiveFraction), pRaw, pAdj, note,
		}); err != nil {
			return nil, err
		}
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}

// ConfirmationReport returns the Markdown confirmation export.
func ConfirmationReport(res ConfirmationResult) string {
	var b strings.Builder
	base := res.BaseSeed
	if base <= 0 {
		base = confirmationBase
	}
	fmt.Fprintf(&b, "# ALS Axon Lab confirmation report\n\n")
	if res.DecisionLog != "" {
		b.WriteString(res.DecisionLog)
		b.WriteString("\n")
	}
	fmt.Fprintf(&b, "Held-out seeds %d to %d. %d runs, %d seeds per cell. Model observations, not validated biology.\n\n", base, base+int64(res.Seeds)-1, res.Runs, res.Seeds)
	b.WriteString("## Decisions\n\n| ID | Claim | Outcome | Reason |\n|---|---|---|---|\n")
	for _, d := range res.Decisions {
		fmt.Fprintf(&b, "| %s | %s | %s | %s |\n", d.ID, d.Claim, d.Outcome, d.Reason)
	}
	b.WriteString("\n## Effects\n\n| Family | Effect | n | Mean diff | d | 95% CI | Adjusted 95% CI | Bootstrap CI | p | p adjusted |\n|---|---|---:|---:|---:|---|---:|---:|---:|---:|\n")
	for _, e := range res.Effects {
		if e.SD < degenerateSD {
			fmt.Fprintf(&b, "| %s | %s | %d | %+.3f | n/a | [%+.3f, %+.3f] | n/a | n/a | n/a | n/a |\n", e.Family, e.Label, e.N, e.MeanDiff, e.CIDiffLow, e.CIDiffHigh)
			continue
		}
		fmt.Fprintf(&b, "| %s | %s | %d | %+.3f | %.3f | [%+.3f, %+.3f] | [%+.3f, %+.3f] | [%+.3f, %+.3f] | %.4f | %.4f |\n", e.Family, e.Label, e.N, e.MeanDiff, e.CohensD, e.CIDiffLow, e.CIDiffHigh, e.CI95LowAdj, e.CI95HighAdj, e.BootstrapCILow, e.BootstrapCIHigh, e.PValue, e.PAdjusted)
	}
	b.WriteString("\n## Minimum detectable difference\n\n| Family | n | Max SD | MDE |\n|---|---:|---:|---:|\n")
	for _, m := range res.MDE {
		fmt.Fprintf(&b, "| %s | %d | %.3f | %.3f |\n", m.Family, m.N, m.MaxSD, m.MDE)
	}
	b.WriteString("\n## Limitations\n\n- Proxy parameters, one-dimensional geometry, ten seeds per cell.\n- Confirmation guards against seed selection, not model misspecification.\n- A failed decision is reported, not hidden.\n")
	return b.String()
}
