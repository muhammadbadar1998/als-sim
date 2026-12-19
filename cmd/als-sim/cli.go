package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/muhammadbadar1998/als-sim/internal/bio"
	"github.com/muhammadbadar1998/als-sim/internal/dashboard"
	"github.com/muhammadbadar1998/als-sim/internal/engine"
	"github.com/muhammadbadar1998/als-sim/internal/logging"
	"github.com/muhammadbadar1998/als-sim/internal/sim"
	"github.com/muhammadbadar1998/als-sim/internal/version"
)

func runCLI(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stdout)
		return 0
	}
	switch args[0] {
	case "serve":
		return runServe(args[1:], stdout, stderr)
	case "run":
		return runSingle(args[1:], stdout, stderr)
	case "sweep":
		return runSweepCLI(args[1:], stdout, stderr)
	case "confirm":
		return runConfirmCLI(args[1:], stdout, stderr)
	case "calibrate":
		return runCalibrateCLI(args[1:], stdout, stderr)
	case "fit":
		return runFitCLI(args[1:], stdout, stderr)
	case "discover":
		return runDiscoverCLI(args[1:], stdout, stderr)
	case "export":
		return runExportCLI(args[1:], stdout, stderr)
	case "help", "-h", "--help":
		printUsage(stdout)
		return 0
	default:
		fmt.Fprintf(stderr, "unknown subcommand %q\n\n", args[0])
		printUsage(stderr)
		return 2
	}
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "ALS Axon Lab simulator and dashboard CLI")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, "  als-sim [serve] [flags]      Start the dashboard server (default)")
	fmt.Fprintln(w, "  als-sim run [flags]          Run one deterministic trajectory")
	fmt.Fprintln(w, "  als-sim sweep [flags]        Run a STMN2 x SNPH parameter sweep")
	fmt.Fprintln(w, "  als-sim confirm [flags]      Run the pre-registered confirmation block")
	fmt.Fprintln(w, "  als-sim calibrate [flags]    Evaluate published validation scorecard targets")
	fmt.Fprintln(w, "  als-sim fit [flags]          Auto-calibrate parameters to 9/9 validation targets")
	fmt.Fprintln(w, "  als-sim discover [flags]     Run a generalized 1D/2D discovery sweep (KM + Bliss)")
	fmt.Fprintln(w, "  als-sim export [flags]       Export a saved run reproducibility bundle (.zip)")
	fmt.Fprintln(w, "  als-sim help                 Show this help")
}

func runServe(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	fs.SetOutput(stderr)
	addr := fs.String("addr", "127.0.0.1:8080", "dashboard listen address")
	workDir := fs.String("work-dir", ".kilo/work", "directory holding the work trackers")
	dataDir := fs.String("data-dir", "data", "directory holding saved runs")
	seed := fs.Int64("seed", 1, "simulation seed")
	moduleID := fs.String("module", string(engine.ModuleALS), "simulation module identifier")
	logFormat := fs.String("log-format", "json", "log format: json or text")
	logLevel := fs.String("log-level", "info", "log level: debug, info, warn, error")
	autoPlay := fs.Bool("autoplay", false, "start simulation playing immediately on startup")
	showVersion := fs.Bool("version", false, "print version and exit")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *showVersion {
		fmt.Fprintln(stdout, version.String())
		return 0
	}

	logger := logging.New(stderr, *logLevel, *logFormat)
	module, ok := sim.NewModule(engine.ModuleID(*moduleID))
	if !ok {
		err := fmt.Errorf("unknown module %q (available: %v)", *moduleID, sim.IDs())
		logger.Error("startup failed", "component", "main", "event", "startup_error", "err", err)
		return 2
	}

	runner, err := engine.NewRunner(module, serveRunnerConfig(*seed, *autoPlay))
	if err != nil {
		logger.Error("runner failed", "component", "main", "event", "startup_error", "err", err)
		return 1
	}

	srv := dashboard.New(runner, dashboard.Config{
		Addr:    *addr,
		WorkDir: *workDir,
		DataDir: *dataDir,
		Logger:  logger,
	})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() { errCh <- srv.ListenAndServe() }()

	logger.Info("listening",
		"component", "main",
		"event", "startup",
		"version", dashboard.Version,
		"addr", *addr,
		"work_dir", *workDir,
		"data_dir", *dataDir,
		"module", *moduleID,
		"seed", *seed,
	)

	select {
	case <-ctx.Done():
	case err := <-errCh:
		if err != nil {
			logger.Error("server stopped", "component", "main", "event", "server_error", "err", err)
			return 1
		}
		return 0
	}

	logger.Info("shutting down", "component", "main", "event", "shutdown")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("shutdown failed", "component", "main", "event", "shutdown_error", "err", err)
		return 1
	}
	if err := <-errCh; err != nil {
		logger.Error("server stopped", "component", "main", "event", "server_error", "err", err)
		return 1
	}
	return 0
}

