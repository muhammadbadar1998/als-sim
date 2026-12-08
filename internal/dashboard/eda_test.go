package dashboard_test

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/muhammadbadar1998/als-sim/internal/dashboard"
	"github.com/muhammadbadar1998/als-sim/internal/sim"
)

func TestAblationRequestShape(t *testing.T) {
	req := dashboard.AblationRequest(2, 1, 5)
	if len(req.Steps) != 40 {
		t.Fatalf("steps: got %d want 40", len(req.Steps))
	}
	if req.Label != "ablation" {
		t.Fatalf("label: %q", req.Label)
	}
	seen := map[string]int{}
	for _, s := range req.Steps {
		seen[s.Config]++
		if s.Seed < 1 || s.Seed > 2 {
			t.Fatalf("seed out of range: %+v", s)
		}
		if s.DurationS != 5 {
			t.Fatalf("duration: %+v", s)
		}
	}
	if len(seen) != 5 {
		t.Fatalf("configs: %+v", seen)
	}
	for _, key := range []string{"all", "no-stress", "no-fission-fusion", "no-motor", "core"} {
		if seen[key] != 8 {
			t.Fatalf("config %q steps: got %d want 8", key, seen[key])
		}
	}
	for _, s := range req.Steps {
		switch s.Config {
		case "all":
			if len(s.Overrides) != 0 {
				t.Fatalf("all config has overrides: %+v", s.Overrides)
			}
		case "no-stress":
			if len(s.Overrides) != 3 {
				t.Fatalf("no-stress overrides: %+v", s.Overrides)
			}
		case "no-fission-fusion":
			if len(s.Overrides) != 2 {
				t.Fatalf("no-fission-fusion overrides: %+v", s.Overrides)
			}
		case "no-motor":
			if len(s.Overrides) != 3 {
				t.Fatalf("no-motor overrides: %+v", s.Overrides)
			}
		case "core":
			if len(s.Overrides) != 8 {
				t.Fatalf("core overrides: %+v", s.Overrides)
			}
		default:
			t.Fatalf("unknown config %q", s.Config)
		}
	}
}

func TestQuantiles(t *testing.T) {
	q := dashboard.Quantiles([]float64{5, 1, 3, 2, 4})
	if q.P10 != 1.4 || q.P50 != 3 || q.P90 != 4.6 {
		t.Fatalf("quantiles: %+v", q)
	}
	if empty := dashboard.Quantiles(nil); empty.P10 != 0 || empty.P50 != 0 || empty.P90 != 0 {
		t.Fatalf("empty quantiles: %+v", empty)
	}
	single := dashboard.Quantiles([]float64{2.5})
	if single.P10 != 2.5 || single.P50 != 2.5 || single.P90 != 2.5 {
		t.Fatalf("single quantiles: %+v", single)
	}
}

func TestPearson(t *testing.T) {
	r, n := dashboard.Pearson([]float64{1, 2, 3, 4}, []float64{2, 4, 6, 8})
	if n != 4 || r < 0.999999 {
		t.Fatalf("perfect positive: r=%v n=%d", r, n)
	}
	r, n = dashboard.Pearson([]float64{1, 2, 3, 4}, []float64{8, 6, 4, 2})
	if n != 4 || r > -0.999999 {
		t.Fatalf("perfect negative: r=%v n=%d", r, n)
	}
	r, n = dashboard.Pearson([]float64{1, 2, 3}, []float64{2, 2, 2})
	if n != 3 || r != 0 {
		t.Fatalf("constant series: r=%v n=%d", r, n)
	}
	if r, n := dashboard.Pearson([]float64{1}, []float64{2}); n != 0 || r != 0 {
		t.Fatalf("too few points: r=%v n=%d", r, n)
	}
}

func TestSummarizeEDAKnownValues(t *testing.T) {
	results := []dashboard.DemoResult{
		{Config: "all", Preset: "baseline", Label: "Healthy", Seed: 1, DistalATP: 2.0, NMJHealth: 1, Threshold: 1.5, MeanTrackIntegrity: 0.5, TimeToThreshold: 120, DurationS: 120},
		{Config: "all", Preset: "baseline", Label: "Healthy", Seed: 2, DistalATP: 3.0, NMJHealth: 1, Threshold: 1.5, MeanTrackIntegrity: 0.7, TimeToThreshold: 120, DurationS: 120},
		{Config: "no-stress", Preset: "baseline", Label: "Healthy", Seed: 1, DistalATP: 2.5, NMJHealth: 1, Threshold: 1.5, MeanTrackIntegrity: 0.6, TimeToThreshold: 60, CrossedThreshold: true, DurationS: 120},
		{Config: "no-stress", Preset: "baseline", Label: "Healthy", Seed: 2, DistalATP: 3.5, NMJHealth: 1, Threshold: 1.5, MeanTrackIntegrity: 0.8, TimeToThreshold: 120, DurationS: 120},
	}
	res := dashboard.SummarizeEDA(results)
	if len(res.Groups) != 2 {
		t.Fatalf("groups: %+v", res.Groups)
	}
	for _, g := range res.Groups {
		if g.Stats.N != 2 {
			t.Fatalf("group n: %+v", g)
		}
	}
	if len(res.Deltas) != 1 {
		t.Fatalf("deltas: %+v", res.Deltas)
	}
	d := res.Deltas[0]
	if d.N != 2 || d.MeanDiff < 0.499 || d.MeanDiff > 0.501 {
		t.Fatalf("delta: %+v", d)
	}
	if d.PositiveFraction != 1 {
		t.Fatalf("positive fraction: %+v", d)
	}
	if len(res.Correlations) != 10 {
		t.Fatalf("correlations: %+v", res.Correlations)
	}
	for _, c := range res.Correlations {
		if c.N != 4 {
			t.Fatalf("correlation n: %+v", c)
		}
		if c.R < -1 || c.R > 1 {
			t.Fatalf("correlation out of range: %+v", c)
		}
	}
}

