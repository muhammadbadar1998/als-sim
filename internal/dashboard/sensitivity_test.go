package dashboard_test

import (
	"net/http"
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
