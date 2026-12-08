package dashboard_test

import (
	"math"
	"net/http"
	"strings"
	"testing"

	"github.com/muhammadbadar1998/als-sim/internal/dashboard"
	"github.com/muhammadbadar1998/als-sim/internal/sim"
)

func TestSensitivityRequestShape(t *testing.T) {
	req := dashboard.SensitivityRequest(1, 1, 1)
	if req.Label != "sensitivity" {
		t.Fatalf("label: %q", req.Label)
	}
	if len(req.Steps) == 0 || len(req.Steps) > 400 {
		t.Fatalf("steps: %d", len(req.Steps))
	}
	keys := map[string]bool{}
	for _, s := range req.Steps {
		if s.Preset != "baseline" {
			t.Fatalf("preset: %+v", s)
		}
		keys[s.Config] = true
	}
	if len(keys) < 90 {
		t.Fatalf("config levels: %d", len(keys))
	}
}

func TestSensitivityLevelsAreBounded(t *testing.T) {
	req := dashboard.SensitivityRequest(1, 1, 1)
	seen := map[string]map[string]float64{}
	for _, s := range req.Steps {
		parts := strings.Split(s.Config, "|")
		if len(parts) != 2 {
			t.Fatalf("config: %q", s.Config)
		}
		if seen[parts[0]] == nil {
			seen[parts[0]] = map[string]float64{}
		}
		for k, v := range s.Overrides {
			seen[parts[0]][parts[1]] = v
			_ = k
		}
	}
	for _, key := range []string{"atp_decay", "track_catastrophe", "nmj_demand", "health_decay"} {
		levels := seen[key]
		if levels == nil {
			t.Fatalf("missing %q", key)
		}
		if levels["low"] <= 0 || levels["low"] >= levels["base"] || levels["base"] >= levels["high"] {
			t.Fatalf("degenerate levels for %q: %+v", key, levels)
		}
	}
	if seen["atp_decay"]["low"] != 0.25 || seen["atp_decay"]["high"] != 1.0 {
		t.Fatalf("atp_decay levels: %+v", seen["atp_decay"])
	}
}

func TestSummarizeSensitivityKnownValues(t *testing.T) {
	results := []dashboard.DemoResult{
		{Config: "stmn2|low", Preset: "baseline", Seed: 1, DistalATP: 1, NMJHealth: 0.5, Threshold: 1.5, DurationS: 1},
		{Config: "stmn2|base", Preset: "baseline", Seed: 1, DistalATP: 2, NMJHealth: 0.5, Threshold: 1.5, DurationS: 1},
		{Config: "stmn2|high", Preset: "baseline", Seed: 1, DistalATP: 3, NMJHealth: 0.5, Threshold: 1.5, DurationS: 1},
	}
	res := dashboard.SummarizeSensitivity(results)
	if res.Method == "" || res.Runs != 3 {
		t.Fatalf("result: %+v", res)
	}
	if len(res.Effects) != 1 {
		t.Fatalf("effects: %+v", res.Effects)
	}
	e := res.Effects[0]
	if e.Key != "stmn2" || e.MeanLow != 1 || e.MeanBase != 2 || e.MeanHigh != 3 {
		t.Fatalf("effect means: %+v", e)
	}
	if e.Effect != 2 || e.AbsoluteEffect != 2 {
		t.Fatalf("effect: %+v", e)
	}
	if e.EvidenceClass == "" {
		t.Fatalf("missing evidence class: %+v", e)
	}
}

func TestGlobalSensitivityRequestShape(t *testing.T) {
	req := dashboard.GlobalSensitivityRequest(16, 1, 1)
	if req.Label != "sensitivity-global" || len(req.Steps) != 16 {
		t.Fatalf("request: %+v", req)
	}
	for _, s := range req.Steps {
		if s.Seed != 1 {
			t.Fatalf("global samples must share the engine seed: %+v", s)
		}
		if len(s.Overrides) == 0 {
			t.Fatalf("missing overrides: %+v", s)
		}
	}
	again := dashboard.GlobalSensitivityRequest(16, 1, 1)
	for i := range req.Steps {
		for k, v := range req.Steps[i].Overrides {
			if again.Steps[i].Overrides[k] != v {
				t.Fatalf("LHS not deterministic at sample %d key %q", i, k)
			}
		}
	}
}

