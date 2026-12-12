package dashboard

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/muhammadbadar1998/als-sim/internal/bio"
	"github.com/muhammadbadar1998/als-sim/internal/engine"
	"github.com/muhammadbadar1998/als-sim/internal/logging"
	"github.com/muhammadbadar1998/als-sim/internal/sim"
)

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":       true,
		"version":  Version,
		"uptime_s": time.Since(s.started).Seconds(),
		"clients":  s.hub.Clients(),
	})
}

func (s *Server) handleVersion(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"version": Version,
		"module":  s.runner.ModuleInfo(),
	})
}

func (s *Server) handleState(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.runner.StateView())
}

func (s *Server) handleHistory(w http.ResponseWriter, r *http.Request) {
	limit := queryInt(r, "limit", 1200)
	if limit < 1 {
		limit = 1
	}
	if limit > 4000 {
		limit = 4000
	}
	samples := s.runner.History()
	if len(samples) > limit {
		samples = samples[len(samples)-limit:]
	}
	writeJSON(w, http.StatusOK, map[string]any{"samples": samples})
}

func (s *Server) handleParamsGet(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"module": s.runner.ModuleInfo(),
		"specs":  s.runner.Specs(),
		"values": s.runner.Params(),
	})
}

func (s *Server) handleParamsPost(w http.ResponseWriter, r *http.Request) {
	if s.demoBusy(w, r) {
		return
	}
	p, err := decodeParams(r)
	if err != nil {
		s.log.Warn("params rejected", "component", "http", "event", "param_reject", "request_id", logging.RequestID(r.Context()), "err", err)
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.runner.SetParams(p); err != nil {
		s.log.Warn("params rejected", "component", "http", "event", "param_reject", "request_id", logging.RequestID(r.Context()), "err", err)
		writeError(w, http.StatusBadRequest, err)
		return
	}
	s.log.Info("params applied", "component", "http", "event", "param_apply", "request_id", logging.RequestID(r.Context()), "keys", paramKeyList(p), "count", len(p))
	writeJSON(w, http.StatusOK, map[string]any{
		"status": s.runner.Status(),
		"values": s.runner.Params(),
	})
}

func (s *Server) handlePresetGet(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"version": Version,
		"params":  s.runner.Params(),
		"specs":   s.runner.Specs(),
	})
}

func (s *Server) handlePresetPost(w http.ResponseWriter, r *http.Request) {
	if s.demoBusy(w, r) {
		return
	}
	p, err := decodeParams(r)
	if err != nil {
		s.log.Warn("preset rejected", "component", "http", "event", "param_reject", "request_id", logging.RequestID(r.Context()), "err", err)
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.runner.SetParams(p); err != nil {
		s.log.Warn("preset rejected", "component", "http", "event", "param_reject", "request_id", logging.RequestID(r.Context()), "err", err)
		writeError(w, http.StatusBadRequest, err)
		return
	}
	s.log.Info("preset imported", "component", "http", "event", "preset_import", "request_id", logging.RequestID(r.Context()), "keys", paramKeyList(p), "count", len(p))
	writeJSON(w, http.StatusOK, map[string]any{"params": s.runner.Params()})
}

func (s *Server) handlePresets(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"presets": sim.Presets()})
}

func (s *Server) handlePresetApply(w http.ResponseWriter, r *http.Request) {
	if s.demoBusy(w, r) {
		return
	}
	name := r.PathValue("name")
	preset, ok := sim.PresetByName(name)
	if !ok {
		s.log.Warn("preset not found", "component", "http", "event", "preset_not_found", "request_id", logging.RequestID(r.Context()), "preset", name)
		writeError(w, http.StatusNotFound, fmt.Errorf("unknown preset %q", name))
		return
	}
	if err := s.runner.SetParams(preset.Params()); err != nil {
		s.log.Warn("preset rejected", "component", "http", "event", "preset_reject", "request_id", logging.RequestID(r.Context()), "preset", name, "err", err)
		writeError(w, http.StatusBadRequest, err)
		return
	}
	s.log.Info("preset applied", "component", "http", "event", "preset_apply", "request_id", logging.RequestID(r.Context()), "preset", name)
	writeJSON(w, http.StatusOK, map[string]any{
		"preset": preset.Name,
		"status": s.runner.Status(),
		"values": s.runner.Params(),
	})
}

