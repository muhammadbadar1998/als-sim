package dashboard_test

import (
	"bufio"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/muhammadbadar1998/als-sim/internal/bio"
	"github.com/muhammadbadar1998/als-sim/internal/dashboard"
	"github.com/muhammadbadar1998/als-sim/internal/engine"
	"github.com/muhammadbadar1998/als-sim/internal/logging"
)

func startDemo(t *testing.T, client *http.Client, base string, body map[string]any) string {
	t.Helper()
	var started dashboard.DemoStatus
	if code := postJSON(t, client, base+"/api/demo", body, &started); code != http.StatusAccepted {
		t.Fatalf("demo start: %d", code)
	}
	if started.ID == "" {
		t.Fatal("demo start returned no id")
	}
	return started.ID
}

func waitDemoStatus(t *testing.T, client *http.Client, base, id string) dashboard.DemoStatus {
	t.Helper()
	deadline := time.Now().Add(60 * time.Second)
	for {
		var st dashboard.DemoStatus
		if code := getJSON(t, client, base+"/api/demo/"+id, &st); code != http.StatusOK {
			t.Fatalf("demo status: %d", code)
		}
		switch st.Status {
		case "done", "error", "cancelled":
			return st
		}
		if time.Now().After(deadline) {
			t.Fatalf("demo did not finish: %+v", st)
		}
		time.Sleep(25 * time.Millisecond)
	}
}

func TestDemoLifecycle(t *testing.T) {
	ts := newTestServer(t)
	client := ts.Client()

	id := startDemo(t, client, ts.URL, map[string]any{
		"label": "lifecycle",
		"steps": []map[string]any{{
			"label": "Healthy", "preset": "baseline", "seed": 3, "duration_s": 1, "pace": 0,
		}},
	})
	st := waitDemoStatus(t, client, ts.URL, id)
	if st.Status != "done" {
		t.Fatalf("demo status: %s (%s)", st.Status, st.Error)
	}
	if st.Done != 1 || st.Total != 1 {
		t.Fatalf("demo progress: done=%d total=%d", st.Done, st.Total)
	}
	if len(st.Results) != 1 {
		t.Fatalf("results: got %d want 1", len(st.Results))
	}
	r := st.Results[0]
	if r.Label != "Healthy" || r.Preset != "baseline" || r.Seed != 3 {
		t.Fatalf("result metadata: %+v", r)
	}
	if r.Verdict != "Survives" && r.Verdict != "Collapse" {
		t.Fatalf("verdict: %q", r.Verdict)
	}
	if r.Threshold != 1.5 {
		t.Fatalf("threshold: %v", r.Threshold)
	}
	if r.DistalATP < 0 || r.NMJHealth < 0 {
		t.Fatalf("negative telemetry: %+v", r)
	}

	var view engine.StateView
	if code := getJSON(t, client, ts.URL+"/api/state", &view); code != http.StatusOK {
		t.Fatalf("state status: %d", code)
	}
	if view.Status.Playing {
		t.Fatal("demo left the runner playing")
	}
	if view.Status.Seed != 3 {
		t.Fatalf("seed: got %d want 3", view.Status.Seed)
	}
	if view.Status.Step != 100 {
		t.Fatalf("step: got %d want 100", view.Status.Step)
	}
}

