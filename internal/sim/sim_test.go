package sim_test

import (
	"context"
	"errors"
	"math"
	"sync"
	"testing"
	"time"

	"github.com/muhammadbadar1998/als-sim/internal/engine"
	"github.com/muhammadbadar1998/als-sim/internal/sim"
)

func TestRegistry(t *testing.T) {
	infos := sim.AllInfos()
	if len(infos) == 0 {
		t.Fatal("no modules registered")
	}
	found := false
	for _, info := range infos {
		if info.ID == engine.ModuleALS {
			found = true
			if info.Name == "" {
				t.Fatal("module name is empty")
			}
		}
	}
	if !found {
		t.Fatal("ModuleALS is not registered")
	}
	m, ok := sim.NewModule(engine.ModuleALS)
	if !ok || m == nil {
		t.Fatal("NewModule(ModuleALS) failed")
	}
	if _, ok := sim.NewModule(engine.ModuleID("missing")); ok {
		t.Fatal("NewModule accepted an unknown module")
	}
	if sim.Name(engine.ModuleALS) == string(engine.ModuleALS) {
		t.Fatal("Name returned the raw identifier")
	}
}

func TestSweepNormalizeClamps(t *testing.T) {
	cfg := sim.SweepConfig{
		STMN2Min:   -1,
		STMN2Max:   5,
		STMN2Steps: 1,
		SNPHMin:    -1,
		SNPHMax:    5,
		SNPHSteps:  99,
		DurationS:  -5,
		Seed:       0,
		MitoCount:  1,
	}.Normalize()
	if cfg.STMN2Min != 0 || cfg.STMN2Max != 1 {
		t.Fatalf("stmn2 clamp: %+v", cfg)
	}
	if cfg.SNPHMin != 0 || cfg.SNPHMax != 1 {
		t.Fatalf("snph clamp: %+v", cfg)
	}
	if cfg.STMN2Steps != 2 || cfg.SNPHSteps != 25 {
		t.Fatalf("steps clamp: %+v", cfg)
	}
	if cfg.DurationS != 1 {
		t.Fatalf("duration clamp: %v", cfg.DurationS)
	}
	if cfg.Seed != 1 {
		t.Fatalf("seed default: %v", cfg.Seed)
	}
	if cfg.MitoCount != 50 {
		t.Fatalf("mito clamp: %v", cfg.MitoCount)
	}
	if cfg.Replicates != 1 {
		t.Fatalf("replicates default: %v", cfg.Replicates)
	}
	zero := sim.SweepConfig{}.Normalize()
	if zero.MitoCount != 800 {
		t.Fatalf("mito default: %v", zero.MitoCount)
	}
	high := sim.SweepConfig{Replicates: 150}.Normalize()
	if high.Replicates != sim.SweepMaxReplicates {
		t.Fatalf("replicates clamp: %v", high.Replicates)
	}
	if high.Threshold != sim.SweepDefaultThreshold {
		t.Fatalf("threshold default: %v", high.Threshold)
	}
	if high.NMJHealthThreshold != sim.SweepDefaultNMJThreshold {
		t.Fatalf("nmj threshold default: %v", high.NMJHealthThreshold)
	}
}

func TestSweepDeterministic(t *testing.T) {
	cfg := sim.SweepConfig{
		STMN2Min: 0.2, STMN2Max: 0.6, STMN2Steps: 3,
		SNPHMin: 0.2, SNPHMax: 0.8, SNPHSteps: 3,
		DurationS: 2, Seed: 7, MitoCount: 50, Replicates: 2,
	}
	a := sim.RunSweep(cfg, nil)
	b := sim.RunSweep(cfg, nil)
	if len(a.Cells) != 9 || len(b.Cells) != 9 {
		t.Fatalf("cell count: a=%d b=%d", len(a.Cells), len(b.Cells))
	}
	for i := range a.Cells {
		if a.Cells[i] != b.Cells[i] {
			t.Fatalf("cell %d differs between identical sweeps: %+v vs %+v", i, a.Cells[i], b.Cells[i])
		}
	}
}

