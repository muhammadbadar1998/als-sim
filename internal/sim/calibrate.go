package sim

import (
	"fmt"
	"math"

	"github.com/muhammadbadar1998/als-sim/internal/bio"
	"github.com/muhammadbadar1998/als-sim/internal/engine"
)

// ScorecardRow pairs one published or directional target with its observed
// model measurement under the evaluated parameters.
type ScorecardRow struct {
	Target      bio.ValidationTarget `json:"target"`
	Observed    float64              `json:"observed"`
	HasObserved bool                 `json:"has_observed"`
	Status      string               `json:"status"`
	Note        string               `json:"note,omitempty"`
}

// CalibrationScorecard summarizes how the active parameters perform against
// every target in bio.ValidationTargets().
type CalibrationScorecard struct {
	Seeds          int            `json:"seeds"`
	DurationS      float64        `json:"duration_s"`
	Passed         int            `json:"passed"`
	Deviations     int            `json:"deviations"`
	Total          int            `json:"total"`
	AnchorsPassed  int            `json:"anchors_passed"`
	AnchorsTotal   int            `json:"anchors_total"`
	EmergentPassed int            `json:"emergent_passed"`
	EmergentTotal  int            `json:"emergent_total"`
	Rows           []ScorecardRow `json:"rows"`
}

// EvaluateValidationTargets runs deterministic benchmarks for the supplied
// parameter set and scores every target in bio.ValidationTargets().
func EvaluateValidationTargets(params engine.Params, seeds int, durationS float64) (CalibrationScorecard, error) {
	targets, err := bio.ValidationTargets()
	if err != nil {
		return CalibrationScorecard{}, err
	}
	if seeds < 1 {
		seeds = 1
	}
	if seeds > 10 {
		seeds = 10
	}
	if durationS <= 0 {
		durationS = 30
	}
	if durationS > 120 {
		durationS = 120
	}
	baseMod := bio.New()
	merged := baseMod.DefaultParams()
	for k, v := range params {
		merged[k] = v
	}
	if err := baseMod.SetParams(merged); err != nil {
		return CalibrationScorecard{}, err
	}

	motileHealthy, velHealthy, ffRate := measureTransportPhenotypes(merged, seeds, durationS)
	snphLowParams := engine.CloneParams(merged)
	snphLowParams[bio.KeySNPHAnchor] = 0.05
	motileSnphLow, _, _ := measureTransportPhenotypes(snphLowParams, seeds, durationS)
	recovRatio := measureSTMN2RecoveryRatio(merged, math.Max(durationS, 60))
	homeoDur := 300.0
	if durationS < 20 {
		homeoDur = math.Max(durationS, 120)
	}
	homeoHealth := measureHealthyHomeostasis(merged, homeoDur)

	card := CalibrationScorecard{
		Seeds:     seeds,
		DurationS: durationS,
		Total:     len(targets),
		Rows:      make([]ScorecardRow, 0, len(targets)),
	}

	for _, t := range targets {
		row := ScorecardRow{Target: t, HasObserved: true}
		switch t.ID {
		case "density_healthy":
			lanes := math.Max(1, merged[bio.KeyLanes])
			length10 := math.Max(1, merged[bio.KeyAxonLength]/10.0)
			row.Observed = (merged[bio.KeyMitoCount] / lanes) / length10
		case "motile_fraction_healthy":
			row.Observed = motileHealthy
		case "motile_fraction_snph_low":
			row.Observed = motileSnphLow
		case "velocity_healthy":
			row.Observed = velHealthy
		case "fission_fusion_rate":
			row.Observed = ffRate
		case "atp_diffusion":
			row.Observed = merged[bio.KeyATPDiffusion]
		case "pcr_diffusion":
			row.Observed = merged[bio.KeyPCrDiffusion]
		case "stmn2_depletion":
			row.Observed = 1 - merged[bio.KeySTMN2]
		case "stmn2_recovery":
			row.Observed = recovRatio
			if recovRatio >= 1.2 {
				row.Status = "pass"
				row.Note = fmt.Sprintf("STMN2=0.10 retains %.2fx more broken tracks than STMN2=0.80", recovRatio)
			} else {
				row.Status = "deviation"
				row.Note = fmt.Sprintf("recovery ratio %.2fx below 1.20 directional margin", recovRatio)
			}
		case "healthy_homeostasis_300s":
			row.Observed = homeoHealth
			if homeoHealth >= t.Min && homeoHealth <= t.Max {
				row.Status = "pass"
				row.Note = fmt.Sprintf("surviving %.0f s homeostasis mean mito health %.3f", homeoDur, homeoHealth)
			} else {
				row.Status = "deviation"
				row.Note = fmt.Sprintf("failed %.0f s homeostasis (value %.3f < %.2f)", homeoDur, homeoHealth, t.Min)
			}
		default:
			row.HasObserved = false
			row.Status = "info"
		}
		if row.Status == "" {
			if t.HasRange {
				if row.Observed >= t.Min && row.Observed <= t.Max {
					row.Status = "pass"
				} else {
					row.Status = "deviation"
				}
			} else if t.HasValue {
				if math.Abs(row.Observed-t.Value) <= 0.35*math.Abs(t.Value) {
					row.Status = "pass"
				} else {
					row.Status = "deviation"
				}
			} else {
				row.Status = "info"
			}
		}
		if t.TargetKind == "anchor" {
			card.AnchorsTotal++
			if row.Status == "pass" {
				card.AnchorsPassed++
			}
		} else {
			card.EmergentTotal++
			if row.Status == "pass" {
				card.EmergentPassed++
			}
		}
		if row.Status == "pass" {
			card.Passed++
		} else if row.Status == "deviation" {
			card.Deviations++
		}
		card.Rows = append(card.Rows, row)
	}
	return card, nil
}

