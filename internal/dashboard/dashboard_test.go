package dashboard_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/muhammadbadar1998/als-sim/internal/bio"
	"github.com/muhammadbadar1998/als-sim/internal/dashboard"
	"github.com/muhammadbadar1998/als-sim/internal/engine"
	"github.com/muhammadbadar1998/als-sim/internal/logging"
	"github.com/muhammadbadar1998/als-sim/internal/sim"
)

type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

func writeWorkDocs(t *testing.T, dir string) {
	t.Helper()
	docs := map[string]string{
		"PLAN": `# Plan

## Milestones

- [x] **M0: Bootstrap.** harness
- [ ] **M1: Dashboard.** views

## Notes

- append only
`,
		"PROGRESS":        "# Progress\n\n- [x] started\n",
		"ISSUES":          "# Issues\n\n- none\n",
		"OPTIMIZATIONS":   "# Optimizations\n\n- none\n",
		"SIMPLIFICATIONS": "# Simplifications\n\n- none\n",
		"ABSTRACTIONS":    "# Abstractions\n\n- none\n",
	}
	for name, body := range docs {
		if err := os.WriteFile(filepath.Join(dir, name+".md"), []byte(body), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
}

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	dir := t.TempDir()
	writeWorkDocs(t, dir)
	runner, err := engine.NewRunner(bio.New(), engine.DefaultConfig(5))
	if err != nil {
		t.Fatalf("runner: %v", err)
	}
	srv := dashboard.New(runner, dashboard.Config{WorkDir: dir, DataDir: t.TempDir()})
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	return ts
}

func getJSON(t *testing.T, client *http.Client, url string, out any) int {
	t.Helper()
	resp, err := client.Get(url)
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}
	defer resp.Body.Close()
	if out != nil && resp.StatusCode < 300 {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			t.Fatalf("decode %s: %v", url, err)
		}
	}
	return resp.StatusCode
}

func postJSON(t *testing.T, client *http.Client, url string, body any, out any) int {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	resp, err := client.Post(url, "application/json", strings.NewReader(string(raw)))
	if err != nil {
		t.Fatalf("POST %s: %v", url, err)
	}
	defer resp.Body.Close()
	if out != nil && resp.StatusCode < 300 {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			t.Fatalf("decode %s: %v", url, err)
		}
	}
	return resp.StatusCode
}

func TestRenderMarkdown(t *testing.T) {
	md := "# Title\n\n- [x] done\n- [ ] open\n\n| a | b |\n|---|---|\n| 1 | 2 |\n\n**bold** `code` [x](https://example.com) <script>alert(1)</script>\n\n[bad](javascript:alert(1))"
	html, boxes, done := dashboard.RenderMarkdown(md)
	if boxes != 2 || done != 1 {
		t.Fatalf("checkbox totals: boxes=%d done=%d", boxes, done)
	}
	for _, want := range []string{
		"<h1>Title</h1>",
		`checked`,
		"<table>",
		"<strong>bold</strong>",
		"<code>code</code>",
		`href="https://example.com"`,
		"&lt;script&gt;",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("rendered HTML missing %q", want)
		}
	}
	if strings.Contains(html, `href="javascript:`) {
		t.Error("unsafe javascript URL was rendered as a link")
	}
}

func TestParseMilestones(t *testing.T) {
	md := "- [x] **M0: Bootstrap.** done\n- [ ] **M1: Views.** open\n- plain item\n"
	ms := dashboard.ParseMilestones(md)
	if len(ms) != 2 {
		t.Fatalf("milestones: got %d want 2", len(ms))
	}
	if ms[0].Title != "M0: Bootstrap." || !ms[0].Done {
		t.Fatalf("first milestone: %+v", ms[0])
	}
	if ms[1].Title != "M1: Views." || ms[1].Done {
		t.Fatalf("second milestone: %+v", ms[1])
	}
}

