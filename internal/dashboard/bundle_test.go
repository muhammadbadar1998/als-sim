package dashboard_test

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/muhammadbadar1998/als-sim/internal/bio"
	"github.com/muhammadbadar1998/als-sim/internal/dashboard"
	"github.com/muhammadbadar1998/als-sim/internal/engine"
	"github.com/muhammadbadar1998/als-sim/internal/logging"
	"github.com/muhammadbadar1998/als-sim/internal/sim"
)

func TestBundleRoundTrip(t *testing.T) {
	workDir := t.TempDir()
	writeWorkDocs(t, workDir)
	dataDir := t.TempDir()

	var logBuf syncBuffer
	logger := logging.New(&logBuf, "info", "json")
	runner, err := engine.NewRunner(bio.New(), engine.DefaultConfig(5))
	if err != nil {
		t.Fatalf("runner: %v", err)
	}
	srv := dashboard.New(runner, dashboard.Config{WorkDir: workDir, DataDir: dataDir, Logger: logger})
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)

	store, err := dashboard.NewRunStore(dataDir, logger)
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	cfg, res := sweepFixture()
	saved, err := store.SaveSweep("bundle-test", cfg, res)
	if err != nil {
		t.Fatalf("SaveSweep: %v", err)
	}

	resp, err := http.Get(ts.URL + "/api/runs/" + saved.ID + "/bundle.zip")
	if err != nil {
		t.Fatalf("GET bundle: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("bundle status: %d want 200", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.Contains(ct, "application/zip") {
		t.Fatalf("Content-Type: %q", ct)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read bundle: %v", err)
	}

	zr, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		t.Fatalf("open zip: %v", err)
	}
	files := make(map[string][]byte, len(zr.File))
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatalf("open zip entry %s: %v", f.Name, err)
		}
		b, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			t.Fatalf("read zip entry %s: %v", f.Name, err)
		}
		files[f.Name] = b
	}

	for _, req := range []string{"manifest.json", "meta.json", "runs.csv", "calibration_snapshot.json", "report.md"} {
		if len(files[req]) == 0 {
			t.Fatalf("bundle missing or empty %q", req)
		}
	}

	var manifest struct {
		RunID         string `json:"run_id"`
		SchemaVersion int    `json:"schema_version"`
		ContentHash   string `json:"content_hash"`
	}
	if err := json.Unmarshal(files["manifest.json"], &manifest); err != nil {
		t.Fatalf("decode manifest: %v", err)
	}
	if manifest.RunID != saved.ID || manifest.SchemaVersion != dashboard.RunSchemaVersion || manifest.ContentHash != saved.ContentHash {
		t.Fatalf("manifest mismatch: %+v vs saved id=%s hash=%s", manifest, saved.ID, saved.ContentHash)
	}

	// Unknown run ID must 404.
	r404, err := http.Get(ts.URL + "/api/runs/does-not-exist/bundle.zip")
	if err != nil {
		t.Fatalf("GET missing bundle: %v", err)
	}
	r404.Body.Close()
	if r404.StatusCode != http.StatusNotFound {
		t.Fatalf("missing bundle status: %d want 404", r404.StatusCode)
	}

	// Also verify POST /api/validation/scorecard returns evaluated scorecard.
	scResp, err := http.Post(ts.URL+"/api/validation/scorecard", "application/json", strings.NewReader(`{"seeds":1,"duration_s":5}`))
	if err != nil {
		t.Fatalf("POST scorecard: %v", err)
	}
	defer scResp.Body.Close()
	if scResp.StatusCode != http.StatusOK {
		t.Fatalf("scorecard status: %d want 200", scResp.StatusCode)
	}
	var card sim.CalibrationScorecard
	if err := json.NewDecoder(scResp.Body).Decode(&card); err != nil {
		t.Fatalf("decode scorecard: %v", err)
	}
	if card.Total == 0 || len(card.Rows) != card.Total {
		t.Fatalf("empty scorecard: %+v", card)
	}
}
