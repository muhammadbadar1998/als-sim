package engine

import (
	"fmt"
	"math"
)

// ParamKind controls the dashboard input type.
type ParamKind uint8

const (
	ParamFloat ParamKind = iota
	ParamInt
	ParamBool
	ParamEnum
)

// ApplyMode controls when a parameter change takes effect.
type ApplyMode uint8

const (
	ApplyLive ApplyMode = iota
	ApplyRestart
)

// ParamSpec declares one simulation parameter for the engine and the dashboard.
type ParamSpec struct {
	Key     string    `json:"key"`
	Label   string    `json:"label"`
	Group   string    `json:"group"`
	Section string    `json:"section"`
	Unit    string    `json:"unit,omitempty"`
	Kind    ParamKind `json:"kind"`
	Default float64   `json:"default"`
	Min     float64   `json:"min"`
	Max     float64   `json:"max"`
	Step    float64   `json:"step"`
	Options []string  `json:"options,omitempty"`
	Apply   ApplyMode `json:"apply"`
}

// Params is the external, JSON-friendly parameter set.
type Params map[string]float64

// DefaultParams builds the defaults declared by the module specs.
func DefaultParams(specs []ParamSpec) Params {
	p := make(Params, len(specs))
	for _, s := range specs {
		p[s.Key] = s.Default
	}
	return p
}

// CloneParams returns a copy of p.
func CloneParams(p Params) Params {
	out := make(Params, len(p))
	for k, v := range p {
		out[k] = v
	}
	return out
}

// ValidateParams checks unknown keys, ranges, integer-ness, and enum bounds.
func ValidateParams(specs []ParamSpec, p Params) error {
	known := make(map[string]ParamSpec, len(specs))
	for _, s := range specs {
		known[s.Key] = s
	}
	for k := range p {
		if _, ok := known[k]; !ok {
			return fmt.Errorf("unknown parameter %q", k)
		}
	}
	for _, s := range specs {
		v, ok := p[s.Key]
		if !ok {
			return fmt.Errorf("missing parameter %q", s.Key)
		}
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return fmt.Errorf("parameter %q must be finite", s.Key)
		}
		if v < s.Min || v > s.Max {
			return fmt.Errorf("parameter %q out of range [%g, %g]: %g", s.Key, s.Min, s.Max, v)
		}
		switch s.Kind {
		case ParamInt:
			if math.Abs(v-math.Round(v)) > 1e-9 {
				return fmt.Errorf("parameter %q must be an integer", s.Key)
			}
		case ParamBool:
			if v != 0 && v != 1 {
				return fmt.Errorf("parameter %q must be 0 or 1", s.Key)
			}
		case ParamEnum:
			i := int(math.Round(v))
			if i < 0 || i >= len(s.Options) {
				return fmt.Errorf("parameter %q has invalid option index %d", s.Key, i)
			}
		}
	}
	return nil
}

// ParamValue returns a parameter with its default fallback.
func ParamValue(p Params, key string, def float64) float64 {
	if v, ok := p[key]; ok {
		return v
	}
	return def
}
