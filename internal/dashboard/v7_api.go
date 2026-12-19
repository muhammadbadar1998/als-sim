package dashboard

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/muhammadbadar1998/als-sim/internal/engine"
	"github.com/muhammadbadar1998/als-sim/internal/logging"
	"github.com/muhammadbadar1998/als-sim/internal/sim"
)

func (s *Server) handleCargoWindow(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	xMin := parseFloat32(q.Get("x_min"), 0)
	xMax := parseFloat32(q.Get("x_max"), xMin+200)
	win := s.runner.CargoWindow(xMin, xMax)
	writeJSON(w, http.StatusOK, win)
}

func (s *Server) handleCargoDetail(w http.ResponseWriter, r *http.Request) {
	idx, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid cargo id"))
		return
	}
	detail, ok := s.runner.CargoDetail(idx)
	if !ok {
		writeError(w, http.StatusNotFound, fmt.Errorf("cargo %d not found", idx))
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

func (s *Server) handlePerturb(w http.ResponseWriter, r *http.Request) {
	raw, err := readAll(r, 1<<16)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var req struct {
		Action    string        `json:"action"`
		XMin      float32       `json:"x_min"`
		XMax      float32       `json:"x_max"`
		Intensity float32       `json:"intensity"`
		Label     string        `json:"label"`
		Params    engine.Params `json:"params"`
	}
	if err := json.Unmarshal(raw, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var marker engine.EventMarker
	broken := 0
	switch req.Action {
	case "laser_sever":
		broken, err = s.runner.LaserSever(req.XMin, req.XMax)
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		label := req.Label
		if label == "" {
			label = fmt.Sprintf("Laser sever %.0f-%.0f um", req.XMin, req.XMax)
		}
		marker = s.runner.AddMarker(label, "laser")
	case "tetanic_burst":
		if req.Intensity <= 0 {
			req.Intensity = 1.0
		}
		if err := s.runner.TetanicBurst(req.Intensity); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		label := req.Label
		if label == "" {
			label = fmt.Sprintf("Tetanic burst (%.1fx)", req.Intensity)
		}
		marker = s.runner.AddMarker(label, "tetanus")
	case "dose":
		if len(req.Params) == 0 {
			writeError(w, http.StatusBadRequest, errors.New("dose requires params"))
			return
		}
		if err := s.runner.SetParams(req.Params); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		label := req.Label
		if label == "" {
			label = "Dose applied"
		}
		marker = s.runner.AddMarker(label, "dose")
	default:
		writeError(w, http.StatusBadRequest, fmt.Errorf("unknown perturb action %q", req.Action))
		return
	}
	s.log.Info("perturbation applied",
		"component", "runner",
		"event", "perturb_apply",
		"request_id", logging.RequestID(r.Context()),
		"action", req.Action,
		"label", marker.Label,
		"broken", broken,
	)
	s.hub.Publish("marker", marker)
	s.publish()
	writeJSON(w, http.StatusOK, map[string]any{
		"marker":    marker,
		"broken":    broken,
		"status":    s.runner.Status(),
		"telemetry": s.runner.Telemetry(),
		"values":    s.runner.Params(),
	})
}

func (s *Server) handleScheduleGet(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"events": s.runner.Schedule(),
	})
}

