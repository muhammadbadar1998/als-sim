package dashboard_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/muhammadbadar1998/als-sim/internal/dashboard"
	"github.com/muhammadbadar1998/als-sim/internal/engine"
)

func TestV7APIsCargoPerturbScheduleTwinFitDiscovery(t *testing.T) {
	ts := newTestServer(t)
	client := ts.Client()

	// Cargo window & detail.
	var win engine.CargoWindow
	if code := getJSON(t, client, ts.URL+"/api/cargo?x_min=0&x_max=500", &win); code != http.StatusOK {
		t.Fatalf("cargo window status: %d", code)
	}
	if len(win.Cargo) == 0 {
		t.Fatal("expected cargo in window [0, 500]")
	}
	var detail engine.CargoDetail
	if code := getJSON(t, client, ts.URL+"/api/cargo/0", &detail); code != http.StatusOK {
		t.Fatalf("cargo detail status: %d", code)
	}
	if code := getJSON(t, client, ts.URL+"/api/cargo/999999", &detail); code != http.StatusNotFound {
		t.Fatalf("out-of-bounds cargo status: got %d want 404", code)
	}

	// Perturbations: laser sever, tetanic burst, dose.
	var pert map[string]any
	if code := postJSON(t, client, ts.URL+"/api/perturb", map[string]any{
		"action": "laser_sever", "x_min": 400, "x_max": 415,
	}, &pert); code != http.StatusOK {
		t.Fatalf("laser sever status: %d", code)
	}
	if pert["broken"].(float64) <= 0 {
		t.Fatalf("expected broken tracks > 0, got %v", pert["broken"])
	}
	if code := postJSON(t, client, ts.URL+"/api/perturb", map[string]any{
		"action": "tetanic_burst", "intensity": 1.0,
	}, &pert); code != http.StatusOK {
		t.Fatalf("tetanic burst status: %d", code)
	}
	if code := postJSON(t, client, ts.URL+"/api/perturb", map[string]any{
		"action": "dose", "label": "SNPH 0.22", "params": map[string]any{"snph_anchor": 0.22},
	}, &pert); code != http.StatusOK {
		t.Fatalf("dose status: %d", code)
	}

	// Schedule set/get.
	var schedResp struct {
		Events []engine.InterventionEvent `json:"events"`
	}
	if code := postJSON(t, client, ts.URL+"/api/schedule", map[string]any{
		"events": []map[string]any{{
			"target_key": "stmn2", "mode": "ramp", "time_s": 0, "end_time_s": 100, "off_value": 0.8, "value": 0.1, "label": "ramp",
		}},
	}, &schedResp); code != http.StatusOK {
		t.Fatalf("schedule post status: %d", code)
	}
	if len(schedResp.Events) != 1 {
		t.Fatalf("expected 1 scheduled event, got %d", len(schedResp.Events))
	}

	// Twin start/state/stop.
	var tv dashboard.TwinStateView
	if code := postJSON(t, client, ts.URL+"/api/twin/start", map[string]any{
		"preset_a": "stmn2-loss-snph-release", "preset_b": "dual-rescue", "seed": 7, "speed": 4,
	}, &tv); code != http.StatusOK {
		t.Fatalf("twin start status: %d", code)
	}
	if !tv.Active {
		t.Fatal("expected twin active after start")
	}
	if code := getJSON(t, client, ts.URL+"/api/twin/state", &tv); code != http.StatusOK || !tv.Active {
		t.Fatalf("twin state status=%d active=%v", code, tv.Active)
	}
	var stopResp map[string]bool
	if code := postJSON(t, client, ts.URL+"/api/twin/stop", map[string]any{}, &stopResp); code != http.StatusOK {
		t.Fatalf("twin stop status: %d", code)
	}

	// Discovery sweep start/poll/csv.
	var dStarted dashboard.DiscoveryStatus
	if code := postJSON(t, client, ts.URL+"/api/discovery/sweep", map[string]any{
		"axis_x_param":  "snph_coupled",
		"x_min":         0.1,
		"x_max":         0.8,
		"x_steps":       2,
		"base_preset":   "baseline",
		"duration_s":    2,
		"replicates":    2,
		"seed":          5,
		"checkpoints_s": []float64{1, 2},
	}, &dStarted); code != http.StatusAccepted {
		t.Fatalf("discovery start status: %d", code)
	}
	deadline := time.Now().Add(15 * time.Second)
	for {
		var ds dashboard.DiscoveryStatus
		if code := getJSON(t, client, ts.URL+"/api/discovery/"+dStarted.ID, &ds); code != http.StatusOK {
			t.Fatalf("discovery poll status: %d", code)
		}
		if ds.Status == "done" {
			if ds.Result == nil || len(ds.Result.Cells) != 2 {
				t.Fatalf("unexpected discovery result: %+v", ds.Result)
			}
			break
		}
		if ds.Status == "error" || time.Now().After(deadline) {
			t.Fatalf("discovery failed/timeout: %+v", ds)
		}
		time.Sleep(25 * time.Millisecond)
	}
}
