package dashboard

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"math"
	"strings"

	"github.com/muhammadbadar1998/als-sim/internal/bio"
	"github.com/muhammadbadar1998/als-sim/internal/engine"
	"github.com/muhammadbadar1998/als-sim/internal/sim"
)

const (
	scopeGridLabel    = "scope-grid"
	scopeGridMaxSeeds = 128
	scopeDurationMax  = 600.0
)

// ScopeStage identifies one pre-registered scientific grid.
type ScopeStage string

const (
	ScopeStageH5Core ScopeStage = "h5-core"
)

var (
	scopeDockRates = []float64{0, 0.27}
	scopeSTMN2     = []float64{0.10, 0.35, 0.80}
	scopeLengths   = []float64{1000, 2000, 3000}
	scopeFamilies  = []string{"F6", "F7", "F8"}
	scopeZeroSD    = 1e-4
)

// ScopeCell is one axis cell in a pre-registered scientific grid.
type ScopeCell struct {
	Stage     ScopeStage    `json:"stage"`
	Label     string        `json:"label"`
	Config    string        `json:"config"`
	DockRate  float64       `json:"dock_rate"`
	STMN2     float64       `json:"stmn2"`
	LengthUM  float64       `json:"axon_length_um"`
	Energy    string        `json:"energy"`
	MitoCount int           `json:"mito_count"`
	DurationS float64       `json:"duration_s"`
	Stats     sim.CellStats `json:"stats"`
	ATP       EDAQuantiles  `json:"distal_atp_quantiles"`
	Verdict   string        `json:"verdict"`
}

// ScopeEffect is one paired contrast or interaction in a scope grid.
type ScopeEffect struct {
	Family           string     `json:"family"`
	Label            string     `json:"label"`
	Stage            ScopeStage `json:"stage"`
	STMN2            float64    `json:"stmn2,omitempty"`
	LengthUM         float64    `json:"axon_length_um,omitempty"`
	DockRate         float64    `json:"dock_rate,omitempty"`
	N                int        `json:"n"`
	MeanDiff         float64    `json:"mean_diff"`
	SD               float64    `json:"sd"`
	CIDiffLow        float64    `json:"ci95_low"`
	CIDiffHigh       float64    `json:"ci95_high"`
	CI95LowAdj       float64    `json:"ci95_low_adj,omitempty"`
	CI95HighAdj      float64    `json:"ci95_high_adj,omitempty"`
	PositiveFraction float64    `json:"positive_fraction"`
	PValue           float64    `json:"p_value"`
	PAdjusted        float64    `json:"p_adjusted"`
}

// ScopeResult is the summary of one pre-registered scientific grid.
type ScopeResult struct {
	Stage     ScopeStage             `json:"stage"`
	Seeds     int                    `json:"seeds"`
	BaseSeed  int64                  `json:"base_seed"`
	Runs      int                    `json:"runs"`
	Threshold float64                `json:"threshold"`
	Cells     []ScopeCell            `json:"cells"`
	Effects   []ScopeEffect          `json:"effects"`
	Decisions []ConfirmationDecision `json:"decisions"`
	MDE       []FamilyMDE            `json:"mde"`
}

type scopeKey struct {
	dock   float64
	stmn2  float64
	length float64
}

// ScopeGridRequest builds one pre-registered scientific grid.
func ScopeGridRequest(stage string, seeds int, baseSeed int64, durationS float64) (DemoRequest, error) {
	if stage == "" {
		stage = string(ScopeStageH5Core)
	}
	seeds = gridSeeds(seeds, scopeGridMaxSeeds)
	baseSeed = gridBaseSeed(baseSeed)
	durationS = gridDuration(durationS)
	switch ScopeStage(stage) {
	case ScopeStageH5Core:
		return h5CoreRequest(seeds, baseSeed, durationS), nil
	default:
		return DemoRequest{}, fmt.Errorf("unsupported scope stage %q", stage)
	}
}