func TestSummarizeGlobalSensitivity(t *testing.T) {
	steps := make([]dashboard.DemoStep, 3)
	results := make([]dashboard.DemoResult, 3)
	for i := 0; i < 3; i++ {
		steps[i].Overrides = map[string]float64{"stmn2": float64(i)}
		results[i] = dashboard.DemoResult{DistalATP: float64(i), Threshold: 1.5}
	}
	res := dashboard.SummarizeGlobalSensitivity(steps, results)
	if len(res.Effects) == 0 {
		t.Fatal("missing effects")
	}
	byKey := map[string]dashboard.GlobalSensitivityEffect{}
	for _, e := range res.Effects {
		byKey[e.Key] = e
	}
	if byKey["stmn2"].Spearman < 0.999999 {
		t.Fatalf("stmn2 spearman: %+v", byKey["stmn2"])
	}
	for i := 1; i < len(res.Effects); i++ {
		if res.Effects[i].AbsoluteSpearman > res.Effects[i-1].AbsoluteSpearman+1e-12 {
			t.Fatalf("effects not ranked: %+v", res.Effects)
		}
	}
}

func TestGlobalSensitivityJob(t *testing.T) {
	ts := newTestServer(t)
	client := ts.Client()
	var started dashboard.DemoStatus
	code := postJSON(t, client, ts.URL+"/api/sensitivity/global", map[string]any{
		"samples": 16, "base_seed": 1, "duration_s": 1,
	}, &started)
	if code != http.StatusAccepted {
		t.Fatalf("global sensitivity start: %d", code)
	}
	st := waitDemoStatus(t, client, ts.URL, started.ID)
	if st.Status != "done" {
		t.Fatalf("status: %s (%s)", st.Status, st.Error)
	}
	if st.GlobalSensitivity == nil {
		t.Fatal("missing global sensitivity payload")
	}
	if len(st.GlobalSensitivity.Effects) < 30 {
		t.Fatalf("effects: %d", len(st.GlobalSensitivity.Effects))
	}
	for _, e := range st.GlobalSensitivity.Effects {
		if e.Spearman < -1.000001 || e.Spearman > 1.000001 {
			t.Fatalf("spearman out of range: %+v", e)
		}
	}
}

func TestSobolRequestShape(t *testing.T) {
	req := dashboard.SobolRequest(16, 1, 1)
	if req.Label != "sensitivity-sobol" {
		t.Fatalf("label: %q", req.Label)
	}
	if len(req.Steps) != 16*10 {
		t.Fatalf("steps: got %d want 160", len(req.Steps))
	}
	counts := map[string]int{}
	for _, s := range req.Steps {
		counts[s.Config]++
	}
	_ = counts
}

func TestSummarizeSobolKnownValues(t *testing.T) {
	// Two key parameters are enough to exercise the estimator shape through the
	// public request builder; a zero-variance outcome must not produce NaN.
	req := dashboard.SobolRequest(16, 1, 1)
	results := make([]dashboard.DemoResult, len(req.Steps))
	for i := range results {
		results[i] = dashboard.DemoResult{DistalATP: 1, Threshold: 1.5}
	}
	res := dashboard.SummarizeSobol(req.Steps, results)
	if len(res.Effects) != 8 {
		t.Fatalf("effects: %+v", res.Effects)
	}
	for _, e := range res.Effects {
		if math.IsNaN(e.FirstOrder) || math.IsNaN(e.TotalEffect) {
			t.Fatalf("NaN index: %+v", e)
		}
	}
}

func TestSummarizeSobolDominantVariable(t *testing.T) {
	// End-to-end estimator check: outcomes are dominated by stmn2, so the
	// Sobol summary must rank stmn2 first by total effect.
	req := dashboard.SobolRequest(32, 1, 1)
	results := make([]dashboard.DemoResult, len(req.Steps))
	for i := range req.Steps {
		ov := req.Steps[i].Overrides
		results[i] = dashboard.DemoResult{
			DistalATP: 10*ov["stmn2"] + 0.5*ov["snph_anchor"],
			Threshold: 1.5,
		}
	}
	res := dashboard.SummarizeSobol(req.Steps, results)
	if len(res.Effects) != 8 {
		t.Fatalf("effects: %+v", res.Effects)
	}
	if res.Effects[0].Key != "stmn2" {
		t.Fatalf("dominant variable not ranked first: %+v", res.Effects)
	}
	if res.Effects[0].FirstOrder <= 0 {
		t.Fatalf("dominant first-order index not positive: %+v", res.Effects[0])
	}
}

func TestSobolRepeatsLayout(t *testing.T) {
	req := dashboard.SobolRequestRepeats(16, 1, 1, 2, "mechanics")
	if len(req.Steps) != 2*16*10 {
		t.Fatalf("steps: got %d want 320", len(req.Steps))
	}
	if !strings.HasPrefix(req.Steps[0].Config, "sobol:mechanics:0:") {
		t.Fatalf("first repeat tag: %q", req.Steps[0].Config)
	}
	if !strings.HasPrefix(req.Steps[160].Config, "sobol:mechanics:1:") {
		t.Fatalf("second repeat tag: %q", req.Steps[160].Config)
	}
}