func (s *Server) handleControl(w http.ResponseWriter, r *http.Request) {
	if s.demoBusy(w, r) {
		return
	}
	var req struct {
		Action  string  `json:"action"`
		Speed   float64 `json:"speed"`
		Seed    int64   `json:"seed"`
		Seconds float64 `json:"seconds"`
	}
	raw, err := readAll(r, 1<<20)
	if err != nil {
		s.log.Warn("control rejected", "component", "http", "event", "control_reject", "request_id", logging.RequestID(r.Context()), "err", err)
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := json.Unmarshal(raw, &req); err != nil {
		s.log.Warn("control rejected", "component", "http", "event", "control_reject", "request_id", logging.RequestID(r.Context()), "err", err)
		writeError(w, http.StatusBadRequest, err)
		return
	}
	switch req.Action {
	case "play":
		s.runner.Play()
	case "pause":
		s.runner.Pause()
	case "step":
		s.runner.Pause()
		secs := req.Seconds
		if secs <= 0 {
			secs = 0.1
		}
		ticks := int(math.Round(secs / 0.01))
		if ticks < 1 {
			ticks = 1
		}
		s.runner.StepTicks(ticks)
	case "reset":
		s.runner.Reset()
	case "speed":
		s.runner.SetSpeed(req.Speed)
	case "seed":
		s.runner.SetSeed(req.Seed)
	default:
		s.log.Warn("control rejected", "component", "http", "event", "control_reject", "request_id", logging.RequestID(r.Context()), "action", req.Action)
		writeError(w, http.StatusBadRequest, fmt.Errorf("unknown action %q", req.Action))
		return
	}
	s.log.Info("control action", "component", "http", "event", "control", "request_id", logging.RequestID(r.Context()), "action", req.Action, "speed", req.Speed, "seed", req.Seed)
	writeJSON(w, http.StatusOK, s.runner.StateView())
}

func (s *Server) handleStream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, fmt.Errorf("streaming unsupported"))
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	ch := s.hub.Subscribe()
	start := time.Now()
	s.log.Info("sse connected", "component", "http", "event", "sse_connect", "request_id", logging.RequestID(r.Context()), "clients", s.hub.Clients())
	defer func() {
		s.log.Info("sse disconnected", "component", "http", "event", "sse_disconnect", "request_id", logging.RequestID(r.Context()), "clients", s.hub.Clients(), "duration_ms", float64(time.Since(start).Microseconds())/1000)
	}()
	defer s.hub.Unsubscribe(ch)

	if err := writeSSE(w, flusher, "hello", map[string]any{"version": Version, "module": s.runner.ModuleInfo()}); err != nil {
		return
	}
	if err := writeSSE(w, flusher, "status", s.runner.Status()); err != nil {
		return
	}
	if err := writeSSE(w, flusher, "telemetry", s.runner.Telemetry()); err != nil {
		return
	}
	for _, f := range s.runner.KymoRecent(300) {
		if err := writeSSE(w, flusher, "kymo", f); err != nil {
			return
		}
	}
	flusher.Flush()

	keepalive := time.NewTicker(15 * time.Second)
	defer keepalive.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case ev, ok := <-ch:
			if !ok {
				return
			}
			if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", ev.Name, ev.Data); err != nil {
				return
			}
			flusher.Flush()
		case <-keepalive.C:
			if _, err := fmt.Fprint(w, ": keepalive\n\n"); err != nil {
				return
			}
			flusher.Flush()
		}
	}
}

func (s *Server) handleKymograph(w http.ResponseWriter, r *http.Request) {
	limit := queryInt(r, "limit", 600)
	if limit < 1 {
		limit = 1
	}
	if limit > 2000 {
		limit = 2000
	}
	frames := s.runner.KymoRecent(limit)
	from := queryInt64(r, "from", -1)
	to := queryInt64(r, "to", -1)
	if from >= 0 || to >= 0 {
		filtered := frames[:0]
		for _, f := range frames {
			if from >= 0 && f.Step < from {
				continue
			}
			if to >= 0 && f.Step > to {
				continue
			}
			filtered = append(filtered, f)
		}
		frames = filtered
	}
	writeJSON(w, http.StatusOK, map[string]any{"frames": frames})
}

func (s *Server) handleWork(w http.ResponseWriter, r *http.Request) {
	bundle := ParseWorkDir(s.cfg.WorkDir)
	for _, name := range WorkNames {
		if doc := bundle.Files[name]; doc.Err != "" {
			s.log.Warn("work document unreadable", "component", "work", "event", "work_read_error", "request_id", logging.RequestID(r.Context()), "document", name, "path", doc.Path, "err", doc.Err)
		}
	}
	writeJSON(w, http.StatusOK, bundle)
}

func (s *Server) handleWorkDoc(w http.ResponseWriter, r *http.Request) {
	name := strings.ToUpper(strings.TrimSpace(r.PathValue("name")))
	allowed := false
	for _, n := range WorkNames {
		if n == name {
			allowed = true
			break
		}
	}
	if !allowed {
		s.log.Warn("work document rejected", "component", "work", "event", "work_read_error", "request_id", logging.RequestID(r.Context()), "document", name)
		writeError(w, http.StatusNotFound, fmt.Errorf("unknown work document %q", name))
		return
	}
	bundle := ParseWorkDir(s.cfg.WorkDir)
	doc, ok := bundle.Files[name]
	if !ok || doc.Err != "" {
		s.log.Warn("work document missing", "component", "work", "event", "work_read_error", "request_id", logging.RequestID(r.Context()), "document", name, "path", doc.Path, "err", doc.Err)
		writeError(w, http.StatusNotFound, fmt.Errorf("work document %q is missing", name))
		return
	}
	writeJSON(w, http.StatusOK, doc)
}

func (s *Server) handleSweepStart(w http.ResponseWriter, r *http.Request) {
	if s.demoBusy(w, r) {
		return
	}
	raw, err := readAll(r, 1<<20)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var cfg sim.SweepConfig
	if err := json.Unmarshal(raw, &cfg); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if cfg.Threshold <= 0 {
		cfg.Threshold = engine.ParamValue(s.runner.Params(), bio.KeyNMJThreshold, sim.SweepDefaultThreshold)
	}
	if cfg.NMJHealthThreshold <= 0 {
		cfg.NMJHealthThreshold = sim.SweepDefaultNMJThreshold
	}
	job := s.sweeps.Start(cfg)
	writeJSON(w, http.StatusAccepted, job.Snapshot())
}

func (s *Server) handleSweepCancel(w http.ResponseWriter, r *http.Request) {
	job, ok := s.sweeps.Get(r.PathValue("id"))
	if !ok {
		s.log.Warn("sweep not found", "component", "sweep", "event", "sweep_not_found", "request_id", logging.RequestID(r.Context()), "sweep_id", r.PathValue("id"))
		writeError(w, http.StatusNotFound, fmt.Errorf("sweep not found"))
		return
	}
	if job.Progress().Status != "running" {
		writeError(w, http.StatusConflict, fmt.Errorf("sweep not running"))
		return
	}
	job.Cancel()
	s.log.Info("sweep cancel requested", "component", "sweep", "event", "sweep_cancel",
		"request_id", logging.RequestID(r.Context()), "sweep_id", job.id)
	writeJSON(w, http.StatusAccepted, job.Snapshot())
}