func h5CoreRequest(seeds int, baseSeed int64, durationS float64) DemoRequest {
	steps := make([]DemoStep, 0, len(scopeDockRates)*len(scopeSTMN2)*len(scopeLengths)*seeds)
	for _, dock := range scopeDockRates {
		for _, stmn2 := range scopeSTMN2 {
			for _, length := range scopeLengths {
				for k := 0; k < seeds; k++ {
					label := fmt.Sprintf("Docking %.2f, STMN2 %.2f, %g um", dock, stmn2, length)
					steps = append(steps, DemoStep{
						Label:     label,
						Preset:    "baseline",
						Seed:      baseSeed + int64(k),
						DurationS: durationS,
						Pace:      0,
						Config:    fmt.Sprintf("scope:%s:dock=%g:stmn2=%g:len=%g", ScopeStageH5Core, dock, stmn2, length),
						Overrides: engine.Params{
							bio.KeySNPHDockRate:   dock,
							bio.KeySTMN2:          stmn2,
							bio.KeyAxonLength:     length,
							bio.KeySNPHAnchor:     0.95,
							bio.KeySNPHRelease:    0.02,
							bio.KeyPCrShuttle:     0,
							bio.KeyGlycolysisRate: 0,
							bio.KeyMitoCount:      800,
						},
					})
				}
			}
		}
	}
	return DemoRequest{Label: scopeGridLabel, Steps: steps}
}

func scopeStepKey(step DemoStep) (scopeKey, bool) {
	dock, okDock := step.Overrides[bio.KeySNPHDockRate]
	stmn2, okSTMN2 := step.Overrides[bio.KeySTMN2]
	length, okLength := step.Overrides[bio.KeyAxonLength]
	if !okDock || !okSTMN2 || !okLength {
		return scopeKey{}, false
	}
	return scopeKey{dock: dock, stmn2: stmn2, length: length}, true
}

// SummarizeScope groups a scope grid and computes its paired families.
func SummarizeScope(stage ScopeStage, steps []DemoStep, results []DemoResult) ScopeResult {
	out := ScopeResult{
		Stage:     stage,
		Cells:     []ScopeCell{},
		Effects:   []ScopeEffect{},
		Decisions: []ConfirmationDecision{},
		MDE:       []FamilyMDE{},
	}
	if len(results) == 0 {
		return out
	}
	out.Runs = len(results)
	out.Threshold = gridThreshold(results)
	if len(steps) > 0 {
		out.BaseSeed = steps[0].Seed
	}
	nmj := sim.SweepDefaultNMJThreshold

	groups := make(map[scopeKey][]DemoResult)
	meta := make(map[scopeKey]DemoStep)
	n := len(steps)
	if len(results) < n {
		n = len(results)
	}
	for i := 0; i < n; i++ {
		key, ok := scopeStepKey(steps[i])
		if !ok {
			continue
		}
		groups[key] = append(groups[key], results[i])
		if _, ok := meta[key]; !ok {
			meta[key] = steps[i]
		}
	}

	minN := 0
	for _, dock := range scopeDockRates {
		for _, stmn2 := range scopeSTMN2 {
			for _, length := range scopeLengths {
				key := scopeKey{dock: dock, stmn2: stmn2, length: length}
				group := groups[key]
				if len(group) == 0 {
					continue
				}
				step := meta[key]
				mito := 800
				if v, ok := step.Overrides[bio.KeyMitoCount]; ok {
					mito = int(v)
				}
				out.Cells = append(out.Cells, scopeCell(group, stage, dock, stmn2, length, step.DurationS, mito, out.Threshold, nmj))
				if minN == 0 || len(group) < minN {
					minN = len(group)
				}
			}
		}
	}
	out.Seeds = minN
	out.Effects = scopeEffects(groups, stage)
	applyScopeHolm(out.Effects)
	out.MDE = scopeMDE(out.Effects)
	out.Decisions = scopeDecisions(out.Effects, out.MDE)
	return out
}

func scopeCell(group []DemoResult, stage ScopeStage, dock, stmn2, length, durationS float64, mito int, threshold float64, nmjThreshold float64) ScopeCell {
	samples := make([]sim.Sample, len(group))
	atp := make([]float64, len(group))
	for i, r := range group {
		samples[i] = demoResultSample(r)
		atp[i] = r.DistalATP
	}
	stats := sim.SummarizeSamples(samples, threshold, nmjThreshold)
	return ScopeCell{
		Stage:     stage,
		Label:     fmt.Sprintf("STMN2 %.2f, %g um, docking %.2f", stmn2, length, dock),
		Config:    fmt.Sprintf("scope:%s:dock=%g:stmn2=%g:len=%g", stage, dock, stmn2, length),
		DockRate:  dock,
		STMN2:     stmn2,
		LengthUM:  length,
		Energy:    "atp-only",
		MitoCount: mito,
		DurationS: durationS,
		Stats:     stats,
		ATP:       Quantiles(atp),
		Verdict:   gridVerdict(stats, threshold, nmjThreshold),
	}
}

func scopeDiffs(off, on []DemoResult) []float64 {
	n := len(off)
	if len(on) < n {
		n = len(on)
	}
	out := make([]float64, n)
	for i := 0; i < n; i++ {
		out[i] = off[i].DistalATP - on[i].DistalATP
	}
	return out
}

