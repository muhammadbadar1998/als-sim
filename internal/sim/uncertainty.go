package sim

import "math"

// Sample is one simulation run used for uncertainty summaries.
type Sample struct {
	DistalATP        float64
	TrackIntegrity   float64
	JamDensity       float64
	NMJHealth        float64
	DyingBack        float64
	MotorATP         float64
	AttachedFraction float64
	MeanStress       float64
	MeanSize         float64
	DemandStopped    float64
	Fused            float64
	Fissioned        float64
}

// CellStats is the uncertainty summary for one grid cell or scenario.
type CellStats struct {
	N                    int     `json:"n"`
	DistalATPMean        float64 `json:"distal_atp_mean"`
	DistalATPSD          float64 `json:"distal_atp_sd"`
	DistalATPSE          float64 `json:"distal_atp_se"`
	DistalATPCI95Low     float64 `json:"distal_atp_ci95_low"`
	DistalATPCI95High    float64 `json:"distal_atp_ci95_high"`
	TrackIntegrityMean   float64 `json:"track_integrity_mean"`
	TrackIntegritySD     float64 `json:"track_integrity_sd"`
	JamDensityMean       float64 `json:"jam_density_mean"`
	JamDensitySD         float64 `json:"jam_density_sd"`
	NMJHealthMean        float64 `json:"nmj_health_mean"`
	NMJHealthSD          float64 `json:"nmj_health_sd"`
	DyingBackMean        float64 `json:"dying_back_mean"`
	DyingBackSD          float64 `json:"dying_back_sd"`
	MotorATPMean         float64 `json:"motor_atp_mean"`
	MotorATPSD           float64 `json:"motor_atp_sd"`
	AttachedFractionMean float64 `json:"attached_fraction_mean"`
	AttachedFractionSD   float64 `json:"attached_fraction_sd"`
	MeanStressMean       float64 `json:"mean_stress_mean"`
	MeanStressSD         float64 `json:"mean_stress_sd"`
	MeanSizeMean         float64 `json:"mean_size_mean"`
	DemandStoppedMean    float64 `json:"demand_stopped_mean"`
	MeanSizeSD           float64 `json:"mean_size_sd"`
	FusedMean            float64 `json:"fused_mean"`
	FissionedMean        float64 `json:"fissioned_mean"`
	SurvivalCount        int     `json:"survival_count"`
	SurvivalFraction     float64 `json:"survival_fraction"`
	SurvivalCI95Low      float64 `json:"survival_ci95_low"`
	SurvivalCI95High     float64 `json:"survival_ci95_high"`
}

// PairedStats is the paired difference between two aligned sample sets.
type PairedStats struct {
	N                int     `json:"n"`
	MeanDiff         float64 `json:"mean_diff"`
	SD               float64 `json:"sd"`
	CIDiffLow        float64 `json:"ci95_low"`
	CIDiffHigh       float64 `json:"ci95_high"`
	PositiveFraction float64 `json:"positive_fraction"`
}

// BoundaryPoint is the interpolated STMN2 survival boundary for one SNPH level.
type BoundaryPoint struct {
	SNPH      float64 `json:"snph"`
	STMN2     float64 `json:"stmn2"`
	Found     bool    `json:"found"`
	Method    string  `json:"method"`
	CI95Low   float64 `json:"ci95_low,omitempty"`
	CI95High  float64 `json:"ci95_high,omitempty"`
	Bootstrap int     `json:"bootstrap,omitempty"`
}