func TestSweepGridShape(t *testing.T) {
	cfg := sim.SweepConfig{
		STMN2Min: 0.1, STMN2Max: 0.9, STMN2Steps: 4,
		SNPHMin: 0.2, SNPHMax: 0.8, SNPHSteps: 5,
		DurationS: 1, Seed: 3, MitoCount: 50,
	}
	res := sim.RunSweep(cfg, nil)
	if len(res.Cells) != 20 {
		t.Fatalf("cells: got %d want 20", len(res.Cells))
	}
	for _, c := range res.Cells {
		if c.STMN2 < 0.1-1e-9 || c.STMN2 > 0.9+1e-9 {
			t.Fatalf("stmn2 out of range: %v", c.STMN2)
		}
		if c.SNPH < 0.2-1e-9 || c.SNPH > 0.8+1e-9 {
			t.Fatalf("snph out of range: %v", c.SNPH)
		}
	}
	if res.Cells[0].STMN2 != 0.1 || res.Cells[0].SNPH != 0.2 {
		t.Fatalf("first cell is not the minimum corner: %+v", res.Cells[0])
	}
	if res.Cells[0].Replicates != 1 {
		t.Fatalf("default replicates: got %d want 1", res.Cells[0].Replicates)
	}
	last := res.Cells[len(res.Cells)-1]
	if math.Abs(last.STMN2-0.9) > 1e-9 || math.Abs(last.SNPH-0.8) > 1e-9 {
		t.Fatalf("last cell is not the maximum corner: %+v", last)
	}
}

func TestSweepProgressCompletes(t *testing.T) {
	cfg := sim.SweepConfig{
		STMN2Min: 0.3, STMN2Max: 0.5, STMN2Steps: 2,
		SNPHMin: 0.3, SNPHMax: 0.5, SNPHSteps: 2,
		DurationS: 1, Seed: 5, MitoCount: 50,
	}
	var mu sync.Mutex
	var calls [][2]int
	sim.RunSweep(cfg, func(done, total int) {
		mu.Lock()
		calls = append(calls, [2]int{done, total})
		mu.Unlock()
	})
	if len(calls) == 0 {
		t.Fatal("progress callback never fired")
	}
	if calls[0] != [2]int{0, 4} {
		t.Fatalf("first progress: got %+v want [0 4]", calls[0])
	}
	sawFinal := false
	for _, c := range calls {
		if c == [2]int{4, 4} {
			sawFinal = true
		}
	}
	if !sawFinal {
		t.Fatalf("never reported final progress: %+v", calls)
	}
}

func TestSweepReplicates(t *testing.T) {
	cfg := sim.SweepConfig{
		STMN2Min: 0.3, STMN2Max: 0.5, STMN2Steps: 2,
		SNPHMin: 0.3, SNPHMax: 0.5, SNPHSteps: 2,
		DurationS: 1, Seed: 5, MitoCount: 50, Replicates: 3,
	}
	var mu sync.Mutex
	var calls [][2]int
	res := sim.RunSweep(cfg, func(done, total int) {
		mu.Lock()
		calls = append(calls, [2]int{done, total})
		mu.Unlock()
	})
	if len(res.Cells) != 4 {
		t.Fatalf("cells: got %d want 4", len(res.Cells))
	}
	for _, c := range res.Cells {
		if c.Replicates != 3 {
			t.Fatalf("cell replicates: got %d want 3", c.Replicates)
		}
	}
	if len(calls) == 0 || calls[0] != [2]int{0, 12} {
		t.Fatalf("first progress: got %+v want [0 12]", calls)
	}
	sawFinal := false
	for _, c := range calls {
		if c == [2]int{12, 12} {
			sawFinal = true
		}
	}
	if !sawFinal {
		t.Fatalf("never reported final replicate progress: %+v", calls)
	}
}

