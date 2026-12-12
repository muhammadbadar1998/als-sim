package sim

import (
	"math"
	"sort"
)

// Sample is one simulation run used for uncertainty summaries.
type Sample struct {
	DistalATP          float64
	TrackIntegrity     float64
	BreakFraction      float64
	ActivityState      float64
	DockedCount        float64
	JamDensity         float64
	TrueJamFraction    float64
	StationaryFraction float64
	NMJHealth          float64
	DyingBack          float64
	MotorATP           float64
	AttachedFraction   float64
	MeanStress         float64
	MeanSize           float64
	DemandStopped      float64
	Fused              float64
	Fissioned          float64
}

// CellStats is the uncertainty summary for one grid cell or scenario.
type CellStats struct {
	N                      int     `json:"n"`
	DistalATPMean          float64 `json:"distal_atp_mean"`
	DistalATPSD            float64 `json:"distal_atp_sd"`
	DistalATPSE            float64 `json:"distal_atp_se"`
	DistalATPCI95Low       float64 `json:"distal_atp_ci95_low"`
	DistalATPCI95High      float64 `json:"distal_atp_ci95_high"`
	TrackIntegrityMean     float64 `json:"track_integrity_mean"`
	TrackIntegritySD       float64 `json:"track_integrity_sd"`
	BreakFractionMean      float64 `json:"break_fraction_mean"`
	ActivityStateMean      float64 `json:"activity_state_mean"`
	DockedCountMean        float64 `json:"docked_count_mean"`
	JamDensityMean         float64 `json:"jam_density_mean"`
	TrueJamFractionMean    float64 `json:"true_jam_fraction_mean"`
	StationaryFractionMean float64 `json:"stationary_fraction_mean"`
	JamDensitySD           float64 `json:"jam_density_sd"`
	NMJHealthMean          float64 `json:"nmj_health_mean"`
	NMJHealthSD            float64 `json:"nmj_health_sd"`
	DyingBackMean          float64 `json:"dying_back_mean"`
	DyingBackSD            float64 `json:"dying_back_sd"`
	MotorATPMean           float64 `json:"motor_atp_mean"`
	MotorATPSD             float64 `json:"motor_atp_sd"`
	AttachedFractionMean   float64 `json:"attached_fraction_mean"`
	AttachedFractionSD     float64 `json:"attached_fraction_sd"`
	MeanStressMean         float64 `json:"mean_stress_mean"`
	MeanStressSD           float64 `json:"mean_stress_sd"`
	MeanSizeMean           float64 `json:"mean_size_mean"`
	DemandStoppedMean      float64 `json:"demand_stopped_mean"`
	MeanSizeSD             float64 `json:"mean_size_sd"`
	FusedMean              float64 `json:"fused_mean"`
	FissionedMean          float64 `json:"fissioned_mean"`
	SurvivalCount          int     `json:"survival_count"`
	SurvivalFraction       float64 `json:"survival_fraction"`
	SurvivalCI95Low        float64 `json:"survival_ci95_low"`
	SurvivalCI95High       float64 `json:"survival_ci95_high"`
}

// PairedStats is the paired difference between two aligned sample sets.
type PairedStats struct {
	N                int     `json:"n"`
	MeanDiff         float64 `json:"mean_diff"`
	SD               float64 `json:"sd"`
	CohensD          float64 `json:"cohens_d"`
	CIDiffLow        float64 `json:"ci95_low"`
	CIDiffHigh       float64 `json:"ci95_high"`
	BCaCILow         float64 `json:"bca_ci95_low,omitempty"`
	BCaCIHigh        float64 `json:"bca_ci95_high,omitempty"`
	PositiveFraction float64 `json:"positive_fraction"`
	PValue           float64 `json:"p_value"`
	PAdjusted        float64 `json:"p_adjusted"`
	WilcoxonP        float64 `json:"wilcoxon_p,omitempty"`
	PermutationP     float64 `json:"permutation_p,omitempty"`
	Skewness         float64 `json:"skewness,omitempty"`
	ZeroFraction     float64 `json:"zero_fraction,omitempty"`
	Skewed           bool    `json:"skewed,omitempty"`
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
		out.BreakFractionMean += s.BreakFraction
		out.ActivityStateMean += s.ActivityState
		out.DockedCountMean += s.DockedCount
		out.JamDensityMean += s.JamDensity
		out.TrueJamFractionMean += s.TrueJamFraction
		out.StationaryFractionMean += s.StationaryFraction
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
	out.BreakFractionMean /= n
	out.ActivityStateMean /= n
	out.DockedCountMean /= n
	out.JamDensityMean /= n
	out.TrueJamFractionMean /= n
	out.StationaryFractionMean /= n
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
	if n > 1 && out.SD > 0 {
		t := out.MeanDiff / (out.SD / math.Sqrt(float64(n)))
		out.PValue = studentTTwoSidedP(t, n-1)
		out.CohensD = out.MeanDiff / out.SD
	}
	out.WilcoxonP = WilcoxonSignedRankP(diffs)
	out.PermutationP = PairedPermutationP(diffs, 0x51a75, 1000)
	out.BCaCILow, out.BCaCIHigh = BCaBootstrapCI(diffs, 0x51a75, 1000)
	out.Skewness, out.ZeroFraction, out.Skewed = SkewnessDiagnostic(diffs)
	return out
}