// SummarizeSamples returns means, sample SDs, a t-based 95% CI for distal ATP,
// and a Wilson 95% interval for the survival fraction.
func SummarizeSamples(samples []Sample, threshold, nmjThreshold float64) CellStats {
	out := CellStats{N: len(samples)}
	if len(samples) == 0 {
		return out
	}
	n := float64(len(samples))
	for _, s := range samples {
		out.DistalATPMean += s.DistalATP
		out.TrackIntegrityMean += s.TrackIntegrity
		out.JamDensityMean += s.JamDensity
		out.NMJHealthMean += s.NMJHealth
		out.DyingBackMean += s.DyingBack
		out.MotorATPMean += s.MotorATP
		out.AttachedFractionMean += s.AttachedFraction
		out.MeanStressMean += s.MeanStress
		out.MeanSizeMean += s.MeanSize
		out.DemandStoppedMean += s.DemandStopped
		out.FusedMean += s.Fused
		out.FissionedMean += s.Fissioned
		if s.DistalATP >= threshold && s.NMJHealth >= nmjThreshold {
			out.SurvivalCount++
		}
	}
	out.DistalATPMean /= n
	out.TrackIntegrityMean /= n
	out.JamDensityMean /= n
	out.NMJHealthMean /= n
	out.DyingBackMean /= n
	out.MotorATPMean /= n
	out.AttachedFractionMean /= n
	out.MeanStressMean /= n
	out.MeanSizeMean /= n
	out.DemandStoppedMean /= n
	out.FusedMean /= n
	out.FissionedMean /= n

	if len(samples) > 1 {
		for _, s := range samples {
			d := s.DistalATP - out.DistalATPMean
			out.DistalATPSD += d * d
			d = s.TrackIntegrity - out.TrackIntegrityMean
			out.TrackIntegritySD += d * d
			d = s.JamDensity - out.JamDensityMean
			out.JamDensitySD += d * d
			d = s.NMJHealth - out.NMJHealthMean
			out.NMJHealthSD += d * d
			d = s.DyingBack - out.DyingBackMean
			out.DyingBackSD += d * d
			d = s.MotorATP - out.MotorATPMean
			out.MotorATPSD += d * d
			d = s.AttachedFraction - out.AttachedFractionMean
			out.AttachedFractionSD += d * d
			d = s.MeanStress - out.MeanStressMean
			out.MeanStressSD += d * d
			d = s.MeanSize - out.MeanSizeMean
			out.MeanSizeSD += d * d
		}
		df := float64(len(samples) - 1)
		out.DistalATPSD = math.Sqrt(out.DistalATPSD / df)
		out.TrackIntegritySD = math.Sqrt(out.TrackIntegritySD / df)
		out.JamDensitySD = math.Sqrt(out.JamDensitySD / df)
		out.NMJHealthSD = math.Sqrt(out.NMJHealthSD / df)
		out.DyingBackSD = math.Sqrt(out.DyingBackSD / df)
		out.MotorATPSD = math.Sqrt(out.MotorATPSD / df)
		out.AttachedFractionSD = math.Sqrt(out.AttachedFractionSD / df)
		out.MeanStressSD = math.Sqrt(out.MeanStressSD / df)
		out.MeanSizeSD = math.Sqrt(out.MeanSizeSD / df)
		out.DistalATPSE = out.DistalATPSD / math.Sqrt(n)
		t := tCritical95(len(samples) - 1)
		out.DistalATPCI95Low = out.DistalATPMean - t*out.DistalATPSE
		out.DistalATPCI95High = out.DistalATPMean + t*out.DistalATPSE
	} else {
		out.DistalATPCI95Low = out.DistalATPMean
		out.DistalATPCI95High = out.DistalATPMean
	}

	out.SurvivalFraction = float64(out.SurvivalCount) / n
	out.SurvivalCI95Low, out.SurvivalCI95High = wilson95(out.SurvivalCount, len(samples))
	return out
}

// PairedDiff compares two aligned sample sets by distal ATP. Callers must pair
// by seed or replicate, not by array position alone.
func PairedDiff(a, b []Sample) PairedStats {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	out := PairedStats{N: n}
	if n == 0 {
		return out
	}
	diffs := make([]float64, n)
	for i := 0; i < n; i++ {
		diffs[i] = a[i].DistalATP - b[i].DistalATP
		out.MeanDiff += diffs[i]
		if diffs[i] > 0 {
			out.PositiveFraction++
		}
	}
	out.MeanDiff /= float64(n)
	out.PositiveFraction /= float64(n)
	if n > 1 {
		for _, d := range diffs {
			out.SD += (d - out.MeanDiff) * (d - out.MeanDiff)
		}
		out.SD = math.Sqrt(out.SD / float64(n-1))
		se := out.SD / math.Sqrt(float64(n))
		t := tCritical95(n - 1)
		out.CIDiffLow = out.MeanDiff - t*se
		out.CIDiffHigh = out.MeanDiff + t*se
	} else {
		out.CIDiffLow = out.MeanDiff
		out.CIDiffHigh = out.MeanDiff
	}
	return out
}

// PhaseBoundary interpolates the STMN2 value where each SNPH row crosses 0.50
// survival. Cells are ordered STMN2-major, then SNPH.
func PhaseBoundary(cells []SweepCell, snphSteps, stmn2Steps int) []BoundaryPoint {
	if snphSteps < 1 || stmn2Steps < 2 || len(cells) < snphSteps*stmn2Steps {
		return nil
	}
	out := make([]BoundaryPoint, 0, snphSteps)
	for y := 0; y < snphSteps; y++ {
		point := BoundaryPoint{SNPH: cells[y].SNPH, Method: "not crossed in grid"}
		for x := 0; x < stmn2Steps-1; x++ {
			a := cells[x*snphSteps+y]
			b := cells[(x+1)*snphSteps+y]
			af := a.Stats.SurvivalFraction
			bf := b.Stats.SurvivalFraction
			if math.Abs(af-0.5) < 1e-12 {
				point.STMN2 = a.STMN2
				point.Found = true
				point.Method = "grid point"
				break
			}
			if (af < 0.5 && bf >= 0.5) || (af >= 0.5 && bf < 0.5) {
				t := 0.5
				if d := bf - af; math.Abs(d) > 1e-12 {
					t = (0.5 - af) / d
				}
				point.STMN2 = a.STMN2 + t*(b.STMN2-a.STMN2)
				point.Found = true
				point.Method = "interpolated, grid-limited"
				break
			}
		}
		out = append(out, point)
	}
	return out
}

