package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/muhammadbadar1998/als-sim/internal/bio"
	"github.com/muhammadbadar1998/als-sim/internal/dashboard"
	"github.com/muhammadbadar1998/als-sim/internal/engine"
	"github.com/muhammadbadar1998/als-sim/internal/sim"
)

func TestCLIHelpAndVersion(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := runCLI([]string{"help"}, &out, &errBuf); code != 0 {
		t.Fatalf("help exit=%d stderr=%s", code, errBuf.String())
	}
	for _, want := range []string{"serve", "run", "sweep", "confirm", "calibrate", "export"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("help output missing %q: %s", want, out.String())
		}
	}

	out.Reset()
	errBuf.Reset()
	if code := runServe([]string{"-version"}, &out, &errBuf); code != 0 {
		t.Fatalf("-version exit=%d stderr=%s", code, errBuf.String())
	}
	if strings.TrimSpace(out.String()) == "" {
		t.Fatal("-version produced empty output")
	}
}

func TestCLIRunAndCalibrate(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := runCLI([]string{"run", "-preset", "baseline", "-seed", "3", "-duration", "2", "-json"}, &out, &errBuf); code != 0 {
		t.Fatalf("run exit=%d stderr=%s", code, errBuf.String())
	}
	var runResp struct {
		Preset    string           `json:"preset"`
		Seed      int64            `json:"seed"`
		Telemetry engine.Telemetry `json:"telemetry"`
	}
	if err := json.Unmarshal(out.Bytes(), &runResp); err != nil {
		t.Fatalf("decode run JSON: %v\nraw=%s", err, out.String())
	}
	if runResp.Preset != "baseline" || runResp.Seed != 3 || runResp.Telemetry.DistalATP <= 0 {
		t.Fatalf("unexpected run response: %+v", runResp)
	}

	out.Reset()
	errBuf.Reset()
	if code := runCLI([]string{"calibrate", "-seeds", "1", "-duration", "2", "-json"}, &out, &errBuf); code != 0 {
		t.Fatalf("calibrate exit=%d stderr=%s", code, errBuf.String())
	}
	var card sim.CalibrationScorecard
	if err := json.Unmarshal(out.Bytes(), &card); err != nil {
		t.Fatalf("decode calibrate JSON: %v\nraw=%s", err, out.String())
	}
	if card.Total == 0 || len(card.Rows) != card.Total {
		t.Fatalf("unexpected scorecard: total=%d rows=%d", card.Total, len(card.Rows))
	}
}

func TestCLISweepExportAndConfirm(t *testing.T) {
	dataDir := t.TempDir()
	var out, errBuf bytes.Buffer

	if code := runCLI([]string{
		"sweep",
		"-stmn2-steps", "2", "-snph-steps", "2",
		"-duration", "2", "-replicates", "1", "-mito", "50",
		"-data-dir", dataDir, "-json",
	}, &out, &errBuf); code != 0 {
		t.Fatalf("sweep exit=%d stderr=%s", code, errBuf.String())
	}
	var sweepResp struct {
		RunID string          `json:"run_id"`
		Cells []sim.SweepCell `json:"cells"`
	}
	if err := json.Unmarshal(out.Bytes(), &sweepResp); err != nil {
		t.Fatalf("decode sweep JSON: %v\nraw=%s", err, out.String())
	}
	if sweepResp.RunID == "" || len(sweepResp.Cells) != 4 {
		t.Fatalf("unexpected sweep response: %+v", sweepResp)
	}

	bundlePath := filepath.Join(t.TempDir(), "sweep-bundle.zip")
	out.Reset()
	errBuf.Reset()
	if code := runCLI([]string{
		"export", "-run-id", sweepResp.RunID, "-data-dir", dataDir, "-out", bundlePath,
	}, &out, &errBuf); code != 0 {
		t.Fatalf("export exit=%d stderr=%s", code, errBuf.String())
	}
	zipBytes, err := os.ReadFile(bundlePath)
	if err != nil {
		t.Fatalf("read exported zip: %v", err)
	}
	zr, err := zip.NewReader(bytes.NewReader(zipBytes), int64(len(zipBytes)))
	if err != nil {
		t.Fatalf("open exported zip: %v", err)
	}
	found := make(map[string]bool, len(zr.File))
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatalf("open entry %s: %v", f.Name, err)
		}
		n, _ := io.Copy(io.Discard, rc)
		rc.Close()
		if n > 0 {
			found[f.Name] = true
		}
	}
	for _, req := range []string{"manifest.json", "meta.json", "runs.csv", "calibration_snapshot.json", "report.md"} {
		if !found[req] {
			t.Fatalf("exported zip missing or empty %q; found=%v", req, found)
		}
	}

	out.Reset()
	errBuf.Reset()
	if code := runCLI([]string{
		"confirm", "-seeds", "2", "-base-seed", "1001", "-duration", "2", "-data-dir", dataDir, "-json",
	}, &out, &errBuf); code != 0 {
		t.Fatalf("confirm exit=%d stderr=%s", code, errBuf.String())
	}
	var confResp struct {
		RunID        string                        `json:"run_id"`
		Status       string                        `json:"status"`
		Confirmation *dashboard.ConfirmationResult `json:"confirmation"`
	}
	if err := json.Unmarshal(out.Bytes(), &confResp); err != nil {
		t.Fatalf("decode confirm JSON: %v\nraw=%s", err, out.String())
	}
	if confResp.RunID == "" || confResp.Status != "done" || confResp.Confirmation == nil || len(confResp.Confirmation.Decisions) == 0 {
		t.Fatalf("unexpected confirm response: %+v", confResp)
	}
}

