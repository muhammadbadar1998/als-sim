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
