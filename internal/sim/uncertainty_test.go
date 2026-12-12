package sim

import (
	"math"
	"reflect"
	"testing"
)

func almost(t *testing.T, got, want, tol float64, name string) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("%s: got %v want %v (tol %v)", name, got, want, tol)
	}
}

func TestSummarizeSamplesKnown(t *testing.T) {
	samples := []Sample{
		{DistalATP: 1, TrackIntegrity: 0.1, JamDensity: 0.0, NMJHealth: 1, DyingBack: 0},
		{DistalATP: 2, TrackIntegrity: 0.2, JamDensity: 0.1, NMJHealth: 1, DyingBack: 0},
		{DistalATP: 3, TrackIntegrity: 0.3, JamDensity: 0.2, NMJHealth: 1, DyingBack: 0},
		{DistalATP: 4, TrackIntegrity: 0.4, JamDensity: 0.3, NMJHealth: 1, DyingBack: 0},
		{DistalATP: 5, TrackIntegrity: 0.5, JamDensity: 0.4, NMJHealth: 1, DyingBack: 0},
	}
	got := SummarizeSamples(samples, 3.5, 0.5)
	if got.N != 5 {
		t.Fatalf("N: got %d want 5", got.N)
	}
	almost(t, got.DistalATPMean, 3, 1e-12, "mean")
	almost(t, got.DistalATPSD, math.Sqrt(2.5), 1e-12, "sd")
	almost(t, got.DistalATPSE, math.Sqrt(2.5)/math.Sqrt(5), 1e-12, "se")
	almost(t, got.DistalATPCI95Low, 1.037, 1e-3, "ci low")
	almost(t, got.DistalATPCI95High, 4.963, 1e-3, "ci high")
	if got.SurvivalCount != 2 {
		t.Fatalf("survival count: got %d want 2", got.SurvivalCount)
	}
	almost(t, got.SurvivalFraction, 0.4, 1e-12, "survival fraction")
	almost(t, got.SurvivalCI95Low, 0.1176, 1e-4, "survival ci low")
	almost(t, got.SurvivalCI95High, 0.7693, 1e-4, "survival ci high")
	almost(t, got.TrackIntegrityMean, 0.3, 1e-12, "track mean")
	almost(t, got.JamDensityMean, 0.2, 1e-12, "jam mean")
	almost(t, got.NMJHealthMean, 1.0, 1e-12, "nmj mean")
}

func TestSummarizeSingleSample(t *testing.T) {
	got := SummarizeSamples([]Sample{{DistalATP: 2, TrackIntegrity: 0.5, JamDensity: 0.1, NMJHealth: 1}}, 1.5, 0.5)
	if got.N != 1 {
		t.Fatalf("N: got %d want 1", got.N)
	}
	almost(t, got.DistalATPCI95Low, 2, 1e-12, "single ci low")
	almost(t, got.DistalATPCI95High, 2, 1e-12, "single ci high")
	almost(t, got.SurvivalFraction, 1, 1e-12, "single survival")
}

func TestSummarizeAllSurvive(t *testing.T) {
	samples := []Sample{
		{DistalATP: 2, NMJHealth: 1},
		{DistalATP: 3, NMJHealth: 1},
		{DistalATP: 4, NMJHealth: 1},
		{DistalATP: 5, NMJHealth: 1},
		{DistalATP: 6, NMJHealth: 1},
	}
	got := SummarizeSamples(samples, 1.5, 0.5)
	almost(t, got.SurvivalFraction, 1, 1e-12, "fraction")
	almost(t, got.SurvivalCI95Low, 0.5655, 1e-4, "wilson low")
	almost(t, got.SurvivalCI95High, 1, 1e-12, "wilson high")
}

func TestSummarizeEmpty(t *testing.T) {
	got := SummarizeSamples(nil, 1.5, 0.5)
	if got.N != 0 || got.SurvivalFraction != 0 {
		t.Fatalf("empty summary: %+v", got)
	}
}