func TestWorkAPI(t *testing.T) {
	ts := newTestServer(t)
	client := ts.Client()
	var bundle dashboard.WorkBundle
	if code := getJSON(t, client, ts.URL+"/api/work", &bundle); code != http.StatusOK {
		t.Fatalf("work status: %d", code)
	}
	if len(bundle.Files) != 6 {
		t.Fatalf("files: got %d want 6", len(bundle.Files))
	}
	for _, name := range dashboard.WorkNames {
		doc, ok := bundle.Files[name]
		if !ok {
			t.Fatalf("missing doc %q", name)
		}
		if doc.Err != "" {
			t.Fatalf("doc %q error: %s", name, doc.Err)
		}
		if doc.HTML == "" {
			t.Fatalf("doc %q has empty HTML", name)
		}
	}
	if len(bundle.Milestones) != 2 {
		t.Fatalf("milestones: got %d want 2", len(bundle.Milestones))
	}
	if bundle.Files["PLAN"].Checkboxes < 2 || bundle.Files["PLAN"].Done < 1 {
		t.Fatalf("PLAN checkbox totals: %+v", bundle.Files["PLAN"])
	}

	var doc dashboard.WorkDoc
	if code := getJSON(t, client, ts.URL+"/api/work/plan", &doc); code != http.StatusOK {
		t.Fatalf("work doc status: %d", code)
	}
	if doc.Name != "PLAN" {
		t.Fatalf("doc name: %q", doc.Name)
	}
	if code := getJSON(t, client, ts.URL+"/api/work/NOPE", nil); code != http.StatusNotFound {
		t.Fatalf("unknown doc status: %d want 454", code)
	}
}

func TestWorkDirMissing(t *testing.T) {
	runner, err := engine.NewRunner(bio.New(), engine.DefaultConfig(1))
	if err != nil {
		t.Fatalf("runner: %v", err)
	}
	srv := dashboard.New(runner, dashboard.Config{WorkDir: filepath.Join(t.TempDir(), "missing"), DataDir: t.TempDir()})
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	var bundle dashboard.WorkBundle
	if code := getJSON(t, ts.Client(), ts.URL+"/api/work", &bundle); code != http.StatusOK {
		t.Fatalf("work status: %d", code)
	}
	if len(bundle.Files) != 6 {
		t.Fatalf("files: got %d want 6", len(bundle.Files))
	}
	if bundle.Files["PLAN"].Err == "" {
		t.Fatal("missing directory should mark docs with an error")
	}
	if code := getJSON(t, ts.Client(), ts.URL+"/api/work/PLAN", nil); code != http.StatusNotFound {
		t.Fatalf("missing doc status: %d want 454", code)
	}
}

func TestHealthVersionState(t *testing.T) {
	ts := newTestServer(t)
	client := ts.Client()

	var health struct {
		OK      bool   `json:"ok"`
		Version string `json:"version"`
	}
	if code := getJSON(t, client, ts.URL+"/api/health", &health); code != http.StatusOK {
		t.Fatalf("health status: %d", code)
	}
	if !health.OK || health.Version == "" {
		t.Fatalf("health payload: %+v", health)
	}

	var version struct {
		Version string            `json:"version"`
		Module  engine.ModuleInfo `json:"module"`
	}
	if code := getJSON(t, client, ts.URL+"/api/version", &version); code != http.StatusOK {
		t.Fatalf("version status: %d", code)
	}
	if version.Module.ID != engine.ModuleALS {
		t.Fatalf("version module: %+v", version.Module)
	}

	var view engine.StateView
	if code := getJSON(t, client, ts.URL+"/api/state", &view); code != http.StatusOK {
		t.Fatalf("state status: %d", code)
	}
	if view.Status.Module != string(engine.ModuleALS) {
		t.Fatalf("state module: %q", view.Status.Module)
	}
	lanes, bins := view.Status.Geometry.Lanes, view.Status.Geometry.Bins
	if len(view.Codes) != lanes*bins || len(view.Tracks) != lanes*bins {
		t.Fatalf("state grid: codes=%d tracks=%d want %d", len(view.Codes), len(view.Tracks), lanes*bins)
	}
}

