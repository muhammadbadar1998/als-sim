package dashboard

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/muhammadbadar1998/als-sim/internal/bio"
	"github.com/muhammadbadar1998/als-sim/internal/engine"
	"github.com/muhammadbadar1998/als-sim/internal/logging"
	"github.com/muhammadbadar1998/als-sim/internal/sim"
	"github.com/muhammadbadar1998/als-sim/internal/version"
)

func (s *Server) handleValidationScorecard(w http.ResponseWriter, r *http.Request) {
	raw, err := readAll(r, 1<<20)
	if err != nil && !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var req struct {
		Seeds     int     `json:"seeds"`
		DurationS float64 `json:"duration_s"`
	}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &req); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
	}
	if req.Seeds <= 0 {
		req.Seeds = 3
	}
	if req.DurationS <= 0 {
		req.DurationS = 30
	}
	card, err := sim.EvaluateValidationTargets(s.runner.Params(), req.Seeds, req.DurationS)
	if err != nil {
		s.log.Warn("validation scorecard failed", "component", "dashboard", "event", "validation_scorecard_error",
			"request_id", logging.RequestID(r.Context()), "err", err)
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	s.log.Info("validation scorecard complete", "component", "dashboard", "event", "validation_scorecard",
		"request_id", logging.RequestID(r.Context()), "passed", card.Passed, "deviations", card.Deviations, "total", card.Total)
	writeJSON(w, http.StatusOK, card)
}

func (s *Server) handleRunBundle(w http.ResponseWriter, r *http.Request) {
	store, ok := s.runStore(w)
	if !ok {
		return
	}
	id := r.PathValue("id")
	rec, err := store.Load(id)
	if errors.Is(err, ErrRunNotFound) {
		writeError(w, http.StatusNotFound, err)
		return
	}
	if err != nil {
		s.log.Warn("run bundle load failed", "component", "runs", "event", "run_bundle_error",
			"request_id", logging.RequestID(r.Context()), "run_id", id, "err", err)
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	var buf bytes.Buffer
	if err := WriteRunBundleZIP(&buf, store, rec, s.runner.Params()); err != nil {
		s.log.Warn("run bundle build failed", "component", "runs", "event", "run_bundle_error",
			"request_id", logging.RequestID(r.Context()), "run_id", id, "err", err)
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	s.log.Info("run bundle exported", "component", "runs", "event", "run_bundle_export",
		"request_id", logging.RequestID(r.Context()), "run_id", id, "bytes", buf.Len())
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", id+"-bundle.zip"))
	_, _ = w.Write(buf.Bytes())
}

// WriteRunBundleZIP writes a self-contained reproducibility bundle archive for
// one saved run (manifest, metadata, raw CSV if present, calibration snapshot,
// and Markdown summary) to w.
func WriteRunBundleZIP(w io.Writer, store *RunStore, rec SavedRun, activeParams engine.Params) error {
	zw := zip.NewWriter(w)

	addFile := func(name string, data []byte) error {
		fw, err := zw.Create(name)
		if err != nil {
			return err
		}
		_, err = fw.Write(data)
		return err
	}

	manifest := struct {
		RunID         string         `json:"run_id"`
		Kind          RunKind        `json:"kind"`
		Label         string         `json:"label"`
		Created       string         `json:"created"`
		ExportedAt    string         `json:"exported_at"`
		SchemaVersion int            `json:"schema_version"`
		ContentHash   string         `json:"content_hash"`
		RawHash       string         `json:"raw_hash,omitempty"`
		Version       string         `json:"version"`
		ActiveParams  map[string]any `json:"active_params,omitempty"`
	}{
		RunID:         rec.ID,
		Kind:          rec.Kind,
		Label:         rec.Label,
		Created:       rec.Created,
		ExportedAt:    time.Now().UTC().Format(time.RFC3339),
		SchemaVersion: rec.SchemaVersion,
		ContentHash:   rec.ContentHash,
		RawHash:       rec.RawHash,
		Version:       version.Version,
	}
	if len(activeParams) > 0 {
		paramsMap := make(map[string]any, len(activeParams))
		for k, v := range activeParams {
			paramsMap[k] = v
		}
		manifest.ActiveParams = paramsMap
	}
	manifestBytes, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		_ = zw.Close()
		return err
	}
	if err := addFile("manifest.json", manifestBytes); err != nil {
		_ = zw.Close()
		return err
	}

	metaBytes, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		_ = zw.Close()
		return err
	}
	if err := addFile("meta.json", metaBytes); err != nil {
		_ = zw.Close()
		return err
	}

	if store != nil {
		if rawPath, err := store.RawCSV(rec.ID); err == nil {
			if rawData, err := os.ReadFile(rawPath); err == nil {
				rawName := rec.RawFile
				if rawName == "" {
					rawName = "runs.csv"
				}
				if err := addFile(filepath.Base(rawName), rawData); err != nil {
					_ = zw.Close()
					return err
				}
			}
		}
	}

	targets, _ := bio.ValidationTargets()
	calSnapshot := struct {
		Entries []bio.CalibrationEntry `json:"entries"`
		Targets []bio.ValidationTarget `json:"targets"`
	}{
		Entries: bio.CalibrationEntries(),
		Targets: targets,
	}
	calBytes, err := json.MarshalIndent(calSnapshot, "", "  ")
	if err != nil {
		_ = zw.Close()
		return err
	}
	if err := addFile("calibration_snapshot.json", calBytes); err != nil {
		_ = zw.Close()
		return err
	}

	report := fmt.Sprintf("# ALS Axon Lab Reproducibility Bundle\n\n"+
		"- **Run ID:** `%s`\n"+
		"- **Kind:** `%s`\n"+
		"- **Label:** %s\n"+
		"- **Created:** %s\n"+
		"- **Seed:** %d\n"+
		"- **Schema Version:** %d\n"+
		"- **Content Hash:** `%s`\n"+
		"- **Binary Version:** `%s`\n",
		rec.ID, rec.Kind, rec.Label, rec.Created, rec.Seed, rec.SchemaVersion, rec.ContentHash, version.Version)
	if err := addFile("report.md", []byte(report)); err != nil {
		_ = zw.Close()
		return err
	}

	return zw.Close()
}
