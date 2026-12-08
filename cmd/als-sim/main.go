// Command als-sim runs the ALS axonal transport simulator and serves the
// embedded localhost dashboard.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/muhammadbadar1998/als-sim/internal/dashboard"
	"github.com/muhammadbadar1998/als-sim/internal/engine"
	"github.com/muhammadbadar1998/als-sim/internal/logging"
	"github.com/muhammadbadar1998/als-sim/internal/sim"
	"github.com/muhammadbadar1998/als-sim/internal/version"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "dashboard listen address")
	workDir := flag.String("work-dir", ".kilo/work", "directory holding the work trackers")
	dataDir := flag.String("data-dir", "data", "directory holding saved runs")
	seed := flag.Int64("seed", 1, "simulation seed")
	moduleID := flag.String("module", string(engine.ModuleALS), "simulation module identifier")
	logFormat := flag.String("log-format", "json", "log format: json or text")
	logLevel := flag.String("log-level", "info", "log level: debug, info, warn, error")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()
	if *showVersion {
		fmt.Println(version.String())
		return
	}

	logger := logging.New(os.Stderr, *logLevel, *logFormat)

	module, ok := sim.NewModule(engine.ModuleID(*moduleID))
	if !ok {
		err := fmt.Errorf("unknown module %q (available: %v)", *moduleID, sim.IDs())
		logger.Error("startup failed", "component", "main", "event", "startup_error", "err", err)
		os.Exit(2)
	}

	runner, err := engine.NewRunner(module, engine.DefaultConfig(*seed))
	if err != nil {
		logger.Error("runner failed", "component", "main", "event", "startup_error", "err", err)
		os.Exit(1)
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
			os.Exit(1)
		}
		return
	}

	logger.Info("shutting down", "component", "main", "event", "shutdown")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("shutdown failed", "component", "main", "event", "shutdown_error", "err", err)
		os.Exit(1)
	}
	if err := <-errCh; err != nil {
		logger.Error("server stopped", "component", "main", "event", "server_error", "err", err)
		os.Exit(1)
	}
}
