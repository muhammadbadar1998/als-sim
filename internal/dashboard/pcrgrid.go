package dashboard

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strings"

	"github.com/muhammadbadar1998/als-sim/internal/bio"
	"github.com/muhammadbadar1998/als-sim/internal/engine"
	"github.com/muhammadbadar1998/als-sim/internal/sim"
)

const (
	pcrGridLabel = "pcr-grid"
	horizonLabel = "horizon"

	pcrGridMaxSeeds = 10
	horizonMaxSeeds = 10
	gridDurationMax = 600.0
)

var pcrCapacities = []float64{5, 15, 30, 60}

var pcrShuttleRates = []float64{0.2, 0.5, 1, 2}

var pcrGridScenarios = []GridScenario{
	{Key: "baseline", Label: "Healthy"},
	{Key: "stmn2-loss-snph-brake", Label: "ALS-like"},
	{Key: "dual-rescue", Label: "Dual rescue"},
}

var horizonLengths = []float64{1000, 2000, 3000}

// GridScenario is one scenario axis of the PCr grid.
type GridScenario struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

// HorizonBuffer is one energy supply mode in the horizon probe.
type HorizonBuffer struct {
	Key      string  `json:"key"`
	Label    string  `json:"label"`
	Shuttle  float64 `json:"shuttle_rate"`
	Capacity float64 `json:"capacity"`
}

var horizonBuffers = []HorizonBuffer{
	{Key: "atp-only", Label: "ATP only", Shuttle: 0, Capacity: 30},
	{Key: "finite-pcr", Label: "Finite PCr", Shuttle: 1, Capacity: 30},
}

// PCrGridCell is one capacity, shuttle rate, and scenario group.
type PCrGridCell struct {
	Capacity      float64       `json:"capacity"`
	ShuttleRate   float64       `json:"shuttle_rate"`
	Scenario      string        `json:"scenario"`
	ScenarioLabel string        `json:"scenario_label"`
	Stats         sim.CellStats `json:"stats"`
	ATP           EDAQuantiles  `json:"distal_atp_quantiles"`
	Verdict       string        `json:"verdict"`
}

// PCrGridResult is the finite phosphocreatine capacity and shuttle grid.
type PCrGridResult struct {
	Capacities   []float64      `json:"capacities"`
	ShuttleRates []float64      `json:"shuttle_rates"`
	Scenarios    []GridScenario `json:"scenarios"`
	Seeds        int            `json:"seeds"`
	Runs         int            `json:"runs"`
	Threshold    float64        `json:"threshold"`
	Cells        []PCrGridCell  `json:"cells"`
}

// HorizonCell is one axon length and energy supply group.
type HorizonCell struct {
	LengthUM    float64       `json:"axon_length_um"`
	Buffer      string        `json:"buffer"`
	BufferLabel string        `json:"buffer_label"`
	Stats       sim.CellStats `json:"stats"`
	ATP         EDAQuantiles  `json:"distal_atp_quantiles"`
	Verdict     string        `json:"verdict"`
}

// HorizonResult is the parking-desert distance versus axon length probe.
type HorizonResult struct {
	Lengths   []float64       `json:"lengths_um"`
	Buffers   []HorizonBuffer `json:"buffers"`
	Seeds     int             `json:"seeds"`
	Runs      int             `json:"runs"`
	Threshold float64         `json:"threshold"`
	Cells     []HorizonCell   `json:"cells"`
}

func gridSeeds(seeds, max int) int {
	if seeds < 1 {
		return 1
	}
	if seeds > max {
		return max
	}
	return seeds
}

func gridDuration(durationS float64) float64 {
	if durationS <= 0 {
		return 120
	}
	if durationS < 1 {
		return 1
	}
	if durationS > gridDurationMax {
		return gridDurationMax
	}
	return durationS
}

func gridBaseSeed(baseSeed int64) int64 {
	if baseSeed <= 0 {
		return 1
	}
	return baseSeed
}

// PCrGridRequest builds the 4 capacity by 4 shuttle rate by 3 scenario grid.
func PCrGridRequest(seeds int, baseSeed int64, durationS float64) DemoRequest {
	seeds = gridSeeds(seeds, pcrGridMaxSeeds)
	baseSeed = gridBaseSeed(baseSeed)
	durationS = gridDuration(durationS)
	steps := make([]DemoStep, 0, len(pcrCapacities)*len(pcrShuttleRates)*len(pcrGridScenarios)*seeds)
	for _, capacity := range pcrCapacities {
		for _, rate := range pcrShuttleRates {
			for _, scenario := range pcrGridScenarios {
				for k := 0; k < seeds; k++ {
					steps = append(steps, DemoStep{
						Label:     scenario.Label,
						Preset:    scenario.Key,
						Seed:      baseSeed + int64(k),
						DurationS: durationS,
						Pace:      0,
						Config:    fmt.Sprintf("pcr:cap=%g:rate=%g", capacity, rate),
						Overrides: engine.Params{
							bio.KeyPCrCapacity: capacity,
							bio.KeyPCrShuttle:  rate,
						},
					})
				}
			}
		}
	}
	return DemoRequest{Label: pcrGridLabel, Steps: steps}
}