func TestAblationJob(t *testing.T) {
	ts := newTestServer(t)
	client := ts.Client()

	var started dashboard.DemoStatus
	code := postJSON(t, client, ts.URL+"/api/eda/ablation", map[string]any{
		"seeds": 2, "base_seed": 1, "duration_s": 1,
	}, &started)
	if code != http.StatusAccepted {
		t.Fatalf("ablation start: %d", code)
	}
	if started.Total != 40 {
		t.Fatalf("total steps: %d", started.Total)
	}
	st := waitDemoStatus(t, client, ts.URL, started.ID)
	if st.Status != "done" {
		t.Fatalf("status: %s (%s)", st.Status, st.Error)
	}
	if len(st.Results) != 40 {
		t.Fatalf("results: %d", len(st.Results))
	}
	if st.EDA == nil {
		t.Fatal("missing eda payload")
	}
	if len(st.EDA.Groups) != 20 {
		t.Fatalf("groups: %d", len(st.EDA.Groups))
	}
	for _, g := range st.EDA.Groups {
		if g.Stats.N != 2 {
			t.Fatalf("group n: %+v", g)
		}
		if g.ATP.P10 > g.ATP.P50 || g.ATP.P50 > g.ATP.P90 {
			t.Fatalf("atp quantiles unordered: %+v", g.ATP)
		}
		if g.TimeToThreshold.P10 > g.TimeToThreshold.P50 || g.TimeToThreshold.P50 > g.TimeToThreshold.P90 {
			t.Fatalf("time quantiles unordered: %+v", g.TimeToThreshold)
		}
		if g.Verdict != "Survives" && g.Verdict != "Collapse" {
			t.Fatalf("verdict: %q", g.Verdict)
		}
	}
	if len(st.EDA.Deltas) != 16 {
		t.Fatalf("deltas: %d", len(st.EDA.Deltas))
	}
	if len(st.EDA.Correlations) != 10 {
		t.Fatalf("correlations: %d", len(st.EDA.Correlations))
	}
	for _, c := range st.EDA.Correlations {
		if c.N != 40 {
			t.Fatalf("correlation n: %+v", c)
		}
	}
	for _, r := range st.Results {
		if r.TimeToThreshold < 0 || r.TimeToThreshold > r.DurationS+1e-9 {
			t.Fatalf("time to threshold out of range: %+v", r)
		}
		if !r.CrossedThreshold && r.TimeToThreshold != r.DurationS {
			t.Fatalf("uncrossed run must report full duration: %+v", r)
		}
	}

	var latest dashboard.SavedRun
	deadline := 40
	for i := 0; i < deadline; i++ {
		code := getJSON(t, client, ts.URL+"/api/eda/latest", &latest)
		if code == http.StatusOK && latest.Kind == dashboard.RunKindAblation {
			break
		}
		if code != http.StatusNoContent && code != http.StatusOK {
			t.Fatalf("eda latest: %d", code)
		}
		if i == deadline-1 {
			t.Fatal("ablation run was not saved")
		}
		time.Sleep(100 * time.Millisecond)
	}
	if latest.EDA == nil || len(latest.EDA.Groups) != 20 {
		t.Fatalf("saved eda: %+v", latest.EDA)
	}
	if len(latest.Steps) != 40 {
		t.Fatalf("saved steps: %d", len(latest.Steps))
	}

	resp, err := client.Get(ts.URL + "/api/runs/" + latest.ID + "/eda.csv")
	if err != nil {
		t.Fatalf("eda csv: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("eda csv status: %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read eda csv: %v", err)
	}
	if !strings.HasPrefix(string(raw), "config,scenario,n,distal_atp_mean") {
		t.Fatalf("eda csv header: %q", string(raw))
	}

	resp2, err := client.Get(ts.URL + "/api/runs/" + latest.ID + "/eda.md")
	if err != nil {
		t.Fatalf("eda report: %v", err)
	}
	defer resp2.Body.Close()
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("eda report status: %d", resp2.StatusCode)
	}
	report, err := io.ReadAll(resp2.Body)
	if err != nil {
		t.Fatalf("read eda report: %v", err)
	}
	if !strings.Contains(string(report), "Ablation") {
		t.Fatalf("eda report missing ablation section: %q", string(report))
	}
}