func measureTransportPhenotypes(params engine.Params, seeds int, durationS float64) (motileFrac, meanVel, ffPerMitoMin float64) {
	ticks := int(math.Round(durationS / 0.01))
	if ticks < 1 {
		ticks = 1
	}
	minutes := durationS / 60.0
	for s := 1; s <= seeds; s++ {
		m := bio.New()
		_ = m.SetParams(params)
		rng := engine.NewRNG(int64(s))
		st := m.NewState()
		st.Seed = int64(s)
		m.Init(st, rng)
		for i := 0; i < ticks; i++ {
			m.Step(st, rng, 0.01)
			st.Time += 0.01
			st.Step++
		}
		tel := m.Observe(st)
		total := len(st.Cargo.X)
		if total > 0 {
			motile := 0
			velSum := 0.0
			velN := 0
			for i := range st.Cargo.X {
				cs := engine.CargoState(st.Cargo.State[i])
				if cs == engine.CargoAnterograde || cs == engine.CargoRetrograde {
					motile++
				}
				if st.Cargo.Vel[i] > 0 {
					velSum += float64(st.Cargo.Vel[i])
					velN++
				}
			}
			motileFrac += float64(motile) / float64(total)
			if velN > 0 {
				meanVel += velSum / float64(velN)
			}
			ffPerMitoMin += float64(tel.Fused+tel.Fissioned) / (float64(total) * minutes)
		}
	}
	fs := float64(seeds)
	return motileFrac / fs, meanVel / fs, ffPerMitoMin / fs
}

func measureSTMN2RecoveryRatio(base engine.Params, durationS float64) float64 {
	runArm := func(stmn2 float64) float64 {
		p := engine.CloneParams(base)
		p[bio.KeySTMN2] = stmn2
		p[bio.KeyTrackCatastrophe] = 0
		if p[bio.KeyTrackRepair] <= 0 {
			p[bio.KeyTrackRepair] = 0.01
		}
		m := bio.New()
		_ = m.SetParams(p)
		rng := engine.NewRNG(77)
		st := m.NewState()
		m.Init(st, rng)
		for i := range st.Tracks.Broken {
			if i%2 == 0 {
				st.Tracks.Broken[i] = 1
				st.Tracks.Integrity[i] = 0.15
			}
		}
		ticks := int(math.Round(durationS / 0.01))
		for i := 0; i < ticks; i++ {
			m.Step(st, rng, 0.01)
			st.Time += 0.01
			st.Step++
		}
		return m.Observe(st).BreakFraction
	}
	remLow := runArm(0.10)
	remHigh := runArm(0.80)
	return remLow / math.Max(0.01, remHigh)
}

func measureHealthyHomeostasis(base engine.Params, durationS float64) float64 {
	m := bio.New()
	if err := m.SetParams(base); err != nil {
		return 0
	}
	rng := engine.NewRNG(91)
	st := m.NewState()
	st.Seed = 91
	m.Init(st, rng)
	ticks := int(math.Round(durationS / 0.01))
	if ticks < 1 {
		ticks = 1
	}
	for i := 0; i < ticks; i++ {
		m.Step(st, rng, 0.01)
		st.Time += 0.01
		st.Step++
	}
	tel := m.Observe(st)
	if tel.DistalATP < base[bio.KeyNMJThreshold] || tel.NMJHealth < 0.50 {
		return 0
	}
	return tel.MeanMitoHealth
}