func TestParamsAPI(t *testing.T) {
	ts := newTestServer(t)
	client := ts.Client()

	var got struct {
		Specs  []engine.ParamSpec `json:"specs"`
		Values engine.Params      `json:"values"`
	}
	if code := getJSON(t, client, ts.URL+"/api/params", &got); code != http.StatusOK {
		t.Fatalf("params status: %d", code)
	}
	if len(got.Specs) != len(bio.New().ParamSpecs()) {
		t.Fatalf("specs: got %d want %d", len(got.Specs), len(bio.New().ParamSpecs()))
	}

	var applied struct {
		Status engine.StatusView `json:"status"`
		Values engine.Params     `json:"values"`
	}
	code := postJSON(t, client, ts.URL+"/api/params", map[string]any{
		"params": map[string]float64{bio.KeySTMN2: 0.5},
	}, &applied)
	if code != http.StatusOK {
		t.Fatalf("apply status: %d", code)
	}
	if applied.Values[bio.KeySTMN2] != 0.5 {
		t.Fatalf("stmn2 not applied: %v", applied.Values[bio.KeySTMN2])
	}

	if code := postJSON(t, client, ts.URL+"/api/params", map[string]any{
		"params": map[string]float64{bio.KeySTMN2: 2},
	}, nil); code != http.StatusBadRequest {
		t.Fatalf("out of range status: %d want 450", code)
	}
	if code := postJSON(t, client, ts.URL+"/api/params", map[string]any{
		"params": map[string]float64{"bogus": 1},
	}, nil); code != http.StatusBadRequest {
		t.Fatalf("unknown param status: %d want 450", code)
	}
}

func TestRestartParamRebuildsState(t *testing.T) {
	ts := newTestServer(t)
	client := ts.Client()

	var applied struct {
		Status engine.StatusView `json:"status"`
	}
	code := postJSON(t, client, ts.URL+"/api/params", map[string]any{
		"params": map[string]float64{bio.KeyAxonLength: 1500},
	}, &applied)
	if code != http.StatusOK {
		t.Fatalf("apply status: %d", code)
	}
	if applied.Status.Geometry.LengthUM != 1500 {
		t.Fatalf("length: %v want 1500", applied.Status.Geometry.LengthUM)
	}
	if applied.Status.Step != 0 {
		t.Fatalf("restart should reset the step: %d", applied.Status.Step)
	}
}

func TestControlAPI(t *testing.T) {
	ts := newTestServer(t)
	client := ts.Client()

	var view engine.StateView
	if code := postJSON(t, client, ts.URL+"/api/control", map[string]any{"action": "step", "seconds": 0.5}, &view); code != http.StatusOK {
		t.Fatalf("step status: %d", code)
	}
	if view.Status.Step != 50 {
		t.Fatalf("step: got %d want 50", view.Status.Step)
	}

	if code := postJSON(t, client, ts.URL+"/api/control", map[string]any{"action": "pause"}, &view); code != http.StatusOK {
		t.Fatalf("pause status: %d", code)
	}
	if view.Status.Playing {
		t.Fatal("pause did not stop playback")
	}

	if code := postJSON(t, client, ts.URL+"/api/control", map[string]any{"action": "speed", "speed": 3}, &view); code != http.StatusOK {
		t.Fatalf("speed status: %d", code)
	}
	if view.Status.Speed != 3 {
		t.Fatalf("speed: got %v want 3", view.Status.Speed)
	}

	if code := postJSON(t, client, ts.URL+"/api/control", map[string]any{"action": "seed", "seed": 99}, &view); code != http.StatusOK {
		t.Fatalf("seed status: %d", code)
	}
	if view.Status.Seed != 99 || view.Status.Step != 0 {
		t.Fatalf("seed reset: seed=%d step=%d", view.Status.Seed, view.Status.Step)
	}

	if code := postJSON(t, client, ts.URL+"/api/control", map[string]any{"action": "nope"}, nil); code != http.StatusBadRequest {
		t.Fatalf("unknown action: %d want 450", code)
	}
}

func TestPresetAPI(t *testing.T) {
	ts := newTestServer(t)
	client := ts.Client()

	var preset struct {
		Version string             `json:"version"`
		Params  engine.Params      `json:"params"`
		Specs   []engine.ParamSpec `json:"specs"`
	}
	if code := getJSON(t, client, ts.URL+"/api/preset", &preset); code != http.StatusOK {
		t.Fatalf("preset status: %d", code)
	}
	if preset.Version == "" || len(preset.Specs) != len(bio.New().ParamSpecs()) {
		t.Fatalf("preset payload: %+v", preset)
	}

	if code := postJSON(t, client, ts.URL+"/api/preset", map[string]any{
		"params": map[string]float64{bio.KeySNPHAnchor: 0.9},
	}, nil); code != http.StatusOK {
		t.Fatalf("preset post status: %d", code)
	}
}

