package dashboard_test

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/muhammadbadar1998/als-sim/internal/dashboard"
	"github.com/muhammadbadar1998/als-sim/internal/logging"
	"github.com/muhammadbadar1998/als-sim/internal/sim"
)

func sweepFixture() (sim.SweepConfig, sim.SweepResult) {
	cfg := sim.SweepConfig{
		STMN2Min: 0.1, STMN2Max: 0.9, STMN2Steps: 2,
		SNPHMin: 0.1, SNPHMax: 0.9, SNPHSteps: 2,
		DurationS: 120, Seed: 7, MitoCount: 50, Replicates: 2,
	}.Normalize()
	runs := []sim.SweepRun{
		{Cell: 0, Rep: 0, Seed: 7, STMN2: 0.1, SNPH: 0.1, Sample: sim.Sample{DistalATP: 1.2, TrackIntegrity: 0.5, JamDensity: 0.2, NMJHealth: 0.8, DyingBack: 0.1}},
		{Cell: 0, Rep: 1, Seed: 111, STMN2: 0.1, SNPH: 0.1, Sample: sim.Sample{DistalATP: 1.8, TrackIntegrity: 0.6, JamDensity: 0.3, NMJHealth: 0.9, DyingBack: 0.2}},
	}
	cells := []sim.SweepCell{
		{
			STMN2: 0.1, SNPH: 0.1, DistalATP: 1.5, TrackIntegrity: 0.55, JamDensity: 0.25,
			NMJHealth: 0.85, DyingBack: 0.15, Replicates: 2,
			Stats: sim.CellStats{N: 2, DistalATPMean: 1.5, DistalATPSD: 0.4, DistalATPCI95Low: 0.5, DistalATPCI95High: 2.5, SurvivalCount: 1, SurvivalFraction: 0.5},
		},
	}
	boundary := []sim.BoundaryPoint{{SNPH: 0.1, STMN2: 0.1, Found: true, Method: "grid point"}}
	res := sim.SweepResult{
		Config: cfg, Cells: cells, Boundary: boundary,
		Threshold: cfg.Threshold, NMJHealthThreshold: cfg.NMJHealthThreshold, Runs: runs,
	}
	return cfg, res
}

