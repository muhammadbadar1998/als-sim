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
	"github.com/muhammadbadar1998/als-sim/internal/sim"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "dashboard listen address")
	workDir := flag.String("work-dir", ".kilo/work", "directory holding the work trackers")
	seed := flag.Int64("seed", 1, "simulation seed")
	moduleID := flag.String("module", string(engine.ModuleALS), "simulation module identifier")
	flag.Parse()

	module, ok := sim.NewModule(engine.ModuleID(*moduleID))
	if !ok {
		fmt.Fprintf(os.Stderr, "als-sim: unknown module %q (available: %v)\n", *moduleID, sim.IDs())
		os.Exit(2)
	}

	runner, err := engine.NewRunner(module, engine.DefaultConfig(*seed))
	if err != nil {
		fmt.Fprintf(os.Stderr, "als-sim: %v\n", err)
		os.Exit(1)
	}

	srv := dashboard.New(runner, dashboard.Config{Addr: *addr, WorkDir: *workDir})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() { errCh <- srv.ListenAndServe() }()

	fmt.Printf("als-sim %s listening on http://%s (module %s, seed %d)\n",
		dashboard.Version, *addr, *moduleID, *seed)

	select {
	case <-ctx.Done():
	case err := <-errCh:
		if err != nil {
			fmt.Fprintf(os.Stderr, "als-sim: server: %v\n", err)
			os.Exit(1)
		}
		return
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		fmt.Fprintf(os.Stderr, "als-sim: shutdown: %v\n", err)
		os.Exit(1)
	}
	if err := <-errCh; err != nil {
		fmt.Fprintf(os.Stderr, "als-sim: server: %v\n", err)
		os.Exit(1)
	}
}
