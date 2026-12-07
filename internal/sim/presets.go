package sim

import (
	"github.com/muhammadbadar1998/als-sim/internal/bio"
	"github.com/muhammadbadar1998/als-sim/internal/engine"
)

// Preset is a named hypothesis scenario expressed as overrides on the module
// defaults. Applying a preset resets parameters to the defaults plus these
// overrides, so every preset is reproducible from the baseline.
type Preset struct {
	Name        string        `json:"name"`
	Label       string        `json:"label"`
	Description string        `json:"description"`
	Overrides   engine.Params `json:"overrides"`
}

var presets = []Preset{
	{
		Name:        "baseline",
		Label:       "Baseline",
		Description: "Default parameters: moderate STMN2 expression and SNPH anchoring.",
		Overrides:   engine.Params{},
	},
	{
		Name:        "stmn2-loss",
		Label:       "STMN2 loss",
		Description: "STMN2 depleted to 0.10 with default anchoring, isolating track catastrophe.",
		Overrides:   engine.Params{bio.KeySTMN2: 0.10},
	},
	{
		Name:        "snph-brake",
		Label:       "SNPH brake engaged",
		Description: "Strong SNPH anchoring and slow release with default STMN2.",
		Overrides:   engine.Params{bio.KeySNPHAnchor: 0.95, bio.KeySNPHRelease: 0.02},
	},
	{
		Name:        "stmn2-loss-snph-release",
		Label:       "STMN2 loss plus SNPH release",
		Description: "STMN2 depleted while the SNPH brake is released, testing whether mobilizing mitochondria helps when tracks are broken.",
		Overrides:   engine.Params{bio.KeySTMN2: 0.10, bio.KeySNPHAnchor: 0.05, bio.KeySNPHRelease: 0.80},
	},
	{
		Name:        "stmn2-loss-snph-brake",
		Label:       "STMN2 loss plus SNPH brake",
		Description: "STMN2 depleted while SNPH anchoring stays high, the combined ALS-like condition.",
		Overrides:   engine.Params{bio.KeySTMN2: 0.10, bio.KeySNPHAnchor: 0.95, bio.KeySNPHRelease: 0.02},
	},
	{
		Name:        "stmn2-rescue-snph-brake",
		Label:       "STMN2 rescue with SNPH brake",
		Description: "STMN2 restored while SNPH anchoring stays high, isolating the anchoring brake.",
		Overrides:   engine.Params{bio.KeySTMN2: 0.80, bio.KeySNPHAnchor: 0.95, bio.KeySNPHRelease: 0.02},
	},
	{
		Name:        "dual-rescue",
		Label:       "Dual rescue",
		Description: "STMN2 restored and SNPH anchoring reduced together.",
		Overrides:   engine.Params{bio.KeySTMN2: 0.80, bio.KeySNPHAnchor: 0.20, bio.KeySNPHRelease: 0.40},
	},
}

// Presets returns a copy of the preset list in display order.
func Presets() []Preset {
	out := make([]Preset, len(presets))
	for i, p := range presets {
		out[i] = p.clone()
	}
	return out
}

// PresetByName returns a copy of one preset.
func PresetByName(name string) (Preset, bool) {
	for _, p := range presets {
		if p.Name == name {
			return p.clone(), true
		}
	}
	return Preset{}, false
}

func (p Preset) clone() Preset {
	return Preset{
		Name:        p.Name,
		Label:       p.Label,
		Description: p.Description,
		Overrides:   engine.CloneParams(p.Overrides),
	}
}

// Params returns the full parameter set for the preset: module defaults plus
// the preset overrides.
func (p Preset) Params() engine.Params {
	full := bio.New().DefaultParams()
	for k, v := range p.Overrides {
		full[k] = v
	}
	return full
}