func TestDemoSummaries(t *testing.T) {
	ts := newTestServer(t)
	client := ts.Client()
	steps := []map[string]any{}
	for _, seed := range []int{1, 2, 3} {
		steps = append(steps,
			map[string]any{"label": "Healthy", "preset": "baseline", "seed": seed, "duration_s": 1, "pace": 0},
			map[string]any{"label": "ALS-like", "preset": "stmn2-loss-snph-brake", "seed": seed, "duration_s": 1, "pace": 0},
		)
	}
	id := startDemo(t, client, ts.URL, map[string]any{"label": "comparison", "steps": steps})
	st := waitDemoStatus(t, client, ts.URL, id)
	if st.Status != "done" {
		t.Fatalf("status: %s (%s)", st.Status, st.Error)
	}
	if len(st.Summaries) != 2 {
		t.Fatalf("summaries: got %d want 2", len(st.Summaries))
	}
	for _, s := range st.Summaries {
		if s.Stats.N != 3 {
			t.Fatalf("summary n: got %d want 3", s.Stats.N)
		}
		if s.Stats.DistalATPCI95Low > s.Stats.DistalATPMean || s.Stats.DistalATPCI95High < s.Stats.DistalATPMean {
			t.Fatalf("summary ci does not contain mean: %+v", s.Stats)
		}
		if s.Verdict != "Survives" && s.Verdict != "Collapse" {
			t.Fatalf("summary verdict: %q", s.Verdict)
		}
	}
	if len(st.Paired) != 1 {
		t.Fatalf("paired effects: got %d want 1", len(st.Paired))
	}
	p := st.Paired[0]
	if p.N != 3 {
		t.Fatalf("paired n: got %d want 3", p.N)
	}
	if p.CIDiffLow > p.CIDiffHigh {
		t.Fatalf("paired ci inverted: %+v", p)
	}
	if p.PositiveFraction < 0 || p.PositiveFraction > 1 {
		t.Fatalf("positive fraction out of range: %+v", p)
	}
}

func TestDemoSummariesIncludeDualMinusRelease(t *testing.T) {
	ts := newTestServer(t)
	client := ts.Client()
	presets := []struct {
		label  string
		preset string
	}{
		{"Healthy", "baseline"},
		{"ALS-like", "stmn2-loss-snph-brake"},
		{"Release the brake", "stmn2-loss-snph-release"},
		{"Dual rescue", "dual-rescue"},
	}
	steps := []map[string]any{}
	for _, seed := range []int{1, 2} {
		for _, p := range presets {
			steps = append(steps, map[string]any{"label": p.label, "preset": p.preset, "seed": seed, "duration_s": 1, "pace": 0})
		}
	}
	id := startDemo(t, client, ts.URL, map[string]any{"label": "comparison", "steps": steps})
	st := waitDemoStatus(t, client, ts.URL, id)
	if st.Status != "done" {
		t.Fatalf("status: %s (%s)", st.Status, st.Error)
	}
	var got *dashboard.PairedEffect
	for i := range st.Paired {
		if st.Paired[i].Label == "Dual rescue - Release the brake" {
			got = &st.Paired[i]
			break
		}
	}
	if got == nil {
		t.Fatalf("dual-minus-release pair missing: %+v", st.Paired)
	}
	if got.A != "dual-rescue" || got.B != "stmn2-loss-snph-release" {
		t.Fatalf("pair operands: got %q - %q", got.A, got.B)
	}
	if got.N != 2 {
		t.Fatalf("pair n: got %d want 2", got.N)
	}
	var dualMean, releaseMean float64
	for _, s := range st.Summaries {
		switch s.Preset {
		case "dual-rescue":
			dualMean = s.Stats.DistalATPMean
		case "stmn2-loss-snph-release":
			releaseMean = s.Stats.DistalATPMean
		}
	}
	want := dualMean - releaseMean
	if diff := got.MeanDiff - want; diff > 1e-9 || diff < -1e-9 {
		t.Fatalf("pair mean diff: got %v want %v", got.MeanDiff, want)
	}
}

func TestDemoRejectsBadRequests(t *testing.T) {
	ts := newTestServer(t)
	client := ts.Client()

	if code := postJSON(t, client, ts.URL+"/api/demo", map[string]any{"steps": []any{}}, nil); code != http.StatusBadRequest {
		t.Fatalf("empty steps: %d want 400", code)
	}
	if code := postJSON(t, client, ts.URL+"/api/demo", map[string]any{
		"steps": []map[string]any{{"preset": "not-a-preset"}},
	}, nil); code != http.StatusBadRequest {
		t.Fatalf("unknown preset: %d want 400", code)
	}
	if code := getJSON(t, client, ts.URL+"/api/demo/missing", nil); code != http.StatusNotFound {
		t.Fatalf("missing demo: %d want 404", code)
	}
}

