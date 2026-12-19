package dashboard

import (
	"fmt"
	"sync"

	"github.com/muhammadbadar1998/als-sim/internal/bio"
	"github.com/muhammadbadar1998/als-sim/internal/engine"
	"github.com/muhammadbadar1998/als-sim/internal/sim"
)

// TwinStateView is the synchronized A/B split-screen snapshot.
type TwinStateView struct {
	Active     bool             `json:"active"`
	PresetA    string           `json:"preset_a,omitempty"`
	PresetB    string           `json:"preset_b,omitempty"`
	LabelA     string           `json:"label_a,omitempty"`
	LabelB     string           `json:"label_b,omitempty"`
	Seed       int64            `json:"seed"`
	Speed      float64          `json:"speed"`
	A          engine.StateView `json:"a,omitempty"`
	B          engine.StateView `json:"b,omitempty"`
	DeltaATP   float64          `json:"delta_atp"`
	DeltaTrack float64          `json:"delta_track"`
	DeltaJam   float64          `json:"delta_jam"`
	DeltaROS   float64          `json:"delta_ros"`
}

// TwinManager runs two identical-seed simulators in lockstep for split-screen comparison.
type TwinManager struct {
	mu      sync.RWMutex
	active  bool
	presetA string
	presetB string
	labelA  string
	labelB  string
	seed    int64
	speed   float64
	runnerA *engine.Runner
	runnerB *engine.Runner
}

// NewTwinManager constructs an idle twin simulation manager.
func NewTwinManager() *TwinManager {
	return &TwinManager{speed: 4}
}

// Start initializes and begins lockstep A/B simulation.
func (tm *TwinManager) Start(presetA, presetB string, overridesA, overridesB engine.Params, seed int64, speed float64) (TwinStateView, error) {
	if seed <= 0 {
		seed = 1
	}
	if speed <= 0 {
		speed = 4
	}
	if speed > 64 {
		speed = 64
	}
	buildRunner := func(name string, overrides engine.Params) (*engine.Runner, string, error) {
		p, ok := sim.PresetByName(name)
		if !ok {
			return nil, "", fmt.Errorf("unknown preset %q", name)
		}
		mod := bio.New()
		params := p.Params()
		for k, v := range overrides {
			params[k] = v
		}
		if err := mod.SetParams(params); err != nil {
			return nil, "", fmt.Errorf("preset %q params: %w", name, err)
		}
		cfg := engine.DefaultConfig(seed)
		cfg.StartPlaying = true
		r, err := engine.NewRunner(mod, cfg)
		if err != nil {
			return nil, "", err
		}
		r.SetSpeed(speed)
		return r, p.Label, nil
	}
	rA, labelA, err := buildRunner(presetA, overridesA)
	if err != nil {
		return TwinStateView{}, err
	}
	rB, labelB, err := buildRunner(presetB, overridesB)
	if err != nil {
		return TwinStateView{}, err
	}
	tm.mu.Lock()
	tm.active = true
	tm.presetA = presetA
	tm.presetB = presetB
	tm.labelA = labelA
	tm.labelB = labelB
	tm.seed = seed
	tm.speed = speed
	tm.runnerA = rA
	tm.runnerB = rB
	view := tm.stateLocked()
	tm.mu.Unlock()
	return view, nil
}

// Stop halts and clears the active twin simulation.
func (tm *TwinManager) Stop() {
	tm.mu.Lock()
	tm.active = false
	tm.runnerA = nil
	tm.runnerB = nil
	tm.mu.Unlock()
}

// Active reports whether a twin simulation is currently running.
func (tm *TwinManager) Active() bool {
	tm.mu.RLock()
	defer tm.mu.RUnlock()
	return tm.active
}

// Advance steps both twin universes in lockstep when active.
func (tm *TwinManager) Advance(dtWall float64) bool {
	tm.mu.RLock()
	active := tm.active
	rA := tm.runnerA
	rB := tm.runnerB
	tm.mu.RUnlock()
	if !active || rA == nil || rB == nil {
		return false
	}
	rA.Advance(dtWall)
	rB.Advance(dtWall)
	return true
}

// State returns the current twin comparison snapshot.
func (tm *TwinManager) State() TwinStateView {
	tm.mu.RLock()
	defer tm.mu.RUnlock()
	return tm.stateLocked()
}

func (tm *TwinManager) stateLocked() TwinStateView {
	if !tm.active || tm.runnerA == nil || tm.runnerB == nil {
		return TwinStateView{Active: false}
	}
	a := tm.runnerA.StateView()
	b := tm.runnerB.StateView()
	return TwinStateView{
		Active:     true,
		PresetA:    tm.presetA,
		PresetB:    tm.presetB,
		LabelA:     tm.labelA,
		LabelB:     tm.labelB,
		Seed:       tm.seed,
		Speed:      tm.speed,
		A:          a,
		B:          b,
		DeltaATP:   b.Telemetry.DistalATP - a.Telemetry.DistalATP,
		DeltaTrack: b.Telemetry.MeanTrackIntegrity - a.Telemetry.MeanTrackIntegrity,
		DeltaJam:   b.Telemetry.TrueJamFraction - a.Telemetry.TrueJamFraction,
		DeltaROS:   b.Telemetry.MeanROS - a.Telemetry.MeanROS,
	}
}
