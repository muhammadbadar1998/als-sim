package bio

import "github.com/muhammadbadar1998/als-sim/internal/engine"

// Parameter keys shared by the module, the dashboard, and the sweep runner.
const (
	KeySTMN2               = "stmn2"
	KeySNPHAnchor          = "snph_anchor"
	KeySNPHRelease         = "snph_release"
	KeySNPHDockRate        = "snph_dock_rate"
	KeySNPHDamageShed      = "snph_damage_shed"
	KeyLaneSwitchRate      = "lane_switch_rate"
	KeyKinesinFast         = "kinesin_fast"
	KeyKinesinSlow         = "kinesin_slow"
	KeyDyneinFast          = "dynein_fast"
	KeyDyneinSlow          = "dynein_slow"
	KeyMotorAttach         = "motor_attach"
	KeyMotorDetach         = "motor_detach"
	KeyMotorATPCost        = "motor_atp_cost"
	KeyStressProduction    = "stress_production"
	KeyStressDecay         = "stress_decay"
	KeyStressDiffusion     = "stress_diffusion"
	KeyStressTrackDamage   = "stress_track_damage"
	KeyStressMitoDamage    = "stress_mito_damage"
	KeyROSDamageLeak       = "ros_damage_leak"
	KeyROSTrackDamage      = "ros_track_damage"
	KeyROSMitoDamage       = "ros_mito_damage"
	KeyCaInfluxRate        = "ca_influx_rate"
	KeyCaMitoBuffer        = "ca_mito_buffer"
	KeyMiroCaArrest        = "miro_ca_arrest"
	KeyCaExcitotoxDamage   = "ca_excitotox_damage"
	KeyATPRepairKm         = "atp_repair_km"
	KeyMotorATPKm          = "motor_atp_km"
	KeyNMJRetractRate      = "nmj_retract_rate"
	KeyFissionRate         = "fission_rate"
	KeyFusionRate          = "fusion_rate"
	KeyFissionHealth       = "fission_health"
	KeyFusionDistance      = "fusion_distance"
	KeyMitoSizeMax         = "mito_size_max"
	KeyFusionRescue        = "fusion_rescue"
	KeyFissionAsymmetry    = "fission_asymmetry"
	KeyMitophagyRate       = "mitophagy_rate"
	KeyHealthDecay         = "health_decay"
	KeyATPProduction       = "atp_production"
	KeyATPDecay            = "atp_decay"
	KeyATPDiffusion        = "atp_diffusion"
	KeyPCrShuttle          = "pcr_shuttle"
	KeyPCrDiffusion        = "pcr_diffusion"
	KeyPCrCapacity         = "pcr_capacity"
	KeyPCrSetpoint         = "pcr_setpoint"
	KeyPCrDecay            = "pcr_decay"
	KeyGlycolysisRate      = "glycolysis_rate"
	KeyGlucoseSupply       = "glucose_supply"
	KeyLactateClearance    = "lactate_clearance"
	KeyLactateDiffusion    = "lactate_diffusion"
	KeyNMJDemand           = "nmj_demand"
	KeyNMJThreshold        = "nmj_survival_threshold"
	KeyDyingBackRate       = "dying_back_rate"
	KeySpawnRate           = "spawn_rate"
	KeyRecycleThreshold    = "recycle_threshold"
	KeyDemandStopProb      = "demand_stop_prob"
	KeyDemandRestart       = "demand_restart"
	KeyDemandZoneUM        = "demand_zone_um"
	KeyTrackCatastrophe    = "track_catastrophe"
	KeyTrackRepair         = "track_repair"
	KeyBreakThreshold      = "break_threshold"
	KeyActivityRate        = "activity_rate"
	KeyActivityDecay       = "activity_decay"
	KeyActivityStopProb    = "activity_stop_prob"
	KeyActivityAnchorBonus = "activity_anchor_bonus"
	KeyAxonLength          = "axon_length"
	KeyLanes               = "lanes"
	KeyMitoCount           = "mito_count"
	KeyBurnInS             = "burn_in_s"
)