func (s *Server) handleSweepStatus(w http.ResponseWriter, r *http.Request) {
	job, ok := s.sweeps.Get(r.PathValue("id"))
	if !ok {
		s.log.Warn("sweep not found", "component", "sweep", "event", "sweep_not_found", "request_id", logging.RequestID(r.Context()), "sweep_id", r.PathValue("id"))
		writeError(w, http.StatusNotFound, fmt.Errorf("sweep not found"))
		return
	}
	writeJSON(w, http.StatusOK, job.Snapshot())
}

func (s *Server) handleSweepEvents(w http.ResponseWriter, r *http.Request) {
	job, ok := s.sweeps.Get(r.PathValue("id"))
	if !ok {
		s.log.Warn("sweep not found", "component", "sweep", "event", "sweep_not_found", "request_id", logging.RequestID(r.Context()), "sweep_id", r.PathValue("id"))
		writeError(w, http.StatusNotFound, fmt.Errorf("sweep not found"))
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, fmt.Errorf("streaming unsupported"))
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.WriteHeader(http.StatusOK)

	if err := writeSSE(w, flusher, "progress", job.Progress()); err != nil {
		return
	}
	if job.Progress().Status != "running" {
		return
	}
	ch, unsubscribe := job.Subscribe()
	defer unsubscribe()
	keepalive := time.NewTicker(15 * time.Second)
	defer keepalive.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case ev, ok := <-ch:
			if !ok {
				return
			}
			if err := writeSSE(w, flusher, "progress", ev); err != nil {
				return
			}
			if ev.Status != "running" {
				return
			}
		case <-keepalive.C:
			if _, err := fmt.Fprint(w, ": keepalive\n\n"); err != nil {
				return
			}
			flusher.Flush()
		}
	}
}

