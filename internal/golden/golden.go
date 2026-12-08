// Package golden implements the determinism gate: fixed configurations and
// seeds are fingerprinted (state signature plus final telemetry), and fresh
// runs must reproduce the committed golden file. A silent model change, like
// the velocity-compounding bug, breaks the gate instead of silently
// invalidating the recorded results.
package golden

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/muhammadbadar1998/als-sim/internal/bio"
	"github.com/muhammadbadar1998/als-sim/internal/engine"
)

// Row is one fixed-configuration fingerprint.
type Row struct {
	Config    string           `json:"config"`
	Seed      int64            `json:"seed"`
	Signature string           `json:"signature"`
	Telemetry engine.Telemetry `json:"telemetry"`
}

// Path returns the committed golden file.
func Path() string {
	return filepath.Join("testdata", "golden.json")
}

// Matrix returns the fixed configurations the gate fingerprints: the four
// preset scenarios at seeds 1-2 plus two sweep-grid cells.
func Matrix() []Row {
	scenarios := []struct{ cfg, key string }{
		{"baseline", "baseline"},
		{"als", "stmn2-loss-snph-brake"},
		{"release", "stmn2-loss-snph-release"},
		{"dual", "dual-rescue"},
	}
	var rows []Row
	for _, s := range scenarios {
		for _, seed := range []int64{1, 2} {
			rows = append(rows, Row{Config: s.cfg, Seed: seed})
		}
	}
	rows = append(rows,
		Row{Config: "sweep:stmn2=0.5,snph=0.5", Seed: 1},
		Row{Config: "sweep:stmn2=0.2,snph=0.8", Seed: 1},
	)
	return rows
}

// Compute runs the full matrix and returns the fingerprints.
func Compute() ([]Row, error) {
	rows := Matrix()
	for i := range rows {
		r, err := runRow(rows[i])
		if err != nil {
			return nil, err
		}
		rows[i] = r
	}
	return rows, nil
}

// Load reads the committed golden file.
func Load() ([]Row, error) {
	raw, err := os.ReadFile(Path())
	if err != nil {
		return nil, err
	}
	var rows []Row
	if err := json.Unmarshal(raw, &rows); err != nil {
		return nil, err
	}
	return rows, nil
}

// Check compares fresh fingerprints to the committed file.
func Check() error {
	fresh, err := Compute()
	if err != nil {
		return err
	}
	committed, err := Load()
	if err != nil {
		return fmt.Errorf("golden file %s missing; regenerate with GOLDEN_UPDATE=1: %w", Path(), err)
	}
	if len(fresh) != len(committed) {
		return fmt.Errorf("golden matrix changed: fresh %d rows, committed %d", len(fresh), len(committed))
	}
	for i := range fresh {
		if fresh[i].Config != committed[i].Config || fresh[i].Seed != committed[i].Seed {
			return fmt.Errorf("golden matrix mismatch at %d: fresh %q/%d, committed %q/%d", i, fresh[i].Config, fresh[i].Seed, committed[i].Config, committed[i].Seed)
		}
		if fresh[i].Signature != committed[i].Signature {
			return fmt.Errorf("golden signature drift on %q seed %d: fresh %s, committed %s", fresh[i].Config, fresh[i].Seed, fresh[i].Signature, committed[i].Signature)
		}
	}
	return nil
}

// Write regenerates the committed golden file (the documented bump procedure).
func Write() error {
	rows, err := Compute()
	if err != nil {
		return err
	}
	raw, err := json.MarshalIndent(rows, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	return os.WriteFile(Path(), raw, 0o644)
}

// snphReleaseForBrake mirrors the sweep mapping in internal/sim so the grid
// cells match the phase diagram runs.
func snphReleaseForBrake(brake float64) float64 {
	if brake < 0 {
		brake = 0
	}
	if brake > 1 {
		brake = 1
	}
	return 0.80 + (0.02-0.80)*brake
}

func runRow(row Row) (Row, error) {
	m := bio.New()
	p := m.DefaultParams()
	apply := func(overrides map[string]float64) {
		for k, v := range overrides {
			p[k] = v
		}
	}
	switch row.Config {
	case "baseline":
	case "als":
		apply(map[string]float64{bio.KeySTMN2: 0.10, bio.KeySNPHAnchor: 0.95, bio.KeySNPHRelease: 0.02})
	case "release":
		apply(map[string]float64{bio.KeySTMN2: 0.10, bio.KeySNPHAnchor: 0.05, bio.KeySNPHRelease: 0.80})
	case "dual":
		apply(map[string]float64{bio.KeySTMN2: 0.80, bio.KeySNPHAnchor: 0.20, bio.KeySNPHRelease: 0.40})
	case "sweep:stmn2=0.5,snph=0.5":
		apply(map[string]float64{bio.KeySTMN2: 0.5, bio.KeySNPHAnchor: 0.5, bio.KeySNPHRelease: snphReleaseForBrake(0.5)})
	case "sweep:stmn2=0.2,snph=0.8":
		apply(map[string]float64{bio.KeySTMN2: 0.2, bio.KeySNPHAnchor: 0.8, bio.KeySNPHRelease: snphReleaseForBrake(0.8)})
	default:
		return row, fmt.Errorf("unknown golden config %q", row.Config)
	}
	if err := m.SetParams(p); err != nil {
		return row, err
	}
	rng := engine.NewRNG(row.Seed)
	s := m.NewState()
	s.Seed = row.Seed
	m.Init(s, rng)
	for i := 0; i < 12000; i++ {
		m.Step(s, rng, 0.01)
		s.Time += 0.01
		s.Step++
	}
	tel := m.Observe(s)
	sig := s.Signature()
	row.Signature = hex.EncodeToString(sig[:])
	row.Telemetry = tel
	return row, nil
}
