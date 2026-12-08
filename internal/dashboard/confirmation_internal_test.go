package dashboard

import (
	"encoding/csv"
	"math"
	"strings"
	"testing"
)

func TestApplyHolmExcludesDegenerate(t *testing.T) {
	effects := []PairedEffect{
		{Label: "a", N: 10, MeanDiff: 0.5, SD: 1, PValue: 0.01},
		{Label: "b", N: 10, MeanDiff: 1.0, SD: 0, PValue: 0},
		{Label: "c", N: 10, MeanDiff: 0.6, SD: 1, PValue: 0.04},
	}
	got := applyHolm("F1", effects)
	if got[0].Family != "F1" || got[1].Family != "F1" || got[2].Family != "F1" {
		t.Fatalf("family not set: %+v", got)
	}
	if got[1].PAdjusted != 0 || got[1].CI95LowAdj != 0 || got[1].CI95HighAdj != 0 {
		t.Fatalf("degenerate effect must stay excluded: %+v", got[1])
	}
	if math.Abs(got[0].PAdjusted-0.02) > 1e-12 {
		t.Fatalf("a adjusted p: got %v want 0.02", got[0].PAdjusted)
	}
	if math.Abs(got[2].PAdjusted-0.04) > 1e-12 {
		t.Fatalf("c adjusted p: got %v want 0.04", got[2].PAdjusted)
	}
	if got[0].CI95LowAdj >= got[0].CIDiffLow {
		t.Fatalf("rank-0 adjusted interval not wider than raw: %+v", got[0])
	}
	if got[2].CI95LowAdj >= got[2].CIDiffLow {
		t.Fatalf("last-rank adjusted interval must equal raw: %+v", got[2])
	}
}

func TestConfirmationCSVZeroVarianceNote(t *testing.T) {
	res := ConfirmationResult{Effects: []PairedEffect{
		{Family: "F1", Label: "ok", N: 10, MeanDiff: 0.5, SD: 1, CohensD: 0.5, CIDiffLow: 0.1, CIDiffHigh: 0.9, BootstrapCILow: 0.2, BootstrapCIHigh: 0.8, PValue: 0.01, PAdjusted: 0.02, CI95LowAdj: 0.05, CI95HighAdj: 0.95},
		{Family: "F2", Label: "flat", N: 10, MeanDiff: 1.0, SD: 0, PValue: 0},
	}}
	raw, err := ConfirmationCSV(res)
	if err != nil {
		t.Fatalf("csv: %v", err)
	}
	rows, err := csvReader(string(raw))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(rows) != 3 {
		t.Fatalf("rows: %d", len(rows))
	}
	flat := rows[2]
	if flat[4] != "" || flat[12] != "" || flat[13] != "" {
		t.Fatalf("degenerate effect-size and p cells must be empty: %+v", flat)
	}
	if flat[7] != "" || flat[8] != "" {
		t.Fatalf("degenerate adjusted CI cells must be empty: %+v", flat)
	}
	if flat[9] != "" || flat[10] != "" {
		t.Fatalf("degenerate bootstrap CI cells must be empty: %+v", flat)
	}
	if flat[14] != "not applicable, zero variance" {
		t.Fatalf("p_note: %q", flat[14])
	}
	if !strings.Contains(rows[1][13], "0.02") {
		t.Fatalf("valid row missing adjusted p: %+v", rows[1])
	}
	if rows[1][4] == "" || !strings.Contains(rows[1][4], "0.5") {
		t.Fatalf("valid row missing cohens d: %+v", rows[1])
	}
	if rows[1][9] == "" || rows[1][10] == "" {
		t.Fatalf("valid row missing bootstrap CI: %+v", rows[1])
	}
}

func csvReader(raw string) ([][]string, error) {
	r := csv.NewReader(strings.NewReader(raw))
	return r.ReadAll()
}

func TestConfirmationDecisionLog(t *testing.T) {
	res := ConfirmationResult{
		BaseSeed: 301,
		Seeds:    10,
		MDE:      []FamilyMDE{{Family: "F1 scenario effects", N: 10, MDE: 1.990}},
		Decisions: []ConfirmationDecision{
			{ID: "H1", Claim: "Combination beats either single intervention", Outcome: "supported", Reason: "positive, Holm-adjusted p below 0.05, adjusted interval excludes zero"},
		},
	}
	log := confirmationDecisionLog(res)
	for _, want := range []string{
		"Decision log (pre-registered)",
		"301 to 310",
		"0.05 per family",
		"F1 scenario effects",
		"supported",
		"Corroborative only",
	} {
		if !strings.Contains(log, want) {
			t.Fatalf("decision log missing %q:\n%s", want, log)
		}
	}
}

func TestPairedEffectPairsBySeed(t *testing.T) {
	a := []DemoResult{{Seed: 1, DistalATP: 2}, {Seed: 2, DistalATP: 4}, {Seed: 3, DistalATP: 6}}
	b := []DemoResult{{Seed: 2, DistalATP: 1}, {Seed: 1, DistalATP: 1}}
	got := pairedEffect("unequal", a, b)
	if got.N != 2 || got.MeanDiff != 2 {
		t.Fatalf("paired effect: %+v", got)
	}
}

func TestDemoCapCoversConfirmationV4(t *testing.T) {
	req := ConfirmationRequest(310, 401, 120)
	if len(req.Steps) > demoMaxSteps {
		t.Fatalf("v4 confirmation has %d steps, over demo cap %d", len(req.Steps), demoMaxSteps)
	}
	if len(req.Steps) != 1680 {
		t.Fatalf("v4 step count: got %d want 1680", len(req.Steps))
	}
}
