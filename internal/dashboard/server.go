package dashboard

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/muhammadbadar1998/als-sim/internal/engine"
	"github.com/muhammadbadar1998/als-sim/internal/logging"
	"github.com/muhammadbadar1998/als-sim/internal/version"
)

// Version is the dashboard and simulator version, stamped at build time.
var Version = version.Version

// Config controls the dashboard server.
type Config struct {
	Addr    string
	WorkDir string
	DataDir string
	Logger  *slog.Logger
}

// Server serves the embedded dashboard and the simulation API.
type Server struct {
	cfg       Config
	log       *slog.Logger
	runner    *engine.Runner
	hub       *Hub
	runs      *RunStore
	sweeps    *SweepManager
	demos     *DemoManager
	twin      *TwinManager
	discovery *DiscoveryManager
	mux       *http.ServeMux
	http      *http.Server
	started   time.Time

	simCancel context.CancelFunc
	closeOnce sync.Once

	lastKymoStep      int64
	lastTelemetryStep int64
}

// New constructs a dashboard server. Addr defaults to 127.0.0.1:8080 and
// WorkDir defaults to .kilo/work.
func New(runner *engine.Runner, cfg Config) *Server {
	if cfg.Addr == "" {
		cfg.Addr = "127.0.0.1:8080"
	}
	if cfg.WorkDir == "" {
		cfg.WorkDir = ".kilo/work"
	}
	if cfg.DataDir == "" {
		cfg.DataDir = "data"
	}
	if cfg.Logger == nil {
		cfg.Logger = logging.Discard()
	}
	var store *RunStore
	if st, err := NewRunStore(cfg.DataDir, cfg.Logger); err != nil {
		cfg.Logger.Warn("run store unavailable",
			"component", "runs",
			"event", "run_store_error",
			"data_dir", cfg.DataDir,
			"err", err,
		)
	} else {
		store = st
	}
	s := &Server{
		cfg:               cfg,
		log:               cfg.Logger,
		runner:            runner,
		hub:               NewHub(),
		runs:              store,
		sweeps:            NewSweepManager(store, cfg.Logger),
		demos:             NewDemoManager(store, runner, cfg.Logger),
		twin:              NewTwinManager(),
		discovery:         NewDiscoveryManager(cfg.Logger),
		mux:               http.NewServeMux(),
		started:           time.Now().UTC(),
		lastKymoStep:      -1,
		lastTelemetryStep: -1,
	}
	s.routes()
	return s
}

// Addr returns the configured listen address.
func (s *Server) Addr() string { return s.cfg.Addr }

// Handler returns the routed handler with security headers and request logs.
func (s *Server) Handler() http.Handler { return s.security(s.logRequests(s.mux)) }

