package bio

import (
	"fmt"
	"math"

	"github.com/muhammadbadar1998/als-sim/internal/engine"
)

const (
	schedTargetSTMN2 uint8 = iota + 1
	schedTargetSNPHAnchor
	schedTargetSNPHRelease
	schedTargetNMJDemand
	schedTargetActivityRate
	schedTargetROSLeak
	schedTargetCaInflux
)

const (
	schedModeStep uint8 = iota + 1
	schedModeRamp
	schedModePulse
)

type compiledEvent struct {
	target     uint8
	mode       uint8
	timeS      float64
	endTimeS   float64
	triggerATP float64
	periodS    float64
	dutyCycle  float64
	value      float64
	offValue   float64
	triggered  bool
	trigTime   float64
}

type activeStepParams struct {
	stmn2        float64
	snphAnchor   float64
	snphRelease  float64
	nmjDemand    float64
	activityRate float64
	rosLeak      float64
	caInflux     float64
}

func compileSchedule(events []engine.InterventionEvent) ([]compiledEvent, error) {
	if len(events) == 0 {
		return nil, nil
	}
	out := make([]compiledEvent, 0, len(events))
	for i, ev := range events {
		var target uint8
		switch ev.TargetKey {
		case KeySTMN2:
			target = schedTargetSTMN2
		case KeySNPHAnchor:
			target = schedTargetSNPHAnchor
		case KeySNPHRelease:
			target = schedTargetSNPHRelease
		case KeyNMJDemand:
			target = schedTargetNMJDemand
		case KeyActivityRate:
			target = schedTargetActivityRate
		case KeyROSDamageLeak:
			target = schedTargetROSLeak
		case KeyCaInfluxRate:
			target = schedTargetCaInflux
		default:
			return nil, fmt.Errorf("schedule event %d: unsupported target_key %q", i, ev.TargetKey)
		}
		modeStr := ev.Mode
		if modeStr == "" {
			modeStr = "step"
		}
		var mode uint8
		switch modeStr {
		case "step":
			mode = schedModeStep
		case "ramp":
			mode = schedModeRamp
			if ev.EndTimeS <= ev.TimeS {
				return nil, fmt.Errorf("schedule event %d: ramp requires end_time_s > time_s", i)
			}
		case "pulse":
			mode = schedModePulse
			if ev.PeriodS <= 0 {
				return nil, fmt.Errorf("schedule event %d: pulse requires period_s > 0", i)
			}
			if ev.DutyCycle <= 0 || ev.DutyCycle > 1 {
				return nil, fmt.Errorf("schedule event %d: pulse requires duty_cycle in (0, 1]", i)
			}
		default:
			return nil, fmt.Errorf("schedule event %d: unknown mode %q", i, ev.Mode)
		}
		out = append(out, compiledEvent{
			target:     target,
			mode:       mode,
			timeS:      ev.TimeS,
			endTimeS:   ev.EndTimeS,
			triggerATP: ev.TriggerATPLt,
			periodS:    ev.PeriodS,
			dutyCycle:  ev.DutyCycle,
			value:      ev.Value,
			offValue:   ev.OffValue,
		})
	}
	return out, nil
}

// SetSchedule validates and compiles a deterministic intervention timeline.
func (m *Module) SetSchedule(events []engine.InterventionEvent) error {
	compiled, err := compileSchedule(events)
	if err != nil {
		return err
	}
	m.rawSchedule = append([]engine.InterventionEvent(nil), events...)
	m.compiledSched = compiled
	return nil
}

// Schedule returns a copy of the configured intervention timeline.
func (m *Module) Schedule() []engine.InterventionEvent {
	return append([]engine.InterventionEvent(nil), m.rawSchedule...)
}

func (m *Module) resetScheduleTriggers() {
	for i := range m.compiledSched {
		m.compiledSched[i].triggered = false
		m.compiledSched[i].trigTime = 0
	}
}

func (m *Module) evalSchedule(s *engine.State) activeStepParams {
	p := m.p
	ap := activeStepParams{
		stmn2:        p.STMN2,
		snphAnchor:   p.SNPHAnchor,
		snphRelease:  p.SNPHRelease,
		nmjDemand:    p.NMJDemand,
		activityRate: p.ActivityRate,
		rosLeak:      p.ROSDamageLeak,
		caInflux:     p.CaInfluxRate,
	}
	if len(m.compiledSched) == 0 {
		return ap
	}
	t := s.Time
	distalATP := float64(s.Obs.DistalATP)
	for i := range m.compiledSched {
		ev := &m.compiledSched[i]
		active := false
		tStart := ev.timeS
		if ev.triggerATP > 0 {
			if !ev.triggered && t >= ev.timeS && distalATP < ev.triggerATP {
				ev.triggered = true
				ev.trigTime = t
			}
			if ev.triggered {
				active = true
				tStart = ev.trigTime
			}
		} else if t >= ev.timeS {
			active = true
		}
		if !active {
			continue
		}
		var val float64
		switch ev.mode {
		case schedModeStep:
			val = ev.value
		case schedModeRamp:
			span := ev.endTimeS - tStart
			if span <= 0 || t >= ev.endTimeS {
				val = ev.value
			} else {
				frac := (t - tStart) / span
				if frac < 0 {
					frac = 0
				}
				if frac > 1 {
					frac = 1
				}
				base := ev.offValue
				val = base + (ev.value-base)*frac
			}
		case schedModePulse:
			phase := math.Mod(t-tStart, ev.periodS)
			if phase < ev.dutyCycle*ev.periodS {
				val = ev.value
			} else {
				val = ev.offValue
			}
		}
		switch ev.target {
		case schedTargetSTMN2:
			ap.stmn2 = clampUnit(val)
		case schedTargetSNPHAnchor:
			ap.snphAnchor = clampUnit(val)
		case schedTargetSNPHRelease:
			ap.snphRelease = clampRange(val, 0, 1)
		case schedTargetNMJDemand:
			ap.nmjDemand = clampRange(val, 0, 20)
		case schedTargetActivityRate:
			ap.activityRate = clampRange(val, 0, 20)
		case schedTargetROSLeak:
			ap.rosLeak = clampRange(val, 0, 2)
		case schedTargetCaInflux:
			ap.caInflux = clampRange(val, 0, 10)
		}
	}
	return ap
}

func clampUnit(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func clampRange(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