// WilcoxonSignedRankP returns the two-sided Wilcoxon signed-rank p-value for
// paired differences. Uses exact sign-flip enumeration for m <= 14 non-zero
// pairs and a tie-corrected normal approximation with continuity correction for m > 14.
func WilcoxonSignedRankP(diffs []float64) float64 {
	absVals := make([]float64, 0, len(diffs))
	signs := make([]int, 0, len(diffs))
	for _, d := range diffs {
		if d > 0 {
			absVals = append(absVals, d)
			signs = append(signs, 1)
		} else if d < 0 {
			absVals = append(absVals, -d)
			signs = append(signs, -1)
		}
	}
	m := len(absVals)
	if m == 0 {
		return 1
	}
	idx := make([]int, m)
	for i := range idx {
		idx[i] = i
	}
	sort.Slice(idx, func(a, b int) bool { return absVals[idx[a]] < absVals[idx[b]] })

	ranks := make([]float64, m)
	tieSum := 0.0
	for i := 0; i < m; {
		j := i + 1
		for j < m && absVals[idx[j]] == absVals[idx[i]] {
			j++
		}
		avgRank := 0.5 * float64(i+1+j)
		for k := i; k < j; k++ {
			ranks[idx[k]] = avgRank
		}
		t := float64(j - i)
		if t > 1 {
			tieSum += t*t*t - t
		}
		i = j
	}

	wPos, wNeg := 0.0, 0.0
	for i := 0; i < m; i++ {
		if signs[i] > 0 {
			wPos += ranks[i]
		} else {
			wNeg += ranks[i]
		}
	}
	wMin := math.Min(wPos, wNeg)

	if m <= 14 {
		// Exact enumeration over 2^m sign configurations using doubled integer ranks.
		w2 := make([]int, m)
		total2 := 0
		for i := 0; i < m; i++ {
			v := int(math.Round(2 * ranks[i]))
			w2[i] = v
			total2 += v
		}
		target2 := int(math.Round(2 * wMin))
		if 2*target2 >= total2 {
			return 1
		}
		// DP count of subsets summing to <= target2.
		dp := make([]int, target2+1)
		dp[0] = 1
		for _, w := range w2 {
			for s := target2; s >= w; s-- {
				dp[s] += dp[s-w]
			}
		}
		tail := 0
		for _, c := range dp {
			tail += c
		}
		p := float64(2*tail) / float64(uint64(1)<<m)
		if p > 1 {
			p = 1
		}
		return p
	}

	fm := float64(m)
	mu := fm * (fm + 1) / 4
	variance := fm*(fm+1)*(2*fm+1)/24 - tieSum/48
	if variance <= 0 {
		return 1
	}
	z := math.Abs(wMin-mu) - 0.5
	if z < 0 {
		z = 0
	}
	z /= math.Sqrt(variance)
	p := math.Erfc(z / math.Sqrt2)
	if p > 1 {
		p = 1
	}
	return p
}

// PairedPermutationP returns a seeded two-sided sign-flip permutation p-value
// on the mean of paired differences.
func PairedPermutationP(diffs []float64, seed uint64, resamples int) float64 {
	n := len(diffs)
	if n == 0 {
		return 1
	}
	if resamples < 100 {
		resamples = 100
	}
	obs := 0.0
	for _, d := range diffs {
		obs += d
	}
	obs = math.Abs(obs / float64(n))
	if obs == 0 {
		return 1
	}
	rng := &bootstrapRNG{state: seed}
	hits := 0
	for r := 0; r < resamples; r++ {
		sum := 0.0
		for i := 0; i < n; i++ {
			if rng.next()&1 == 0 {
				sum += diffs[i]
			} else {
				sum -= diffs[i]
			}
		}
		if math.Abs(sum/float64(n)) >= obs-1e-12 {
			hits++
		}
	}
	return float64(hits+1) / float64(resamples+1)
}