// BioParams is the typed parameter set used inside Step. Keeping it typed
// avoids map iteration in the hot path.
type BioParams struct {
	STMN2               float64
	SNPHAnchor          float64
	SNPHRelease         float64
	SNPHDockRate        float64
	SNPHDamageShed      float64
	LaneSwitchRate      float64
	KinesinFast         float64
	KinesinSlow         float64
	DyneinFast          float64
	DyneinSlow          float64
	MotorAttach         float64
	MotorDetach         float64
	MotorATPCost        float64
	StressProduction    float64
	StressDecay         float64
	StressDiffusion     float64
	StressTrackDamage   float64
	StressMitoDamage    float64
	ROSDamageLeak       float64
	ROSTrackDamage      float64
	ROSMitoDamage       float64
	CaInfluxRate        float64
	CaMitoBuffer        float64
	MiroCaArrest        float64
	CaExcitotoxDamage   float64
	ATPRepairKm         float64
	MotorATPKm          float64
	NMJRetractRate      float64
	FissionRate         float64
	FusionRate          float64
	FissionHealth       float64
	FusionDistance      float64
	MitoSizeMax         float64
	FusionRescue        float64
	FissionAsymmetry    float64
	MitophagyRate       float64
	HealthDecay         float64
	ATPProduction       float64
	ATPDecay            float64
	ATPDiffusion        float64
	PCrShuttle          float64
	PCrDiffusion        float64
	PCrCapacity         float64
	PCrSetpoint         float64
	PCrDecay            float64
	GlycolysisRate      float64
	GlucoseSupply       float64
	LactateClearance    float64
	LactateDiffusion    float64
	NMJDemand           float64
	NMJThreshold        float64
	DyingBackRate       float64
	SpawnRate           float64
	RecycleThreshold    float64
	DemandStopProb      float64
	DemandRestart       float64
	DemandZoneUM        float64
	TrackCatastrophe    float64
	TrackRepair         float64
	BreakThreshold      int
	ActivityRate        float64
	ActivityDecay       float64
	ActivityStopProb    float64
	ActivityAnchorBonus float64
	AxonLength          float64
	Lanes               int
	MitoCount           int
	BurnInS             float64
}

func floatSpec(key, label, group, section, unit string, def, min, max, step float64, apply engine.ApplyMode) engine.ParamSpec {
	return engine.ParamSpec{
		Key: key, Label: label, Group: group, Section: section, Unit: unit,
		Kind: engine.ParamFloat, Default: def, Min: min, Max: max, Step: step, Apply: apply,
	}
}

func intSpec(key, label, group, section, unit string, def, min, max float64, apply engine.ApplyMode) engine.ParamSpec {
	return engine.ParamSpec{
		Key: key, Label: label, Group: group, Section: section, Unit: unit,
		Kind: engine.ParamInt, Default: def, Min: min, Max: max, Step: 1, Apply: apply,
	}
}