func scopePairedFromDiffs(diffs []float64) sim.PairedStats {
	a := make([]sim.Sample, len(diffs))
	b := make([]sim.Sample, len(diffs))
	for i, d := range diffs {
		a[i].DistalATP = d
	}
	return sim.PairedDiff(a, b)
}

func scopeEffect(family, label string, stage ScopeStage, stmn2, length, dock float64, ps sim.PairedStats) ScopeEffect {
	return ScopeEffect{
		Family:           family,
		Label:            label,
		Stage:            stage,
		STMN2:            stmn2,
		LengthUM:         length,
		DockRate:         dock,
		N:                ps.N,
		MeanDiff:         ps.MeanDiff,
		SD:               ps.SD,
		CIDiffLow:        ps.CIDiffLow,
		CIDiffHigh:       ps.CIDiffHigh,
		PositiveFraction: ps.PositiveFraction,
		PValue:           ps.PValue,
	}
}

func scopeEffects(groups map[scopeKey][]DemoResult, stage ScopeStage) []ScopeEffect {
	out := make([]ScopeEffect, 0, 9+7)
	cellDiffs := make(map[scopeKey][]float64)
	for _, stmn2 := range scopeSTMN2 {
		for _, length := range scopeLengths {
			off := groups[scopeKey{dock: 0, stmn2: stmn2, length: length}]
			on := groups[scopeKey{dock: 0.27, stmn2: stmn2, length: length}]
			if len(off) == 0 || len(on) == 0 {
				continue
			}
			diffs := scopeDiffs(off, on)
			cellDiffs[scopeKey{dock: 0, stmn2: stmn2, length: length}] = diffs
			ps := scopePairedFromDiffs(diffs)
			out = append(out, scopeEffect("cell", fmt.Sprintf("Docking off - on, STMN2 %.2f, %g um", stmn2, length), stage, stmn2, length, 0, ps))
		}
	}

	for _, stmn2 := range scopeSTMN2 {
		diffs := cellDiffs[scopeKey{dock: 0, stmn2: stmn2, length: 2000}]
		if len(diffs) == 0 {
			continue
		}
		ps := scopePairedFromDiffs(diffs)
		out = append(out, scopeEffect("F6", fmt.Sprintf("STMN2 %.2f: docking off - on", stmn2), stage, stmn2, 2000, 0, ps))
	}

	base := cellDiffs[scopeKey{dock: 0, stmn2: 0.10, length: 2000}]
	for _, length := range []float64{1000, 3000} {
		other := cellDiffs[scopeKey{dock: 0, stmn2: 0.10, length: length}]
		if len(base) == 0 || len(other) == 0 {
			continue
		}
		interaction := make([]float64, minInt(len(base), len(other)))
		for i := range interaction {
			interaction[i] = other[i] - base[i]
		}
		ps := scopePairedFromDiffs(interaction)
		out = append(out, scopeEffect("F7", fmt.Sprintf("Length %g um vs 2000 um: docking effect difference", length), stage, 0.10, length, 0, ps))
	}

	baseSTMN2 := cellDiffs[scopeKey{dock: 0, stmn2: 0.35, length: 2000}]
	for _, stmn2 := range []float64{0.10, 0.80} {
		other := cellDiffs[scopeKey{dock: 0, stmn2: stmn2, length: 2000}]
		if len(baseSTMN2) == 0 || len(other) == 0 {
			continue
		}
		interaction := make([]float64, minInt(len(baseSTMN2), len(other)))
		for i := range interaction {
			interaction[i] = other[i] - baseSTMN2[i]
		}
		ps := scopePairedFromDiffs(interaction)
		out = append(out, scopeEffect("F8", fmt.Sprintf("STMN2 %.2f vs 0.35: docking effect difference", stmn2), stage, stmn2, 2000, 0, ps))
	}
	return out
}

func applyScopeHolm(effects []ScopeEffect) {
	for _, family := range scopeFamilies {
		idx := []int{}
		p := []float64{}
		for i := range effects {
			if effects[i].Family == family {
				idx = append(idx, i)
				p = append(p, effects[i].PValue)
			}
		}
		if len(idx) == 0 {
			continue
		}
		adj := sim.HolmAdjust(p)
		alphas := sim.HolmAlphas(p)
		for j, i := range idx {
			effects[i].PAdjusted = adj[j]
			low, high := sim.AdjustedCI(effects[i].MeanDiff, effects[i].SD, effects[i].N, alphas[j])
			effects[i].CI95LowAdj = low
			effects[i].CI95HighAdj = high
		}
	}
}