func TestSobolEnergyGroup(t *testing.T) {
	req := dashboard.SobolRequestRepeats(16, 1, 1, 1, "energy")
	// 7 energy keys: 16 * (7 + 2) = 144 steps.
	if len(req.Steps) != 144 {
		t.Fatalf("steps: got %d want 144", len(req.Steps))
	}
	if req.Steps[0].Config[:13] != "sobol:energy:" {
		t.Fatalf("energy tag: %q", req.Steps[0].Config)
	}
	keys := map[string]bool{}
	for _, s := range req.Steps {
		if strings.HasPrefix(s.Config, "sobol:energy:0:AB:") {
			parts := strings.Split(s.Config, ":")
			keys[parts[4]] = true
		}
	}
	if len(keys) != 7 {
		t.Fatalf("energy keys: %d", len(keys))
	}
	for _, key := range []string{"pcr_shuttle", "glycolysis_rate", "lactate_clearance"} {
		if !keys[key] {
			t.Fatalf("missing energy key %q", key)
		}
	}
	res := dashboard.SummarizeSobol(req.Steps, make([]dashboard.DemoResult, len(req.Steps)))
	if res.Group != "energy" {
		t.Fatalf("group: %q", res.Group)
	}
}

func TestSobolAllGroupCap(t *testing.T) {
	req := dashboard.SobolRequestRepeats(64, 1, 1, 4, "all")
	// 15 keys, block 17: 800 / (4 * 17) = 11 base samples, 4 * 11 * 17 = 748 steps.
	if len(req.Steps) > 800 {
		t.Fatalf("steps over cap: %d", len(req.Steps))
	}
	if len(req.Steps) != 4*11*17 {
		t.Fatalf("steps: got %d want %d", len(req.Steps), 4*11*17)
	}
	res := dashboard.SummarizeSobol(req.Steps, make([]dashboard.DemoResult, len(req.Steps)))
	if res.Group != "all" || res.BaseSamples != 11 {
		t.Fatalf("result: %+v", res)
	}
	if len(res.Effects) != 15 {
		t.Fatalf("effects: %d", len(res.Effects))
	}
}

func TestSobolUnknownGroupDefaultsToMechanics(t *testing.T) {
	req := dashboard.SobolRequestRepeats(16, 1, 1, 1, "bogus")
	if len(req.Steps) != 160 {
		t.Fatalf("steps: got %d want 160", len(req.Steps))
	}
	if !strings.HasPrefix(req.Steps[0].Config, "sobol:mechanics:0:") {
		t.Fatalf("default tag: %q", req.Steps[0].Config)
	}
}

func TestSobolFullGroup(t *testing.T) {
	req := dashboard.SobolRequestRepeats(16, 1, 1, 1, "full")
	// 20 keys, block 22: 16 * 22 = 352 steps.
	if len(req.Steps) != 16*22 {
		t.Fatalf("steps: got %d want %d", len(req.Steps), 16*22)
	}
	if !strings.HasPrefix(req.Steps[0].Config, "sobol:full:0:") {
		t.Fatalf("full tag: %q", req.Steps[0].Config)
	}
	keys := map[string]bool{}
	for _, s := range req.Steps {
		if strings.HasPrefix(s.Config, "sobol:full:0:AB:") {
			parts := strings.Split(s.Config, ":")
			keys[parts[4]] = true
		}
	}
	if len(keys) != 20 {
		t.Fatalf("full keys: %d", len(keys))
	}
	for _, key := range []string{"stmn2", "glycolysis_rate", "break_threshold", "activity_rate"} {
		if !keys[key] {
			t.Fatalf("missing full key %q", key)
		}
	}
	res := dashboard.SummarizeSobol(req.Steps, make([]dashboard.DemoResult, len(req.Steps)))
	if res.Group != "full" || len(res.Effects) != 20 {
		t.Fatalf("full result: %+v", res)
	}
}

func TestSobolFullGroupCap(t *testing.T) {
	req := dashboard.SobolRequestRepeats(64, 1, 1, 4, "full")
	// 20 keys, block 22: 800 / (4 * 22) = 9 base samples, 4 * 9 * 22 = 792 steps.
	if len(req.Steps) > 800 {
		t.Fatalf("steps over cap: %d", len(req.Steps))
	}
	if len(req.Steps) != 4*9*22 {
		t.Fatalf("steps: got %d want %d", len(req.Steps), 4*9*22)
	}
}

