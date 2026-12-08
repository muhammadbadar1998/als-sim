package dashboard_test

import (
	"net/http"
	"testing"

	"github.com/muhammadbadar1998/als-sim/internal/dashboard"
)

func TestGlycolysisRequestShape(t *testing.T) {
	req := dashboard.GlycolysisRequest(2, 1, 1)
	if req.Label != "glycolysis-2x2" || len(req.Steps) != 16 {
		t.Fatalf("request: label=%q steps=%d", req.Label, len(req.Steps))
	}
	for _, s := range req.Steps {
		if s.Overrides["axon_length"] != 2000 {
			t.Fatalf("parking desert length: %+v", s.Overrides)
		}
	}
}

func TestGlycolysisJob(t *testing.T) {
	ts := newTestServer(t)
	client := ts.Client()
	var started dashboard.DemoStatus
	code := postJSON(t, client, ts.URL+"/api/eda/glycolysis", map[string]any{
		"seeds": 1, "base_seed": 1, "duration_s": 1,
	}, &started)
	if code != http.StatusAccepted {
		t.Fatalf("glycolysis start: %d", code)
	}
	st := waitDemoStatus(t, client, ts.URL, started.ID)
	if st.Status != "done" || st.Glycolysis == nil {
		t.Fatalf("status=%s err=%s", st.Status, st.Error)
	}
	if len(st.Glycolysis.Cells) != 8 || len(st.Glycolysis.Effects) != 8 {
		t.Fatalf("cells=%d effects=%d", len(st.Glycolysis.Cells), len(st.Glycolysis.Effects))
	}
	for _, e := range st.Glycolysis.Effects {
		if e.N != 1 || e.Family != "exploratory" {
			t.Fatalf("effect: %+v", e)
		}
	}
}

func TestGlycolysisSavedAndExported(t *testing.T) {
	ts := newTestServer(t)
	client := ts.Client()
	var started dashboard.DemoStatus
	postJSON(t, client, ts.URL+"/api/eda/glycolysis", map[string]any{
		"seeds": 1, "base_seed": 1, "duration_s": 1,
	}, &started)
	waitDemoStatus(t, client, ts.URL, started.ID)
	var latest dashboard.SavedRun
	if code := getJSON(t, client, ts.URL+"/api/eda/glycolysis/latest", &latest); code != http.StatusOK {
		t.Fatalf("latest: %d", code)
	}
	if latest.Kind != dashboard.RunKindGlycolysis || latest.Glycolysis == nil {
		t.Fatalf("latest: %+v", latest)
	}
	resp, err := client.Get(ts.URL + "/api/runs/" + latest.ID + "/glycolysis.csv")
	if err != nil {
		t.Fatalf("csv: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("csv status: %d", resp.StatusCode)
	}
}
