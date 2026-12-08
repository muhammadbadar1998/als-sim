package bio

// Evidence classes separate literature-supported ranges from authored
// calibration targets. No entry is validated biology.
const (
	EvidenceLiteratureRange    = "literature_range"
	EvidenceReferenceInformed  = "reference_informed"
	EvidenceModelProxy         = "model_proxy"
	EvidenceOutputUnit         = "output_unit"
	EvidenceConfigurationRange = "configuration_range"
)

// CalibrationEntry records the reference status of one parameter. The values are
// calibration targets from .kilo/BIO_CONTEXT.md, not validated biology.
type CalibrationEntry struct {
	Key           string  `json:"key"`
	Label         string  `json:"label"`
	Unit          string  `json:"unit,omitempty"`
	EvidenceClass string  `json:"evidence_class"`
	Target        string  `json:"target,omitempty"`
	ReferenceMin  float64 `json:"reference_min,omitempty"`
	ReferenceMax  float64 `json:"reference_max,omitempty"`
	HasRange      bool    `json:"has_range"`
	Source        string  `json:"source"`
	Validated     bool    `json:"validated"`
}

// CalibrationEntries returns one entry for every ALS parameter.
func CalibrationEntries() []CalibrationEntry {
	entries := []CalibrationEntry{
		{Key: KeySTMN2, Target: "0.35 baseline", Source: "Model baseline; not a measured clinical value."},
		{Key: KeyTrackCatastrophe, Target: "0.005 1/s", Source: "Reference-informed starting target; not measured."},
		{Key: KeyTrackRepair, Target: "0.010 1/s", Source: "Model target; not measured."},
		{Key: KeySNPHAnchor, Target: "0.60", Source: "Model target; not measured."},
		{Key: KeySNPHRelease, Target: "0.15 1/s", Source: "Model target; not measured."},
		{Key: KeyRecycleThreshold, Target: "0.25", Source: "Model target; not measured."},
		{Key: KeyDemandStopProb, Target: "0.30", Source: "Model proxy for demand-site halting; probe shows a distance budget, not a measured probability."},
		{Key: KeyDemandRestart, Target: "0.05 1/s", Source: "Model proxy for restart at the demand site; not measured."},
		{Key: KeyDemandZoneUM, Target: "15 um", Source: "Model proxy set to one ATP decay length (sqrt(D/k) about 16 um); not measured."},
		{Key: KeyKinesinFast, Target: "0.77 um/s", ReferenceMin: 0.3, ReferenceMax: 1.0, HasRange: true, Source: "Reference range 0.3-1.0 um/s; not independently validated."},
		{Key: KeyKinesinSlow, Target: "0.36 um/s", ReferenceMin: 0.3, ReferenceMax: 1.0, HasRange: true, Source: "Reference range 0.3-1.0 um/s; not independently validated."},
		{Key: KeyDyneinFast, Target: "0.77 um/s", ReferenceMin: 0.3, ReferenceMax: 1.0, HasRange: true, Source: "Reference range 0.3-1.0 um/s; not independently validated."},
		{Key: KeyDyneinSlow, Target: "0.36 um/s", ReferenceMin: 0.3, ReferenceMax: 1.0, HasRange: true, Source: "Reference range 0.3-1.0 um/s; not independently validated."},
		{Key: KeyMotorAttach, Target: "1.2 1/s", Source: "Model target for motor pausing; not measured."},
		{Key: KeyMotorDetach, Target: "0.6 1/s", Source: "Model target for detachment at broken tracks; not measured."},
		{Key: KeyMotorATPCost, Target: "0.02 ATP/s", Source: "Aggregate motor ATP target informed by kinesin hydrolysis; not a per-step count."},
		{Key: KeyStressProduction, Target: "0.005 a.u./ATP", Source: "Model proxy for calcium and ROS from ATP turnover; not measured."},
		{Key: KeyStressDecay, Target: "0.5 1/s", Source: "Model target for stress clearance; not measured."},
		{Key: KeyStressDiffusion, Target: "1.0 bin^2/s", Source: "Model target for stress spread; not measured."},
		{Key: KeyStressTrackDamage, Target: "0.002 1/s per a.u.", Source: "Model target for stress-driven track damage; not measured."},
		{Key: KeyStressMitoDamage, Target: "0.002 1/s per a.u.", Source: "Model target for stress-driven mitochondrial damage; not measured."},
		{Key: KeyFissionRate, Target: "0.02 1/s", Source: "Model target for mitochondrial fission; not measured."},
		{Key: KeyFusionRate, Target: "0.02 1/s", Source: "Model target for mitochondrial fusion; not measured."},
		{Key: KeyFissionHealth, Target: "0.5", Source: "Model threshold below which fission is favored; not measured."},
		{Key: KeyFusionDistance, Target: "5 um", Source: "Model proximity for fusion; not measured."},
		{Key: KeyMitoSizeMax, Target: "2.0 relative", Source: "Model cap on merged mitochondrial size; not measured."},
		{Key: KeyFusionRescue, Target: "0.1 fraction", Source: "Model complementation bonus on fusion; not measured."},
		{Key: KeyHealthDecay, Target: "0.002 1/s", Source: "Reference-informed target; not measured."},
		{Key: KeyPCrShuttle, Target: "0 (off); probe enables 1.0", Source: "Coarse-grained phosphocreatine shuttle proxy; not measured."},
		{Key: KeyPCrDiffusion, Target: "10 bin^2/s", Source: "Proxy chosen above ATP diffusion; not measured."},
		{Key: KeyPCrCapacity, Target: "30 ATP per bin", Source: "Proxy for a finite phosphocreatine pool; not measured."},
		{Key: KeyPCrDecay, Target: "0.01 1/s", Source: "Proxy pool turnover; not measured."},
		{Key: KeyGlycolysisRate, Target: "0 (off); experiment 1.5 ATP/s", Source: "Coarse glycolysis proxy; not measured."},
		{Key: KeyGlucoseSupply, Target: "1.0 fraction", Source: "Proxy supply scale; not measured."},
		{Key: KeyLactateClearance, Target: "0.1 1/s", Source: "Proxy clearance; not measured."},
		{Key: KeyATPProduction, Target: "6.0 ATP/s", Source: "Calibration target after the demo retune; not validated biology."},
		{Key: KeyATPDecay, Target: "0.50 1/s", Source: "Calibration target; not validated biology."},
		{Key: KeyATPDiffusion, Target: "5.0 bin^2/s", Source: "Calibration target after the demo retune; not validated biology."},
		{Key: KeyNMJDemand, Target: "1.0 ATP/s", Source: "Calibration target after the demo retune; not validated biology."},
		{Key: KeyNMJThreshold, Target: "1.5 ATP", Source: "Model survival definition; not a clinical threshold."},
		{Key: KeyDyingBackRate, Target: "0.02 1/s", Source: "Model target; not measured."},
		{Key: KeySpawnRate, Target: "2.0 1/s", Source: "Model target; not measured."},
		{Key: KeyAxonLength, Target: "2000 um", ReferenceMin: 1000, ReferenceMax: 5000, HasRange: true, Source: "Model default and configuration range; not a specific neuron measurement."},
		{Key: KeyLanes, Target: "8 lanes", ReferenceMin: 1, ReferenceMax: 16, HasRange: true, Source: "Model default and configuration range; not a specific axon measurement."},
		{Key: KeyMitoCount, Target: "800", ReferenceMin: 100, ReferenceMax: 5000, HasRange: true, Source: "Model default and configuration range; not a specific count."},
	}
	classes := map[string]string{
		KeySTMN2:             EvidenceModelProxy,
		KeyTrackCatastrophe:  EvidenceReferenceInformed,
		KeyTrackRepair:       EvidenceReferenceInformed,
		KeySNPHAnchor:        EvidenceModelProxy,
		KeySNPHRelease:       EvidenceModelProxy,
		KeyRecycleThreshold:  EvidenceModelProxy,
		KeyDemandStopProb:    EvidenceModelProxy,
		KeyDemandRestart:     EvidenceModelProxy,
		KeyDemandZoneUM:      EvidenceModelProxy,
		KeyKinesinFast:       EvidenceLiteratureRange,
		KeyKinesinSlow:       EvidenceLiteratureRange,
		KeyDyneinFast:        EvidenceLiteratureRange,
		KeyDyneinSlow:        EvidenceLiteratureRange,
		KeyMotorAttach:       EvidenceModelProxy,
		KeyMotorDetach:       EvidenceModelProxy,
		KeyMotorATPCost:      EvidenceReferenceInformed,
		KeyStressProduction:  EvidenceModelProxy,
		KeyStressDecay:       EvidenceModelProxy,
		KeyStressDiffusion:   EvidenceModelProxy,
		KeyStressTrackDamage: EvidenceModelProxy,
		KeyStressMitoDamage:  EvidenceModelProxy,
		KeyFissionRate:       EvidenceReferenceInformed,
		KeyFusionRate:        EvidenceReferenceInformed,
		KeyFissionHealth:     EvidenceModelProxy,
		KeyFusionDistance:    EvidenceModelProxy,
		KeyMitoSizeMax:       EvidenceModelProxy,
		KeyFusionRescue:      EvidenceReferenceInformed,
		KeyHealthDecay:       EvidenceReferenceInformed,
		KeyPCrShuttle:        EvidenceModelProxy,
		KeyPCrDiffusion:      EvidenceModelProxy,
		KeyPCrCapacity:       EvidenceModelProxy,
		KeyPCrDecay:          EvidenceModelProxy,
		KeyGlycolysisRate:    EvidenceModelProxy,
		KeyGlucoseSupply:     EvidenceModelProxy,
		KeyLactateClearance:  EvidenceModelProxy,
		KeyATPProduction:     EvidenceOutputUnit,
		KeyATPDecay:          EvidenceOutputUnit,
		KeyATPDiffusion:      EvidenceOutputUnit,
		KeyNMJDemand:         EvidenceOutputUnit,
		KeyNMJThreshold:      EvidenceOutputUnit,
		KeyDyingBackRate:     EvidenceModelProxy,
		KeySpawnRate:         EvidenceModelProxy,
		KeyAxonLength:        EvidenceConfigurationRange,
		KeyLanes:             EvidenceConfigurationRange,
		KeyMitoCount:         EvidenceConfigurationRange,
	}
	for i := range entries {
		entries[i].EvidenceClass = classes[entries[i].Key]
	}
	specs := (&Module{}).ParamSpecs()
	type specMeta struct {
		label string
		unit  string
	}
	byKey := make(map[string]specMeta, len(specs))
	for _, s := range specs {
		byKey[s.Key] = specMeta{label: s.Label, unit: s.Unit}
	}
	for i := range entries {
		if s, ok := byKey[entries[i].Key]; ok {
			entries[i].Label = s.label
			entries[i].Unit = s.unit
		}
	}
	return entries
}