func scopeMDE(effects []ScopeEffect) []FamilyMDE {
	out := []FamilyMDE{}
	for _, family := range scopeFamilies {
		var n int
		var maxSD float64
		for _, e := range effects {
			if e.Family != family {
				continue
			}
			if e.N > n {
				n = e.N
			}
			if e.SD > maxSD {
				maxSD = e.SD
			}
		}
		if n > 0 {
			out = append(out, FamilyMDE{Family: family, N: n, MaxSD: maxSD, MDE: sim.MinimumDetectableDifference(maxSD, n)})
		}
	}
	return out
}

func scopeMDEFor(mde []FamilyMDE, family string) float64 {
	for _, m := range mde {
		if m.Family == family {
			return m.MDE
		}
	}
	return 0
}

func scopeOutcome(e ScopeEffect, mde float64) string {
	if e.N < 2 || e.SD <= scopeZeroSD {
		return "not applicable"
	}
	excludesZero := e.CI95LowAdj > 0 || e.CI95HighAdj < 0
	if !excludesZero {
		return "unresolved"
	}
	if mde > 0 && math.Abs(e.MeanDiff) < mde {
		return "unresolved, below MDE"
	}
	if e.Family == "F6" {
		if e.MeanDiff > 0 {
			return "supported"
		}
		return "falsified, reversed"
	}
	if e.MeanDiff > 0 {
		return "supported interaction (positive)"
	}
	return "supported interaction (negative)"
}

