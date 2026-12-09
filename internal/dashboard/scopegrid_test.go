package dashboard_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/muhammadbadar1998/als-sim/internal/dashboard"
)

func TestScopeGridRequestShape(t *testing.T) {
	req, err := dashboard.ScopeGridRequest("h5-core", 64, 801, 120)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	if req.Label != "scope-grid" || len(req.Steps) != 1152 {
		t.Fatalf("scope request: label=%q steps=%d", req.Label, len(req.Steps))
	}
	first := req.Steps[0]
	if first.Seed != 801 || first.DurationS != 120 || first.Preset != "baseline" {
		t.Fatalf("first step: %+v", first)
	}
	if _, err := dashboard.ScopeGridRequest("unknown", 1, 1, 1); err == nil {
		t.Fatal("unknown stage must be rejected")
	}
}

func TestScopeGridJob(t *testing.T) {
	ts := newTestServer(t)
	client := ts.Client()
	var started dashboard.DemoStatus
	code := postJSON(t, client, ts.URL+"/api/eda/scope-grid", map[string]any{
		"stage": "h5-core", "seeds": 2, "base_seed": 801, "duration_s": 1,
	}, &started)
	if code != http.StatusAccepted {
		t.Fatalf("scope start: %d", code)
	}
	st := waitDemoStatus(t, client, ts.URL, started.ID)
	if st.Status != "done" || st.ScopeGrid == nil {
		t.Fatalf("scope status=%s err=%s", st.Status, st.Error)
	}
	waitRunCount(t, client, ts.URL, 1)
	if len(st.ScopeGrid.Cells) != 18 {
		t.Fatalf("scope cells: %d", len(st.ScopeGrid.Cells))
	}
	if len(st.ScopeGrid.Effects) != 16 {
		t.Fatalf("scope effects: %d", len(st.ScopeGrid.Effects))
	}
	if len(st.ScopeGrid.MDE) != 3 || len(st.ScopeGrid.Decisions) == 0 {
		t.Fatalf("scope mde=%d decisions=%d", len(st.ScopeGrid.MDE), len(st.ScopeGrid.Decisions))
	}
	for _, c := range st.ScopeGrid.Cells {
		if c.Stats.N != 2 || c.ATP.P10 > c.ATP.P50 || c.ATP.P50 > c.ATP.P90 {
			t.Fatalf("bad cell: %+v", c)
		}
	}
}

func TestScopeGridSavedAndExported(t *testing.T) {
	ts := newTestServer(t)
	client := ts.Client()
	var started dashboard.DemoStatus
	postJSON(t, client, ts.URL+"/api/eda/scope-grid", map[string]any{
		"stage": "h5-core", "seeds": 1, "base_seed": 801, "duration_s": 1,
	}, &started)
	waitDemoStatus(t, client, ts.URL, started.ID)
	var latest dashboard.SavedRun
	code := getJSON(t, client, ts.URL+"/api/eda/scope-grid/latest", &latest)
	if code != http.StatusOK || latest.Kind != dashboard.RunKindScopeGrid || latest.ScopeGrid == nil {
		t.Fatalf("latest scope: %d %+v", code, latest)
	}
	resp, err := client.Get(ts.URL + "/api/runs/" + latest.ID + "/scope-grid.csv")
	if err != nil {
		t.Fatalf("csv: %v", err)
	}
	defer resp.Body.Close()
	buf := make([]byte, 300)
	n, _ := resp.Body.Read(buf)
	if !strings.HasPrefix(string(buf[:n]), "stage,dock_rate,stmn2") {
		t.Fatalf("csv header: %q", string(buf[:n]))
	}
	resp2, err := client.Get(ts.URL + "/api/runs/" + latest.ID + "/scope-grid.md")
	if err != nil {
		t.Fatalf("report: %v", err)
	}
	defer resp2.Body.Close()
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("report status: %d", resp2.StatusCode)
	}
}