func (s *Server) handleSweepCSV(w http.ResponseWriter, r *http.Request) {
	job, ok := s.sweeps.Get(r.PathValue("id"))
	if !ok {
		s.log.Warn("sweep not found", "component", "sweep", "event", "sweep_not_found", "request_id", logging.RequestID(r.Context()), "sweep_id", r.PathValue("id"))
		writeError(w, http.StatusNotFound, fmt.Errorf("sweep not found"))
		return
	}
	if job.Progress().Status != "done" {
		s.log.Warn("sweep export rejected", "component", "sweep", "event", "sweep_export_reject", "request_id", logging.RequestID(r.Context()), "sweep_id", job.id)
		writeError(w, http.StatusConflict, fmt.Errorf("sweep not complete"))
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", job.id+".csv"))
	if err := job.WriteCSV(w); err != nil {
		writeError(w, http.StatusInternalServerError, err)
	}
}

func (s *Server) handleSweepRunsCSV(w http.ResponseWriter, r *http.Request) {
	job, ok := s.sweeps.Get(r.PathValue("id"))
	if !ok {
		s.log.Warn("sweep not found", "component", "sweep", "event", "sweep_not_found", "request_id", logging.RequestID(r.Context()), "sweep_id", r.PathValue("id"))
		writeError(w, http.StatusNotFound, fmt.Errorf("sweep not found"))
		return
	}
	if job.Progress().Status != "done" {
		s.log.Warn("sweep runs export rejected", "component", "sweep", "event", "sweep_runs_export_reject", "request_id", logging.RequestID(r.Context()), "sweep_id", job.id)
		writeError(w, http.StatusConflict, fmt.Errorf("sweep not complete"))
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", job.id+"-runs.csv"))
	if err := job.WriteRunsCSV(w); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	s.log.Info("sweep runs exported", "component", "sweep", "event", "sweep_runs_export",
		"request_id", logging.RequestID(r.Context()), "sweep_id", job.id)
}

func (s *Server) handleCalibration(w http.ResponseWriter, r *http.Request) {
	entries := bio.CalibrationEntries()
	s.log.Info("calibration read", "component", "dashboard", "event", "calibration_read",
		"request_id", logging.RequestID(r.Context()), "entries", len(entries))
	writeJSON(w, http.StatusOK, map[string]any{"entries": entries})
}

func (s *Server) handleValidationTargets(w http.ResponseWriter, r *http.Request) {
	targets, err := bio.ValidationTargets()
	if err != nil {
		s.log.Warn("validation targets failed", "component", "dashboard", "event", "validation_targets_error",
			"request_id", logging.RequestID(r.Context()), "err", err)
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	s.log.Info("validation targets read", "component", "dashboard", "event", "validation_targets_read",
		"request_id", logging.RequestID(r.Context()), "targets", len(targets))
	writeJSON(w, http.StatusOK, map[string]any{"targets": targets})
}

func (s *Server) runStore(w http.ResponseWriter) (*RunStore, bool) {
	if s.runs == nil {
		writeError(w, http.StatusServiceUnavailable, errors.New("run store unavailable"))
		return nil, false
	}
	return s.runs, true
}

func (s *Server) handleRunsList(w http.ResponseWriter, r *http.Request) {
	store, ok := s.runStore(w)
	if !ok {
		return
	}
	runs, err := store.List()
	if err != nil {
		s.log.Warn("runs list failed", "component", "runs", "event", "run_list_error",
			"request_id", logging.RequestID(r.Context()), "err", err)
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"runs": runs})
}

func (s *Server) handleRunGet(w http.ResponseWriter, r *http.Request) {
	store, ok := s.runStore(w)
	if !ok {
		return
	}
	rec, err := store.Load(r.PathValue("id"))
	if errors.Is(err, ErrRunNotFound) {
		writeError(w, http.StatusNotFound, err)
		return
	}
	if err != nil {
		s.log.Warn("run load failed", "component", "runs", "event", "run_load_error",
			"request_id", logging.RequestID(r.Context()), "run_id", r.PathValue("id"), "err", err)
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, rec)
}

func (s *Server) handleRunCSV(w http.ResponseWriter, r *http.Request) {
	store, ok := s.runStore(w)
	if !ok {
		return
	}
	if _, err := store.RawCSV(r.PathValue("id")); err != nil {
		if errors.Is(err, ErrRunNotFound) {
			writeError(w, http.StatusNotFound, err)
			return
		}
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", r.PathValue("id")+"-runs.csv"))
	if err := store.WriteRawCSV(w, r.PathValue("id")); err != nil {
		writeError(w, http.StatusInternalServerError, err)
	}
}

func (s *Server) handleRunDelete(w http.ResponseWriter, r *http.Request) {
	store, ok := s.runStore(w)
	if !ok {
		return
	}
	err := store.Delete(r.PathValue("id"))
	if errors.Is(err, ErrRunNotFound) {
		writeError(w, http.StatusNotFound, err)
		return
	}
	if err != nil {
		s.log.Warn("run delete failed", "component", "runs", "event", "run_delete_error",
			"request_id", logging.RequestID(r.Context()), "run_id", r.PathValue("id"), "err", err)
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleRunReplay(w http.ResponseWriter, r *http.Request) {
	store, ok := s.runStore(w)
	if !ok {
		return
	}
	rec, err := store.Load(r.PathValue("id"))
	if errors.Is(err, ErrRunNotFound) {
		writeError(w, http.StatusNotFound, err)
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	switch rec.Kind {
	case RunKindSweep:
		if rec.Sweep == nil {
			writeError(w, http.StatusUnprocessableEntity, errors.New("saved sweep has no config"))
			return
		}
		job := s.sweeps.Start(rec.Sweep.Config)
		s.log.Info("run replay", "component", "runs", "event", "run_replay",
			"request_id", logging.RequestID(r.Context()), "run_id", rec.ID,
			"kind", string(rec.Kind), "job_id", job.id)
		writeJSON(w, http.StatusAccepted, map[string]any{
			"kind":   string(RunKindSweep),
			"id":     job.id,
			"status": job.Progress().Status,
		})
	case RunKindAblation:
		if len(rec.Steps) == 0 {
			writeError(w, http.StatusUnprocessableEntity, errors.New("saved ablation has no steps"))
			return
		}
		job, err := s.demos.Start(DemoRequest{Label: "ablation", Steps: rec.Steps})
		if errors.Is(err, ErrDemoBusy) {
			writeError(w, http.StatusConflict, err)
			return
		}
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		s.log.Info("run replay", "component", "runs", "event", "run_replay",
			"request_id", logging.RequestID(r.Context()), "run_id", rec.ID,
			"kind", string(rec.Kind), "job_id", job.id)
		writeJSON(w, http.StatusAccepted, map[string]any{
			"kind":   string(RunKindAblation),
			"id":     job.id,
			"status": job.Progress().Status,
		})
	case RunKindComparison:
		if len(rec.Steps) == 0 {
			writeError(w, http.StatusUnprocessableEntity, errors.New("saved comparison has no steps"))
			return
		}
		job, err := s.demos.Start(DemoRequest{Label: "comparison", Steps: rec.Steps})
		if errors.Is(err, ErrDemoBusy) {
			writeError(w, http.StatusConflict, err)
			return
		}
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		s.log.Info("run replay", "component", "runs", "event", "run_replay",
			"request_id", logging.RequestID(r.Context()), "run_id", rec.ID,
			"kind", string(rec.Kind), "job_id", job.id)
		writeJSON(w, http.StatusAccepted, map[string]any{
			"kind":   string(RunKindComparison),
			"id":     job.id,
			"status": job.Progress().Status,
		})
	default:
		writeError(w, http.StatusUnprocessableEntity, fmt.Errorf("unsupported run kind %q", rec.Kind))
	}
}

func (s *Server) demoBusy(w http.ResponseWriter, r *http.Request) bool {
	if !s.demos.Busy() {
		return false
	}
	s.log.Warn("demo run in progress", "component", "demo", "event", "demo_busy",
		"request_id", logging.RequestID(r.Context()), "path", r.URL.Path)
	writeError(w, http.StatusConflict, ErrDemoBusy)
	return true
}

func (s *Server) handleDemoStart(w http.ResponseWriter, r *http.Request) {
	raw, err := readAll(r, 1<<20)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var req DemoRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	job, err := s.demos.Start(req)
	if errors.Is(err, ErrDemoBusy) {
		writeError(w, http.StatusConflict, err)
		return
	}
	if err != nil {
		s.log.Warn("demo rejected", "component", "demo", "event", "demo_reject",
			"request_id", logging.RequestID(r.Context()), "err", err)
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusAccepted, job.Snapshot())
}

func (s *Server) handleDemoStatus(w http.ResponseWriter, r *http.Request) {
	job, ok := s.demos.Get(r.PathValue("id"))
	if !ok {
		s.log.Warn("demo not found", "component", "demo", "event", "demo_not_found",
			"request_id", logging.RequestID(r.Context()), "demo_id", r.PathValue("id"))
		writeError(w, http.StatusNotFound, fmt.Errorf("demo not found"))
		return
	}
	writeJSON(w, http.StatusOK, job.Snapshot())
}

func (s *Server) handleDemoActive(w http.ResponseWriter, _ *http.Request) {
	job, ok := s.demos.Active()
	if !ok {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	writeJSON(w, http.StatusOK, job.Snapshot())
}

func (s *Server) handleDemoEvents(w http.ResponseWriter, r *http.Request) {
	job, ok := s.demos.Get(r.PathValue("id"))
	if !ok {
		s.log.Warn("demo not found", "component", "demo", "event", "demo_not_found",
			"request_id", logging.RequestID(r.Context()), "demo_id", r.PathValue("id"))
		writeError(w, http.StatusNotFound, fmt.Errorf("demo not found"))
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, fmt.Errorf("streaming unsupported"))
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.WriteHeader(http.StatusOK)

	ch, unsubscribe := job.Subscribe()
	defer unsubscribe()
	current := job.Progress()
	if err := writeSSE(w, flusher, "progress", current); err != nil {
		return
	}
	if current.Status != "running" {
		return
	}
	keepalive := time.NewTicker(15 * time.Second)
	defer keepalive.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case ev, ok := <-ch:
			if !ok {
				return
			}
			if err := writeSSE(w, flusher, "progress", ev); err != nil {
				return
			}
			if ev.Status != "running" {
				return
			}
		case <-keepalive.C:
			if _, err := fmt.Fprint(w, ": keepalive\n\n"); err != nil {
				return
			}
			flusher.Flush()
		}
	}
}

func (s *Server) handleDemoCancel(w http.ResponseWriter, r *http.Request) {
	job, ok := s.demos.Get(r.PathValue("id"))
	if !ok {
		s.log.Warn("demo not found", "component", "demo", "event", "demo_not_found",
			"request_id", logging.RequestID(r.Context()), "demo_id", r.PathValue("id"))
		writeError(w, http.StatusNotFound, fmt.Errorf("demo not found"))
		return
	}
	if job.Progress().Status != "running" {
		writeError(w, http.StatusConflict, fmt.Errorf("demo not running"))
		return
	}
	job.Cancel()
	writeJSON(w, http.StatusAccepted, job.Snapshot())
}

func (s *Server) handleEDAAblation(w http.ResponseWriter, r *http.Request) {
	raw, err := readAll(r, 1<<20)
	if err != nil && !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var req struct {
		Seeds     int     `json:"seeds"`
		BaseSeed  int64   `json:"base_seed"`
		DurationS float64 `json:"duration_s"`
	}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &req); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
	}
	job, err := s.demos.Start(AblationRequest(req.Seeds, req.BaseSeed, req.DurationS))
	if errors.Is(err, ErrDemoBusy) {
		writeError(w, http.StatusConflict, err)
		return
	}
	if err != nil {
		s.log.Warn("eda ablation rejected", "component", "demo", "event", "eda_ablation_reject",
			"request_id", logging.RequestID(r.Context()), "err", err)
		writeError(w, http.StatusBadRequest, err)
		return
	}
	s.log.Info("eda ablation started", "component", "demo", "event", "eda_ablation_start",
		"request_id", logging.RequestID(r.Context()), "demo_id", job.id, "steps", len(job.Snapshot().Steps))
	writeJSON(w, http.StatusAccepted, job.Snapshot())
}

func (s *Server) handleSensitivity(w http.ResponseWriter, r *http.Request) {
	raw, err := readAll(r, 1<<20)
	if err != nil && !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var req struct {
		Seeds     int     `json:"seeds"`
		BaseSeed  int64   `json:"base_seed"`
		DurationS float64 `json:"duration_s"`
	}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &req); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
	}
	job, err := s.demos.Start(SensitivityRequest(req.Seeds, req.BaseSeed, req.DurationS))
	if errors.Is(err, ErrDemoBusy) {
		writeError(w, http.StatusConflict, err)
		return
	}
	if err != nil {
		s.log.Warn("sensitivity rejected", "component", "demo", "event", "sensitivity_reject",
			"request_id", logging.RequestID(r.Context()), "err", err)
		writeError(w, http.StatusBadRequest, err)
		return
	}
	s.log.Info("sensitivity started", "component", "demo", "event", "sensitivity_start",
		"request_id", logging.RequestID(r.Context()), "demo_id", job.id, "steps", len(job.Snapshot().Steps))
	writeJSON(w, http.StatusAccepted, job.Snapshot())
}

func (s *Server) handleSensitivityGlobal(w http.ResponseWriter, r *http.Request) {
	raw, err := readAll(r, 1<<20)
	if err != nil && !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var req struct {
		Samples   int     `json:"samples"`
		BaseSeed  int64   `json:"base_seed"`
		DurationS float64 `json:"duration_s"`
	}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &req); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
	}
	job, err := s.demos.Start(GlobalSensitivityRequest(req.Samples, req.BaseSeed, req.DurationS))
	if errors.Is(err, ErrDemoBusy) {
		writeError(w, http.StatusConflict, err)
		return
	}
	if err != nil {
		s.log.Warn("global sensitivity rejected", "component", "demo", "event", "sensitivity_global_reject",
			"request_id", logging.RequestID(r.Context()), "err", err)
		writeError(w, http.StatusBadRequest, err)
		return
	}
	s.log.Info("global sensitivity started", "component", "demo", "event", "sensitivity_global_start",
		"request_id", logging.RequestID(r.Context()), "demo_id", job.id, "steps", len(job.Snapshot().Steps))
	writeJSON(w, http.StatusAccepted, job.Snapshot())
}

