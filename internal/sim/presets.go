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
	{
		Name:        "v7-goldilocks-022",
		Label:       "v7 Goldilocks SNPH 0.22",
		Description: "Partial SNPH anchoring (0.22) balancing mobility and distal NMJ retention.",
		Overrides:   engine.Params{bio.KeySTMN2: 0.80, bio.KeySNPHAnchor: 0.22, bio.KeySNPHRelease: 0.40},
	},
	{
		Name:        "v7-calibrated-9of9",
		Label:       "v8 Calibrated (10/10 targets)",
		Description: "Parameters matched to all 10 targets (4 input anchors + 6 emergent phenotypes including 300s homeostasis with mitophagy).",
		Overrides: engine.Params{
			bio.KeyLanes:            4,
			bio.KeyMitoCount:        1360,
			bio.KeyAxonLength:       2000,
			bio.KeyFissionRate:      0.0006,
			bio.KeyFusionRate:       0.0006,
			bio.KeyFissionAsymmetry: 0.15,
			bio.KeyMitophagyRate:    0.006,
			bio.KeyHealthDecay:      0.0004,
			bio.KeySpawnRate:        6.0,
			bio.KeyATPDiffusion:     86.0,
			bio.KeyPCrDiffusion:     640.0,
			bio.KeySTMN2:            0.35,
			bio.KeySNPHAnchor:       0.62,
			bio.KeySNPHRelease:      0.15,
			bio.KeySNPHDockRate:     0.27,
		},
	},
	{
		Name:        "v7-coupled-healthy",
		Label:       "v8 Coupled Healthy (Ca2+/ROS/Mitophagy)",
		Description: "Next-gen coupled biophysics with physiological ROS leak (0.025), axonal mitophagy, asymmetric fission, Ca2+/Miro1 arrest, ATP-coupled repair, Michaelis-Menten motors, and NMJ retraction.",
		Overrides: engine.Params{
			bio.KeyROSDamageLeak:     0.030,
			bio.KeyROSTrackDamage:    0.04,
			bio.KeyROSMitoDamage:     0.015,
			bio.KeyMitophagyRate:     0.015,
			bio.KeyFissionAsymmetry:  0.15,
			bio.KeyHealthDecay:       0.0004,
			bio.KeySpawnRate:         4.0,
			bio.KeyCaInfluxRate:      1.5,
			bio.KeyCaMitoBuffer:      0.6,
			bio.KeyMiroCaArrest:      0.35,
			bio.KeyCaExcitotoxDamage: 0.02,
			bio.KeyATPRepairKm:       1.0,
			bio.KeyMotorATPKm:        0.15,
			bio.KeyNMJRetractRate:    1.5,
		},
	},
	{
		Name:        "v7-coupled-als",
		Label:       "v8 Coupled ALS (Ca2+/ROS/Mitophagy)",
		Description: "Coupled v8 biophysics with STMN2 depleted to 0.10 and SNPH brake locked at 0.95.",
		Overrides: engine.Params{
			bio.KeySTMN2:             0.10,
			bio.KeySNPHAnchor:        0.95,
			bio.KeySNPHRelease:       0.02,
			bio.KeyROSDamageLeak:     0.030,
			bio.KeyROSTrackDamage:    0.04,
			bio.KeyROSMitoDamage:     0.015,
			bio.KeyMitophagyRate:     0.015,
			bio.KeyFissionAsymmetry:  0.15,
			bio.KeyHealthDecay:       0.0004,
			bio.KeySpawnRate:         4.0,
			bio.KeyCaInfluxRate:      1.5,
			bio.KeyCaMitoBuffer:      0.6,
			bio.KeyMiroCaArrest:      0.35,
			bio.KeyCaExcitotoxDamage: 0.02,
			bio.KeyATPRepairKm:       1.0,
			bio.KeyMotorATPKm:        0.15,
			bio.KeyNMJRetractRate:    1.5,
		},
	},
	{
		Name:        "v7-ff-motor-neuron",
		Label:       "v8 Fast-Fatigable (FF) MN",
		Description: "ALS-vulnerable fast-fatigable subtype: long axon (3500 um), high firing rate, high NMJ demand, coupled Ca2+/ROS/Mitophagy.",
		Overrides: engine.Params{
			bio.KeyAxonLength:        3500,
			bio.KeyMitoCount:         1400,
			bio.KeyActivityRate:      6.0,
			bio.KeyNMJDemand:         1.8,
			bio.KeyROSDamageLeak:     0.030,
			bio.KeyROSTrackDamage:    0.04,
			bio.KeyROSMitoDamage:     0.015,
			bio.KeyMitophagyRate:     0.015,
			bio.KeyFissionAsymmetry:  0.15,
			bio.KeyHealthDecay:       0.0004,
			bio.KeySpawnRate:         8.0,
			bio.KeyCaInfluxRate:      1.5,
			bio.KeyCaMitoBuffer:      0.6,
			bio.KeyMiroCaArrest:      0.35,
			bio.KeyCaExcitotoxDamage: 0.02,
			bio.KeyATPRepairKm:       1.0,
			bio.KeyMotorATPKm:        0.15,
			bio.KeyNMJRetractRate:    1.5,
		},
	},
	{
		Name:        "v7-slow-motor-neuron",
		Label:       "v8 Slow / Oculomotor (S) MN",
		Description: "ALS-resistant slow/oculomotor subtype: shorter axon (1500 um), lower demand, strong Ca2+ buffering, coupled Ca2+/ROS/Mitophagy.",
		Overrides: engine.Params{
			bio.KeyAxonLength:        1500,
			bio.KeyMitoCount:         600,
			bio.KeyActivityRate:      1.5,
			bio.KeyNMJDemand:         0.8,
			bio.KeyROSDamageLeak:     0.030,
			bio.KeyROSTrackDamage:    0.04,
			bio.KeyROSMitoDamage:     0.015,
			bio.KeyMitophagyRate:     0.015,
			bio.KeyFissionAsymmetry:  0.15,
			bio.KeyHealthDecay:       0.0004,
			bio.KeySpawnRate:         3.5,
			bio.KeyCaInfluxRate:      1.5,
			bio.KeyCaMitoBuffer:      1.2,
			bio.KeyMiroCaArrest:      0.35,
			bio.KeyCaExcitotoxDamage: 0.02,
			bio.KeyATPRepairKm:       1.0,
			bio.KeyMotorATPKm:        0.15,
			bio.KeyNMJRetractRate:    1.5,
		},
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