func (s *Server) routes() {
	s.mux.HandleFunc("GET /api/health", s.handleHealth)
	s.mux.HandleFunc("GET /api/version", s.handleVersion)
	s.mux.HandleFunc("GET /api/state", s.handleState)
	s.mux.HandleFunc("GET /api/history", s.handleHistory)
	s.mux.HandleFunc("GET /api/params", s.handleParamsGet)
	s.mux.HandleFunc("POST /api/params", s.handleParamsPost)
	s.mux.HandleFunc("GET /api/preset", s.handlePresetGet)
	s.mux.HandleFunc("POST /api/preset", s.handlePresetPost)
	s.mux.HandleFunc("GET /api/presets", s.handlePresets)
	s.mux.HandleFunc("POST /api/presets/{name}", s.handlePresetApply)
	s.mux.HandleFunc("POST /api/control", s.handleControl)
	s.mux.HandleFunc("GET /api/stream", s.handleStream)
	s.mux.HandleFunc("GET /api/kymograph", s.handleKymograph)
	s.mux.HandleFunc("GET /api/work", s.handleWork)
	s.mux.HandleFunc("GET /api/work/{name}", s.handleWorkDoc)
	s.mux.HandleFunc("POST /api/sweep", s.handleSweepStart)
	s.mux.HandleFunc("GET /api/sweep/{id}", s.handleSweepStatus)
	s.mux.HandleFunc("GET /api/sweep/{id}/events", s.handleSweepEvents)
	s.mux.HandleFunc("GET /api/sweep/{id}/export.csv", s.handleSweepCSV)
	s.mux.HandleFunc("GET /api/sweep/{id}/runs.csv", s.handleSweepRunsCSV)
	s.mux.HandleFunc("POST /api/sweep/{id}/cancel", s.handleSweepCancel)
	s.mux.HandleFunc("GET /api/calibration", s.handleCalibration)
	s.mux.HandleFunc("GET /api/validation", s.handleValidationTargets)
	s.mux.HandleFunc("POST /api/validation/scorecard", s.handleValidationScorecard)
	s.mux.HandleFunc("POST /api/validation/fit", s.handleValidationFit)
	s.mux.HandleFunc("GET /api/cargo", s.handleCargoWindow)
	s.mux.HandleFunc("GET /api/cargo/{id}", s.handleCargoDetail)
	s.mux.HandleFunc("POST /api/perturb", s.handlePerturb)
	s.mux.HandleFunc("GET /api/schedule", s.handleScheduleGet)
	s.mux.HandleFunc("POST /api/schedule", s.handleSchedulePost)
	s.mux.HandleFunc("POST /api/twin/start", s.handleTwinStart)
	s.mux.HandleFunc("POST /api/twin/stop", s.handleTwinStop)
	s.mux.HandleFunc("GET /api/twin/state", s.handleTwinState)
	s.mux.HandleFunc("POST /api/discovery/sweep", s.handleDiscoveryStart)
	s.mux.HandleFunc("GET /api/discovery/{id}", s.handleDiscoveryStatus)
	s.mux.HandleFunc("GET /api/discovery/{id}/events", s.handleDiscoveryEvents)
	s.mux.HandleFunc("POST /api/discovery/{id}/cancel", s.handleDiscoveryCancel)
	s.mux.HandleFunc("GET /api/discovery/{id}/export.csv", s.handleDiscoveryCSV)
	s.mux.HandleFunc("GET /api/discovery/{id}/report.md", s.handleDiscoveryReport)
	s.mux.HandleFunc("GET /api/runs", s.handleRunsList)
	s.mux.HandleFunc("GET /api/runs/{id}", s.handleRunGet)
	s.mux.HandleFunc("GET /api/runs/{id}/runs.csv", s.handleRunCSV)
	s.mux.HandleFunc("GET /api/runs/{id}/bundle.zip", s.handleRunBundle)
	s.mux.HandleFunc("DELETE /api/runs/{id}", s.handleRunDelete)
	s.mux.HandleFunc("POST /api/runs/{id}/replay", s.handleRunReplay)
	s.mux.HandleFunc("POST /api/demo", s.handleDemoStart)
	s.mux.HandleFunc("GET /api/demo/active", s.handleDemoActive)
	s.mux.HandleFunc("GET /api/demo/{id}", s.handleDemoStatus)
	s.mux.HandleFunc("GET /api/demo/{id}/events", s.handleDemoEvents)
	s.mux.HandleFunc("POST /api/demo/{id}/cancel", s.handleDemoCancel)
	s.mux.HandleFunc("POST /api/eda/ablation", s.handleEDAAblation)
	s.mux.HandleFunc("POST /api/eda/glycolysis", s.handleGlycolysis)
	s.mux.HandleFunc("GET /api/eda/glycolysis/latest", s.handleGlycolysisLatest)
	s.mux.HandleFunc("GET /api/runs/{id}/glycolysis.csv", s.handleRunGlycolysisCSV)
	s.mux.HandleFunc("GET /api/runs/{id}/glycolysis.md", s.handleRunGlycolysisReport)
	s.mux.HandleFunc("POST /api/eda/confirmation", s.handleConfirmation)
	s.mux.HandleFunc("GET /api/eda/confirmation/latest", s.handleConfirmationLatest)
	s.mux.HandleFunc("GET /api/runs/{id}/confirmation.csv", s.handleRunConfirmationCSV)
	s.mux.HandleFunc("GET /api/runs/{id}/confirmation.md", s.handleRunConfirmationReport)
	s.mux.HandleFunc("POST /api/eda/pcr-grid", s.handlePCrGrid)
	s.mux.HandleFunc("POST /api/eda/horizon", s.handleHorizon)
	s.mux.HandleFunc("GET /api/eda/pcr-grid/latest", s.handlePCrGridLatest)
	s.mux.HandleFunc("GET /api/eda/horizon/latest", s.handleHorizonLatest)
	s.mux.HandleFunc("GET /api/runs/{id}/pcr-grid.csv", s.handleRunPCrGridCSV)
	s.mux.HandleFunc("GET /api/runs/{id}/pcr-grid.md", s.handleRunPCrGridReport)
	s.mux.HandleFunc("GET /api/runs/{id}/horizon.csv", s.handleRunHorizonCSV)
	s.mux.HandleFunc("GET /api/runs/{id}/horizon.md", s.handleRunHorizonReport)
	s.mux.HandleFunc("POST /api/eda/scope-grid", s.handleScopeGrid)
	s.mux.HandleFunc("GET /api/eda/scope-grid/latest", s.handleScopeGridLatest)
	s.mux.HandleFunc("GET /api/runs/{id}/scope-grid.csv", s.handleRunScopeGridCSV)
	s.mux.HandleFunc("GET /api/runs/{id}/scope-grid.md", s.handleRunScopeGridReport)
	s.mux.HandleFunc("POST /api/sensitivity", s.handleSensitivity)
	s.mux.HandleFunc("POST /api/sensitivity/global", s.handleSensitivityGlobal)
	s.mux.HandleFunc("POST /api/sensitivity/sobol", s.handleSensitivitySobol)
	s.mux.HandleFunc("GET /api/eda/latest", s.handleEDALatest)
	s.mux.HandleFunc("GET /api/runs/{id}/eda.csv", s.handleRunEDACSV)
	s.mux.HandleFunc("GET /api/runs/{id}/eda.md", s.handleRunEDAMarkdown)

	sub := webFS()
	fileServer := http.FileServer(http.FS(sub))
	s.mux.Handle("/static/", http.StripPrefix("/static/", noStore(fileServer)))
	s.mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		data, err := fsReadFile(sub, "index.html")
		if err != nil {
			http.Error(w, "dashboard not built", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(data)
	})
}