func TestTCritical95(t *testing.T) {
	cases := []struct {
		df   int
		want float64
	}{
		{0, 1.96},
		{1, 12.7062},
		{4, 2.7764},
		{30, 2.0423},
		{31, 1.96},
	}
	for _, c := range cases {
		almost(t, tCritical95(c.df), c.want, 1e-4, "t critical")
	}
}

func TestWilson95(t *testing.T) {
	low, high := wilson95(2, 5)
	almost(t, low, 0.1176, 1e-4, "wilson low")
	almost(t, high, 0.7693, 1e-4, "wilson high")
	low, high = wilson95(0, 5)
	if low != 0 {
		t.Fatalf("wilson zero low: %v", low)
	}
	if high >= 0.5 {
		t.Fatalf("wilson zero high should be below 0.5: %v", high)
	}
}

func TestPhaseBoundaryInterpolates(t *testing.T) {
	// 3 STMN2 steps x 2 SNPH steps, STMN2-major.
	cells := []SweepCell{
		{STMN2: 0.3, SNPH: 0.2, Stats: CellStats{SurvivalFraction: 0.0}},
		{STMN2: 0.3, SNPH: 0.8, Stats: CellStats{SurvivalFraction: 1.0}},
		{STMN2: 0.5, SNPH: 0.2, Stats: CellStats{SurvivalFraction: 0.4}},
		{STMN2: 0.5, SNPH: 0.8, Stats: CellStats{SurvivalFraction: 1.0}},
		{STMN2: 0.7, SNPH: 0.2, Stats: CellStats{SurvivalFraction: 0.8}},
		{STMN2: 0.7, SNPH: 0.8, Stats: CellStats{SurvivalFraction: 1.0}},
	}
	points := PhaseBoundary(cells, 2, 3)
	if len(points) != 2 {
		t.Fatalf("points: got %d want 2", len(points))
	}
	if !points[0].Found {
		t.Fatalf("first row should cross: %+v", points[0])
	}
	almost(t, points[0].STMN2, 0.55, 1e-12, "boundary stmn2")
	if points[1].Found {
		t.Fatalf("second row should not cross: %+v", points[1])
	}
	if points[1].Method != "not crossed in grid" {
		t.Fatalf("second row method: %q", points[1].Method)
	}
}

func TestPhaseBoundaryBootstrap(t *testing.T) {
	cells := []SweepCell{
		{STMN2: 0.4, SNPH: 0.1, Stats: CellStats{N: 10, SurvivalCount: 2, SurvivalFraction: 0.2}},
		{STMN2: 0.4, SNPH: 0.9, Stats: CellStats{N: 10, SurvivalCount: 1, SurvivalFraction: 0.1}},
		{STMN2: 0.6, SNPH: 0.1, Stats: CellStats{N: 10, SurvivalCount: 8, SurvivalFraction: 0.8}},
		{STMN2: 0.6, SNPH: 0.9, Stats: CellStats{N: 10, SurvivalCount: 3, SurvivalFraction: 0.3}},
	}
	a := PhaseBoundaryBootstrap(cells, 2, 2, 200)
	b := PhaseBoundaryBootstrap(cells, 2, 2, 200)
	if len(a) != 2 || len(b) != 2 {
		t.Fatalf("bootstrap rows: %v %v", a, b)
	}
	if a[0] != b[0] {
		t.Fatalf("bootstrap not deterministic: %v vs %v", a, b)
	}
	if !a[0].Found || a[0].Bootstrap != 200 {
		t.Fatalf("bootstrap point: %+v", a[0])
	}
	if a[0].CI95Low > a[0].STMN2 || a[0].STMN2 > a[0].CI95High {
		t.Fatalf("bootstrap interval does not bracket the point: %+v", a[0])
	}
	if a[0].CI95Low < 0.4 || a[0].CI95High > 0.6 {
		t.Fatalf("bootstrap interval outside grid: %+v", a[0])
	}
	if a[1].Found {
		t.Fatalf("second row should not cross: %+v", a[1])
	}
}