func serveRunnerConfig(seed int64, autoPlay bool) engine.Config {
	cfg := engine.DefaultConfig(seed)
	cfg.StartPlaying = autoPlay
	return cfg
}

func runSingle(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	fs.SetOutput(stderr)
	presetName := fs.String("preset", "baseline", "scenario preset name")
	seed := fs.Int64("seed", 1, "RNG seed")
	durationS := fs.Float64("duration", 120, "simulation duration in seconds")
	burnInS := fs.Float64("burn-in", 0, "steady-state burn-in seconds")
	moduleID := fs.String("module", string(engine.ModuleALS), "simulation module identifier")
	scheduleJSON := fs.String("schedule-json", "", "JSON array of InterventionEvent objects")
	var overrides multiOverride
	fs.Var(&overrides, "override", "key=value parameter override (repeatable)")
	jsonOut := fs.Bool("json", false, "output JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	burnInExplicit := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "burn-in" {
			burnInExplicit = true
		}
	})

	module, ok := sim.NewModule(engine.ModuleID(*moduleID))
	if !ok {
		fmt.Fprintf(stderr, "unknown module %q\n", *moduleID)
		return 2
	}
	preset, ok := sim.PresetByName(*presetName)
	if !ok {
		fmt.Fprintf(stderr, "unknown preset %q\n", *presetName)
		return 2
	}
	params := preset.Params()
	if burnInExplicit {
		params[bio.KeyBurnInS] = *burnInS
	}
	if err := overrides.apply(params); err != nil {
		fmt.Fprintf(stderr, "invalid override: %v\n", err)
		return 2
	}
	if err := module.SetParams(params); err != nil {
		fmt.Fprintf(stderr, "invalid params: %v\n", err)
		return 1
	}
	if *scheduleJSON != "" {
		var events []engine.InterventionEvent
		if err := json.Unmarshal([]byte(*scheduleJSON), &events); err != nil {
			fmt.Fprintf(stderr, "invalid schedule-json: %v\n", err)
			return 2
		}
		if p, ok := module.(engine.Perturbable); ok {
			if err := p.SetSchedule(events); err != nil {
				fmt.Fprintf(stderr, "invalid schedule: %v\n", err)
				return 2
			}
		}
	}

	const dt = 0.01
	ticks := int(math.Round(*durationS / dt))
	if ticks < 1 {
		ticks = 1
	}
	if *seed <= 0 {
		*seed = 1
	}

	rng := engine.NewRNG(*seed)
	state := module.NewState()
	state.Seed = *seed
	module.Init(state, rng)
	for i := 0; i < ticks; i++ {
		module.Step(state, rng, dt)
		state.Time += dt
		state.Step++
	}
	tel := module.Observe(state)

	if *jsonOut {
		out := struct {
			Preset    string           `json:"preset"`
			Seed      int64            `json:"seed"`
			DurationS float64          `json:"duration_s"`
			Telemetry engine.Telemetry `json:"telemetry"`
		}{
			Preset:    *presetName,
			Seed:      *seed,
			DurationS: *durationS,
			Telemetry: tel,
		}
		return writeCLIJSON(stdout, stderr, out)
	}

	fmt.Fprintf(stdout, "preset=%s seed=%d duration=%.2fs distal_atp=%.3f nmj_health=%.3f track_integrity=%.3f stationary=%.3f jam_density=%.3f true_jam=%.3f\n",
		*presetName, *seed, state.Time, tel.DistalATP, tel.NMJHealth, tel.MeanTrackIntegrity,
		tel.StationaryFraction, tel.JamDensity, tel.TrueJamFraction)
	return 0
}