func (s *Server) handleSensitivitySobol(w http.ResponseWriter, r *http.Request) {
	raw, err := readAll(r, 1<<20)
	if err != nil && !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var req struct {
		BaseSamples int     `json:"base_samples"`
		BaseSeed    int64   `json:"base_seed"`
		DurationS   float64 `json:"duration_s"`
		Repeats     int     `json:"repeats"`
		Group       string  `json:"group"`
		MaxSteps    int     `json:"max_steps"`
	}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &req); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
	}
	job, err := s.demos.Start(SobolRequestWithBudget(req.BaseSamples, req.BaseSeed, req.DurationS, req.Repeats, req.Group, req.MaxSteps))
	if errors.Is(err, ErrDemoBusy) {
		writeError(w, http.StatusConflict, err)
		return
	}
	if err != nil {
		s.log.Warn("sobol sensitivity rejected", "component", "demo", "event", "sensitivity_sobol_reject",
			"request_id", logging.RequestID(r.Context()), "err", err)
		writeError(w, http.StatusBadRequest, err)
		return
	}
	s.log.Info("sobol sensitivity started", "component", "demo", "event", "sensitivity_sobol_start",
		"request_id", logging.RequestID(r.Context()), "demo_id", job.id, "steps", len(job.Snapshot().Steps))
	writeJSON(w, http.StatusAccepted, job.Snapshot())
}