func TestRunStoreSweepLifecycle(t *testing.T) {
	dir := t.TempDir()
	var buf syncBuffer
	store, err := dashboard.NewRunStore(dir, logging.New(&buf, "info", "json"))
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	cfg, res := sweepFixture()
	saved, err := store.SaveSweep("sweep-1", cfg, res)
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	if saved.ID == "" || saved.Kind != dashboard.RunKindSweep {
		t.Fatalf("summary: %+v", saved)
	}
	if saved.Cells != 1 || saved.Runs != 2 {
		t.Fatalf("summary counts: %+v", saved)
	}
	if saved.ContentHash == "" {
		t.Fatal("missing content hash")
	}

	list, err := store.List()
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 1 || list[0].ID != saved.ID {
		t.Fatalf("list: %+v", list)
	}
	rec, err := store.Load(saved.ID)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if rec.Kind != dashboard.RunKindSweep || rec.Sweep == nil {
		t.Fatalf("loaded record: %+v", rec)
	}
	if len(rec.Sweep.Cells) != 1 || len(rec.Sweep.Boundary) != 1 {
		t.Fatalf("loaded sweep: %+v", rec.Sweep)
	}
	if rec.RawRows != 2 || rec.RawHash == "" {
		t.Fatalf("raw metadata: %+v", rec)
	}

	csvPath, err := store.RawCSV(saved.ID)
	if err != nil {
		t.Fatalf("raw csv: %v", err)
	}
	raw, err := os.ReadFile(csvPath)
	if err != nil {
		t.Fatalf("read csv: %v", err)
	}
	if !strings.HasPrefix(string(raw), "cell,rep,seed") {
		t.Fatalf("csv header: %q", string(raw))
	}
	if got := strings.Count(strings.TrimSpace(string(raw)), "\n") + 1; got != 3 {
		t.Fatalf("csv rows: got %d want 3", got)
	}

	if err := store.Delete(saved.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := store.Load(saved.ID); !errors.Is(err, dashboard.ErrRunNotFound) {
		t.Fatalf("load deleted: %v", err)
	}
	list, err = store.List()
	if err != nil {
		t.Fatalf("list after delete: %v", err)
	}
	if len(list) != 0 {
		t.Fatalf("list after delete: %+v", list)
	}
	if !strings.Contains(buf.String(), `"event":"run_saved"`) || !strings.Contains(buf.String(), `"event":"run_delete"`) {
		t.Fatalf("missing run logs: %q", buf.String())
	}
}

func TestRunStoreComparison(t *testing.T) {
	store, err := dashboard.NewRunStore(t.TempDir(), nil)
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	status := dashboard.DemoStatus{
		Label: "comparison",
		Steps: []dashboard.DemoStep{
			{Label: "Healthy", Preset: "baseline", Seed: 1, DurationS: 1, Pace: 0},
			{Label: "ALS-like", Preset: "stmn2-loss-snph-brake", Seed: 1, DurationS: 1, Pace: 0},
		},
		Results: []dashboard.DemoResult{
			{Label: "Healthy", Preset: "baseline", Seed: 1, DistalATP: 2.1, NMJHealth: 0.8, Threshold: 1.5, Verdict: "Survives"},
			{Label: "ALS-like", Preset: "stmn2-loss-snph-brake", Seed: 1, DistalATP: 1.1, NMJHealth: 0.4, Threshold: 1.5, Verdict: "Collapse"},
		},
		Summaries: []dashboard.DemoSummary{{Label: "Healthy", Preset: "baseline", Threshold: 1.5, Stats: sim.CellStats{N: 1, DistalATPMean: 2.1}, Verdict: "Survives"}},
		Paired:    []dashboard.PairedEffect{{Label: "Healthy - ALS-like", N: 1, MeanDiff: 1.0}},
	}
	saved, err := store.SaveDemo("demo-1", status)
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	if saved.Kind != dashboard.RunKindComparison || saved.Cells != 1 || saved.Runs != 2 {
		t.Fatalf("summary: %+v", saved)
	}
	rec, err := store.Load(saved.ID)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if rec.Comparison == nil || len(rec.Comparison.Summaries) != 1 || len(rec.Comparison.Paired) != 1 {
		t.Fatalf("comparison: %+v", rec.Comparison)
	}
	if len(rec.Steps) != 2 {
		t.Fatalf("steps: %+v", rec.Steps)
	}
}

func TestRunStoreCorruptSkipped(t *testing.T) {
	dir := t.TempDir()
	var buf syncBuffer
	store, err := dashboard.NewRunStore(dir, logging.New(&buf, "info", "json"))
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	cfg, res := sweepFixture()
	if _, err := store.SaveSweep("sweep-1", cfg, res); err != nil {
		t.Fatalf("save: %v", err)
	}
	badDir := filepath.Join(dir, "runs", "bad-run")
	if err := os.MkdirAll(badDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(badDir, "meta.json"), []byte("{"), 0o644); err != nil {
		t.Fatalf("write bad meta: %v", err)
	}
	list, err := store.List()
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("list: %+v", list)
	}
	if !strings.Contains(buf.String(), `"event":"run_meta_error"`) {
		t.Fatalf("missing corrupt warning: %q", buf.String())
	}
	if _, err := store.Load("bad-run"); err == nil {
		t.Fatal("corrupt run should not load")
	}
}

func TestRunStoreMigration(t *testing.T) {
	dir := t.TempDir()
	var buf syncBuffer
	store, err := dashboard.NewRunStore(dir, logging.New(&buf, "info", "json"))
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	cfg, res := sweepFixture()
	saved, err := store.SaveSweep("sweep-1", cfg, res)
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	metaPath := filepath.Join(dir, "runs", saved.ID, "meta.json")
	raw, err := os.ReadFile(metaPath)
	if err != nil {
		t.Fatalf("read meta: %v", err)
	}
	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil {
		t.Fatalf("decode meta: %v", err)
	}
	obj["schema_version"] = 0
	delete(obj, "content_hash")
	raw, err = json.Marshal(obj)
	if err != nil {
		t.Fatalf("encode meta: %v", err)
	}
	if err := os.WriteFile(metaPath, raw, 0o644); err != nil {
		t.Fatalf("write meta: %v", err)
	}
	rec, err := store.Load(saved.ID)
	if err != nil {
		t.Fatalf("load migrated: %v", err)
	}
	if rec.SchemaVersion != dashboard.RunSchemaVersion || rec.ContentHash == "" {
		t.Fatalf("migrated record: %+v", rec)
	}
	if !rec.Legacy {
		t.Fatal("migrated v1 record must be marked legacy so the stationary-fraction column renders n/a")
	}
	if !strings.Contains(buf.String(), `"event":"run_migrated"`) {
		t.Fatalf("missing migration log: %q", buf.String())
	}
}

func TestRunStoreRejectsTraversal(t *testing.T) {
	store, err := dashboard.NewRunStore(t.TempDir(), nil)
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	for _, id := range []string{"../x", "..", "a/b", ""} {
		if _, err := store.Load(id); !errors.Is(err, dashboard.ErrRunNotFound) {
			t.Fatalf("load %q: %v", id, err)
		}
		if err := store.Delete(id); !errors.Is(err, dashboard.ErrRunNotFound) {
			t.Fatalf("delete %q: %v", id, err)
		}
	}
}