func runSweepCLI(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("sweep", flag.ContinueOnError)
	fs.SetOutput(stderr)
	stmn2Min := fs.Float64("stmn2-min", 0.2, "STMN2 minimum")
	stmn2Max := fs.Float64("stmn2-max", 0.8, "STMN2 maximum")
	stmn2Steps := fs.Int("stmn2-steps", 5, "STMN2 grid steps")
	snphMin := fs.Float64("snph-min", 0.2, "SNPH minimum")
	snphMax := fs.Float64("snph-max", 0.8, "SNPH maximum")
	snphSteps := fs.Int("snph-steps", 5, "SNPH grid steps")
	durationS := fs.Float64("duration", 120, "duration per run in seconds")
	replicates := fs.Int("replicates", 5, "replicates per cell")
	seed := fs.Int64("seed", 7, "base seed")
	mitoCount := fs.Int("mito", 800, "initial mitochondria count")
	dataDir := fs.String("data-dir", "data", "directory holding saved runs (empty disables saving)")
	jsonOut := fs.Bool("json", false, "output JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	cfg := sim.SweepConfig{
		STMN2Min:   *stmn2Min,
		STMN2Max:   *stmn2Max,
		STMN2Steps: *stmn2Steps,
		SNPHMin:    *snphMin,
		SNPHMax:    *snphMax,
		SNPHSteps:  *snphSteps,
		DurationS:  *durationS,
		Seed:       *seed,
		MitoCount:  *mitoCount,
		Replicates: *replicates,
	}.Normalize()

	start := time.Now()
	res, err := sim.RunSweepContext(context.Background(), cfg, nil)
	if err != nil {
		fmt.Fprintf(stderr, "sweep failed: %v\n", err)
		return 1
	}
	elapsedS := time.Since(start).Seconds()

	var runID string
	if *dataDir != "" {
		store, err := dashboard.NewRunStore(*dataDir, logging.Discard())
		if err != nil {
			fmt.Fprintf(stderr, "open run store: %v\n", err)
			return 1
		}
		jobID := fmt.Sprintf("cli-%d", time.Now().UnixNano())
		summary, err := store.SaveSweep(jobID, res.Config, res)
		if err != nil {
			fmt.Fprintf(stderr, "save sweep: %v\n", err)
			return 1
		}
		runID = summary.ID
	}

	if *jsonOut {
		out := struct {
			RunID              string              `json:"run_id,omitempty"`
			ElapsedS           float64             `json:"elapsed_s"`
			Config             sim.SweepConfig     `json:"config"`
			Cells              []sim.SweepCell     `json:"cells"`
			Boundary           []sim.BoundaryPoint `json:"boundary"`
			Threshold          float64             `json:"threshold"`
			NMJHealthThreshold float64             `json:"nmj_health_threshold"`
		}{
			RunID:              runID,
			ElapsedS:           elapsedS,
			Config:             res.Config,
			Cells:              res.Cells,
			Boundary:           res.Boundary,
			Threshold:          res.Threshold,
			NMJHealthThreshold: res.NMJHealthThreshold,
		}
		return writeCLIJSON(stdout, stderr, out)
	}

	surviving := 0
	for _, c := range res.Cells {
		if c.DistalATP >= res.Threshold && c.NMJHealth >= res.NMJHealthThreshold {
			surviving++
		}
	}
	fmt.Fprintf(stdout, "sweep complete: run_id=%s grid=%dx%d replicates=%d surviving=%d/%d elapsed=%.2fs\n",
		runID, res.Config.STMN2Steps, res.Config.SNPHSteps, res.Config.Replicates, surviving, len(res.Cells), elapsedS)
	return 0
}