// BCaBootstrapCI returns the deterministic 95% bias-corrected and accelerated
// (BCa) bootstrap confidence interval for the mean of diffs.
func BCaBootstrapCI(diffs []float64, seed uint64, resamples int) (low, high float64) {
	n := len(diffs)
	if n == 0 {
		return 0, 0
	}
	sum := 0.0
	for _, d := range diffs {
		sum += d
	}
	obsMean := sum / float64(n)
	if n == 1 {
		return obsMean, obsMean
	}
	if resamples < 100 {
		resamples = 100
	}
	rng := &bootstrapRNG{state: seed}
	means := make([]float64, resamples)
	for r := 0; r < resamples; r++ {
		s := 0.0
		for i := 0; i < n; i++ {
			s += diffs[int(rng.next()%uint64(n))]
		}
		means[r] = s / float64(n)
	}
	sort.Float64s(means)
	if means[0] == means[len(means)-1] {
		return obsMean, obsMean
	}

	less := 0.0
	for _, v := range means {
		if v < obsMean {
			less++
		} else if v == obsMean {
			less += 0.5
		}
	}
	prop := less / float64(resamples)
	minProp := 0.5 / float64(resamples)
	if prop < minProp {
		prop = minProp
	}
	if prop > 1-minProp {
		prop = 1 - minProp
	}
	z0 := normInv(prop)

	// Jackknife acceleration parameter a.
	jack := make([]float64, n)
	jackMean := 0.0
	for i := 0; i < n; i++ {
		jack[i] = (sum - diffs[i]) / float64(n-1)
		jackMean += jack[i]
	}
	jackMean /= float64(n)
	num, denSq := 0.0, 0.0
	for _, jv := range jack {
		d := jackMean - jv
		d2 := d * d
		denSq += d2
		num += d2 * d
	}
	a := 0.0
	if denSq > 0 {
		a = num / (6 * math.Pow(denSq, 1.5))
		if a > 0.25 {
			a = 0.25
		} else if a < -0.25 {
			a = -0.25
		}
	}

	adj := func(zAlpha float64) float64 {
		u := z0 + zAlpha
		denom := 1 - a*u
		if denom <= 0.1 {
			denom = 0.1
		}
		q := 0.5 * math.Erfc(-(z0+u/denom)/math.Sqrt2)
		if q < 0.001 {
			return 0.001
		}
		if q > 0.999 {
			return 0.999
		}
		return q
	}

	qLo := adj(-1.959963984540054)
	qHi := adj(1.959963984540054)
	if qLo > qHi {
		qLo, qHi = qHi, qLo
	}
	return bootstrapPercentile(means, qLo), bootstrapPercentile(means, qHi)
}

// SkewnessDiagnostic computes sample skewness, zero-value fraction, and flags
// skewed or zero-inflated distributions (|skew| > 1.0 or zeroFrac >= 0.25).
func SkewnessDiagnostic(vals []float64) (skew, zeroFrac float64, skewed bool) {
	n := len(vals)
	if n == 0 {
		return 0, 0, false
	}
	zeros := 0
	mean := 0.0
	for _, v := range vals {
		if math.Abs(v) <= 1e-9 {
			zeros++
		}
		mean += v
	}
	mean /= float64(n)
	zeroFrac = float64(zeros) / float64(n)
	m2, m3 := 0.0, 0.0
	for _, v := range vals {
		d := v - mean
		d2 := d * d
		m2 += d2
		m3 += d2 * d
	}
	m2 /= float64(n)
	m3 /= float64(n)
	if m2 > 0 && n >= 3 {
		skew = m3 / math.Pow(m2, 1.5)
	}
	skewed = math.Abs(skew) > 1.0 || zeroFrac >= 0.25
	return skew, zeroFrac, skewed
}