// ParamSpecs returns every ALS parameter in dashboard order.
func (m *Module) ParamSpecs() []engine.ParamSpec {
	return []engine.ParamSpec{
		floatSpec(KeySTMN2, "STMN2 expression", "Track integrity", "Microtubules", "fraction", 0.35, 0, 1, 0.01, engine.ApplyLive),
		floatSpec(KeyTrackCatastrophe, "Track catastrophe rate", "Track integrity", "Microtubules", "1/s", 0.005, 0, 0.1, 0.001, engine.ApplyLive),
		floatSpec(KeyTrackRepair, "Track repair rate", "Track integrity", "Microtubules", "1/s", 0.010, 0, 0.1, 0.001, engine.ApplyLive),
		intSpec(KeyBreakThreshold, "Track break load threshold", "Track integrity", "Microtubules", "cargo per bin", 3, 1, 64, engine.ApplyLive),
		floatSpec(KeyActivityRate, "Distal activity rate", "Activity", "Distal synapse", "1/s", 2.0, 0, 20, 0.1, engine.ApplyLive),
		floatSpec(KeyActivityDecay, "Distal activity decay", "Activity", "Distal synapse", "1/s", 0.5, 0, 5, 0.01, engine.ApplyLive),
		floatSpec(KeyActivityStopProb, "Activity docking probability", "Activity", "Distal synapse", "fraction", 0.05, 0, 1, 0.01, engine.ApplyLive),
		floatSpec(KeyActivityAnchorBonus, "Activity SNPH hold", "Activity", "Distal synapse", "fraction", 0.30, 0, 1, 0.01, engine.ApplyLive),
		floatSpec(KeySNPHAnchor, "SNPH anchoring propensity", "Anchoring", "Syntaphilin", "fraction", 0.62, 0, 1, 0.01, engine.ApplyLive),
		floatSpec(KeySNPHDockRate, "SNPH mid-axon docking rate", "Anchoring", "Syntaphilin", "1/s", 0.27, 0, 2, 0.01, engine.ApplyLive),
		floatSpec(KeySNPHRelease, "SNPH release rate", "Anchoring", "Syntaphilin", "1/s", 0.15, 0, 1, 0.01, engine.ApplyLive),
		floatSpec(KeySNPHDamageShed, "Damaged-mito SNPH shedding", "Anchoring", "Syntaphilin", "fraction", 0.35, 0, 1, 0.05, engine.ApplyLive),
		floatSpec(KeyRecycleThreshold, "Retrograde clearance threshold", "Anchoring", "Syntaphilin", "fraction", 0.25, 0, 1, 0.01, engine.ApplyLive),
		floatSpec(KeyDemandStopProb, "Demand-site stopping probability", "Delivery", "Demand site", "fraction", 0.30, 0, 1, 0.01, engine.ApplyLive),
		floatSpec(KeyDemandRestart, "Demand-site restart rate", "Delivery", "Demand site", "1/s", 0.05, 0, 1, 0.01, engine.ApplyLive),
		floatSpec(KeyDemandZoneUM, "Demand-site zone", "Delivery", "Demand site", "um", 15, 5, 500, 5, engine.ApplyLive),
		floatSpec(KeyKinesinFast, "Kinesin fast run", "Motors", "Kinesin and dynein", "um/s", 0.77, 0.1, 2, 0.01, engine.ApplyLive),
		floatSpec(KeyKinesinSlow, "Kinesin slow run", "Motors", "Kinesin and dynein", "um/s", 0.36, 0.1, 2, 0.01, engine.ApplyLive),
		floatSpec(KeyDyneinFast, "Dynein fast run", "Motors", "Kinesin and dynein", "um/s", 0.77, 0.1, 2, 0.01, engine.ApplyLive),
		floatSpec(KeyDyneinSlow, "Dynein slow run", "Motors", "Kinesin and dynein", "um/s", 0.36, 0.1, 2, 0.01, engine.ApplyLive),
		floatSpec(KeyMotorAttach, "Motor attachment rate", "Motors", "Kinesin and dynein", "1/s", 1.2, 0.1, 10, 0.1, engine.ApplyLive),
		floatSpec(KeyMotorDetach, "Motor detachment rate", "Motors", "Kinesin and dynein", "1/s", 0.6, 0, 10, 0.1, engine.ApplyLive),
		floatSpec(KeyLaneSwitchRate, "Lateral lane-switch rate", "Motors", "Kinesin and dynein", "1/s", 0.40, 0, 5, 0.05, engine.ApplyLive),
		floatSpec(KeyMotorATPCost, "Motor ATP cost", "Motors", "Kinesin and dynein", "mM/s", 0.02, 0, 1, 0.005, engine.ApplyLive),
		floatSpec(KeyStressProduction, "Stress production per ATP", "Stress", "Calcium and ROS", "a.u./mM", 0.005, 0, 0.1, 0.001, engine.ApplyLive),
		floatSpec(KeyStressDecay, "Stress clearance", "Stress", "Calcium and ROS", "1/s", 0.5, 0, 5, 0.01, engine.ApplyLive),
		floatSpec(KeyStressDiffusion, "Stress diffusion", "Stress", "Calcium and ROS", "um^2/s", 25.0, 0, 200, 1, engine.ApplyLive),
		floatSpec(KeyStressTrackDamage, "Stress track damage", "Stress", "Calcium and ROS", "1/s per a.u.", 0.002, 0, 0.1, 0.0005, engine.ApplyLive),
		floatSpec(KeyStressMitoDamage, "Stress mitochondrial damage", "Stress", "Calcium and ROS", "1/s per a.u.", 0.002, 0, 0.1, 0.0005, engine.ApplyLive),
		floatSpec(KeyROSDamageLeak, "Damaged-mito ROS leak", "Stress", "Calcium and ROS", "a.u./s", 0, 0, 2, 0.05, engine.ApplyLive),
		floatSpec(KeyROSTrackDamage, "ROS track damage", "Stress", "Calcium and ROS", "1/s per a.u.", 0, 0, 0.5, 0.01, engine.ApplyLive),
		floatSpec(KeyROSMitoDamage, "ROS mitochondrial damage", "Stress", "Calcium and ROS", "1/s per a.u.", 0, 0, 0.5, 0.01, engine.ApplyLive),
		floatSpec(KeyCaInfluxRate, "Synaptic Ca2+ influx", "Stress", "Calcium and ROS", "uM/s", 0, 0, 10, 0.1, engine.ApplyLive),
		floatSpec(KeyCaMitoBuffer, "Mitochondrial Ca2+ buffering", "Stress", "Calcium and ROS", "1/s", 0, 0, 5, 0.1, engine.ApplyLive),
		floatSpec(KeyMiroCaArrest, "Miro1 Ca2+ arrest sensitivity", "Stress", "Calcium and ROS", "1/(uM*s)", 0, 0, 2, 0.05, engine.ApplyLive),
		floatSpec(KeyCaExcitotoxDamage, "Ca2+ excitotoxic damage", "Stress", "Calcium and ROS", "1/s per uM", 0, 0, 0.5, 0.01, engine.ApplyLive),
		floatSpec(KeyATPRepairKm, "ATP-coupled repair Km", "Track integrity", "Microtubules", "mM", 0, 0, 5, 0.1, engine.ApplyLive),
		floatSpec(KeyMotorATPKm, "Motor Michaelis-Menten ATP Km", "Motors", "Kinesin and dynein", "mM", 0, 0, 3, 0.05, engine.ApplyLive),
		floatSpec(KeyNMJRetractRate, "NMJ physical retraction rate", "NMJ", "Distal synapse", "um/s", 0, 0, 50, 0.5, engine.ApplyLive),
		floatSpec(KeyFissionRate, "Fission rate", "Fission and fusion", "Mitochondria", "1/s", 0.02, 0, 1, 0.001, engine.ApplyLive),
		floatSpec(KeyFusionRate, "Fusion rate", "Fission and fusion", "Mitochondria", "1/s", 0.02, 0, 1, 0.001, engine.ApplyLive),
		floatSpec(KeyFissionHealth, "Fission health threshold", "Fission and fusion", "Mitochondria", "fraction", 0.5, 0, 1, 0.01, engine.ApplyLive),
		floatSpec(KeyFusionDistance, "Fusion distance", "Fission and fusion", "Mitochondria", "um", 5, 0, 50, 0.5, engine.ApplyLive),
		floatSpec(KeyMitoSizeMax, "Maximum mitochondrial size", "Fission and fusion", "Mitochondria", "relative", 2.0, 1, 4, 0.1, engine.ApplyLive),
		floatSpec(KeyFusionRescue, "Fusion rescue bonus", "Fission and fusion", "Mitochondria", "fraction", 0.1, 0, 0.5, 0.01, engine.ApplyLive),
		floatSpec(KeyFissionAsymmetry, "Asymmetric fission segregation", "Fission and fusion", "Mitochondria", "fraction", 0, 0, 0.5, 0.01, engine.ApplyLive),
		floatSpec(KeyMitophagyRate, "Axonal mitophagy clearance rate", "Fission and fusion", "Mitochondria", "1/s", 0, 0, 0.2, 0.005, engine.ApplyLive),
		floatSpec(KeyHealthDecay, "Mitochondrial health decay", "Metabolism", "Mitochondria", "1/s", 0.002, 0, 0.05, 0.0005, engine.ApplyLive),
		floatSpec(KeyATPProduction, "ATP production per healthy mitochondrion", "Metabolism", "ATP", "mM/s", 6.0, 0, 10, 0.1, engine.ApplyLive),
		floatSpec(KeyATPDecay, "ATP decay", "Metabolism", "ATP", "1/s", 0.50, 0, 5, 0.01, engine.ApplyLive),
		floatSpec(KeyATPDiffusion, "ATP diffusion", "Metabolism", "ATP", "um^2/s", 125.0, 0, 600, 5, engine.ApplyLive),
		floatSpec(KeyPCrShuttle, "Phosphocreatine shuttle rate", "Metabolism", "ATP", "1/s", 0, 0, 10, 0.1, engine.ApplyLive),
		floatSpec(KeyPCrDiffusion, "Phosphocreatine diffusion", "Metabolism", "ATP", "um^2/s", 250.0, 0, 800, 10, engine.ApplyLive),
		floatSpec(KeyGlycolysisRate, "Glycolysis rate", "Metabolism", "ATP", "mM/s", 0, 0, 20, 0.1, engine.ApplyLive),
		floatSpec(KeyGlucoseSupply, "Glucose supply", "Metabolism", "ATP", "fraction", 1, 0, 5, 0.1, engine.ApplyLive),
		floatSpec(KeyLactateClearance, "Lactate clearance", "Metabolism", "ATP", "1/s", 0.1, 0, 5, 0.01, engine.ApplyLive),
		floatSpec(KeyLactateDiffusion, "Lactate diffusion", "Metabolism", "ATP", "um^2/s", 50.0, 0, 300, 5, engine.ApplyLive),
		floatSpec(KeyPCrCapacity, "Phosphocreatine pool capacity", "Metabolism", "ATP", "mM", 30, 1, 200, 1, engine.ApplyLive),
		floatSpec(KeyPCrSetpoint, "Phosphocreatine ATP equilibrium setpoint", "Metabolism", "ATP", "mM", 2.0, 0.5, 5.0, 0.1, engine.ApplyLive),
		floatSpec(KeyPCrDecay, "Phosphocreatine decay", "Metabolism", "ATP", "1/s", 0.01, 0, 1, 0.001, engine.ApplyLive),
		floatSpec(KeyNMJDemand, "NMJ ATP demand", "NMJ", "Distal synapse", "mM/s", 1.0, 0, 20, 0.1, engine.ApplyLive),
		floatSpec(KeyNMJThreshold, "NMJ survival threshold", "NMJ", "Distal synapse", "mM", 1.5, 0, 10, 0.1, engine.ApplyLive),
		floatSpec(KeyDyingBackRate, "Dying-back rate", "NMJ", "Distal synapse", "1/s", 0.02, 0, 1, 0.005, engine.ApplyLive),
		floatSpec(KeySpawnRate, "Soma mitochondrial supply", "Supply", "Soma", "1/s", 2.0, 0, 10, 0.1, engine.ApplyLive),
		floatSpec(KeyAxonLength, "Axon length", "Geometry", "Axon", "um", 2000, 1000, 5000, 100, engine.ApplyRestart),
		intSpec(KeyLanes, "Microtubule lanes", "Geometry", "Axon", "lanes", 8, 1, 16, engine.ApplyRestart),
		intSpec(KeyMitoCount, "Initial mitochondria", "Geometry", "Axon", "count", 800, 50, 5000, engine.ApplyRestart),
		floatSpec(KeyBurnInS, "Steady-state burn-in", "Geometry", "Axon", "s", 0, 0, 600, 10, engine.ApplyRestart),
	}
}

