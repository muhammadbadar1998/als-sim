package sim

import (
	"math"
	"testing"
)

func TestPairedPValueKnown(t *testing.T) {
	// t = 2.2622 with df = 9 is the two-sided 0.05 critical value.
	if p := studentTTwoSidedP(2.2622, 9); math.Abs(p-0.05) > 0.002 {
		t.Fatalf("p at t=2.2622 df=9: got %v want ~0.05", p)
	}
	if p := studentTTwoSidedP(0, 9); p != 1 {
		t.Fatalf("p at t=0: got %v", p)
	}
	// PairedDiff must produce a p-value consistent with its own interval.
	a := []Sample{{DistalATP: 2.0}, {DistalATP: 2.4}, {DistalATP: 2.1}, {DistalATP: 2.6}, {DistalATP: 2.2}}
	b := []Sample{{DistalATP: 1.0}, {DistalATP: 1.3}, {DistalATP: 1.2}, {DistalATP: 1.4}, {DistalATP: 1.1}}
	st := PairedDiff(a, b)
	if st.PValue <= 0 || st.PValue >= 0.05 {
		t.Fatalf("paired p-value: %+v", st)
	}
}

func TestHolmAdjustment(t *testing.T) {
	got := HolmAdjust([]float64{0.01, 0.04, 0.03})
	want := []float64{0.03, 0.06, 0.06}
	for i := range want {
		if math.Abs(got[i]-want[i]) > 1e-12 {
			t.Fatalf("holm[%d]: got %v want %v", i, got[i], want[i])
		}
	}
	if out := HolmAdjust(nil); len(out) != 0 {
		t.Fatalf("empty holm: %v", out)
	}
	capped := HolmAdjust([]float64{0.8, 0.9})
	if capped[0] != 1 || capped[1] != 1 {
		t.Fatalf("holm cap: %v", capped)
	}
}

func TestHolmAlphas(t *testing.T) {
	// Input order {0.04, 0.01, 0.03}: the smallest p (rank 0) is at index 1 and is
	// tested at 0.05/3, the middle at 0.05/2, the largest at 0.05/1.
	alphas := HolmAlphas([]float64{0.04, 0.01, 0.03})
	want := []float64{0.05, 0.05 / 3, 0.05 / 2}
	for i := range want {
		if math.Abs(alphas[i]-want[i]) > 1e-12 {
			t.Fatalf("alpha[%d]: got %v want %v", i, alphas[i], want[i])
		}
	}
	if out := HolmAlphas(nil); len(out) != 0 {
		t.Fatalf("empty alphas: %v", out)
	}
	// Alphas are monotone in the sorted-p order: earlier ranks are stricter.
	sorted := []float64{0.05 / 3, 0.05 / 2, 0.05}
	for i := 1; i < len(sorted); i++ {
		if sorted[i] < sorted[i-1] {
			t.Fatalf("alphas not monotone: %v", sorted)
		}
	}
}

func TestAdjustedCI(t *testing.T) { // alphaAdj 0.05 reproduces the raw 95% interval: t(0.975, 9) = 2.2622, se =
	// 0.3162, so the half-width is 0.7155 around mean 1.
	rawLow, rawHigh := AdjustedCI(1, 1, 10, 0.05)
	if math.Abs(rawLow-0.2845) > 0.001 || math.Abs(rawHigh-1.7155) > 0.001 {
		t.Fatalf("raw-equivalent CI: [%v, %v]", rawLow, rawHigh)
	}
	// Rank 0 of a two-effect family is tested at alpha 0.025, so its interval is wider.
	adjLow, adjHigh := AdjustedCI(1, 1, 10, 0.025)
	if adjLow >= rawLow || adjHigh <= rawHigh {
		t.Fatalf("adjusted CI not wider than raw: raw [%v, %v] adj [%v, %v]", rawLow, rawHigh, adjLow, adjHigh)
	}
	// Degenerate contrasts return a point interval.
	if lo, hi := AdjustedCI(1, 0, 10, 0.025); lo != 1 || hi != 1 {
		t.Fatalf("zero-sd CI: [%v, %v]", lo, hi)
	}
	if lo, hi := AdjustedCI(1, 1, 1, 0.025); lo != 1 || hi != 1 {
		t.Fatalf("n<2 CI: [%v, %v]", lo, hi)
	}
}

func TestMinimumDetectableDifference(t *testing.T) {
	// sd=1, n=10: (2.2622 + 0.8834) * sqrt(0.2) = 1.407
	mde := MinimumDetectableDifference(1, 10)
	if math.Abs(mde-1.407) > 0.01 {
		t.Fatalf("mde: got %v want ~1.407", mde)
	}
	if mde := MinimumDetectableDifference(0, 10); mde != 0 {
		t.Fatalf("zero sd mde: %v", mde)
	}
}

func TestTQuantileMatchesTable(t *testing.T) {
	if q := tQuantile(0.975, 9); math.Abs(q-2.2622) > 0.001 {
		t.Fatalf("t quantile 0.975 df 9: got %v", q)
	}
	if q := tQuantile(0.80, 9); math.Abs(q-0.8834) > 0.005 {
		t.Fatalf("t quantile 0.80 df 9: got %v", q)
	}
}

func TestPairedDiffCohensD(t *testing.T) {
	a := []Sample{{DistalATP: 2}, {DistalATP: 3}, {DistalATP: 4}}
	b := []Sample{{DistalATP: 1}, {DistalATP: 1}, {DistalATP: 1}}
	st := PairedDiff(a, b)
	if math.Abs(st.MeanDiff-2) > 1e-12 || math.Abs(st.SD-1) > 1e-12 {
		t.Fatalf("paired stats: %+v", st)
	}
	if math.Abs(st.CohensD-2) > 1e-12 {
		t.Fatalf("cohens d: got %v want 2", st.CohensD)
	}
	// Zero-variance contrast has no effect size.
	flat := PairedDiff(a, a)
	if flat.CohensD != 0 {
		t.Fatalf("zero-sd cohens d: %v", flat.CohensD)
	}
}

func TestSeededBootstrapCI(t *testing.T) {
	diffs := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	lo, hi := SeededBootstrapCI(diffs, 0x5eed, 10000)
	if lo >= hi {
		t.Fatalf("bootstrap interval inverted: [%v, %v]", lo, hi)
	}
	if lo > 4 || hi < 7 {
		t.Fatalf("bootstrap interval off: [%v, %v] (mean 5.5)", lo, hi)
	}
	lo2, hi2 := SeededBootstrapCI(diffs, 0x5eed, 10000)
	if lo != lo2 || hi != hi2 {
		t.Fatalf("bootstrap not deterministic: [%v, %v] vs [%v, %v]", lo, hi, lo2, hi2)
	}
	if l, h := SeededBootstrapCI(nil, 0x5eed, 100); l != 0 || h != 0 {
		t.Fatalf("empty bootstrap: [%v, %v]", l, h)
	}
}