// StationarityCheck compares the first and second halves of a trajectory and
// reports whether the mean drift is small relative to its scale and variation.
func StationarityCheck(series []float64) (drift float64, stationary bool) {
	n := len(series)
	if n < 6 {
		return 0, true
	}
	mid := n / 2
	meanA, meanB, meanAll := 0.0, 0.0, 0.0
	for i, v := range series {
		meanAll += v
		if i < mid {
			meanA += v
		} else {
			meanB += v
		}
	}
	meanA /= float64(mid)
	meanB /= float64(n - mid)
	meanAll /= float64(n)
	drift = math.Abs(meanB - meanA)
	varAll := 0.0
	for _, v := range series {
		d := v - meanAll
		varAll += d * d
	}
	sd := math.Sqrt(varAll / float64(n-1))
	if sd == 0 {
		return 0, true
	}
	relDrift := drift / math.Max(1.0, math.Abs(meanAll))
	return drift, drift <= sd && relDrift <= 0.20
}

// normInv approximates the inverse standard normal CDF (Acklam's rational method).
func normInv(p float64) float64 {
	const (
		a1 = -3.969683028665376e+01
		a2 = 2.209460984245205e+02
		a3 = -2.759285104469687e+02
		a4 = 1.383577518672690e+02
		a5 = -3.066479806614716e+01
		a6 = 2.506628277459239e+00

		b1 = -5.447609879822406e+01
		b2 = 1.615858368580409e+02
		b3 = -1.556989798598866e+02
		b4 = 6.680131188771972e+01
		b5 = -1.328068155288572e+01

		c1 = -7.784894002430293e-03
		c2 = -3.223964580411365e-01
		c3 = -2.400758277161838e+00
		c4 = -2.549732539343734e+00
		c5 = 4.374664141464968e+00
		c6 = 2.938163982698783e+00

		d1 = 7.784695709041462e-03
		d2 = 3.224671290700398e-01
		d3 = 2.445134137142996e+00
		d4 = 3.754408661907416e+00
	)
	const pLow = 0.02425
	const pHigh = 1 - pLow
	if p < pLow {
		q := math.Sqrt(-2 * math.Log(p))
		return (((((c1*q+c2)*q+c3)*q+c4)*q+c5)*q + c6) / ((((d1*q+d2)*q+d3)*q+d4)*q + 1)
	}
	if p <= pHigh {
		q := p - 0.5
		r := q * q
		return (((((a1*r+a2)*r+a3)*r+a4)*r+a5)*r + a6) * q / (((((b1*r+b2)*r+b3)*r+b4)*r+b5)*r + 1)
	}
	q := math.Sqrt(-2 * math.Log(1-p))
	return -(((((c1*q+c2)*q+c3)*q+c4)*q+c5)*q + c6) / ((((d1*q+d2)*q+d3)*q+d4)*q + 1)
}

// SeededBootstrapCI returns the 95% percentile interval for the mean of the
// paired differences, resampling with replacement. The RNG is seeded so the
// interval is deterministic for the same input and seed.
func SeededBootstrapCI(diffs []float64, seed uint64, resamples int) (low, high float64) {
	n := len(diffs)
	if n == 0 {
		return 0, 0
	}
	if resamples < 100 {
		resamples = 100
	}
	rng := &bootstrapRNG{state: seed}
	means := make([]float64, resamples)
	for r := 0; r < resamples; r++ {
		sum := 0.0
		for i := 0; i < n; i++ {
			sum += diffs[int(rng.next()%uint64(n))]
		}
		means[r] = sum / float64(n)
	}
	sort.Float64s(means)
	return bootstrapPercentile(means, 0.025), bootstrapPercentile(means, 0.975)
}

// HolmAdjust returns Holm-adjusted p-values in the input order.
func HolmAdjust(p []float64) []float64 {
	m := len(p)
	out := make([]float64, m)
	if m == 0 {
		return out
	}
	idx := make([]int, m)
	for i := range idx {
		idx[i] = i
	}
	for i := 1; i < m; i++ {
		for j := i; j > 0 && p[idx[j]] < p[idx[j-1]]; j-- {
			idx[j], idx[j-1] = idx[j-1], idx[j]
		}
	}
	prev := 0.0
	for rank, id := range idx {
		adj := p[id] * float64(m-rank)
		if adj > 1 {
			adj = 1
		}
		if adj < prev {
			adj = prev
		}
		prev = adj
		out[id] = adj
	}
	return out
}