type bootstrapRNG struct{ state uint64 }

func (r *bootstrapRNG) next() uint64 {
	r.state ^= r.state << 13
	r.state ^= r.state >> 7
	r.state ^= r.state << 17
	return r.state
}

func (r *bootstrapRNG) float() float64 {
	return float64(r.next()>>11) / float64(uint64(1)<<53)
}

func (r *bootstrapRNG) binomial(n int, p float64) int {
	if n <= 0 || p <= 0 {
		return 0
	}
	if p >= 1 {
		return n
	}
	k := 0
	for i := 0; i < n; i++ {
		if r.float() < p {
			k++
		}
	}
	return k
}

func bootstrapPercentile(sorted []float64, q float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	if len(sorted) == 1 {
		return sorted[0]
	}
	pos := q * float64(len(sorted)-1)
	lo := int(math.Floor(pos))
	hi := int(math.Ceil(pos))
	if lo == hi {
		return sorted[lo]
	}
	return sorted[lo] + (pos-float64(lo))*(sorted[hi]-sorted[lo])
}

// PhaseBoundaryBootstrap recomputes the boundary after binomial resampling of each
// cell's survival outcomes. It is deterministic and returns percentile intervals.
func PhaseBoundaryBootstrap(cells []SweepCell, snphSteps, stmn2Steps, resamples int) []BoundaryPoint {
	out := PhaseBoundary(cells, snphSteps, stmn2Steps)
	if len(out) == 0 || resamples < 1 {
		return out
	}
	hasCounts := false
	for _, cell := range cells {
		if cell.Stats.N > 0 {
			hasCounts = true
			break
		}
	}
	if !hasCounts {
		return out
	}
	rng := &bootstrapRNG{state: 0x9e3779b97f4a7c15}
	boot := make(map[int][]float64, snphSteps)
	for i := 0; i < resamples; i++ {
		resampled := make([]SweepCell, len(cells))
		for j, cell := range cells {
			resampled[j] = cell
			n := cell.Stats.N
			if n <= 0 {
				continue
			}
			p := cell.Stats.SurvivalFraction
			if p < 0 {
				p = 0
			}
			if p > 1 {
				p = 1
			}
			resampled[j].Stats.SurvivalFraction = float64(rng.binomial(n, p)) / float64(n)
		}
		points := PhaseBoundary(resampled, snphSteps, stmn2Steps)
		for y, point := range points {
			if point.Found {
				boot[y] = append(boot[y], point.STMN2)
			}
		}
	}
	for y := range out {
		if !out[y].Found {
			continue
		}
		values := boot[y]
		sortFloat64s(values)
		out[y].Bootstrap = resamples
		if len(values) == 0 {
			continue
		}
		out[y].CI95Low = bootstrapPercentile(values, 0.025)
		out[y].CI95High = bootstrapPercentile(values, 0.975)
	}
	return out
}

func sortFloat64s(values []float64) {
	for i := 1; i < len(values); i++ {
		for j := i; j > 0 && values[j] < values[j-1]; j-- {
			values[j], values[j-1] = values[j-1], values[j]
		}
	}
}

// tCritical95 returns the two-sided 95% t critical value for df.
func tCritical95(df int) float64 {
	table := [...]float64{
		0, 12.7062, 4.3027, 3.1824, 2.7764, 2.5706, 2.4469, 2.3646, 2.3060,
		2.2622, 2.2281, 2.2010, 2.1788, 2.1604, 2.1448, 2.1314, 2.1199,
		2.1098, 2.1009, 2.0930, 2.0860, 2.0796, 2.0739, 2.0687, 2.0639,
		2.0595, 2.0555, 2.0518, 2.0484, 2.0452, 2.0423,
	}
	if df < 1 || df >= len(table) {
		return 1.96
	}
	return table[df]
}

func wilson95(k, n int) (float64, float64) {
	if n <= 0 {
		return 0, 0
	}
	z := 1.96
	z2 := z * z
	fn := float64(n)
	p := float64(k) / fn
	denom := 1 + z2/fn
	center := (p + z2/(2*fn)) / denom
	margin := z * math.Sqrt(p*(1-p)/fn+z2/(4*fn*fn)) / denom
	low := center - margin
	high := center + margin
	if low < 0 {
		low = 0
	}
	if high > 1 {
		high = 1
	}
	return low, high
}