func TestCLIRunOverrideScheduleFitAndDiscover(t *testing.T) {
	var out, errBuf bytes.Buffer

	sched := `[{"target_key":"stmn2","mode":"step","time_s":0.5,"value":0.8,"label":"rescue"}]`
	if code := runCLI([]string{
		"run", "-preset", "v7-coupled-healthy", "-seed", "7001", "-duration", "2",
		"-override", "stmn2=0.1", "-override", "snph_anchor=0.22",
		"-schedule-json", sched, "-json",
	}, &out, &errBuf); code != 0 {
		t.Fatalf("run override/schedule exit=%d stderr=%s", code, errBuf.String())
	}
	var runResp struct {
		Preset    string           `json:"preset"`
		Seed      int64            `json:"seed"`
		Telemetry engine.Telemetry `json:"telemetry"`
	}
	if err := json.Unmarshal(out.Bytes(), &runResp); err != nil {
		t.Fatalf("decode run JSON: %v\nraw=%s", err, out.String())
	}
	if runResp.Preset != "v7-coupled-healthy" || runResp.Seed != 7001 || runResp.Telemetry.ActiveSTMN2 < 0.79 {
		t.Fatalf("unexpected scheduled run response: active_stmn2=%.3f preset=%s", runResp.Telemetry.ActiveSTMN2, runResp.Preset)
	}

	out.Reset()
	errBuf.Reset()
	if code := runCLI([]string{"fit", "-seeds", "2", "-duration", "20", "-json"}, &out, &errBuf); code != 0 {
		t.Fatalf("fit exit=%d stderr=%s", code, errBuf.String())
	}
	var fitResp sim.FitResult
	if err := json.Unmarshal(out.Bytes(), &fitResp); err != nil {
		t.Fatalf("decode fit JSON: %v\nraw=%s", err, out.String())
	}
	if fitResp.After.Total != 10 || fitResp.After.Passed != 10 {
		t.Fatalf("expected fit 10/10, got %d/%d", fitResp.After.Passed, fitResp.After.Total)
	}

	runDisc := func() string {
		var dOut, dErr bytes.Buffer
		if code := runCLI([]string{
			"discover", "-preset", "v7-coupled-healthy",
			"-x", "snph_coupled", "-x-min", "0.1", "-x-max", "0.5", "-x-steps", "2",
			"-duration", "2", "-replicates", "2", "-seed", "7001", "-json",
		}, &dOut, &dErr); code != 0 {
			t.Fatalf("discover exit=%d stderr=%s", code, dErr.String())
		}
		return dOut.String()
	}
	raw1 := runDisc()
	raw2 := runDisc()
	var d1, d2 sim.DiscoveryResult
	if err := json.Unmarshal([]byte(raw1), &d1); err != nil {
		t.Fatalf("decode discover JSON 1: %v", err)
	}
	if err := json.Unmarshal([]byte(raw2), &d2); err != nil {
		t.Fatalf("decode discover JSON 2: %v", err)
	}
	if len(d1.Cells) != 2 || len(d2.Cells) != 2 {
		t.Fatalf("unexpected discover cells: %d, %d", len(d1.Cells), len(d2.Cells))
	}
	for i := range d1.Cells {
		if d1.Cells[i].ATPMean != d2.Cells[i].ATPMean || d1.Cells[i].SurvivalFrac != d2.Cells[i].SurvivalFrac {
			t.Fatalf("discover not deterministic at cell %d: %+v vs %+v", i, d1.Cells[i], d2.Cells[i])
		}
	}

	var mdOut, mdErr bytes.Buffer
	if code := runCLI([]string{
		"discover", "-preset", "baseline",
		"-x", "snph_coupled", "-x-min", "0.1", "-x-max", "0.5", "-x-steps", "2",
		"-duration", "1", "-replicates", "1", "-seed", "7001",
	}, &mdOut, &mdErr); code != 0 {
		t.Fatalf("discover markdown exit=%d stderr=%s", code, mdErr.String())
	}
	if !strings.Contains(mdOut.String(), "snph_coupled") && !strings.Contains(mdOut.String(), "ATP") {
		t.Fatalf("unexpected discover markdown: %s", mdOut.String())
	}
}

func TestServeDefaultsToPaused(t *testing.T) {
	cfg := serveRunnerConfig(1, false)
	if cfg.StartPlaying {
		t.Fatalf("expected serve default StartPlaying=false, got true")
	}
	r, err := engine.NewRunner(bio.New(), cfg)
	if err != nil {
		t.Fatalf("new runner: %v", err)
	}
	if ticks := r.Advance(0.5); ticks != 0 {
		t.Fatalf("expected paused runner to advance 0 ticks, got %d", ticks)
	}
	st := r.Status()
	if st.Playing || st.Step != 0 {
		t.Fatalf("expected playing=false step=0, got playing=%v step=%d", st.Playing, st.Step)
	}

	autoCfg := serveRunnerConfig(1, true)
	rAuto, err := engine.NewRunner(bio.New(), autoCfg)
	if err != nil {
		t.Fatalf("new autoplay runner: %v", err)
	}
	if ticks := rAuto.Advance(0.1); ticks == 0 {
		t.Fatalf("expected autoplay runner to advance ticks, got 0")
	}
}