func (s *Server) handleGlycolysis(w http.ResponseWriter, r *http.Request) {
	raw, err := readAll(r, 1<<20)
	if err != nil && !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var req struct {
		Seeds     int     `json:"seeds"`
		BaseSeed  int64   `json:"base_seed"`
		DurationS float64 `json:"duration_s"`
	}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &req); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
	}
	job, err := s.demos.Start(GlycolysisRequest(req.Seeds, req.BaseSeed, req.DurationS))
	if errors.Is(err, ErrDemoBusy) {
		writeError(w, http.StatusConflict, err)
		return
	}
	if err != nil {
		s.log.Warn("glycolysis rejected", "component", "demo", "event", "glycolysis_reject",
			"request_id", logging.RequestID(r.Context()), "err", err)
		writeError(w, http.StatusBadRequest, err)
		return
	}
	s.log.Info("glycolysis started", "component", "demo", "event", "glycolysis_start",
		"request_id", logging.RequestID(r.Context()), "demo_id", job.id, "steps", len(job.Snapshot().Steps))
	writeJSON(w, http.StatusAccepted, job.Snapshot())
}

func (s *Server) handleGlycolysisLatest(w http.ResponseWriter, r *http.Request) {
	s.handleLatestRunKind(w, r, RunKindGlycolysis)
}

func (s *Server) handleRunGlycolysisCSV(w http.ResponseWriter, r *http.Request) {
	store, ok := s.runStore(w)
	if !ok {
		return
	}
	rec, err := store.Load(r.PathValue("id"))
	if errors.Is(err, ErrRunNotFound) {
		writeError(w, http.StatusNotFound, err)
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if rec.Kind != RunKindGlycolysis || rec.Glycolysis == nil {
		writeError(w, http.StatusConflict, fmt.Errorf("run is not a glycolysis experiment"))
		return
	}
	raw, err := GlycolysisCSV(*rec.Glycolysis)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", rec.ID+"-glycolysis.csv"))
	_, _ = w.Write(raw)
}

func (s *Server) handleRunGlycolysisReport(w http.ResponseWriter, r *http.Request) {
	store, ok := s.runStore(w)
	if !ok {
		return
	}
	rec, err := store.Load(r.PathValue("id"))
	if errors.Is(err, ErrRunNotFound) {
		writeError(w, http.StatusNotFound, err)
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if rec.Kind != RunKindGlycolysis || rec.Glycolysis == nil {
		writeError(w, http.StatusConflict, fmt.Errorf("run is not a glycolysis experiment"))
		return
	}
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", rec.ID+"-glycolysis.md"))
	_, _ = w.Write([]byte(GlycolysisReport(*rec.Glycolysis)))
}

func (s *Server) handleConfirmation(w http.ResponseWriter, r *http.Request) {
	raw, err := readAll(r, 1<<20)
	if err != nil && !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var req struct {
		Seeds     int     `json:"seeds"`
		BaseSeed  int64   `json:"base_seed"`
		DurationS float64 `json:"duration_s"`
	}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &req); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
	}
	job, err := s.demos.Start(ConfirmationRequest(req.Seeds, req.BaseSeed, req.DurationS))
	if errors.Is(err, ErrDemoBusy) {
		writeError(w, http.StatusConflict, err)
		return
	}
	if err != nil {
		s.log.Warn("confirmation rejected", "component", "demo", "event", "confirmation_reject",
			"request_id", logging.RequestID(r.Context()), "err", err)
		writeError(w, http.StatusBadRequest, err)
		return
	}
	s.log.Info("confirmation started", "component", "demo", "event", "confirmation_start",
		"request_id", logging.RequestID(r.Context()), "demo_id", job.id, "steps", len(job.Snapshot().Steps))
	writeJSON(w, http.StatusAccepted, job.Snapshot())
}

func (s *Server) handleConfirmationLatest(w http.ResponseWriter, r *http.Request) {
	s.handleLatestRunKind(w, r, RunKindConfirmation)
}

func (s *Server) handleRunConfirmationCSV(w http.ResponseWriter, r *http.Request) {
	store, ok := s.runStore(w)
	if !ok {
		return
	}
	rec, err := store.Load(r.PathValue("id"))
	if errors.Is(err, ErrRunNotFound) {
		writeError(w, http.StatusNotFound, err)
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if rec.Kind != RunKindConfirmation || rec.Confirmation == nil {
		writeError(w, http.StatusConflict, fmt.Errorf("run is not a confirmation"))
		return
	}
	raw, err := ConfirmationCSV(*rec.Confirmation)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", rec.ID+"-confirmation.csv"))
	_, _ = w.Write(raw)
}

func (s *Server) handleRunConfirmationReport(w http.ResponseWriter, r *http.Request) {
	store, ok := s.runStore(w)
	if !ok {
		return
	}
	rec, err := store.Load(r.PathValue("id"))
	if errors.Is(err, ErrRunNotFound) {
		writeError(w, http.StatusNotFound, err)
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if rec.Kind != RunKindConfirmation || rec.Confirmation == nil {
		writeError(w, http.StatusConflict, fmt.Errorf("run is not a confirmation"))
		return
	}
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", rec.ID+"-confirmation.md"))
	_, _ = w.Write([]byte(ConfirmationReport(*rec.Confirmation)))
}

func (s *Server) handlePCrGrid(w http.ResponseWriter, r *http.Request) {
	raw, err := readAll(r, 1<<20)
	if err != nil && !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var req struct {
		Seeds     int     `json:"seeds"`
		BaseSeed  int64   `json:"base_seed"`
		DurationS float64 `json:"duration_s"`
	}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &req); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
	}
	job, err := s.demos.Start(PCrGridRequest(req.Seeds, req.BaseSeed, req.DurationS))
	if errors.Is(err, ErrDemoBusy) {
		writeError(w, http.StatusConflict, err)
		return
	}
	if err != nil {
		s.log.Warn("pcr grid rejected", "component", "demo", "event", "pcr_grid_reject",
			"request_id", logging.RequestID(r.Context()), "err", err)
		writeError(w, http.StatusBadRequest, err)
		return
	}
	s.log.Info("pcr grid started", "component", "demo", "event", "pcr_grid_start",
		"request_id", logging.RequestID(r.Context()), "demo_id", job.id, "steps", len(job.Snapshot().Steps))
	writeJSON(w, http.StatusAccepted, job.Snapshot())
}