func TestStreamSSE(t *testing.T) {
	ts := newTestServer(t)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, ts.URL+"/api/stream", nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	resp, err := ts.Client().Do(req)
	if err != nil {
		t.Fatalf("stream: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("stream status: %d", resp.StatusCode)
	}

	reader := bufio.NewReader(resp.Body)
	var sb strings.Builder
	for {
		line, err := reader.ReadString('\n')
		sb.WriteString(line)
		text := sb.String()
		if strings.Contains(text, "event: telemetry") && strings.Contains(text, "event: kymo") {
			break
		}
		if err != nil {
			break
		}
	}
	text := sb.String()
	for _, want := range []string{"event: status", "event: telemetry", "event: kymo"} {
		if !strings.Contains(text, want) {
			t.Errorf("stream missing %q; got %q", want, text)
		}
	}
}

func TestKymographAPI(t *testing.T) {
	ts := newTestServer(t)
	var payload struct {
		Frames []engine.KymoFrame `json:"frames"`
	}
	if code := getJSON(t, ts.Client(), ts.URL+"/api/kymograph?limit=5", &payload); code != http.StatusOK {
		t.Fatalf("kymograph status: %d", code)
	}
	if len(payload.Frames) == 0 {
		t.Fatal("kymograph returned no frames")
	}
	if len(payload.Frames) > 5 {
		t.Fatalf("limit ignored: %d frames", len(payload.Frames))
	}
}

func TestHistoryAPI(t *testing.T) {
	ts := newTestServer(t)
	var payload struct {
		Samples []engine.Telemetry `json:"samples"`
	}
	if code := getJSON(t, ts.Client(), ts.URL+"/api/history?limit=5", &payload); code != http.StatusOK {
		t.Fatalf("history status: %d", code)
	}
	if len(payload.Samples) == 0 {
		t.Fatal("history returned no samples")
	}
	if len(payload.Samples) > 5 {
		t.Fatalf("history limit ignored: %d", len(payload.Samples))
	}
	last := payload.Samples[len(payload.Samples)-1]
	if last.Step < 0 {
		t.Fatalf("history step: %d", last.Step)
	}
}

func TestSweepLifecycle(t *testing.T) {
	ts := newTestServer(t)
	client := ts.Client()

	var started struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}
	code := postJSON(t, client, ts.URL+"/api/sweep", map[string]any{
		"stmn2_min": 0.3, "stmn2_max": 0.5, "stmn2_steps": 2,
		"snph_min": 0.3, "snph_max": 0.5, "snph_steps": 2,
		"duration_s": 1, "seed": 5, "mito_count": 50, "replicates": 2,
	}, &started)
	if code != http.StatusAccepted {
		t.Fatalf("sweep start: %d", code)
	}
	if started.ID == "" {
		t.Fatal("sweep returned no id")
	}
	if code := postJSON(t, client, ts.URL+"/api/sweep", map[string]any{
		"stmn2_steps": "not-an-int",
	}, nil); code != http.StatusBadRequest {
		t.Fatalf("malformed sweep body: %d want 450", code)
	}

	var job struct {
		ID     string `json:"id"`
		Status string `json:"status"`
		Done   int    `json:"done"`
		Total  int    `json:"total"`
		Result *struct {
			Cells []struct {
				STMN2     float64 `json:"stmn2"`
				SNPH      float64 `json:"snph"`
				DistalATP float64 `json:"distal_atp"`
				Stats     struct {
					N                 int     `json:"n"`
					DistalATPCI95Low  float64 `json:"distal_atp_ci95_low"`
					DistalATPCI95High float64 `json:"distal_atp_ci95_high"`
					SurvivalCount     int     `json:"survival_count"`
					SurvivalFraction  float64 `json:"survival_fraction"`
				} `json:"stats"`
			} `json:"cells"`
		} `json:"result"`
	}
	done := false
	for i := 0; i < 100; i++ {
		if code := getJSON(t, client, ts.URL+"/api/sweep/"+started.ID, &job); code != http.StatusOK {
			t.Fatalf("sweep status: %d", code)
		}
		if job.Status == "done" {
			done = true
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if !done {
		t.Fatalf("sweep did not finish: %+v", job)
	}
	if job.Result == nil || len(job.Result.Cells) != 4 {
		t.Fatalf("sweep result cells: %+v", job.Result)
	}
	for _, c := range job.Result.Cells {
		if c.DistalATP < 0 {
			t.Fatalf("negative distal ATP: %+v", c)
		}
		if c.Stats.N != 2 {
			t.Fatalf("cell stats n: got %d want 2", c.Stats.N)
		}
		if c.Stats.DistalATPCI95Low > c.DistalATP || c.Stats.DistalATPCI95High < c.DistalATP {
			t.Fatalf("ci does not contain mean: %+v", c)
		}
		if c.Stats.SurvivalCount < 0 || c.Stats.SurvivalCount > c.Stats.N {
			t.Fatalf("survival count out of range: %+v", c.Stats)
		}
		if c.Stats.SurvivalFraction < 0 || c.Stats.SurvivalFraction > 1 {
			t.Fatalf("survival fraction out of range: %+v", c.Stats)
		}
	}

	resp, err := client.Get(ts.URL + "/api/sweep/" + started.ID + "/export.csv")
	if err != nil {
		t.Fatalf("csv: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("csv status: %d", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("csv read: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(body)), "\n")
	if len(lines) != 5 {
		t.Fatalf("csv rows: got %d want 5", len(lines))
	}
	if !strings.HasPrefix(lines[0], "stmn2,snph,n,distal_atp") {
		t.Fatalf("csv header: %q", lines[0])
	}
	if !strings.Contains(lines[0], "survival_fraction") {
		t.Fatalf("csv header missing survival: %q", lines[0])
	}

	runsResp, err := client.Get(ts.URL + "/api/sweep/" + started.ID + "/runs.csv")
	if err != nil {
		t.Fatalf("runs csv: %v", err)
	}
	defer runsResp.Body.Close()
	if runsResp.StatusCode != http.StatusOK {
		t.Fatalf("runs csv status: %d", runsResp.StatusCode)
	}
	runsBody, err := io.ReadAll(runsResp.Body)
	if err != nil {
		t.Fatalf("runs csv read: %v", err)
	}
	runsLines := strings.Split(strings.TrimSpace(string(runsBody)), "\n")
	if len(runsLines) != 9 {
		t.Fatalf("runs csv rows: got %d want 9", len(runsLines))
	}
	if !strings.HasPrefix(runsLines[0], "cell,rep,seed") {
		t.Fatalf("runs csv header: %q", runsLines[0])
	}

	if code := getJSON(t, client, ts.URL+"/api/sweep/missing", nil); code != http.StatusNotFound {
		t.Fatalf("missing sweep: %d want 454", code)
	}
	if code := getJSON(t, client, ts.URL+"/api/sweep/missing/export.csv", nil); code != http.StatusNotFound {
		t.Fatalf("missing csv: %d want 454", code)
	}
}

func TestSweepCancel(t *testing.T) {
	ts := newTestServer(t)
	client := ts.Client()

	var started struct {
		ID string `json:"id"`
	}
	if code := postJSON(t, client, ts.URL+"/api/sweep", map[string]any{
		"stmn2_min": 0.2, "stmn2_max": 0.8, "stmn2_steps": 5,
		"snph_min": 0.2, "snph_max": 0.8, "snph_steps": 5,
		"duration_s": 600, "seed": 5, "mito_count": 50, "replicates": 1,
	}, &started); code != http.StatusAccepted {
		t.Fatalf("sweep start: %d", code)
	}
	if started.ID == "" {
		t.Fatal("sweep returned no id")
	}
	if code := postJSON(t, client, ts.URL+"/api/sweep/"+started.ID+"/cancel", map[string]any{}, nil); code != http.StatusAccepted {
		t.Fatalf("sweep cancel: %d want 202", code)
	}

	var job struct {
		Status string `json:"status"`
		Done   int    `json:"done"`
		Total  int    `json:"total"`
	}
	deadline := time.Now().Add(20 * time.Second)
	for {
		if code := getJSON(t, client, ts.URL+"/api/sweep/"+started.ID, &job); code != http.StatusOK {
			t.Fatalf("sweep status: %d", code)
		}
		if job.Status == "cancelled" {
			break
		}
		if job.Status == "done" {
			t.Fatalf("sweep finished before cancel: %+v", job)
		}
		if time.Now().After(deadline) {
			t.Fatalf("sweep did not cancel: %+v", job)
		}
		time.Sleep(50 * time.Millisecond)
	}

	if code := postJSON(t, client, ts.URL+"/api/sweep/"+started.ID+"/cancel", map[string]any{}, nil); code != http.StatusConflict {
		t.Fatalf("second cancel: %d want 459", code)
	}
	resp, err := client.Get(ts.URL + "/api/sweep/" + started.ID + "/export.csv")
	if err != nil {
		t.Fatalf("cancelled csv: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("cancelled csv status: %d want 459", resp.StatusCode)
	}
}

func TestCalibrationAPI(t *testing.T) {
	ts := newTestServer(t)
	var cal struct {
		Entries []struct {
			Key       string `json:"key"`
			Label     string `json:"label"`
			Source    string `json:"source"`
			HasRange  bool   `json:"has_range"`
			Validated bool   `json:"validated"`
		} `json:"entries"`
	}
	if code := getJSON(t, ts.Client(), ts.URL+"/api/calibration", &cal); code != http.StatusOK {
		t.Fatalf("calibration status: %d", code)
	}
	specs := (&bio.Module{}).ParamSpecs()
	if len(cal.Entries) != len(specs) {
		t.Fatalf("calibration entries: got %d want %d", len(cal.Entries), len(specs))
	}
	for _, e := range cal.Entries {
		if e.Key == "" || e.Label == "" || e.Source == "" {
			t.Fatalf("calibration entry missing fields: %+v", e)
		}
		if e.Validated {
			t.Fatalf("calibration entry claims validation: %+v", e)
		}
	}
}

func TestPresetsAPI(t *testing.T) {
	ts := newTestServer(t)
	client := ts.Client()

	var list struct {
		Presets []struct {
			Name        string             `json:"name"`
			Label       string             `json:"label"`
			Description string             `json:"description"`
			Overrides   map[string]float64 `json:"overrides"`
		} `json:"presets"`
	}
	if code := getJSON(t, client, ts.URL+"/api/presets", &list); code != http.StatusOK {
		t.Fatalf("presets status: %d", code)
	}
	if len(list.Presets) < 7 {
		t.Fatalf("presets: got %d want at least 7", len(list.Presets))
	}
	for _, p := range list.Presets {
		if p.Name == "" || p.Label == "" || p.Description == "" {
			t.Fatalf("preset metadata missing: %+v", p)
		}
	}

	var applied struct {
		Preset string            `json:"preset"`
		Status engine.StatusView `json:"status"`
		Values engine.Params     `json:"values"`
	}
	if code := postJSON(t, client, ts.URL+"/api/presets/dual-rescue", map[string]any{}, &applied); code != http.StatusOK {
		t.Fatalf("apply preset status: %d", code)
	}
	if applied.Preset != "dual-rescue" {
		t.Fatalf("preset echo: %q", applied.Preset)
	}
	if applied.Values[bio.KeySTMN2] != 0.80 {
		t.Fatalf("stmn2 not applied: %v", applied.Values[bio.KeySTMN2])
	}

	if code := postJSON(t, client, ts.URL+"/api/params", map[string]any{
		"params": map[string]float64{bio.KeySTMN2: 0.5},
	}, nil); code != http.StatusOK {
		t.Fatalf("param change status: %d", code)
	}
	var reset struct {
		Values engine.Params `json:"values"`
	}
	if code := postJSON(t, client, ts.URL+"/api/presets/baseline", map[string]any{}, &reset); code != http.StatusOK {
		t.Fatalf("baseline status: %d", code)
	}
	if reset.Values[bio.KeySTMN2] != 0.35 {
		t.Fatalf("baseline did not reset stmn2: %v", reset.Values[bio.KeySTMN2])
	}

	if code := postJSON(t, client, ts.URL+"/api/presets/nope", map[string]any{}, nil); code != http.StatusNotFound {
		t.Fatalf("unknown preset status: %d want 454", code)
	}
}

func TestHubDropsOnSlowClient(t *testing.T) {
	h := dashboard.NewHub()
	ch := h.Subscribe()
	if h.Clients() != 1 {
		t.Fatalf("clients: got %d want 1", h.Clients())
	}
	for i := 0; i < 300; i++ {
		h.Publish("metric", i)
	}
	if got := len(ch); got != 128 {
		t.Fatalf("slow client buffer: got %d want 128 (events should drop, not block)", got)
	}
	h.Unsubscribe(ch)
	if h.Clients() != 0 {
		t.Fatalf("clients after unsubscribe: %d", h.Clients())
	}
	h.Publish("metric", 1)
}

func TestHTTPLogging(t *testing.T) {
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
		Logger:  logging.New(&buf, "debug", "json"),
	})
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	resp, err := ts.Client().Get(ts.URL + "/api/health")
	if err != nil {
		t.Fatalf("health: %v", err)
	}
	if resp.Header.Get("X-Request-ID") == "" {
		t.Fatal("response missing X-Request-ID header")
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	resp.Body.Close()

	deadline := time.Now().Add(2 * time.Second)
	for {
		found := false
		lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
		for _, line := range lines {
			var event map[string]any
			if json.Unmarshal([]byte(line), &event) != nil {
				continue
			}
			if event["event"] == "http_request" && event["status"] == float64(http.StatusOK) && event["request_id"] != "" {
				found = true
				break
			}
		}
		if found {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("no http_request event logged; buffer=%q", buf.String())
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestSweepManagerLogs(t *testing.T) {
	var buf syncBuffer
	mgr := dashboard.NewSweepManager(nil, logging.New(&buf, "info", "json"))
	job := mgr.Start(sim.SweepConfig{
		STMN2Min: 0.3, STMN2Max: 0.5, STMN2Steps: 2,
		SNPHMin: 0.3, SNPHMax: 0.5, SNPHSteps: 2,
		DurationS: 1, Seed: 5, MitoCount: 50,
	})

	deadline := time.Now().Add(5 * time.Second)
	for {
		text := buf.String()
		if job.Progress().Status == "done" &&
			strings.Contains(text, `"event":"sweep_start"`) &&
			strings.Contains(text, `"event":"sweep_done"`) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("sweep logs missing; status=%s buffer=%q", job.Progress().Status, text)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestValidationTargetsAPI(t *testing.T) {
	ts := newTestServer(t)
	var out struct {
		Targets []bio.ValidationTarget `json:"targets"`
	}
	if code := getJSON(t, ts.Client(), ts.URL+"/api/validation", &out); code != http.StatusOK {
		t.Fatalf("validation targets status: %d", code)
	}
	if len(out.Targets) < 9 {
		t.Fatalf("validation targets: %d", len(out.Targets))
	}
	for _, target := range out.Targets {
		if target.ID == "" || target.Phenotype == "" || target.Unit == "" || target.Source == "" {
			t.Fatalf("incomplete validation target: %+v", target)
		}
	}
}

func TestStateViewIncludesSpatialProfile(t *testing.T) {
	ts := newTestServer(t)
	var out struct {
		Profile engine.SpatialProfile `json:"profile"`
	}
	if code := getJSON(t, ts.Client(), ts.URL+"/api/state", &out); code != http.StatusOK {
		t.Fatalf("state status: %d", code)
	}
	if out.Profile.Bins <= 0 || len(out.Profile.ATP) != out.Profile.Bins {
		t.Fatalf("missing or mismatched spatial profile: bins=%d len=%d", out.Profile.Bins, len(out.Profile.ATP))
	}
}

func TestEmbeddedStaticModules(t *testing.T) {
	ts := newTestServer(t)
	client := ts.Client()

	resp, err := client.Get(ts.URL + "/")
	if err != nil {
		t.Fatalf("GET /: %v", err)
	}
	bodyBytes, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		t.Fatalf("read /: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET / status: %d", resp.StatusCode)
	}
	body := string(bodyBytes)
	if !strings.Contains(body, `type="module" src="/static/js/main.js"`) {
		t.Fatalf("GET / missing module script /static/js/main.js")
	}
	if strings.Contains(body, "/static/app.js") {
		t.Fatalf("GET / still references legacy /static/app.js")
	}

	modules := []string{
		"main.js", "state.js", "theme.js", "shortcuts.js",
		"live.js", "demo.js", "params.js", "sweep.js",
		"validation.js", "explore.js", "runs.js", "guide.js",
		"microscope.js", "discovery.js", "academy.js",
	}
	for _, mod := range modules {
		r, err := client.Get(ts.URL + "/static/js/" + mod)
		if err != nil {
			t.Fatalf("GET /static/js/%s: %v", mod, err)
		}
		r.Body.Close()
		if r.StatusCode != http.StatusOK {
			t.Fatalf("GET /static/js/%s status: %d", mod, r.StatusCode)
		}
		if ct := r.Header.Get("Content-Type"); !strings.Contains(ct, "javascript") {
			t.Fatalf("GET /static/js/%s Content-Type = %q, want javascript", mod, ct)
		}
	}
}