func runConfirmCLI(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("confirm", flag.ContinueOnError)
	fs.SetOutput(stderr)
	seeds := fs.Int("seeds", 40, "held-out seeds per primary scenario")
	baseSeed := fs.Int64("base-seed", 1001, "first held-out seed")
	durationS := fs.Float64("duration", 120, "duration per run in seconds")
	dataDir := fs.String("data-dir", "data", "directory holding saved runs (empty disables saving)")
	jsonOut := fs.Bool("json", false, "output JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	var store *dashboard.RunStore
	if *dataDir != "" {
		st, err := dashboard.NewRunStore(*dataDir, logging.Discard())
		if err != nil {
			fmt.Fprintf(stderr, "open run store: %v\n", err)
			return 1
		}
		store = st
	}

	runner, err := engine.NewRunner(bio.New(), engine.DefaultConfig(*baseSeed))
	if err != nil {
		fmt.Fprintf(stderr, "init runner: %v\n", err)
		return 1
	}

	start := time.Now()
	dm := dashboard.NewDemoManager(store, runner, logging.Discard())
	req := dashboard.ConfirmationRequest(*seeds, *baseSeed, *durationS)
	job, err := dm.Start(req)
	if err != nil {
		fmt.Fprintf(stderr, "start confirmation: %v\n", err)
		return 1
	}
	dm.Wait()
	elapsedS := time.Since(start).Seconds()

	snap := job.Snapshot()
	if snap.Status != "done" || snap.Confirmation == nil {
		fmt.Fprintf(stderr, "confirmation failed: status=%s err=%s\n", snap.Status, snap.Error)
		return 1
	}

	var runID string
	if store != nil {
		if latest, ok := store.LatestKind(dashboard.RunKindConfirmation); ok {
			runID = latest.ID
		}
	}

	if *jsonOut {
		out := struct {
			RunID        string                        `json:"run_id,omitempty"`
			ElapsedS     float64                       `json:"elapsed_s"`
			Status       string                        `json:"status"`
			Confirmation *dashboard.ConfirmationResult `json:"confirmation"`
		}{
			RunID:        runID,
			ElapsedS:     elapsedS,
			Status:       snap.Status,
			Confirmation: snap.Confirmation,
		}
		return writeCLIJSON(stdout, stderr, out)
	}

	fmt.Fprintf(stdout, "confirmation complete: run_id=%s seeds=%d base_seed=%d runs=%d elapsed=%.2fs\n",
		runID, snap.Confirmation.Seeds, snap.Confirmation.BaseSeed, snap.Confirmation.Runs, elapsedS)
	if snap.Confirmation.DecisionLog != "" {
		fmt.Fprintln(stdout, snap.Confirmation.DecisionLog)
	}
	for _, d := range snap.Confirmation.Decisions {
		fmt.Fprintf(stdout, "%s: %s (%s)\n", d.ID, d.Outcome, d.Reason)
	}
	return 0
}

func runCalibrateCLI(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("calibrate", flag.ContinueOnError)
	fs.SetOutput(stderr)
	seeds := fs.Int("seeds", 3, "seeds per validation condition")
	durationS := fs.Float64("duration", 30, "duration per condition in seconds")
	jsonOut := fs.Bool("json", false, "output JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	card, err := sim.EvaluateValidationTargets(bio.New().DefaultParams(), *seeds, *durationS)
	if err != nil {
		fmt.Fprintf(stderr, "calibrate failed: %v\n", err)
		return 1
	}

	if *jsonOut {
		return writeCLIJSON(stdout, stderr, card)
	}

	fmt.Fprintf(stdout, "calibration scorecard: %d/%d passed, %d deviations (%d seeds, %.1f s)\n",
		card.Passed, card.Total, card.Deviations, card.Seeds, card.DurationS)
	for _, r := range card.Rows {
		fmt.Fprintf(stdout, "- %-28s observed=%8.3f status=%s\n", r.Target.ID, r.Observed, r.Status)
	}
	return 0
}

func runExportCLI(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("export", flag.ContinueOnError)
	fs.SetOutput(stderr)
	runID := fs.String("run-id", "", "saved run ID to export")
	dataDir := fs.String("data-dir", "data", "directory holding saved runs")
	outPath := fs.String("out", "", "output bundle .zip path (defaults to <run-id>-bundle.zip)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *runID == "" {
		fmt.Fprintln(stderr, "export requires -run-id")
		return 2
	}

	store, err := dashboard.NewRunStore(*dataDir, logging.Discard())
	if err != nil {
		fmt.Fprintf(stderr, "open run store: %v\n", err)
		return 1
	}
	rec, err := store.Load(*runID)
	if err != nil {
		fmt.Fprintf(stderr, "load run %q: %v\n", *runID, err)
		return 1
	}
	dest := *outPath
	if dest == "" {
		dest = rec.ID + "-bundle.zip"
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		fmt.Fprintf(stderr, "prepare output directory: %v\n", err)
		return 1
	}
	f, err := os.Create(dest)
	if err != nil {
		fmt.Fprintf(stderr, "create %s: %v\n", dest, err)
		return 1
	}
	if err := dashboard.WriteRunBundleZIP(f, store, rec, nil); err != nil {
		f.Close()
		_ = os.Remove(dest)
		fmt.Fprintf(stderr, "write bundle: %v\n", err)
		return 1
	}
	if err := f.Close(); err != nil {
		fmt.Fprintf(stderr, "close %s: %v\n", dest, err)
		return 1
	}
	fmt.Fprintf(stdout, "exported %s -> %s\n", rec.ID, dest)
	return 0
}

func writeCLIJSON(stdout, stderr io.Writer, v any) int {
	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		fmt.Fprintf(stderr, "encode json: %v\n", err)
		return 1
	}
	return 0
}

type multiOverride []string

func (m *multiOverride) String() string { return strings.Join(*m, ",") }
func (m *multiOverride) Set(v string) error {
	*m = append(*m, v)
	return nil
}
func (m multiOverride) apply(p engine.Params) error {
	for _, item := range m {
		k, vStr, ok := strings.Cut(item, "=")
		if !ok {
			return fmt.Errorf("expected key=value, got %q", item)
		}
		v, err := strconv.ParseFloat(strings.TrimSpace(vStr), 64)
		if err != nil {
			return fmt.Errorf("invalid value for %q: %w", k, err)
		}
		p[strings.TrimSpace(k)] = v
	}
	return nil
}

func runFitCLI(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("fit", flag.ContinueOnError)
	fs.SetOutput(stderr)
	seeds := fs.Int("seeds", 2, "seeds per validation condition")
	durationS := fs.Float64("duration", 20, "duration per condition in seconds")
	jsonOut := fs.Bool("json", false, "output JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	res, err := sim.FitCalibrationTargets(bio.New().DefaultParams(), *seeds, *durationS)
	if err != nil {
		fmt.Fprintf(stderr, "fit failed: %v\n", err)
		return 1
	}
	if *jsonOut {
		return writeCLIJSON(stdout, stderr, res)
	}
	fmt.Fprintf(stdout, "fit complete: %d/%d -> %d/%d passed (loss %.3f -> %.3f, %.1f ms)\n",
		res.Before.Passed, res.Before.Total, res.After.Passed, res.After.Total, res.LossBefore, res.LossAfter, res.WallMS)
	for _, k := range res.FittedKeys {
		fmt.Fprintf(stdout, "  %-18s = %.6g\n", k, res.Params[k])
	}
	return 0
}

func runDiscoverCLI(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("discover", flag.ContinueOnError)
	fs.SetOutput(stderr)
	axisX := fs.String("x", "snph_coupled", "X axis parameter (or snph_coupled, intervention_time, pulse_duty)")
	xMin := fs.Float64("x-min", 0.02, "X minimum")
	xMax := fs.Float64("x-max", 0.92, "X maximum")
	xSteps := fs.Int("x-steps", 5, "X steps")
	axisY := fs.String("y", "", "optional Y axis parameter")
	yMin := fs.Float64("y-min", 0.1, "Y minimum")
	yMax := fs.Float64("y-max", 0.8, "Y maximum")
	ySteps := fs.Int("y-steps", 1, "Y steps")
	preset := fs.String("preset", "baseline", "base scenario preset")
	durationS := fs.Float64("duration", 120, "duration per run in seconds")
	checkpoints := fs.String("checkpoints", "", "comma-separated checkpoint seconds")
	replicates := fs.Int("replicates", 10, "replicates per cell")
	seed := fs.Int64("seed", 7001, "base seed")
	schedJSON := fs.String("schedule-json", "", "JSON array of InterventionEvent objects")
	var overrides multiOverride
	fs.Var(&overrides, "override", "key=value parameter override (repeatable)")
	jsonOut := fs.Bool("json", false, "output JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	ov := engine.Params{}
	if err := overrides.apply(ov); err != nil {
		fmt.Fprintf(stderr, "invalid override: %v\n", err)
		return 2
	}
	var sched []engine.InterventionEvent
	if *schedJSON != "" {
		if err := json.Unmarshal([]byte(*schedJSON), &sched); err != nil {
			fmt.Fprintf(stderr, "invalid schedule-json: %v\n", err)
			return 2
		}
	}
	var cps []float64
	if strings.TrimSpace(*checkpoints) != "" {
		for _, tok := range strings.Split(*checkpoints, ",") {
			v, err := strconv.ParseFloat(strings.TrimSpace(tok), 64)
			if err != nil {
				fmt.Fprintf(stderr, "invalid checkpoint %q: %v\n", tok, err)
				return 2
			}
			cps = append(cps, v)
		}
	}

	cfg := sim.DiscoveryConfig{
		AxisXParam:    *axisX,
		XMin:          *xMin,
		XMax:          *xMax,
		XSteps:        *xSteps,
		AxisYParam:    *axisY,
		YMin:          *yMin,
		YMax:          *yMax,
		YSteps:        *ySteps,
		BasePreset:    *preset,
		BaseOverrides: ov,
		Schedule:      sched,
		DurationS:     *durationS,
		CheckpointsS:  cps,
		Replicates:    *replicates,
		Seed:          *seed,
	}
	res, err := sim.RunDiscovery(context.Background(), cfg, nil)
	if err != nil {
		fmt.Fprintf(stderr, "discover failed: %v\n", err)
		return 1
	}
	if *jsonOut {
		return writeCLIJSON(stdout, stderr, res)
	}
	_ = sim.WriteDiscoveryMarkdown(stdout, res)
	return 0
}