func TestAblationRejectsUnknownOverride(t *testing.T) {
	ts := newTestServer(t)
	client := ts.Client()
	code := postJSON(t, client, ts.URL+"/api/demo", map[string]any{
		"label": "ablation",
		"steps": []map[string]any{{
			"preset": "baseline", "seed": 1, "duration_s": 1, "pace": 0,
			"config": "bad", "overrides": map[string]float64{"not_a_parameter": 1},
		}},
	}, nil)
	if code != http.StatusBadRequest {
		t.Fatalf("unknown override: %d want 400", code)
	}
}

func TestRunStoreAblation(t *testing.T) {
	store, err := dashboard.NewRunStore(t.TempDir(), nil)
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	status := dashboard.DemoStatus{
		Label: "ablation",
		Steps: []dashboard.DemoStep{
			{Label: "Healthy", Preset: "baseline", Seed: 1, DurationS: 1, Config: "all"},
			{Label: "Healthy", Preset: "baseline", Seed: 1, DurationS: 1, Config: "no-stress", Overrides: map[string]float64{"stress_production": 0}},
		},
		Results: []dashboard.DemoResult{
			{Config: "all", Preset: "baseline", Label: "Healthy", Seed: 1, DistalATP: 2, Threshold: 1.5, DurationS: 1},
			{Config: "no-stress", Preset: "baseline", Label: "Healthy", Seed: 1, DistalATP: 2.4, Threshold: 1.5, DurationS: 1},
		},
	}
	eda := dashboard.SummarizeEDA(status.Results)
	status.EDA = &eda

	saved, err := store.SaveAblation("demo-9", status)
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	if saved.Kind != dashboard.RunKindAblation || saved.Runs != 2 {
		t.Fatalf("summary: %+v", saved)
	}
	rec, err := store.Load(saved.ID)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if rec.EDA == nil || len(rec.EDA.Groups) != 2 {
		t.Fatalf("loaded eda: %+v", rec.EDA)
	}
	latest, ok := store.LatestAblation()
	if !ok || latest.ID != saved.ID {
		t.Fatalf("latest ablation: %+v %v", latest, ok)
	}
}

func TestEDASummaryCSVAndReport(t *testing.T) {
	results := []dashboard.DemoResult{
		{Config: "all", Preset: "baseline", Label: "Healthy", Seed: 1, DistalATP: 2, NMJHealth: 1, Threshold: 1.5, DurationS: 120, TimeToThreshold: 120},
		{Config: "no-stress", Preset: "baseline", Label: "Healthy", Seed: 1, DistalATP: 2.4, NMJHealth: 1, Threshold: 1.5, DurationS: 120, TimeToThreshold: 90, CrossedThreshold: true},
	}
	res := dashboard.SummarizeEDA(results)
	raw, err := dashboard.EDASummaryCSV(res)
	if err != nil {
		t.Fatalf("csv: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) != 3 {
		t.Fatalf("csv lines: %d", len(lines))
	}
	if !strings.HasPrefix(lines[0], "config,scenario,n,distal_atp_mean") {
		t.Fatalf("csv header: %q", lines[0])
	}
	if !strings.Contains(lines[1], "all") || !strings.Contains(lines[2], "no-stress") {
		t.Fatalf("csv rows: %q", lines)
	}
	report := dashboard.EDAReport(res)
	for _, want := range []string{"Ablation", "Configuration deltas", "Correlations", "not validated biology"} {
		if !strings.Contains(report, want) {
			t.Fatalf("report missing %q", want)
		}
	}
	if !strings.Contains(report, "2.40") && !strings.Contains(report, "2.4") {
		t.Fatalf("report missing observed mean: %q", report)
	}
}

func TestEDASummaryUsesServerStatistics(t *testing.T) {
	results := []dashboard.DemoResult{
		{Config: "all", Preset: "baseline", Label: "Healthy", Seed: 1, DistalATP: 2, NMJHealth: 1, Threshold: 1.5, DurationS: 10},
		{Config: "all", Preset: "baseline", Label: "Healthy", Seed: 2, DistalATP: 3, NMJHealth: 1, Threshold: 1.5, DurationS: 10},
	}
	res := dashboard.SummarizeEDA(results)
	want := sim.SummarizeSamples([]sim.Sample{
		{DistalATP: 2, NMJHealth: 1},
		{DistalATP: 3, NMJHealth: 1},
	}, 1.5, sim.SweepDefaultNMJThreshold)
	got := res.Groups[0].Stats
	if got.N != want.N || got.DistalATPMean != want.DistalATPMean || got.DistalATPCI95Low != want.DistalATPCI95Low {
		t.Fatalf("stats mismatch: got %+v want %+v", got, want)
	}
}