func (s *Server) handleSchedulePost(w http.ResponseWriter, r *http.Request) {
	raw, err := readAll(r, 1<<18)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var req struct {
		Events []engine.InterventionEvent `json:"events"`
	}
	if err := json.Unmarshal(raw, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.runner.SetSchedule(req.Events); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	s.log.Info("schedule updated",
		"component", "runner",
		"event", "schedule_update",
		"request_id", logging.RequestID(r.Context()),
		"count", len(req.Events),
	)
	writeJSON(w, http.StatusOK, map[string]any{
		"events": s.runner.Schedule(),
	})
}

func (s *Server) handleTwinStart(w http.ResponseWriter, r *http.Request) {
	raw, err := readAll(r, 1<<16)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var req struct {
		PresetA    string        `json:"preset_a"`
		PresetB    string        `json:"preset_b"`
		OverridesA engine.Params `json:"overrides_a"`
		OverridesB engine.Params `json:"overrides_b"`
		Seed       int64         `json:"seed"`
		Speed      float64       `json:"speed"`
	}
	if err := json.Unmarshal(raw, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if req.PresetA == "" {
		req.PresetA = "stmn2-loss-snph-release"
	}
	if req.PresetB == "" {
		req.PresetB = "dual-rescue"
	}
	view, err := s.twin.Start(req.PresetA, req.PresetB, req.OverridesA, req.OverridesB, req.Seed, req.Speed)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	s.log.Info("twin started",
		"component", "runner",
		"event", "twin_start",
		"request_id", logging.RequestID(r.Context()),
		"preset_a", req.PresetA,
		"preset_b", req.PresetB,
		"seed", req.Seed,
	)
	writeJSON(w, http.StatusOK, view)
}

func (s *Server) handleTwinStop(w http.ResponseWriter, r *http.Request) {
	s.twin.Stop()
	s.log.Info("twin stopped", "component", "runner", "event", "twin_stop",
		"request_id", logging.RequestID(r.Context()))
	writeJSON(w, http.StatusOK, map[string]bool{"active": false})
}

func (s *Server) handleTwinState(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.twin.State())
}

func (s *Server) handleValidationFit(w http.ResponseWriter, r *http.Request) {
	raw, _ := readAll(r, 1<<16)
	var req struct {
		Seeds     int     `json:"seeds"`
		DurationS float64 `json:"duration_s"`
		Apply     bool    `json:"apply"`
	}
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &req)
	}
	if req.Seeds <= 0 {
		req.Seeds = 2
	}
	if req.DurationS <= 0 {
		req.DurationS = 20
	}
	res, err := sim.FitCalibrationTargets(s.runner.Params(), req.Seeds, req.DurationS)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if req.Apply {
		if err := s.runner.SetParams(res.Params); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		s.publish()
	}
	s.log.Info("validation auto-fit",
		"component", "runner",
		"event", "validation_fit",
		"request_id", logging.RequestID(r.Context()),
		"before_passed", res.Before.Passed,
		"after_passed", res.After.Passed,
		"applied", req.Apply,
	)
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleDiscoveryStart(w http.ResponseWriter, r *http.Request) {
	raw, err := readAll(r, 1<<18)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var cfg sim.DiscoveryConfig
	if err := json.Unmarshal(raw, &cfg); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	job := s.discovery.Start(cfg)
	writeJSON(w, http.StatusAccepted, job.Snapshot())
}

func (s *Server) handleDiscoveryStatus(w http.ResponseWriter, r *http.Request) {
	job, ok := s.discovery.Get(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, errors.New("discovery job not found"))
		return
	}
	writeJSON(w, http.StatusOK, job.Snapshot())
}

func (s *Server) handleDiscoveryEvents(w http.ResponseWriter, r *http.Request) {
	job, ok := s.discovery.Get(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, errors.New("discovery job not found"))
		return
	}
	ServeJobSSE(w, r, job.Progress(), func(ev DiscoveryProgress) bool {
		return ev.Status != "running"
	}, job.Broadcaster())
}

func (s *Server) handleDiscoveryCancel(w http.ResponseWriter, r *http.Request) {
	job, ok := s.discovery.Get(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, errors.New("discovery job not found"))
		return
	}
	job.Cancel()
	writeJSON(w, http.StatusOK, job.Progress())
}

func (s *Server) handleDiscoveryCSV(w http.ResponseWriter, r *http.Request) {
	job, ok := s.discovery.Get(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, errors.New("discovery job not found"))
		return
	}
	snap := job.Snapshot()
	if snap.Result == nil {
		writeError(w, http.StatusConflict, errors.New("discovery job not complete"))
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", snap.ID+".csv"))
	_ = sim.WriteDiscoveryCSV(w, *snap.Result)
}

func (s *Server) handleDiscoveryReport(w http.ResponseWriter, r *http.Request) {
	job, ok := s.discovery.Get(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, errors.New("discovery job not found"))
		return
	}
	snap := job.Snapshot()
	if snap.Result == nil {
		writeError(w, http.StatusConflict, errors.New("discovery job not complete"))
		return
	}
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", snap.ID+".md"))
	_ = sim.WriteDiscoveryMarkdown(w, *snap.Result)
}

func parseFloat32(raw string, def float32) float32 {
	if raw == "" {
		return def
	}
	v, err := strconv.ParseFloat(raw, 32)
	if err != nil {
		return def
	}
	return float32(v)
}