func TestSweepStatsAndRawRuns(t *testing.T) {
	cfg := sim.SweepConfig{
		STMN2Min: 0.2, STMN2Max: 0.6, STMN2Steps: 2,
		SNPHMin: 0.2, SNPHMax: 0.8, SNPHSteps: 2,
		DurationS: 1, Seed: 5, MitoCount: 50, Replicates: 3,
	}
	res := sim.RunSweep(cfg, nil)
	if len(res.Cells) != 4 {
		t.Fatalf("cells: got %d want 4", len(res.Cells))
	}
	if len(res.Runs) != 12 {
		t.Fatalf("raw runs: got %d want 12", len(res.Runs))
	}
	if len(res.Boundary) != 2 {
		t.Fatalf("boundary rows: got %d want 2", len(res.Boundary))
	}
	for _, c := range res.Cells {
		if c.Replicates != 3 || c.Stats.N != 3 {
			t.Fatalf("cell replicates: %+v", c)
		}
		if c.Stats.DistalATPCI95Low > c.Stats.DistalATPMean || c.Stats.DistalATPCI95High < c.Stats.DistalATPMean {
			t.Fatalf("ci does not contain mean: %+v", c.Stats)
		}
		if c.Stats.SurvivalFraction < 0 || c.Stats.SurvivalFraction > 1 {
			t.Fatalf("survival fraction out of range: %+v", c.Stats)
		}
		if c.Stats.SurvivalCount < 0 || c.Stats.SurvivalCount > c.Stats.N {
			t.Fatalf("survival count out of range: %+v", c.Stats)
		}
	}
	for _, p := range res.Boundary {
		if p.Method == "" {
			t.Fatalf("boundary method empty: %+v", p)
		}
	}
	for cell := 0; cell < 4; cell++ {
		for rep := 0; rep < 3; rep++ {
			r := res.Runs[cell*3+rep]
			want := cfg.Seed + int64(rep)*104729
			if r.Seed != want {
				t.Fatalf("seed cell %d rep %d: got %d want %d", cell, rep, r.Seed, want)
			}
			if r.Cell != cell || r.Rep != rep {
				t.Fatalf("run identity: %+v", r)
			}
		}
	}
}

func TestSweepThresholdApplied(t *testing.T) {
	cfg := sim.SweepConfig{
		STMN2Min: 0.2, STMN2Max: 0.4, STMN2Steps: 2,
		SNPHMin: 0.2, SNPHMax: 0.4, SNPHSteps: 2,
		DurationS: 1, Seed: 5, MitoCount: 50, Replicates: 2,
		Threshold: 3.0, NMJHealthThreshold: 0.4,
	}
	res := sim.RunSweep(cfg, nil)
	if res.Threshold != 3.0 || res.Config.Threshold != 3.0 {
		t.Fatalf("threshold not applied: %+v", res.Config)
	}
	if res.NMJHealthThreshold != 0.4 || res.Config.NMJHealthThreshold != 0.4 {
		t.Fatalf("nmj threshold not applied: %+v", res.Config)
	}
}

func TestSweepCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(30 * time.Millisecond)
		cancel()
	}()
	cfg := sim.SweepConfig{
		STMN2Min: 0.2, STMN2Max: 0.8, STMN2Steps: 5,
		SNPHMin: 0.2, SNPHMax: 0.8, SNPHSteps: 5,
		DurationS: 60, Seed: 5, MitoCount: 50, Replicates: 1,
	}
	_, err := sim.RunSweepContext(ctx, cfg, nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel error: got %v want context.Canceled", err)
	}
}

func TestSweepCancelMidCell(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(30 * time.Millisecond)
		cancel()
	}()
	cfg := sim.SweepConfig{
		STMN2Min: 0.2, STMN2Max: 0.8, STMN2Steps: 2,
		SNPHMin: 0.2, SNPHMax: 0.8, SNPHSteps: 2,
		DurationS: 600, Seed: 5, MitoCount: 50, Replicates: 1,
	}
	start := time.Now()
	_, err := sim.RunSweepContext(ctx, cfg, nil)
	elapsed := time.Since(start)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel error: got %v want context.Canceled", err)
	}
	if elapsed >= 2*time.Second {
		t.Fatalf("mid-cell cancel took %v, want < 2s", elapsed)
	}
}