func TestDemoGuardAndCancel(t *testing.T) {
	ts := newTestServer(t)
	client := ts.Client()

	id := startDemo(t, client, ts.URL, map[string]any{
		"steps": []map[string]any{{
			"label": "Long", "preset": "baseline", "seed": 1, "duration_s": 4, "pace": 1,
		}},
	})
	t.Cleanup(func() {
		_ = postJSON(t, client, ts.URL+"/api/demo/"+id+"/cancel", map[string]any{}, nil)
	})

	guardCases := []struct {
		path string
		body map[string]any
	}{
		{"/api/control", map[string]any{"action": "pause"}},
		{"/api/params", map[string]any{"params": map[string]float64{bio.KeySTMN2: 0.5}}},
		{"/api/presets/baseline", map[string]any{}},
		{"/api/sweep", map[string]any{"duration_s": 1}},
	}
	for _, c := range guardCases {
		if code := postJSON(t, client, ts.URL+c.path, c.body, nil); code != http.StatusConflict {
			t.Fatalf("%s during demo: %d want 409", c.path, code)
		}
	}

	if code := postJSON(t, client, ts.URL+"/api/demo/"+id+"/cancel", map[string]any{}, nil); code != http.StatusAccepted {
		t.Fatalf("cancel status: %d want 202", code)
	}
	st := waitDemoStatus(t, client, ts.URL, id)
	if st.Status != "cancelled" {
		t.Fatalf("status after cancel: %s", st.Status)
	}

	var view engine.StateView
	if code := postJSON(t, client, ts.URL+"/api/control", map[string]any{"action": "pause"}, &view); code != http.StatusOK {
		t.Fatalf("control after cancel: %d want 200", code)
	}
	if view.Status.Playing {
		t.Fatal("runner playing after cancel")
	}
}

func TestDemoCancel(t *testing.T) {
	ts := newTestServer(t)
	client := ts.Client()

	id := startDemo(t, client, ts.URL, map[string]any{
		"steps": []map[string]any{{
			"label": "Long", "preset": "baseline", "seed": 2, "duration_s": 8, "pace": 1,
		}},
	})
	if code := postJSON(t, client, ts.URL+"/api/demo/"+id+"/cancel", map[string]any{}, nil); code != http.StatusAccepted {
		t.Fatalf("cancel status: %d want 202", code)
	}
	st := waitDemoStatus(t, client, ts.URL, id)
	if st.Status != "cancelled" {
		t.Fatalf("status: %s", st.Status)
	}
	if st.Done < 0 || st.Done > st.Total {
		t.Fatalf("done out of range: %d/%d", st.Done, st.Total)
	}
}