func TestPhaseBoundaryBootstrapNeedsCounts(t *testing.T) {
	cells := []SweepCell{
		{STMN2: 0.4, SNPH: 0.1, Stats: CellStats{SurvivalFraction: 0.2}},
		{STMN2: 0.6, SNPH: 0.1, Stats: CellStats{SurvivalFraction: 0.8}},
	}
	points := PhaseBoundaryBootstrap(cells, 1, 2, 100)
	if len(points) != 1 || !points[0].Found {
		t.Fatalf("points: %+v", points)
	}
	if points[0].Bootstrap != 0 || points[0].CI95Low != 0 || points[0].CI95High != 0 {
		t.Fatalf("no-count bootstrap should leave CI empty: %+v", points[0])
	}
}

func TestPhaseBoundaryGridPoint(t *testing.T) {
	cells := []SweepCell{
		{STMN2: 0.3, SNPH: 0.1, Stats: CellStats{SurvivalFraction: 0.5}},
		{STMN2: 0.5, SNPH: 0.1, Stats: CellStats{SurvivalFraction: 1.0}},
	}
	points := PhaseBoundary(cells, 1, 2)
	if len(points) != 1 || !points[0].Found {
		t.Fatalf("grid point boundary: %+v", points)
	}
	almost(t, points[0].STMN2, 0.3, 1e-12, "grid point stmn2")
	if points[0].Method != "grid point" {
		t.Fatalf("method: %q", points[0].Method)
	}
}

func TestPairedDiff(t *testing.T) {
	a := []Sample{{DistalATP: 2}, {DistalATP: 3}, {DistalATP: 4}}
	b := []Sample{{DistalATP: 1}, {DistalATP: 1}, {DistalATP: 1}}
	got := PairedDiff(a, b)
	if got.N != 3 {
		t.Fatalf("N: got %d want 3", got.N)
	}
	almost(t, got.MeanDiff, 2, 1e-12, "mean diff")
	almost(t, got.SD, 1, 1e-12, "sd")
	almost(t, got.CIDiffLow, -0.484, 1e-3, "ci low")
	almost(t, got.CIDiffHigh, 4.484, 1e-3, "ci high")
	almost(t, got.PositiveFraction, 1, 1e-12, "positive fraction")
}

func TestPairedDiffNoEffect(t *testing.T) {
	a := []Sample{{DistalATP: 2}, {DistalATP: 3}}
	b := []Sample{{DistalATP: 2}, {DistalATP: 3}}
	got := PairedDiff(a, b)
	almost(t, got.MeanDiff, 0, 1e-12, "mean diff")
	almost(t, got.PositiveFraction, 0, 1e-12, "positive fraction")
}

func TestSummarizeDeterministic(t *testing.T) {
	samples := []Sample{{DistalATP: 1, NMJHealth: 1}, {DistalATP: 2, NMJHealth: 1}, {DistalATP: 5, NMJHealth: 0}}
	a := SummarizeSamples(samples, 1.5, 0.5)
	b := SummarizeSamples(samples, 1.5, 0.5)
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("summary not deterministic: %+v vs %+v", a, b)
	}
}