func TestRunStoreNoTempDirs(t *testing.T) {
	dir := t.TempDir()
	store, err := dashboard.NewRunStore(dir, nil)
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	cfg, res := sweepFixture()
	if _, err := store.SaveSweep("sweep-1", cfg, res); err != nil {
		t.Fatalf("save: %v", err)
	}
	entries, err := os.ReadDir(filepath.Join(dir, "runs"))
	if err != nil {
		t.Fatalf("read runs: %v", err)
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".") {
			t.Fatalf("temporary directory left behind: %s", e.Name())
		}
	}
}

func waitRunCount(t *testing.T, client *http.Client, base string, want int) []dashboard.RunSummary {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for {
		var list struct {
			Runs []dashboard.RunSummary `json:"runs"`
		}
		if code := getJSON(t, client, base+"/api/runs", &list); code != http.StatusOK {
			t.Fatalf("runs list: %d", code)
		}
		if len(list.Runs) >= want {
			return list.Runs
		}
		if time.Now().After(deadline) {
			t.Fatalf("runs: got %d want %d", len(list.Runs), want)
		}
		time.Sleep(25 * time.Millisecond)
	}
}

func waitSweepDone(t *testing.T, client *http.Client, base, id string) {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for {
		var st dashboard.SweepStatus
		if code := getJSON(t, client, base+"/api/sweep/"+id, &st); code != http.StatusOK {
			t.Fatalf("sweep status: %d", code)
		}
		if st.Status == "done" {
			return
		}
		if st.Status == "error" || st.Status == "cancelled" {
			t.Fatalf("sweep ended %s: %s", st.Status, st.Error)
		}
		if time.Now().After(deadline) {
			t.Fatalf("sweep did not finish: %+v", st)
		}
		time.Sleep(25 * time.Millisecond)
	}
}