func scopeDecisions(effects []ScopeEffect, mde []FamilyMDE) []ConfirmationDecision {
	out := []ConfirmationDecision{}
	supportedF6 := 0
	f6Count := 0
	interactionSupported := false
	f6Falsified := false
	for _, e := range effects {
		if e.Family != "F6" {
			continue
		}
		f6Count++
		familyMDE := scopeMDEFor(mde, "F6")
		outcome := scopeOutcome(e, familyMDE)
		if outcome == "supported" {
			supportedF6++
		}
		if strings.HasPrefix(outcome, "falsified") {
			f6Falsified = true
		}
		out = append(out, ConfirmationDecision{
			ID:      fmt.Sprintf("F6-STMN2-%.2f", e.STMN2),
			Claim:   e.Label,
			Outcome: outcome,
			Reason:  fmt.Sprintf("mean %.3f ATP, 95%% CI [%.3f, %.3f], adjusted CI [%.3f, %.3f], MDE %.3f", e.MeanDiff, e.CIDiffLow, e.CIDiffHigh, e.CI95LowAdj, e.CI95HighAdj, familyMDE),
		})
	}
	for _, e := range effects {
		if e.Family != "F7" && e.Family != "F8" {
			continue
		}
		familyMDE := scopeMDEFor(mde, e.Family)
		outcome := scopeOutcome(e, familyMDE)
		if strings.HasPrefix(outcome, "supported interaction") {
			interactionSupported = true
		}
		out = append(out, ConfirmationDecision{
			ID:      e.Family + "-" + e.Label,
			Claim:   e.Label,
			Outcome: outcome,
			Reason:  fmt.Sprintf("mean %.3f ATP, 95%% CI [%.3f, %.3f], adjusted CI [%.3f, %.3f], MDE %.3f", e.MeanDiff, e.CIDiffLow, e.CIDiffHigh, e.CI95LowAdj, e.CI95HighAdj, familyMDE),
		})
	}
	overall := "H5 unresolved in the core scope"
	switch {
	case interactionSupported && f6Count > 0 && supportedF6 == f6Count:
		overall = "H5 supported; the rescue magnitude is length-dependent"
	case interactionSupported:
		overall = "H5 conditional; an interaction is supported and F6 is incomplete"
	case f6Falsified:
		overall = "H5 not robust; an F6 contrast is reversed"
	case f6Count > 0 && supportedF6 == f6Count:
		overall = "H5 robust in the core scope"
	}
	out = append(out, ConfirmationDecision{
		ID:      "H5-core",
		Claim:   "Docking-off rescue across STMN2 and length",
		Outcome: overall,
		Reason:  fmt.Sprintf("%d of %d F6 contrasts supported; interaction supported: %t", supportedF6, f6Count, interactionSupported),
	})
	return out
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// ScopeGridCSV returns one row per scope cell.
func ScopeGridCSV(res ScopeResult) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write([]string{
		"stage", "dock_rate", "stmn2", "axon_length_um", "energy", "mito_count", "duration_s",
		"n", "distal_atp_mean", "distal_atp_ci95_low", "distal_atp_ci95_high", "survival_count",
		"survival_fraction", "track_integrity_mean", "jam_density_mean", "stationary_fraction_mean", "verdict",
	}); err != nil {
		return nil, err
	}
	for _, c := range res.Cells {
		if err := w.Write([]string{
			string(c.Stage), csvFloat(c.DockRate), csvFloat(c.STMN2), csvFloat(c.LengthUM), c.Energy,
			fmt.Sprint(c.MitoCount), csvFloat(c.DurationS), fmt.Sprint(c.Stats.N), csvFloat(c.Stats.DistalATPMean),
			csvFloat(c.Stats.DistalATPCI95Low), csvFloat(c.Stats.DistalATPCI95High),
			fmt.Sprint(c.Stats.SurvivalCount), csvFloat(c.Stats.SurvivalFraction),
			csvFloat(c.Stats.TrackIntegrityMean), csvFloat(c.Stats.JamDensityMean),
			csvFloat(c.Stats.StationaryFractionMean), c.Verdict,
		}); err != nil {
			return nil, err
		}
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}

// ScopeGridReport returns the Markdown report for a scope grid.
func ScopeGridReport(res ScopeResult) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# ALS Axon Lab scope grid: %s\n\n", res.Stage)
	fmt.Fprintf(&b, "Model observations, not validated biology. %d runs, %d seeds per cell. Distal ATP survival threshold %.2f ATP.\n\n", res.Runs, res.Seeds, res.Threshold)
	b.WriteString("## Axes\n\n")
	b.WriteString("| Axis | Values |\n|---|---|\n")
	fmt.Fprintf(&b, "| Dock rate (1/s) | %s |\n", floatList(scopeDockRates))
	fmt.Fprintf(&b, "| STMN2 | %s |\n", floatList(scopeSTMN2))
	fmt.Fprintf(&b, "| Axon length (um) | %s |\n", floatList(scopeLengths))
	b.WriteString("\n## MDE\n\n| Family | n | Max SD | MDE |\n|---|---:|---:|---:|\n")
	for _, m := range res.MDE {
		fmt.Fprintf(&b, "| %s | %d | %.3f | %.3f |\n", m.Family, m.N, m.MaxSD, m.MDE)
	}
	b.WriteString("\n## Cells\n\n")
	b.WriteString("| STMN2 | Length | Dock | n | Mean ATP | 95% CI | Survival | Jam | Stationary | Verdict |\n")
	b.WriteString("|---:|---:|---:|---:|---:|---|---:|---:|---:|---|\n")
	for _, c := range res.Cells {
		fmt.Fprintf(&b, "| %.2f | %.0f | %.2f | %d | %.2f | [%.2f, %.2f] | %d/%d | %.3f | %.3f | %s |\n",
			c.STMN2, c.LengthUM, c.DockRate, c.Stats.N, c.Stats.DistalATPMean,
			c.Stats.DistalATPCI95Low, c.Stats.DistalATPCI95High,
			c.Stats.SurvivalCount, c.Stats.N, c.Stats.JamDensityMean, c.Stats.StationaryFractionMean, c.Verdict)
	}
	b.WriteString("\n## Paired families\n\n")
	b.WriteString("| Family | Contrast | n | Mean diff | 95% CI | Adjusted CI | Adjusted p |\n|---|---|---:|---:|---|---|---:|\n")
	for _, e := range res.Effects {
		if e.Family == "cell" {
			continue
		}
		fmt.Fprintf(&b, "| %s | %s | %d | %.3f | [%.3f, %.3f] | [%.3f, %.3f] | %.4f |\n",
			e.Family, e.Label, e.N, e.MeanDiff, e.CIDiffLow, e.CIDiffHigh, e.CI95LowAdj, e.CI95HighAdj, e.PAdjusted)
	}
	b.WriteString("\n## Decisions\n\n")
	b.WriteString("| ID | Claim | Outcome | Evidence |\n|---|---|---|---|\n")
	for _, d := range res.Decisions {
		fmt.Fprintf(&b, "| %s | %s | %s | %s |\n", d.ID, d.Claim, d.Outcome, d.Reason)
	}
	b.WriteString("\n## Limitations\n\n")
	b.WriteString("- The model is not clinically validated.\n")
	b.WriteString("- This is a pre-registered scope grid; a result inside its MDE is unresolved.\n")
	b.WriteString("- Shared cells across families are intentional; no cross-family pooled claim is allowed.\n")
	b.WriteString("- Length changes restart the simulation, so each length is a separate run set.\n")
	return b.String()
}