func TestWilcoxonSignedRankKnown(t *testing.T) {
	// 8 strictly positive differences: exact two-sided p = 2 / 2^8 = 0.0078125.
	pos := []float64{1.1, 2.3, 0.5, 4.0, 1.8, 3.2, 0.9, 2.7}
	p := WilcoxonSignedRankP(pos)
	almost(t, p, 2.0/256.0, 1e-12, "exact positive wilcoxon p")

	// Symmetric zero-centered differences: p must be large (> 0.5).
	sym := []float64{-2.0, -1.0, 1.0, 2.0, -0.5, 0.5, -3.0, 3.0}
	pSym := WilcoxonSignedRankP(sym)
	if pSym <= 0.5 {
		t.Fatalf("expected symmetric wilcoxon p > 0.5, got %v", pSym)
	}

	// Larger sample (n = 20 > 14, normal approximation path) strongly positive.
	big := make([]float64, 20)
	for i := range big {
		big[i] = float64(i + 1)
	}
	if pBig := WilcoxonSignedRankP(big); pBig >= 1e-3 {
		t.Fatalf("expected large-sample wilcoxon p < 1e-3, got %v", pBig)
	}
}

func TestPairedPermutationDeterministic(t *testing.T) {
	pos := []float64{1.2, 2.5, 0.8, 3.1, 1.9, 4.0, 1.5, 2.2}
	p1 := PairedPermutationP(pos, 42, 1000)
	p2 := PairedPermutationP(pos, 42, 1000)
	if p1 != p2 {
		t.Fatalf("permutation p not deterministic: %v vs %v", p1, p2)
	}
	if p1 >= 0.05 {
		t.Fatalf("expected strong positive permutation p < 0.05, got %v", p1)
	}

	sym := []float64{-2.0, 2.0, -1.0, 1.0, -0.5, 0.5, -3.0, 3.0}
	if pSym := PairedPermutationP(sym, 42, 1000); pSym <= 0.5 {
		t.Fatalf("expected symmetric permutation p > 0.5, got %v", pSym)
	}
}

func TestBCaBootstrapCI(t *testing.T) {
	skewed := []float64{0.2, 0.3, 0.4, 0.5, 0.6, 1.2, 2.5, 5.0, 8.0, 12.0}
	lo1, hi1 := BCaBootstrapCI(skewed, 99, 1000)
	lo2, hi2 := BCaBootstrapCI(skewed, 99, 1000)
	if lo1 != lo2 || hi1 != hi2 {
		t.Fatalf("BCa CI not deterministic: [%v,%v] vs [%v,%v]", lo1, hi1, lo2, hi2)
	}
	if lo1 <= 0 || hi1 <= lo1 {
		t.Fatalf("expected positive BCa interval excluding zero, got [%v, %v]", lo1, hi1)
	}

	// Constant diffs should return exact constant interval.
	cLo, cHi := BCaBootstrapCI([]float64{2.5, 2.5, 2.5, 2.5}, 99, 500)
	almost(t, cLo, 2.5, 1e-12, "constant BCa low")
	almost(t, cHi, 2.5, 1e-12, "constant BCa high")
}

func TestSkewnessAndStationarity(t *testing.T) {
	zeroInflated := []float64{0, 0, 0, 0, 0, 0, 0, 0.1, 4.0, 10.0}
	skew, zeroFrac, skewed := SkewnessDiagnostic(zeroInflated)
	if !skewed || zeroFrac < 0.6 || skew <= 1.0 {
		t.Fatalf("expected skewed zero-inflated diagnostic: skew=%v zeroFrac=%v skewed=%v", skew, zeroFrac, skewed)
	}

	symmetric := []float64{1, 2, 3, 4, 5, 4, 3, 2, 1}
	_, zeroSym, skewedSym := SkewnessDiagnostic(symmetric)
	if skewedSym || zeroSym != 0 {
		t.Fatalf("expected symmetric series not skewed: zeroFrac=%v skewed=%v", zeroSym, skewedSym)
	}

	steady := []float64{4.9, 5.1, 4.95, 5.05, 5.0, 4.98, 5.02, 5.01, 4.99, 5.0}
	if _, ok := StationarityCheck(steady); !ok {
		t.Fatalf("expected steady series stationary")
	}
	trending := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	if drift, ok := StationarityCheck(trending); ok || drift <= 0 {
		t.Fatalf("expected trending series non-stationary, drift=%v ok=%v", drift, ok)
	}
}