// HolmAlphas returns the Holm-adjusted per-test alpha for each p-value in input
// order. For a family of size m, the effect with the r-th smallest p (r = 0 is
// smallest) is tested at alpha / (m - r). The confidence for its adjusted interval
// is 1 - that alpha, so earlier ranks get wider intervals than the raw 95%.
func HolmAlphas(p []float64) []float64 {
	m := len(p)
	out := make([]float64, m)
	if m == 0 {
		return out
	}
	idx := make([]int, m)
	for i := range idx {
		idx[i] = i
	}
	for i := 1; i < m; i++ {
		for j := i; j > 0 && p[idx[j]] < p[idx[j-1]]; j-- {
			idx[j], idx[j-1] = idx[j-1], idx[j]
		}
	}
	for rank, id := range idx {
		out[id] = 0.05 / float64(m-rank)
	}
	return out
}

// AdjustedCI returns the two-sided confidence interval for a mean at the given
// per-test alpha level. Its critical value is the t with two-sided p equal to
// alphaAdj, so an alphaAdj of 0.05 reproduces the raw 95% interval and any
// stricter alpha is wider. A degenerate contrast (n < 2 or sd <= 0) has no
// interval and returns a point at the mean.
func AdjustedCI(mean, sd float64, n int, alphaAdj float64) (low, high float64) {
	if n < 2 || sd <= 0 || alphaAdj <= 0 {
		return mean, mean
	}
	t := tQuantile(1-alphaAdj/2, n-1)
	se := sd / math.Sqrt(float64(n))
	return mean - t*se, mean + t*se
}

// MinimumDetectableDifference returns the paired difference detectable at
// alpha 0.05 and power 0.80 for n pairs with the given standard deviation.
func MinimumDetectableDifference(sd float64, n int) float64 {
	if n < 2 || sd <= 0 {
		return 0
	}
	df := n - 1
	return (tQuantile(0.975, df) + tQuantile(0.80, df)) * sd * math.Sqrt(2/float64(n))
}

func logBeta(a, b float64) float64 {
	la, _ := math.Lgamma(a)
	lb, _ := math.Lgamma(b)
	lab, _ := math.Lgamma(a + b)
	return lab - la - lb
}

func betaContinuedFraction(a, b, x float64) float64 {
	const maxIter = 200
	const eps = 3e-14
	const fpMin = 1e-300
	qab := a + b
	qap := a + 1
	qam := a - 1
	c := 1.0
	d := 1 - qab*x/qap
	if math.Abs(d) < fpMin {
		d = fpMin
	}
	d = 1 / d
	h := d
	for m := 1; m <= maxIter; m++ {
		mf := float64(m)
		m2 := 2 * mf
		aa := mf * (b - mf) * x / ((qam + m2) * (a + m2))
		d = 1 + aa*d
		if math.Abs(d) < fpMin {
			d = fpMin
		}
		c = 1 + aa/c
		if math.Abs(c) < fpMin {
			c = fpMin
		}
		d = 1 / d
		h *= d * c
		aa = -(a + mf) * (qab + mf) * x / ((a + m2) * (qap + m2))
		d = 1 + aa*d
		if math.Abs(d) < fpMin {
			d = fpMin
		}
		c = 1 + aa/c
		if math.Abs(c) < fpMin {
			c = fpMin
		}
		d = 1 / d
		del := d * c
		h *= del
		if math.Abs(del-1) < eps {
			break
		}
	}
	return h
}

func regularizedIncompleteBeta(a, b, x float64) float64 {
	if x <= 0 {
		return 0
	}
	if x >= 1 {
		return 1
	}
	bt := math.Exp(logBeta(a, b) + a*math.Log(x) + b*math.Log(1-x))
	if x < (a+1)/(a+b+2) {
		return bt * betaContinuedFraction(a, b, x) / a
	}
	return 1 - bt*betaContinuedFraction(b, a, 1-x)/b
}

// studentTTwoSidedP returns the two-sided p-value for a t statistic at df.
func studentTTwoSidedP(t float64, df int) float64 {
	if df < 1 {
		return 1
	}
	if t == 0 {
		return 1
	}
	x := float64(df) / (float64(df) + t*t)
	return regularizedIncompleteBeta(float64(df)/2, 0.5, x)
}

// tQuantile returns the t value with the given two-sided confidence for df.
func tQuantile(conf float64, df int) float64 {
	if df < 1 {
		return 0
	}
	target := 2 * (1 - conf)
	lo, hi := 0.0, 100.0
	for i := 0; i < 200; i++ {
		mid := (lo + hi) / 2
		if studentTTwoSidedP(mid, df) > target {
			lo = mid
		} else {
			hi = mid
		}
	}
	return (lo + hi) / 2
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