func TestDemoLogs(t *testing.T) {
	dir := t.TempDir()
	writeWorkDocs(t, dir)
	runner, err := engine.NewRunner(bio.New(), engine.DefaultConfig(1))
	if err != nil {
		t.Fatalf("runner: %v", err)
	}
	var buf syncBuffer
	srv := dashboard.New(runner, dashboard.Config{
		WorkDir: dir,
		DataDir: t.TempDir(),
		Logger:  logging.New(&buf, "info", "json"),
	})
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	id := startDemo(t, ts.Client(), ts.URL, map[string]any{
		"steps": []map[string]any{{
			"preset": "baseline", "seed": 1, "duration_s": 1, "pace": 0,
		}},
	})
	if st := waitDemoStatus(t, ts.Client(), ts.URL, id); st.Status != "done" {
		t.Fatalf("status: %s", st.Status)
	}

	deadline := time.Now().Add(3 * time.Second)
	for {
		text := buf.String()
		if strings.Contains(text, `"event":"demo_start"`) &&
			strings.Contains(text, `"event":"demo_progress"`) &&
			strings.Contains(text, `"event":"demo_done"`) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("demo logs missing; buffer=%q", text)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestDemoSSE(t *testing.T) {
	ts := newTestServer(t)
	client := ts.Client()

	id := startDemo(t, client, ts.URL, map[string]any{
		"steps": []map[string]any{{
			"preset": "baseline", "seed": 1, "duration_s": 2, "pace": 1,
		}},
	})
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, ts.URL+"/api/demo/"+id+"/events", nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("demo events: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("demo events status: %d", resp.StatusCode)
	}

	reader := bufio.NewReader(resp.Body)
	var sb strings.Builder
	for {
		line, err := reader.ReadString('\n')
		sb.WriteString(line)
		text := sb.String()
		if strings.Contains(text, `"status":"done"`) {
			break
		}
		if err != nil {
			break
		}
	}
	text := sb.String()
	if !strings.Contains(text, "event: progress") {
		t.Fatalf("demo stream missing progress event: %q", text)
	}
	if !strings.Contains(text, `"status":"done"`) {
		t.Fatalf("demo stream missing done frame: %q", text)
	}
}

func TestDemoActive(t *testing.T) {
	ts := newTestServer(t)
	client := ts.Client()

	resp, err := client.Get(ts.URL + "/api/demo/active")
	if err != nil {
		t.Fatalf("active: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("idle active status: %d want 204", resp.StatusCode)
	}

	id := startDemo(t, client, ts.URL, map[string]any{
		"steps": []map[string]any{{
			"preset": "baseline", "seed": 1, "duration_s": 3, "pace": 1,
		}},
	})
	t.Cleanup(func() {
		_ = postJSON(t, client, ts.URL+"/api/demo/"+id+"/cancel", map[string]any{}, nil)
	})
	var active dashboard.DemoStatus
	if code := getJSON(t, client, ts.URL+"/api/demo/active", &active); code != http.StatusOK {
		t.Fatalf("active status: %d", code)
	}
	if active.ID != id {
		t.Fatalf("active id: %q want %q", active.ID, id)
	}
}

func TestDemoSavedBeforeDoneStatus(t *testing.T) {
	store, err := dashboard.NewRunStore(t.TempDir(), logging.Discard())
	if err != nil {
		t.Fatalf("run store: %v", err)
	}
	runner, err := engine.NewRunner(bio.New(), engine.DefaultConfig(1))
	if err != nil {
		t.Fatalf("runner: %v", err)
	}
	mgr := dashboard.NewDemoManager(store, runner, logging.Discard())
	t.Cleanup(func() {
		_ = mgr.Shutdown(context.Background())
	})
	job, err := mgr.Start(dashboard.DemoRequest{
		Label: "comparison",
		Steps: []dashboard.DemoStep{
			{Label: "Healthy", Preset: "baseline", Seed: 1, DurationS: 1, Pace: 0},
			{Label: "ALS-like", Preset: "stmn2-loss-snph-brake", Seed: 1, DurationS: 1, Pace: 0},
		},
	})
	if err != nil {
		t.Fatalf("start demo: %v", err)
	}
	deadline := time.Now().Add(60 * time.Second)
	for {
		st := job.Snapshot()
		if st.Status == "done" {
			runs, err := store.List()
			if err != nil {
				t.Fatalf("list runs: %v", err)
			}
			if len(runs) != 1 {
				t.Fatalf("saved runs immediately at status=done: got %d want 1", len(runs))
			}
			return
		}
		if st.Status == "error" || st.Status == "cancelled" {
			t.Fatalf("unexpected demo status %s: %s", st.Status, st.Error)
		}
		if time.Now().After(deadline) {
			t.Fatalf("demo timed out: %+v", st)
		}
	}
}
