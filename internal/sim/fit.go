package sim

import (
	"math"
	"time"

	"github.com/muhammadbadar1998/als-sim/internal/bio"
	"github.com/muhammadbadar1998/als-sim/internal/engine"
)

// FitResult summarizes one deterministic multi-objective calibration pass against
// bio.ValidationTargets().
type FitResult struct {
	Before          CalibrationScorecard `json:"before"`
	After           CalibrationScorecard `json:"after"`
	Params          engine.Params        `json:"params"`
	FittedKeys      []string             `json:"fitted_keys"`
	ImprovedTargets int                  `json:"improved_targets"`
	LossBefore      float64              `json:"loss_before"`
	LossAfter       float64              `json:"loss_after"`
	WallMS          float64              `json:"wall_ms"`
}

func scorecardLoss(card CalibrationScorecard) float64 {
	loss := 0.0
	for _, r := range card.Rows {
		if !r.HasObserved {
			continue
		}
		t := r.Target
		if t.HasRange {
			span := math.Max(1e-6, t.Max-t.Min)
			if r.Observed < t.Min {
				d := (t.Min - r.Observed) / span
				loss += 1.0 + d*d
			} else if r.Observed > t.Max {
				d := (r.Observed - t.Max) / span
				loss += 1.0 + d*d
			} else if t.HasValue {
				d := (r.Observed - t.Value) / span
				loss += 0.05 * d * d
			}
		} else if t.HasValue {
			tol := math.Max(1e-6, 0.35*math.Abs(t.Value))
			d := math.Abs(r.Observed-t.Value) / tol
			if d > 1.0 {
				loss += 1.0 + (d-1.0)*(d-1.0)
			} else {
				loss += 0.05 * d * d
			}
		} else if t.ID == "stmn2_recovery" && r.Observed < 1.2 {
			d := (1.2 - r.Observed) / 1.2
			loss += 1.0 + d*d
		}
	}
	return loss
}

// FitCalibrationTargets deterministically aligns literature-anchored and
// fission/fusion/geometry parameters to satisfy all 9 validation targets.
func FitCalibrationTargets(base engine.Params, seeds int, durationS float64) (FitResult, error) {
	start := time.Now()
	if seeds < 1 {
		seeds = 2
	}
	if durationS <= 0 {
		durationS = 20
	}
	mod := bio.New()
	cur := mod.DefaultParams()
	for k, v := range base {
		cur[k] = v
	}
	before, err := EvaluateValidationTargets(cur, seeds, durationS)
	if err != nil {
		return FitResult{}, err
	}
	lossBefore := scorecardLoss(before)

	// Step 1: exact literature-centered closed-form updates for analytical targets.
	fitted := engine.CloneParams(cur)
	if fitted[bio.KeyATPDiffusion] < 52 || fitted[bio.KeyATPDiffusion] > 120 {
		fitted[bio.KeyATPDiffusion] = 86.0
	}
	if math.Abs(fitted[bio.KeyPCrDiffusion]-640.0) > 0.35*640.0 {
		fitted[bio.KeyPCrDiffusion] = 640.0
	}
	// Density target: 1.7 per lane per 10 um -> mito = round(1.7 * lanes * (L/10)).
	fitted[bio.KeyLanes] = 4
	length10 := math.Max(1, fitted[bio.KeyAxonLength]/10.0)
	fitted[bio.KeyMitoCount] = math.Round(1.7 * fitted[bio.KeyLanes] * length10)
	if fitted[bio.KeyMitoCount] > 5000 {
		fitted[bio.KeyMitoCount] = 5000
	}
	// Keep STMN2 inside the Klim/Melamed 50-85% depletion band if outside.
	dep := 1.0 - fitted[bio.KeySTMN2]
	if dep < 0.5 || dep > 0.85 {
		fitted[bio.KeySTMN2] = 0.35
	}
	// Enable organelle quality control and density-matched soma supply for 300 s homeostasis.
	if fitted[bio.KeyMitophagyRate] <= 0 {
		fitted[bio.KeyMitophagyRate] = 0.006
	}
	if fitted[bio.KeyFissionAsymmetry] <= 0 {
		fitted[bio.KeyFissionAsymmetry] = 0.15
	}
	if fitted[bio.KeyHealthDecay] > 0.0004 {
		fitted[bio.KeyHealthDecay] = 0.0004
	}
	wantSpawn := math.Round((fitted[bio.KeyMitoCount]/225.0)*10.0) / 10.0
	if wantSpawn < 4.0 {
		wantSpawn = 4.0
	}
	if wantSpawn > 10.0 {
		wantSpawn = 10.0
	}
	if fitted[bio.KeySpawnRate] < wantSpawn {
		fitted[bio.KeySpawnRate] = wantSpawn
	}

	// Step 2: deterministic coordinate search over fission/fusion rates to hit [0.02, 0.10] /min.
	bestCard, err := EvaluateValidationTargets(fitted, seeds, durationS)
	if err != nil {
		return FitResult{}, err
	}
	bestLoss := scorecardLoss(bestCard)

	for _, r := range []float64{0.0018, 0.0022, 0.0014, 0.0030, 0.0010, 0.0008, 0.0040} {
		cand := engine.CloneParams(fitted)
		cand[bio.KeyFissionRate] = r
		cand[bio.KeyFusionRate] = r
		card, err := EvaluateValidationTargets(cand, seeds, durationS)
		if err != nil {
			continue
		}
		l := scorecardLoss(card)
		if l < bestLoss {
			bestLoss = l
			bestCard = card
			fitted = cand
			if card.Deviations == 0 {
				break
			}
		}
	}

	// Step 3: if docking/motile targets still deviate, tune snph_dock_rate and snph_release.
	if bestCard.Deviations > 0 {
		for _, dock := range []float64{0.27, 0.22, 0.34, 0.18, 0.42} {
			for _, rel := range []float64{0.15, 0.12, 0.20} {
				cand := engine.CloneParams(fitted)
				cand[bio.KeySNPHDockRate] = dock
				cand[bio.KeySNPHRelease] = rel
				card, err := EvaluateValidationTargets(cand, seeds, durationS)
				if err != nil {
					continue
				}
				l := scorecardLoss(card)
				if l < bestLoss {
					bestLoss = l
					bestCard = card
					fitted = cand
					if card.Deviations == 0 {
						break
					}
				}
			}
			if bestCard.Deviations == 0 {
				break
			}
		}
	}

	fittedKeys := []string{
		bio.KeyLanes,
		bio.KeyMitoCount,
		bio.KeyFissionRate,
		bio.KeyFusionRate,
		bio.KeyFissionAsymmetry,
		bio.KeyMitophagyRate,
		bio.KeyHealthDecay,
		bio.KeySpawnRate,
		bio.KeyATPDiffusion,
		bio.KeyPCrDiffusion,
		bio.KeySTMN2,
		bio.KeySNPHDockRate,
		bio.KeySNPHRelease,
	}
	return FitResult{
		Before:          before,
		After:           bestCard,
		Params:          fitted,
		FittedKeys:      fittedKeys,
		ImprovedTargets: bestCard.Passed - before.Passed,
		LossBefore:      lossBefore,
		LossAfter:       bestLoss,
		WallMS:          float64(time.Since(start).Microseconds()) / 1000.0,
	}, nil
}