func TestRunsAPISweep(t *testing.T) {
	ts := newTestServer(t)
	client := ts.Client()
	var started struct {
		ID string `json:"id"`
	}
	if code := postJSON(t, client, ts.URL+"/api/sweep", map[string]any{
		"stmn2_min": 0.2, "stmn2_max": 0.4, "stmn2_steps": 2,
		"snph_min": 0.2, "snph_max": 0.4, "snph_steps": 2,
		"duration_s": 1, "seed": 5, "mito_count": 50, "replicates": 1,
	}, &started); code != http.StatusAccepted {
		t.Fatalf("sweep start: %d", code)
	}
	waitSweepDone(t, client, ts.URL, started.ID)
	runs := waitRunCount(t, client, ts.URL, 1)
	run := runs[0]
	if run.Kind != dashboard.RunKindSweep || run.Cells != 4 || run.Runs != 4 {
		t.Fatalf("summary: %+v", run)
	}

	var rec dashboard.SavedRun
	if code := getJSON(t, client, ts.URL+"/api/runs/"+run.ID, &rec); code != http.StatusOK {
		t.Fatalf("run detail: %d", code)
	}
	if rec.Sweep == nil || len(rec.Sweep.Cells) != 4 {
		t.Fatalf("run detail: %+v", rec)
	}

	resp, err := client.Get(ts.URL + "/api/runs/" + run.ID + "/runs.csv")
	if err != nil {
		t.Fatalf("runs csv: %v", err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("runs csv status: %d", resp.StatusCode)
	}
	if got := strings.Count(strings.TrimSpace(string(body)), "\n") + 1; got != 5 {
		t.Fatalf("runs csv rows: got %d want 5", got)
	}

	var replay struct {
		Kind string `json:"kind"`
		ID   string `json:"id"`
	}
	if code := postJSON(t, client, ts.URL+"/api/runs/"+run.ID+"/replay", map[string]any{}, &replay); code != http.StatusAccepted {
		t.Fatalf("replay: %d", code)
	}
	if replay.Kind != "sweep" || replay.ID == "" {
		t.Fatalf("replay response: %+v", replay)
	}
	waitSweepDone(t, client, ts.URL, replay.ID)
	runs = waitRunCount(t, client, ts.URL, 2)

	req, _ := http.NewRequest(http.MethodDelete, ts.URL+"/api/runs/"+run.ID, nil)
	del, err := client.Do(req)
	if err != nil {
		t.Fatalf("delete: %v", err)
	}
	del.Body.Close()
	if del.StatusCode != http.StatusNoContent {
		t.Fatalf("delete status: %d", del.StatusCode)
	}
	if code := getJSON(t, client, ts.URL+"/api/runs/"+run.ID, nil); code != http.StatusNotFound {
		t.Fatalf("deleted get: %d", code)
	}
	runs = waitRunCount(t, client, ts.URL, 1)
	if runs[0].ID == run.ID {
		t.Fatal("deleted run still listed")
	}
}

func TestRunsAPIComparison(t *testing.T) {
	ts := newTestServer(t)
	client := ts.Client()
	id := startDemo(t, client, ts.URL, map[string]any{
		"label": "comparison",
		"steps": []map[string]any{
			{"label": "Healthy", "preset": "baseline", "seed": 1, "duration_s": 1, "pace": 0},
			{"label": "Healthy", "preset": "baseline", "seed": 2, "duration_s": 1, "pace": 0},
			{"label": "ALS-like", "preset": "stmn2-loss-snph-brake", "seed": 1, "duration_s": 1, "pace": 0},
			{"label": "ALS-like", "preset": "stmn2-loss-snph-brake", "seed": 2, "duration_s": 1, "pace": 0},
		},
	})
	if st := waitDemoStatus(t, client, ts.URL, id); st.Status != "done" {
		t.Fatalf("demo status: %s (%s)", st.Status, st.Error)
	}
	runs := waitRunCount(t, client, ts.URL, 1)
	run := runs[0]
	if run.Kind != dashboard.RunKindComparison || run.Cells != 2 || run.Runs != 4 {
		t.Fatalf("summary: %+v", run)
	}

	var rec dashboard.SavedRun
	if code := getJSON(t, client, ts.URL+"/api/runs/"+run.ID, &rec); code != http.StatusOK {
		t.Fatalf("run detail: %d", code)
	}
	if rec.Comparison == nil || len(rec.Comparison.Summaries) != 2 {
		t.Fatalf("comparison detail: %+v", rec.Comparison)
	}

	var replay struct {
		Kind string `json:"kind"`
		ID   string `json:"id"`
	}
	if code := postJSON(t, client, ts.URL+"/api/runs/"+run.ID+"/replay", map[string]any{}, &replay); code != http.StatusAccepted {
		t.Fatalf("replay: %d", code)
	}
	if replay.Kind != "comparison" || replay.ID == "" {
		t.Fatalf("replay response: %+v", replay)
	}
	if st := waitDemoStatus(t, client, ts.URL, replay.ID); st.Status != "done" {
		t.Fatalf("replay status: %s (%s)", st.Status, st.Error)
	}
	waitRunCount(t, client, ts.URL, 2)
}

func TestRunStoreMigratesV2ScopeGridNil(t *testing.T) {
	dir := t.TempDir()
	var buf syncBuffer
	store, err := dashboard.NewRunStore(dir, logging.New(&buf, "info", "json"))
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	cfg, res := sweepFixture()
	saved, err := store.SaveSweep("sweep-v2", cfg, res)
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	metaPath := filepath.Join(dir, "runs", saved.ID, "meta.json")
	raw, err := os.ReadFile(metaPath)
	if err != nil {
		t.Fatalf("read meta: %v", err)
	}
	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil {
		t.Fatalf("decode meta: %v", err)
	}
	obj["schema_version"] = 2
	delete(obj, "content_hash")
	raw, err = json.Marshal(obj)
	if err != nil {
		t.Fatalf("encode meta: %v", err)
	}
	if err := os.WriteFile(metaPath, raw, 0o644); err != nil {
		t.Fatalf("write meta: %v", err)
	}
	rec, err := store.Load(saved.ID)
	if err != nil {
		t.Fatalf("load migrated: %v", err)
	}
	if rec.SchemaVersion != dashboard.RunSchemaVersion || rec.ScopeGrid != nil {
		t.Fatalf("v2 migration: version=%d scope=%+v", rec.SchemaVersion, rec.ScopeGrid)
	}
}

func TestRunStoreMigratesV3ToV4(t *testing.T) {
	dir := t.TempDir()
	var buf syncBuffer
	store, err := dashboard.NewRunStore(dir, logging.New(&buf, "info", "json"))
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	cfg, res := sweepFixture()
	saved, err := store.SaveSweep("sweep-v3", cfg, res)
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	metaPath := filepath.Join(dir, "runs", saved.ID, "meta.json")
	raw, err := os.ReadFile(metaPath)
	if err != nil {
		t.Fatalf("read meta: %v", err)
	}
	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil {
		t.Fatalf("decode meta: %v", err)
	}
	obj["schema_version"] = 3
	delete(obj, "content_hash")
	raw, err = json.Marshal(obj)
	if err != nil {
		t.Fatalf("encode meta: %v", err)
	}
	if err := os.WriteFile(metaPath, raw, 0o644); err != nil {
		t.Fatalf("write meta: %v", err)
	}
	rec, err := store.Load(saved.ID)
	if err != nil {
		t.Fatalf("load migrated v3: %v", err)
	}
	if rec.SchemaVersion != dashboard.RunSchemaVersion || !rec.Legacy {
		t.Fatalf("v3 migration: version=%d legacy=%v", rec.SchemaVersion, rec.Legacy)
	}
}