func TestSummarizeSobolRepeatsMedian(t *testing.T) {
	req := dashboard.SobolRequestRepeats(16, 1, 1, 2, "mechanics")
	results := make([]dashboard.DemoResult, len(req.Steps))
	for i := range req.Steps {
		ov := req.Steps[i].Overrides
		results[i] = dashboard.DemoResult{DistalATP: 10 * ov["stmn2"], Threshold: 1.5}
	}
	res := dashboard.SummarizeSobol(req.Steps, results)
	if res.Repeats != 2 || res.BaseSamples != 16 || res.Group != "mechanics" {
		t.Fatalf("layout: %+v", res)
	}
	if len(res.Effects) != 8 || res.Effects[0].Key != "stmn2" {
		t.Fatalf("ranking: %+v", res.Effects)
	}
	top := res.Effects[0]
	if top.FirstOrderMin > top.FirstOrder || top.FirstOrder > top.FirstOrderMax {
		t.Fatalf("first-order median outside range: %+v", top)
	}
	if top.TotalMin > top.TotalEffect || top.TotalEffect > top.TotalMax {
		t.Fatalf("total median outside range: %+v", top)
	}
}

func TestSobolJob(t *testing.T) {
	ts := newTestServer(t)
	client := ts.Client()
	var started dashboard.DemoStatus
	code := postJSON(t, client, ts.URL+"/api/sensitivity/sobol", map[string]any{
		"base_samples": 16, "base_seed": 1, "duration_s": 1,
	}, &started)
	if code != http.StatusAccepted {
		t.Fatalf("sobol start: %d", code)
	}
	st := waitDemoStatus(t, client, ts.URL, started.ID)
	if st.Status != "done" {
		t.Fatalf("status: %s (%s)", st.Status, st.Error)
	}
	if st.Sobol == nil {
		t.Fatal("missing sobol payload")
	}
	if st.Sobol.Group != "mechanics" {
		t.Fatalf("default group: %q", st.Sobol.Group)
	}
	if len(st.Sobol.Effects) != 8 {
		t.Fatalf("effects: %d", len(st.Sobol.Effects))
	}
	for i := 1; i < len(st.Sobol.Effects); i++ {
		if st.Sobol.Effects[i].AbsoluteTotal > st.Sobol.Effects[i-1].AbsoluteTotal+1e-12 {
			t.Fatalf("effects not ranked: %+v", st.Sobol.Effects)
		}
	}
}

func TestSobolJobEnergyGroup(t *testing.T) {
	ts := newTestServer(t)
	client := ts.Client()
	var started dashboard.DemoStatus
	code := postJSON(t, client, ts.URL+"/api/sensitivity/sobol", map[string]any{
		"base_samples": 16, "base_seed": 1, "duration_s": 1, "group": "energy",
	}, &started)
	if code != http.StatusAccepted {
		t.Fatalf("sobol energy start: %d", code)
	}
	st := waitDemoStatus(t, client, ts.URL, started.ID)
	if st.Status != "done" {
		t.Fatalf("status: %s (%s)", st.Status, st.Error)
	}
	if st.Sobol == nil || st.Sobol.Group != "energy" {
		t.Fatalf("energy result: %+v", st.Sobol)
	}
	if len(st.Sobol.Effects) != 7 {
		t.Fatalf("energy effects: %d", len(st.Sobol.Effects))
	}
}

func TestSensitivityJob(t *testing.T) {
	ts := newTestServer(t)
	client := ts.Client()
	var started dashboard.DemoStatus
	code := postJSON(t, client, ts.URL+"/api/sensitivity", map[string]any{
		"seeds": 1, "base_seed": 1, "duration_s": 1,
	}, &started)
	if code != http.StatusAccepted {
		t.Fatalf("sensitivity start: %d", code)
	}
	st := waitDemoStatus(t, client, ts.URL, started.ID)
	if st.Status != "done" {
		t.Fatalf("status: %s (%s)", st.Status, st.Error)
	}
	if st.Sensitivity == nil {
		t.Fatal("missing sensitivity payload")
	}
	if len(st.Sensitivity.Effects) < 30 {
		t.Fatalf("effects: %d", len(st.Sensitivity.Effects))
	}
	for i := 1; i < len(st.Sensitivity.Effects); i++ {
		if st.Sensitivity.Effects[i].AbsoluteEffect > st.Sensitivity.Effects[i-1].AbsoluteEffect+1e-12 {
			t.Fatalf("effects not ranked: %+v", st.Sensitivity.Effects)
		}
	}
	for _, e := range st.Sensitivity.Effects {
		if e.N != 1 || e.High <= e.Low {
			t.Fatalf("bad effect: %+v", e)
		}
	}
	_ = sim.SweepDefaultThreshold
}
