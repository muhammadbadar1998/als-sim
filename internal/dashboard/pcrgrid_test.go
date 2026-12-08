package dashboard_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/muhammadbadar1998/als-sim/internal/dashboard"
)

func TestPCrGridRequestShape(t *testing.T) {
	req := dashboard.PCrGridRequest(2, 1, 1)
	if req.Label != "pcr-grid" || len(req.Steps) != 96 {
		t.Fatalf("grid request: label=%q steps=%d", req.Label, len(req.Steps))
	}
	hreq := dashboard.HorizonRequest(2, 1, 1)
	if hreq.Label != "horizon" || len(hreq.Steps) != 12 {
		t.Fatalf("horizon request: label=%q steps=%d", hreq.Label, len(hreq.Steps))
	}
}

func TestPCrGridJob(t *testing.T) {
	ts := newTestServer(t)
	client := ts.Client()
	var started dashboard.DemoStatus
	code := postJSON(t, client, ts.URL+"/api/eda/pcr-grid", map[string]any{
		"seeds": 1, "base_seed": 1, "duration_s": 1,
	}, &started)
	if code != http.StatusAccepted {
		t.Fatalf("grid start: %d", code)
	}
	st := waitDemoStatus(t, client, ts.URL, started.ID)
	if st.Status != "done" || st.PCrGrid == nil {
		t.Fatalf("grid status=%s err=%s", st.Status, st.Error)
	}
	if len(st.PCrGrid.Cells) != 48 {
		t.Fatalf("grid cells: %d", len(st.PCrGrid.Cells))
	}
	for _, c := range st.PCrGrid.Cells {
		if c.Stats.N != 1 || c.ATP.P10 > c.ATP.P50 || c.ATP.P50 > c.ATP.P90 {
			t.Fatalf("bad cell: %+v", c)
		}
	}
}

func TestHorizonJob(t *testing.T) {
	ts := newTestServer(t)
	client := ts.Client()
	var started dashboard.DemoStatus
	code := postJSON(t, client, ts.URL+"/api/eda/horizon", map[string]any{
		"seeds": 1, "base_seed": 1, "duration_s": 1,
	}, &started)
	if code != http.StatusAccepted {
		t.Fatalf("horizon start: %d", code)
	}
	st := waitDemoStatus(t, client, ts.URL, started.ID)
	if st.Status != "done" || st.Horizon == nil {
		t.Fatalf("horizon status=%s err=%s", st.Status, st.Error)
	}
	if len(st.Horizon.Cells) != 6 {
		t.Fatalf("horizon cells: %d", len(st.Horizon.Cells))
	}
}

func TestPCrGridSavedAndExported(t *testing.T) {
	ts := newTestServer(t)
	client := ts.Client()
	var started dashboard.DemoStatus
	postJSON(t, client, ts.URL+"/api/eda/pcr-grid", map[string]any{
		"seeds": 1, "base_seed": 1, "duration_s": 1,
	}, &started)
	waitDemoStatus(t, client, ts.URL, started.ID)
	var latest dashboard.SavedRun
	code := getJSON(t, client, ts.URL+"/api/eda/pcr-grid/latest", &latest)
	if code != http.StatusOK || latest.Kind != dashboard.RunKindPCrGrid {
		t.Fatalf("latest grid: %d %+v", code, latest)
	}
	resp, err := client.Get(ts.URL + "/api/runs/" + latest.ID + "/pcr-grid.csv")
	if err != nil {
		t.Fatalf("csv: %v", err)
	}
	defer resp.Body.Close()
	buf := make([]byte, 200)
	n, _ := resp.Body.Read(buf)
	if !strings.HasPrefix(string(buf[:n]), "capacity,shuttle_rate,scenario") {
		t.Fatalf("csv header: %q", string(buf[:n]))
	}
	resp2, err := client.Get(ts.URL + "/api/runs/" + latest.ID + "/pcr-grid.md")
	if err != nil {
		t.Fatalf("report: %v", err)
	}
	defer resp2.Body.Close()
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("report status: %d", resp2.StatusCode)
	}
}