// HorizonRequest builds the parking-desert horizon probe at three axon lengths.
func HorizonRequest(seeds int, baseSeed int64, durationS float64) DemoRequest {
	seeds = gridSeeds(seeds, horizonMaxSeeds)
	baseSeed = gridBaseSeed(baseSeed)
	durationS = gridDuration(durationS)
	steps := make([]DemoStep, 0, len(horizonLengths)*len(horizonBuffers)*seeds)
	for _, length := range horizonLengths {
		for _, buffer := range horizonBuffers {
			for k := 0; k < seeds; k++ {
				steps = append(steps, DemoStep{
					Label:     "Parking desert " + buffer.Label,
					Preset:    "baseline",
					Seed:      baseSeed + int64(k),
					DurationS: durationS,
					Pace:      0,
					Config:    fmt.Sprintf("horizon:len=%g:buffer=%s", length, buffer.Key),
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
	return DemoRequest{Label: horizonLabel, Steps: steps}
}

func gridThreshold(results []DemoResult) float64 {
	if len(results) > 0 && results[0].Threshold > 0 {
		return results[0].Threshold
	}
	return sim.SweepDefaultThreshold
}

func gridVerdict(stats sim.CellStats, threshold, nmjThreshold float64) string {
	if stats.N > 0 && stats.DistalATPMean >= threshold && stats.NMJHealthMean >= nmjThreshold {
		return "Survives"
	}
	return "Collapse"
}

type pcrGridKey struct {
	capacity float64
	rate     float64
	scenario string
}

// SummarizePCrGrid groups the grid by capacity, shuttle rate, and scenario.
func SummarizePCrGrid(steps []DemoStep, results []DemoResult) PCrGridResult {
	out := PCrGridResult{
		Capacities:   append([]float64(nil), pcrCapacities...),
		ShuttleRates: append([]float64(nil), pcrShuttleRates...),
		Scenarios:    append([]GridScenario(nil), pcrGridScenarios...),
		Cells:        []PCrGridCell{},
	}
	if len(results) == 0 {
		return out
	}
	out.Runs = len(results)
	out.Threshold = gridThreshold(results)
	nmj := sim.SweepDefaultNMJThreshold

	groups := make(map[pcrGridKey][]DemoResult)
	n := len(steps)
	if len(results) < n {
		n = len(results)
	}
	for i := 0; i < n; i++ {
		capacity, okCapacity := steps[i].Overrides[bio.KeyPCrCapacity]
		rate, okRate := steps[i].Overrides[bio.KeyPCrShuttle]
		if !okCapacity || !okRate {
			continue
		}
		key := pcrGridKey{capacity: capacity, rate: rate, scenario: steps[i].Preset}
		groups[key] = append(groups[key], results[i])
	}

	minN := 0
	for _, capacity := range pcrCapacities {
		for _, rate := range pcrShuttleRates {
			for _, scenario := range pcrGridScenarios {
				group := groups[pcrGridKey{capacity: capacity, rate: rate, scenario: scenario.Key}]
				if len(group) == 0 {
					continue
				}
				out.Cells = append(out.Cells, pcrGridCell(group, capacity, rate, scenario, out.Threshold, nmj))
				if minN == 0 || len(group) < minN {
					minN = len(group)
				}
			}
		}
	}
	out.Seeds = minN
	return out
}

func pcrGridCell(group []DemoResult, capacity, rate float64, scenario GridScenario, threshold, nmj float64) PCrGridCell {
	samples := make([]sim.Sample, len(group))
	atp := make([]float64, len(group))
	for i, r := range group {
		samples[i] = demoResultSample(r)
		atp[i] = r.DistalATP
	}
	stats := sim.SummarizeSamples(samples, threshold, nmj)
	return PCrGridCell{
		Capacity:      capacity,
		ShuttleRate:   rate,
		Scenario:      scenario.Key,
		ScenarioLabel: scenario.Label,
		Stats:         stats,
		ATP:           Quantiles(atp),
		Verdict:       gridVerdict(stats, threshold, nmj),
	}
}

type horizonKey struct {
	length float64
	buffer string
}

// SummarizeHorizon groups the parking-desert probe by axon length and supply mode.
func SummarizeHorizon(steps []DemoStep, results []DemoResult) HorizonResult {
	out := HorizonResult{
		Lengths: append([]float64(nil), horizonLengths...),
		Buffers: append([]HorizonBuffer(nil), horizonBuffers...),
		Cells:   []HorizonCell{},
	}
	if len(results) == 0 {
		return out
	}
	out.Runs = len(results)
	out.Threshold = gridThreshold(results)
	nmj := sim.SweepDefaultNMJThreshold

	groups := make(map[horizonKey][]DemoResult)
	n := len(steps)
	if len(results) < n {
		n = len(results)
	}
	for i := 0; i < n; i++ {
		length, okLength := steps[i].Overrides[bio.KeyAxonLength]
		if !okLength {
			continue
		}
		buffer := horizonBufferKey(steps[i])
		if buffer == "" {
			continue
		}
		key := horizonKey{length: length, buffer: buffer}
		groups[key] = append(groups[key], results[i])
	}

	minN := 0
	for _, length := range horizonLengths {
		for _, buffer := range horizonBuffers {
			group := groups[horizonKey{length: length, buffer: buffer.Key}]
			if len(group) == 0 {
				continue
			}
			out.Cells = append(out.Cells, horizonCell(group, length, buffer, out.Threshold, nmj))
			if minN == 0 || len(group) < minN {
				minN = len(group)
			}
		}
	}
	out.Seeds = minN
	return out
}

func horizonBufferKey(step DemoStep) string {
	if step.Overrides[bio.KeyPCrShuttle] > 0 {
		return "finite-pcr"
	}
	return "atp-only"
}

func horizonCell(group []DemoResult, length float64, buffer HorizonBuffer, threshold, nmj float64) HorizonCell {
	samples := make([]sim.Sample, len(group))
	atp := make([]float64, len(group))
	for i, r := range group {
		samples[i] = demoResultSample(r)
		atp[i] = r.DistalATP
	}
	stats := sim.SummarizeSamples(samples, threshold, nmj)
	return HorizonCell{
		LengthUM:    length,
		Buffer:      buffer.Key,
		BufferLabel: buffer.Label,
		Stats:       stats,
		ATP:         Quantiles(atp),
		Verdict:     gridVerdict(stats, threshold, nmj),
	}
}

// PCrGridCSV returns one row per capacity, shuttle rate, and scenario group.
func PCrGridCSV(res PCrGridResult) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write([]string{
		"capacity", "shuttle_rate", "scenario", "n", "distal_atp_mean", "distal_atp_ci95_low",
		"distal_atp_ci95_high", "survival_count", "survival_fraction", "survival_ci95_low",
		"survival_ci95_high", "atp_p10", "atp_p50", "atp_p90", "verdict",
	}); err != nil {
		return nil, err
	}
	for _, c := range res.Cells {
		row := []string{
			csvFloat(c.Capacity),
			csvFloat(c.ShuttleRate),
			c.Scenario,
			fmt.Sprint(c.Stats.N),
			csvFloat(c.Stats.DistalATPMean),
			csvFloat(c.Stats.DistalATPCI95Low),
			csvFloat(c.Stats.DistalATPCI95High),
			fmt.Sprint(c.Stats.SurvivalCount),
			csvFloat(c.Stats.SurvivalFraction),
			csvFloat(c.Stats.SurvivalCI95Low),
			csvFloat(c.Stats.SurvivalCI95High),
			csvFloat(c.ATP.P10),
			csvFloat(c.ATP.P50),
			csvFloat(c.ATP.P90),
			c.Verdict,
		}
		if err := w.Write(row); err != nil {
			return nil, err
		}
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}

// HorizonCSV returns one row per axon length and supply mode.
func HorizonCSV(res HorizonResult) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write([]string{
		"axon_length_um", "buffer", "n", "distal_atp_mean", "distal_atp_ci95_low",
		"distal_atp_ci95_high", "survival_count", "survival_fraction", "survival_ci95_low",
		"survival_ci95_high", "atp_p10", "atp_p50", "atp_p90", "verdict",
	}); err != nil {
		return nil, err
	}
	for _, c := range res.Cells {
		row := []string{
			csvFloat(c.LengthUM),
			c.Buffer,
			fmt.Sprint(c.Stats.N),
			csvFloat(c.Stats.DistalATPMean),
			csvFloat(c.Stats.DistalATPCI95Low),
			csvFloat(c.Stats.DistalATPCI95High),
			fmt.Sprint(c.Stats.SurvivalCount),
			csvFloat(c.Stats.SurvivalFraction),
			csvFloat(c.Stats.SurvivalCI95Low),
			csvFloat(c.Stats.SurvivalCI95High),
			csvFloat(c.ATP.P10),
			csvFloat(c.ATP.P50),
			csvFloat(c.ATP.P90),
			c.Verdict,
		}
		if err := w.Write(row); err != nil {
			return nil, err
		}
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}

func floatList(values []float64) string {
	parts := make([]string, len(values))
	for i, v := range values {
		parts[i] = fmt.Sprintf("%g", v)
	}
	return strings.Join(parts, ", ")
}

func scenarioList(values []GridScenario) string {
	parts := make([]string, len(values))
	for i, v := range values {
		parts[i] = v.Label
	}
	return strings.Join(parts, ", ")
}

// PCrGridReport returns the Markdown grid export built only from observed results.
func PCrGridReport(res PCrGridResult) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# ALS Axon Lab PCr grid report\n\n")
	fmt.Fprintf(&b, "Model observations, not validated biology. %d runs, %d seeds per cell. Distal ATP survival threshold %.2f ATP.\n\n", res.Runs, res.Seeds, res.Threshold)
	b.WriteString("## Grid axes\n\n")
	b.WriteString("| Axis | Values |\n|---|---|\n")
	fmt.Fprintf(&b, "| Capacities (ATP per bin) | %s |\n", floatList(res.Capacities))
	fmt.Fprintf(&b, "| Shuttle rates (1/s) | %s |\n", floatList(res.ShuttleRates))
	fmt.Fprintf(&b, "| Scenarios | %s |\n", scenarioList(res.Scenarios))
	b.WriteString("\n## Capacity and shuttle cells\n\n")
	b.WriteString("| Capacity | Shuttle rate | Scenario | n | Mean ATP | 95% CI | Survival | ATP p10 | ATP p50 | ATP p90 | Verdict |\n")
	b.WriteString("|---:|---:|---|---:|---:|---|---:|---:|---:|---:|---|\n")
	for _, c := range res.Cells {
		fmt.Fprintf(&b, "| %.0f | %.1f | %s | %d | %.2f | [%.2f, %.2f] | %d/%d (%.0f%%) | %.2f | %.2f | %.2f | %s |\n",
			c.Capacity, c.ShuttleRate, c.ScenarioLabel, c.Stats.N, c.Stats.DistalATPMean,
			c.Stats.DistalATPCI95Low, c.Stats.DistalATPCI95High,
			c.Stats.SurvivalCount, c.Stats.N, c.Stats.SurvivalFraction*100,
			c.ATP.P10, c.ATP.P50, c.ATP.P90, c.Verdict)
	}
	b.WriteString("\n## Limitations\n\n")
	b.WriteString("- The model is not clinically validated.\n")
	b.WriteString("- Capacity and shuttle rate are not identifiable from this probe alone. Read the grid, not a point estimate.\n")
	b.WriteString("- Each cell is an independent set of simulations with common seeds across cells.\n")
	b.WriteString("- The finite pool is a model proxy, not a measured phosphocreatine concentration.\n")
	return b.String()
}

// HorizonReport returns the Markdown horizon export built only from observed results.
func HorizonReport(res HorizonResult) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# ALS Axon Lab horizon report\n\n")
	fmt.Fprintf(&b, "Model observations, not validated biology. %d runs, %d seeds per cell. Distal ATP survival threshold %.2f ATP.\n\n", res.Runs, res.Seeds, res.Threshold)
	b.WriteString("Parking desert: demand-site stopping probability 0.30 inside the last 100 um. ATP only has no shuttle; finite PCr uses capacity 30 per bin, shuttle 1 1/s, and decay 0.01 1/s.\n\n")
	b.WriteString("| Axon length (um) | Supply | n | Mean ATP | 95% CI | Survival | Verdict |\n")
	b.WriteString("|---:|---|---:|---:|---|---:|---|\n")
	for _, c := range res.Cells {
		fmt.Fprintf(&b, "| %.0f | %s | %d | %.2f | [%.2f, %.2f] | %d/%d (%.0f%%) | %s |\n",
			c.LengthUM, c.BufferLabel, c.Stats.N, c.Stats.DistalATPMean,
			c.Stats.DistalATPCI95Low, c.Stats.DistalATPCI95High,
			c.Stats.SurvivalCount, c.Stats.N, c.Stats.SurvivalFraction*100, c.Verdict)
	}
	b.WriteString("\n## Limitations\n\n")
	b.WriteString("- The model is not clinically validated.\n")
	b.WriteString("- Geometry changes restart the simulation, so each length is a separate run set.\n")
	b.WriteString("- The finite pool and the demand-site halting probability are model proxies, not measured values.\n")
	return b.String()
}
