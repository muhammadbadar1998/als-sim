package dashboard_test

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/muhammadbadar1998/als-sim/internal/dashboard"
)

func TestConfirmationRequestShape(t *testing.T) {
	req := dashboard.ConfirmationRequest(2, 101, 1)
	if req.Label != "confirmation" {
		t.Fatalf("label: %q", req.Label)
	}
	if len(req.Steps) != 5*2+3*2*2+3*2*2+2 {
		t.Fatalf("steps: got %d want 36", len(req.Steps))
	}
	seen := map[string]bool{}
	for _, s := range req.Steps {
		if s.Seed < 101 || s.Seed > 102 {
			t.Fatalf("confirmation seed outside held-out family: %+v", s)
		}
		seen[s.Config] = true
	}
	if len(seen) != 5+6+6+1 {
		t.Fatalf("configs: %d", len(seen))
	}
}

func TestConfirmationJob(t *testing.T) {
	ts := newTestServer(t)
	client := ts.Client()
	var started dashboard.DemoStatus
	code := postJSON(t, client, ts.URL+"/api/eda/confirmation", map[string]any{
		"seeds": 2, "base_seed": 101, "duration_s": 1,
	}, &started)
	if code != http.StatusAccepted {
		t.Fatalf("confirmation start: %d", code)
	}
	st := waitDemoStatus(t, client, ts.URL, started.ID)
	if st.Status != "done" || st.Confirmation == nil {
		t.Fatalf("confirmation status=%s err=%s", st.Status, st.Error)
	}
	waitRunCount(t, client, ts.URL, 1)
	res := st.Confirmation
	if len(res.Groups) != 6 || len(res.Horizon) != 6 || len(res.Grid) != 6 {
		t.Fatalf("groups=%d horizon=%d grid=%d", len(res.Groups), len(res.Horizon), len(res.Grid))
	}
	if len(res.Effects) != 12 {
		t.Fatalf("effects: %d", len(res.Effects))
	}
	for _, e := range res.Effects {
		if e.N != 2 || e.Family == "" || e.PValue < 0 {
			t.Fatalf("bad effect: %+v", e)
		}
		if e.SD >= 1e-4 && e.PAdjusted < e.PValue-1e-12 {
			t.Fatalf("bad effect: %+v", e)
		}
		if e.SD >= 1e-4 && e.CI95LowAdj > e.CI95HighAdj {
			t.Fatalf("adjusted interval inverted: %+v", e)
		}
		if e.SD < 1e-4 && (e.PAdjusted != 0 || e.CI95LowAdj != 0 || e.CI95HighAdj != 0) {
			t.Fatalf("degenerate effect not excluded: %+v", e)
		}
	}
	if len(res.Decisions) != 4 {
		t.Fatalf("decisions: %d", len(res.Decisions))
	}
	for _, d := range res.Decisions {
		if d.Outcome != "supported" && d.Outcome != "unresolved" && d.Outcome != "falsified" {
			t.Fatalf("decision outcome: %+v", d)
		}
	}
	if len(res.MDE) != 4 {
		t.Fatalf("mde families: %d", len(res.MDE))
	}
}

func TestConfirmationSavedAndExported(t *testing.T) {
	ts := newTestServer(t)
	client := ts.Client()
	var started dashboard.DemoStatus
	postJSON(t, client, ts.URL+"/api/eda/confirmation", map[string]any{
		"seeds": 1, "base_seed": 101, "duration_s": 1,
	}, &started)
	waitDemoStatus(t, client, ts.URL, started.ID)
	var latest dashboard.SavedRun
	if code := getJSON(t, client, ts.URL+"/api/eda/confirmation/latest", &latest); code != http.StatusOK {
		t.Fatalf("latest confirmation: %d", code)
	}
	if latest.Kind != dashboard.RunKindConfirmation || latest.Confirmation == nil {
		t.Fatalf("latest payload: %+v", latest)
	}
	resp, err := client.Get(ts.URL + "/api/runs/" + latest.ID + "/confirmation.csv")
	if err != nil {
		t.Fatalf("csv: %v", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if !strings.HasPrefix(string(raw), "family,effect,n,mean_diff") {
		t.Fatalf("csv header: %q", string(raw))
	}
	if !strings.Contains(string(raw), "ci95_low_adj") || !strings.Contains(string(raw), "p_note") {
		t.Fatalf("csv header missing v2 columns: %q", string(raw))
	}
	resp2, err := client.Get(ts.URL + "/api/runs/" + latest.ID + "/confirmation.md")
	if err != nil {
		t.Fatalf("report: %v", err)
	}
	defer resp2.Body.Close()
	body, _ := io.ReadAll(resp2.Body)
	if !strings.Contains(string(body), "Decisions") || !strings.Contains(string(body), "H1") {
		t.Fatalf("report body: %q", string(body))
	}
}