func (s *Server) handleHorizon(w http.ResponseWriter, r *http.Request) {
	raw, err := readAll(r, 1<<20)
	if err != nil && !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var req struct {
		Seeds     int     `json:"seeds"`
		BaseSeed  int64   `json:"base_seed"`
		DurationS float64 `json:"duration_s"`
	}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &req); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
	}
	job, err := s.demos.Start(HorizonRequest(req.Seeds, req.BaseSeed, req.DurationS))
	if errors.Is(err, ErrDemoBusy) {
		writeError(w, http.StatusConflict, err)
		return
	}
	if err != nil {
		s.log.Warn("horizon probe rejected", "component", "demo", "event", "horizon_reject",
			"request_id", logging.RequestID(r.Context()), "err", err)
		writeError(w, http.StatusBadRequest, err)
		return
	}
	s.log.Info("horizon probe started", "component", "demo", "event", "horizon_start",
		"request_id", logging.RequestID(r.Context()), "demo_id", job.id, "steps", len(job.Snapshot().Steps))
	writeJSON(w, http.StatusAccepted, job.Snapshot())
}

func (s *Server) handleScopeGrid(w http.ResponseWriter, r *http.Request) {
	raw, err := readAll(r, 1<<20)
	if err != nil && !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var req struct {
		Stage     string  `json:"stage"`
		Seeds     int     `json:"seeds"`
		BaseSeed  int64   `json:"base_seed"`
		DurationS float64 `json:"duration_s"`
	}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &req); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
	}
	gridReq, err := ScopeGridRequest(req.Stage, req.Seeds, req.BaseSeed, req.DurationS)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	job, err := s.demos.Start(gridReq)
	if errors.Is(err, ErrDemoBusy) {
		writeError(w, http.StatusConflict, err)
		return
	}
	if err != nil {
		s.log.Warn("scope grid rejected", "component", "demo", "event", "scope_grid_reject",
			"request_id", logging.RequestID(r.Context()), "err", err)
		writeError(w, http.StatusBadRequest, err)
		return
	}
	s.log.Info("scope grid started", "component", "demo", "event", "scope_grid_start",
		"request_id", logging.RequestID(r.Context()), "demo_id", job.id, "stage", req.Stage,
		"steps", len(job.Snapshot().Steps))
	writeJSON(w, http.StatusAccepted, job.Snapshot())
}

func (s *Server) handleScopeGridLatest(w http.ResponseWriter, r *http.Request) {
	s.handleLatestRunKind(w, r, RunKindScopeGrid)
}