func (s *Server) security(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Content-Security-Policy",
			"default-src 'self'; script-src 'self'; style-src 'self'; connect-src 'self'; img-src 'self' data:; base-uri 'none'; form-action 'self'")
		next.ServeHTTP(w, r)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	if r.status == 0 {
		r.status = code
	}
	r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	return r.ResponseWriter.Write(b)
}

func (r *statusRecorder) Flush() {
	if f, ok := r.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (r *statusRecorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

func (s *Server) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := logging.NewRequestID()
		w.Header().Set("X-Request-ID", id)
		r = r.WithContext(logging.WithRequestID(r.Context(), id))
		start := time.Now()
		s.log.Debug("http request start",
			"component", "http",
			"event", "http_request_start",
			"request_id", id,
			"method", r.Method,
			"path", r.URL.Path,
		)
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		s.log.Info("http request",
			"component", "http",
			"event", "http_request",
			"request_id", id,
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"duration_ms", float64(time.Since(start).Microseconds())/1000,
		)
	})
}

func noStore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

// ListenAndServe starts the simulation loop and blocks on the HTTP server.
func (s *Server) ListenAndServe() error {
	ctx, cancel := context.WithCancel(context.Background())
	s.simCancel = cancel
	status := s.runner.Status()
	s.log.Info("simulation loop starting",
		"component", "runner",
		"event", "runner_start",
		"module", status.Module,
		"seed", status.Seed,
	)
	go s.simLoop(ctx)
	s.http = &http.Server{
		Addr:              s.cfg.Addr,
		Handler:           s.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	err := s.http.ListenAndServe()
	cancel()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

// Shutdown stops the simulation loop and drains the HTTP server.
func (s *Server) Shutdown(ctx context.Context) error {
	var demoErr error
	s.closeOnce.Do(func() {
		if s.simCancel != nil {
			s.simCancel()
		}
		if s.demos != nil {
			demoErr = s.demos.Shutdown(ctx)
		}
	})
	if demoErr != nil {
		return demoErr
	}
	if s.http == nil {
		return nil
	}
	return s.http.Shutdown(ctx)
}

func (s *Server) simLoop(ctx context.Context) {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			s.log.Info("simulation loop stopped", "component", "runner", "event", "runner_stop")
			return
		case <-ticker.C:
			s.runner.Advance(0.1)
			s.publish()
			if s.twin != nil && s.twin.Advance(0.1) {
				s.hub.Publish("twin", s.twin.State())
			}
		}
	}
}

func (s *Server) publish() {
	status := s.runner.Status()
	if status.Step < s.lastKymoStep || status.Step < s.lastTelemetryStep {
		s.lastKymoStep = -1
		s.lastTelemetryStep = -1
	}
	s.hub.Publish("status", status)

	if tel := s.runner.Telemetry(); tel.Step != s.lastTelemetryStep {
		s.hub.Publish("telemetry", tel)
		s.lastTelemetryStep = tel.Step
	}
	frames := s.runner.KymoSince(s.lastKymoStep)
	if len(frames) > 0 {
		s.lastKymoStep = frames[len(frames)-1].Step
		if len(frames) <= 2 {
			for _, f := range frames {
				s.hub.Publish("kymo", f)
			}
		} else {
			// Cap burst kymograph SSE delivery at 2 frames per tick while full history stays in KymoRing.
			s.hub.Publish("kymo", frames[len(frames)/2])
			s.hub.Publish("kymo", frames[len(frames)-1])
		}
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func readAll(r *http.Request, max int64) ([]byte, error) {
	if r.Body == nil {
		return nil, io.EOF
	}
	return io.ReadAll(io.LimitReader(r.Body, max))
}