// DefaultParams returns the default external parameter set.
func (m *Module) DefaultParams() engine.Params {
	return engine.DefaultParams(m.ParamSpecs())
}

// Params returns a copy of the current external parameter set.
func (m *Module) Params() engine.Params { return engine.CloneParams(m.raw) }

// SetParams validates and applies a complete parameter set.
func (m *Module) SetParams(p engine.Params) error {
	if err := engine.ValidateParams(m.ParamSpecs(), p); err != nil {
		return err
	}
	m.raw = engine.CloneParams(p)
	m.p = BioParams{
		STMN2:               p[KeySTMN2],
		SNPHAnchor:          p[KeySNPHAnchor],
		SNPHRelease:         p[KeySNPHRelease],
		SNPHDockRate:        p[KeySNPHDockRate],
		SNPHDamageShed:      p[KeySNPHDamageShed],
		LaneSwitchRate:      p[KeyLaneSwitchRate],
		KinesinFast:         p[KeyKinesinFast],
		KinesinSlow:         p[KeyKinesinSlow],
		DyneinFast:          p[KeyDyneinFast],
		DyneinSlow:          p[KeyDyneinSlow],
		MotorAttach:         p[KeyMotorAttach],
		MotorDetach:         p[KeyMotorDetach],
		MotorATPCost:        p[KeyMotorATPCost],
		StressProduction:    p[KeyStressProduction],
		StressDecay:         p[KeyStressDecay],
		StressDiffusion:     p[KeyStressDiffusion],
		StressTrackDamage:   p[KeyStressTrackDamage],
		StressMitoDamage:    p[KeyStressMitoDamage],
		ROSDamageLeak:       p[KeyROSDamageLeak],
		ROSTrackDamage:      p[KeyROSTrackDamage],
		ROSMitoDamage:       p[KeyROSMitoDamage],
		CaInfluxRate:        p[KeyCaInfluxRate],
		CaMitoBuffer:        p[KeyCaMitoBuffer],
		MiroCaArrest:        p[KeyMiroCaArrest],
		CaExcitotoxDamage:   p[KeyCaExcitotoxDamage],
		ATPRepairKm:         p[KeyATPRepairKm],
		MotorATPKm:          p[KeyMotorATPKm],
		NMJRetractRate:      p[KeyNMJRetractRate],
		FissionRate:         p[KeyFissionRate],
		FusionRate:          p[KeyFusionRate],
		FissionHealth:       p[KeyFissionHealth],
		FusionDistance:      p[KeyFusionDistance],
		MitoSizeMax:         p[KeyMitoSizeMax],
		FusionRescue:        p[KeyFusionRescue],
		FissionAsymmetry:    p[KeyFissionAsymmetry],
		MitophagyRate:       p[KeyMitophagyRate],
		HealthDecay:         p[KeyHealthDecay],
		ATPProduction:       p[KeyATPProduction],
		ATPDecay:            p[KeyATPDecay],
		ATPDiffusion:        p[KeyATPDiffusion],
		PCrShuttle:          p[KeyPCrShuttle],
		PCrDiffusion:        p[KeyPCrDiffusion],
		PCrCapacity:         p[KeyPCrCapacity],
		PCrSetpoint:         p[KeyPCrSetpoint],
		PCrDecay:            p[KeyPCrDecay],
		GlycolysisRate:      p[KeyGlycolysisRate],
		GlucoseSupply:       p[KeyGlucoseSupply],
		LactateClearance:    p[KeyLactateClearance],
		LactateDiffusion:    p[KeyLactateDiffusion],
		NMJDemand:           p[KeyNMJDemand],
		NMJThreshold:        p[KeyNMJThreshold],
		DyingBackRate:       p[KeyDyingBackRate],
		SpawnRate:           p[KeySpawnRate],
		RecycleThreshold:    p[KeyRecycleThreshold],
		DemandStopProb:      p[KeyDemandStopProb],
		DemandRestart:       p[KeyDemandRestart],
		DemandZoneUM:        p[KeyDemandZoneUM],
		TrackCatastrophe:    p[KeyTrackCatastrophe],
		TrackRepair:         p[KeyTrackRepair],
		BreakThreshold:      int(p[KeyBreakThreshold]),
		ActivityRate:        p[KeyActivityRate],
		ActivityDecay:       p[KeyActivityDecay],
		ActivityStopProb:    p[KeyActivityStopProb],
		ActivityAnchorBonus: p[KeyActivityAnchorBonus],
		AxonLength:          p[KeyAxonLength],
		Lanes:               int(p[KeyLanes]),
		MitoCount:           int(p[KeyMitoCount]),
		BurnInS:             p[KeyBurnInS],
	}
	return nil
}