func (s *Server) handleRunScopeGridCSV(w http.ResponseWriter, r *http.Request) {
	store, ok := s.runStore(w)
	if !ok {
		return
	}
	rec, err := store.Load(r.PathValue("id"))
	if errors.Is(err, ErrRunNotFound) {
		writeError(w, http.StatusNotFound, err)
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if rec.Kind != RunKindScopeGrid || rec.ScopeGrid == nil {
		writeError(w, http.StatusConflict, fmt.Errorf("run is not a scope grid"))
		return
	}
	raw, err := ScopeGridCSV(*rec.ScopeGrid)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", rec.ID+"-scope-grid.csv"))
	_, _ = w.Write(raw)
}

func (s *Server) handleRunScopeGridReport(w http.ResponseWriter, r *http.Request) {
	store, ok := s.runStore(w)
	if !ok {
		return
	}
	rec, err := store.Load(r.PathValue("id"))
	if errors.Is(err, ErrRunNotFound) {
		writeError(w, http.StatusNotFound, err)
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if rec.Kind != RunKindScopeGrid || rec.ScopeGrid == nil {
		writeError(w, http.StatusConflict, fmt.Errorf("run is not a scope grid"))
		return
	}
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", rec.ID+"-scope-grid.md"))
	_, _ = w.Write([]byte(ScopeGridReport(*rec.ScopeGrid)))
}

func (s *Server) handleLatestRunKind(w http.ResponseWriter, r *http.Request, kind RunKind) {
	store, ok := s.runStore(w)
	if !ok {
		return
	}
	rec, found := store.LatestKind(kind)
	if !found {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	writeJSON(w, http.StatusOK, rec)
}

func (s *Server) handlePCrGridLatest(w http.ResponseWriter, r *http.Request) {
	s.handleLatestRunKind(w, r, RunKindPCrGrid)
}

func (s *Server) handleHorizonLatest(w http.ResponseWriter, r *http.Request) {
	s.handleLatestRunKind(w, r, RunKindHorizon)
}

func (s *Server) handleRunPCrGridCSV(w http.ResponseWriter, r *http.Request) {
	store, ok := s.runStore(w)
	if !ok {
		return
	}
	rec, err := store.Load(r.PathValue("id"))
	if errors.Is(err, ErrRunNotFound) {
		writeError(w, http.StatusNotFound, err)
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if rec.Kind != RunKindPCrGrid || rec.PCrGrid == nil {
		writeError(w, http.StatusConflict, fmt.Errorf("run is not a pcr grid"))
		return
	}
	raw, err := PCrGridCSV(*rec.PCrGrid)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", rec.ID+"-pcr-grid.csv"))
	_, _ = w.Write(raw)
}

func (s *Server) handleRunPCrGridReport(w http.ResponseWriter, r *http.Request) {
	store, ok := s.runStore(w)
	if !ok {
		return
	}
	rec, err := store.Load(r.PathValue("id"))
	if errors.Is(err, ErrRunNotFound) {
		writeError(w, http.StatusNotFound, err)
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if rec.Kind != RunKindPCrGrid || rec.PCrGrid == nil {
		writeError(w, http.StatusConflict, fmt.Errorf("run is not a pcr grid"))
		return
	}
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", rec.ID+"-pcr-grid.md"))
	_, _ = w.Write([]byte(PCrGridReport(*rec.PCrGrid)))
}

func (s *Server) handleRunHorizonCSV(w http.ResponseWriter, r *http.Request) {
	store, ok := s.runStore(w)
	if !ok {
		return
	}
	rec, err := store.Load(r.PathValue("id"))
	if errors.Is(err, ErrRunNotFound) {
		writeError(w, http.StatusNotFound, err)
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if rec.Kind != RunKindHorizon || rec.Horizon == nil {
		writeError(w, http.StatusConflict, fmt.Errorf("run is not a horizon probe"))
		return
	}
	raw, err := HorizonCSV(*rec.Horizon)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", rec.ID+"-horizon.csv"))
	_, _ = w.Write(raw)
}

func (s *Server) handleRunHorizonReport(w http.ResponseWriter, r *http.Request) {
	store, ok := s.runStore(w)
	if !ok {
		return
	}
	rec, err := store.Load(r.PathValue("id"))
	if errors.Is(err, ErrRunNotFound) {
		writeError(w, http.StatusNotFound, err)
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if rec.Kind != RunKindHorizon || rec.Horizon == nil {
		writeError(w, http.StatusConflict, fmt.Errorf("run is not a horizon probe"))
		return
	}
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", rec.ID+"-horizon.md"))
	_, _ = w.Write([]byte(HorizonReport(*rec.Horizon)))
}

func (s *Server) handleEDALatest(w http.ResponseWriter, r *http.Request) {
	store, ok := s.runStore(w)
	if !ok {
		return
	}
	rec, found := store.LatestAblation()
	if !found {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	s.log.Info("eda read", "component", "demo", "event", "eda_read",
		"request_id", logging.RequestID(r.Context()), "run_id", rec.ID, "groups", len(rec.EDA.Groups))
	writeJSON(w, http.StatusOK, rec)
}

func (s *Server) handleRunEDACSV(w http.ResponseWriter, r *http.Request) {
	store, ok := s.runStore(w)
	if !ok {
		return
	}
	rec, err := store.Load(r.PathValue("id"))
	if errors.Is(err, ErrRunNotFound) {
		writeError(w, http.StatusNotFound, err)
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if rec.Kind != RunKindAblation || rec.EDA == nil {
		writeError(w, http.StatusConflict, fmt.Errorf("run is not an ablation"))
		return
	}
	raw, err := EDASummaryCSV(*rec.EDA)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", rec.ID+"-eda.csv"))
	_, _ = w.Write(raw)
	s.log.Info("eda summary exported", "component", "demo", "event", "eda_export",
		"request_id", logging.RequestID(r.Context()), "run_id", rec.ID, "format", "csv")
}

func (s *Server) handleRunEDAMarkdown(w http.ResponseWriter, r *http.Request) {
	store, ok := s.runStore(w)
	if !ok {
		return
	}
	rec, err := store.Load(r.PathValue("id"))
	if errors.Is(err, ErrRunNotFound) {
		writeError(w, http.StatusNotFound, err)
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if rec.Kind != RunKindAblation || rec.EDA == nil {
		writeError(w, http.StatusConflict, fmt.Errorf("run is not an ablation"))
		return
	}
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", rec.ID+"-eda.md"))
	_, _ = w.Write([]byte(EDAReport(*rec.EDA)))
	s.log.Info("eda report exported", "component", "demo", "event", "eda_export",
		"request_id", logging.RequestID(r.Context()), "run_id", rec.ID, "format", "markdown")
}

func paramKeyList(p engine.Params) []string {
	keys := make([]string, 0, len(p))
	for k := range p {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func decodeParams(r *http.Request) (engine.Params, error) {
	raw, err := readAll(r, 1<<20)
	if err != nil {
		return nil, err
	}
	var wrap struct {
		Params engine.Params `json:"params"`
	}
	if err := json.Unmarshal(raw, &wrap); err == nil && wrap.Params != nil {
		return wrap.Params, nil
	}
	var direct engine.Params
	if err := json.Unmarshal(raw, &direct); err != nil {
		return nil, err
	}
	return direct, nil
}

func writeSSE(w http.ResponseWriter, f http.Flusher, name string, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", name, data); err != nil {
		return err
	}
	f.Flush()
	return nil
}

func queryInt(r *http.Request, key string, def int) int {
	raw := r.URL.Query().Get(key)
	if raw == "" {
		return def
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return def
	}
	return v
}

func queryInt64(r *http.Request, key string, def int64) int64 {
	raw := r.URL.Query().Get(key)
	if raw == "" {
		return def
	}
	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return def
	}
	return v
}
