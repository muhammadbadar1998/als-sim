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
		{Key: KeySTMN2, Target: "0.35 baseline (about 65% depletion)", ReferenceMin: 0.15, ReferenceMax: 0.5, HasRange: true, Source: "Klim et al. 2019 Nat Neurosci 22:167-179 and Melamed et al. 2019 Nat Neurosci (PMC6348009): STMN2 mRNA reduced about 50-85% after TDP-43 knockdown; the 0.35 baseline sits inside that range."},
		{Key: KeyTrackCatastrophe, Target: "0.005 1/s", Source: "Reference-informed starting target; no measured catastrophe rate exists in these per-bin units."},
		{Key: KeyTrackRepair, Target: "0.010 1/s", Source: "Model target informed by the cytosim_MT_breaking discrete breakage reference; track regrowth rate not measured in these units."},
		{Key: KeyBreakThreshold, Target: "3 cargo per bin", Source: "Model proxy for the segment break-load threshold concept in the cytosim_MT_breaking reference (breaking_threshold 50 pN example). Chosen at the 2026-12-08 calibration gate: threshold 3 with quadratic load scaling keeps the baseline above the survival threshold while leaving the load-gated mechanism visible; thresholds 5-6 make breakage too rare to matter in this geometry."},
		{Key: KeyActivityRate, Target: "2.0 1/s", Source: "Model proxy for distal synaptic firing; neuronal activity immobilizes axonal mitochondria (Kang et al. 2013 J Cell Biol 202:351). Arrival rate not measured in these units."},
		{Key: KeyActivityDecay, Target: "0.5 1/s", Source: "Model proxy for the decay of the activity signal between bursts; not measured."},
		{Key: KeyActivityStopProb, Target: "0.05", Source: "Model proxy for activity-induced mitochondrial docking at the demand site, informed by Ca2+-dependent arrest of mitochondrial motion (Chen and Sheng 2013; Kang 2013); not a measured probability."},
		{Key: KeyActivityAnchorBonus, Target: "0.30", Source: "Model proxy for SNPH-mediated immobilization under activity (Kang 2013); not a measured fraction."},
		{Key: KeySNPHAnchor, Target: "0.62", ReferenceMin: 0.5, ReferenceMax: 0.8, HasRange: true, Source: "Kang et al. 2008 Cell 132:762-773: 38 +/- 16% of axonal mitochondria are motile, so the stationary pool is about 62%; snph deletion raises the motile fraction to 76 +/- 20%. Baseline 0.62 matches the measured stationary fraction."},
		{Key: KeySNPHRelease, Target: "0.15 1/s", Source: "Model target; SNPH release dynamics are not measured in these units (Kang 2008 shows SNPH immobilizes mitochondria, not release kinetics)."},
		{Key: KeySNPHDockRate, Target: "0.27 1/s (about 62% stationary at the defaults)", Source: "Model proxy for the constitutive mid-axon SNPH docking rate; the rate is not measured. The target is the measured stationary pool: Kang et al. 2008 Cell 132:762-773 reports 38 +/- 16% motile, so about 62% stationary. The default follows the two-state equilibrium d/(d+r), not a measured docking rate."},
		{Key: KeySNPHDamageShed, Target: "0.35 fraction", Source: "Model proxy for stress-induced SNPH shedding on damaged mitochondria below recycle_threshold; not independently measured in these units."},
		{Key: KeyLaneSwitchRate, Target: "0.40 1/s", Source: "Model proxy for lateral lane-switching around roadblocks and broken bins; not measured in these units."},
		{Key: KeyRecycleThreshold, Target: "0.25", Source: "Model target; no measured health threshold for retrograde clearance."},
		{Key: KeyDemandStopProb, Target: "0.30", Source: "Model proxy for demand-site halting; the mitofusion reference has a stopping probability but no value is published in these units."},
		{Key: KeyDemandRestart, Target: "0.05 1/s", Source: "Model proxy for restart at the demand site; not measured."},
		{Key: KeyDemandZoneUM, Target: "15 um", Source: "Model proxy set to one ATP decay length (sqrt(D/k) about 16 um); not measured."},
		{Key: KeyKinesinFast, Target: "0.77 um/s", ReferenceMin: 0.1, ReferenceMax: 1.0, HasRange: true, Source: "KIF5A single-motor velocity 0.45 +/- 0.11 um/s (EMBO J 2022, PMC9346498); kinesin-1 gliding 0.73-0.88 um/s (Ebbing et al. 2008 Hum Mol Genet); kinesin-1 processive range 0.1-1.0 um/s (review 2021). Fast regime 0.77 matches the gliding assay."},
		{Key: KeyKinesinSlow, Target: "0.36 um/s", ReferenceMin: 0.2, ReferenceMax: 2.0, HasRange: true, Source: "Mitochondrial motile pool moves at 0.2-2.0 um/s with an average of 0.5 +/- 0.4 um/s (Kang 2008 Cell; review PMC7572491). Slow regime is the lower end of the motile pool."},
		{Key: KeyDyneinFast, Target: "0.77 um/s", ReferenceMin: 0.1, ReferenceMax: 1.0, HasRange: true, Source: "Dynein drives retrograde mitochondrial transport in the same motile pool; no cleaner published dynein velocity is available, so it shares the kinesin gliding range (Ebbing 2008; Kang 2008)."},
		{Key: KeyDyneinSlow, Target: "0.36 um/s", ReferenceMin: 0.2, ReferenceMax: 2.0, HasRange: true, Source: "Retrograde mitochondrial velocity falls in the 0.2-2.0 um/s motile pool (Kang 2008; review PMC7572491)."},
		{Key: KeyMotorAttach, Target: "1.2 1/s", Source: "Model target for motor pausing and re-attachment; not measured."},
		{Key: KeyMotorDetach, Target: "0.6 1/s", Source: "Model target for detachment at broken tracks; not measured."},
		{Key: KeyMotorATPCost, Target: "0.02 mM/s", Source: "Aggregate per-cargo cost informed by kinesin hydrolysis of 1 ATP per 8 nm step (standard chemomechanical coupling); at 0.77 um/s an active motor burns about 96 ATP/s, and this parameter is the model's small aggregate share, not a per-step count."},
		{Key: KeyStressProduction, Target: "0.005 a.u./mM", Source: "Model proxy for calcium and ROS from ATP turnover; no measured value exists in these arbitrary units."},
		{Key: KeyStressDecay, Target: "0.5 1/s", Source: "Model target for stress clearance; not measured."},
		{Key: KeyStressDiffusion, Target: "25 um^2/s", Source: "Model target for stress spread in physical um^2/s; no measured value for this composite field."},
		{Key: KeyStressTrackDamage, Target: "0.002 1/s per a.u.", Source: "Model target for stress-driven track damage; not measured."},
		{Key: KeyStressMitoDamage, Target: "0.002 1/s per a.u.", Source: "Model target for stress-driven mitochondrial damage; not measured."},
		{Key: KeyROSDamageLeak, Target: "0 (off); v7 0.4 a.u./s", Source: "Model proxy for ROS emitted by depolarized damaged mitochondria; not measured in these arbitrary units."},
		{Key: KeyROSTrackDamage, Target: "0 (off); v7 0.04 1/s per a.u.", Source: "Model proxy for local ROS-mediated microtubule oxidation and catastrophe acceleration; not measured."},
		{Key: KeyROSMitoDamage, Target: "0 (off); v7 0.03 1/s per a.u.", Source: "Model proxy for bystander ROS damage to neighboring mitochondria; not measured."},
		{Key: KeyCaInfluxRate, Target: "0 (off); v7 1.5 uM/s", Source: "Model proxy for activity-driven distal synaptic Ca2+ influx; not measured in these compartment units."},
		{Key: KeyCaMitoBuffer, Target: "0 (off); v7 0.6 1/s", Source: "Model proxy for MCU-mediated mitochondrial Ca2+ buffering proportional to health and size; not measured."},
		{Key: KeyMiroCaArrest, Target: "0 (off); v7 0.35 1/(uM*s)", Source: "Reference-informed Miro1/kinesin Ca2+-dependent mitochondrial arrest mechanism (Wang & Schwarz 2009 Cell 136:163-174); numeric rate is a model target."},
		{Key: KeyCaExcitotoxDamage, Target: "0 (off); v7 0.02 1/s per uM", Source: "Model proxy for excess Ca2+ (> 1.0 uM) excitotoxic track and mitochondrial damage; not measured."},
		{Key: KeyATPRepairKm, Target: "0 (off); v7 1.0 mM", Source: "Model proxy for ATP-dependence of local microtubule repair and stabilization; not measured."},
		{Key: KeyMotorATPKm, Target: "0 (off); v7 0.15 mM", Source: "Reference-informed Michaelis-Menten ATP dependence of kinesin-1 velocity (Schnitzer & Block 1997 Nature; Visscher et al. 1999 Nature 400:184-189); effective axonal Km is a model target."},
		{Key: KeyNMJRetractRate, Target: "0 (off); v7 1.5 um/s", Source: "Model proxy for physical distal NMJ retraction during sustained dying-back; not measured in these units."},
		{Key: KeyFissionRate, Target: "0.02 1/s", Source: "Published event rates are 0.023 +/- 0.003 fissions per mitochondrion per minute in cortical neurons (Safiulina & Kaasik 2013 PLoS Biol 11:e1001755), about 0.05 per mitochondrion per minute in axons (Yu et al. 2016 Sci Rep 6:18981), and about 5 cycles per hour (Twig et al. 2008 BBA 1777:1248). The model rate is a per-tick attempt probability, which produces more events than the per-organelle rates; kept as a calibration target, not an event rate."},
		{Key: KeyFusionRate, Target: "0.02 1/s", Source: "Published fusion frequency about once per 5-20 min per mitochondrion (Twig 2008), 0.023 +/- 0.003 per mitochondrion per minute (Safiulina 2013), 0.045 +/- 0.006 in cerebellar granule neurons. Same attempt-rate caveat as fission."},
		{Key: KeyFissionHealth, Target: "0.5", Source: "Model threshold below which fission is favored; not measured."},
		{Key: KeyFusionDistance, Target: "5 um", Source: "Model proximity for fusion; fusion requires contact and only about 1 in 14 mitochondrial contacts fuse (Safiulina 2013); 5 um is a proxy for contact reach."},
		{Key: KeyMitoSizeMax, Target: "2.0 relative", Source: "Model cap on merged mitochondrial size; not a measured length."},
		{Key: KeyFusionRescue, Target: "0.1 fraction", Source: "Model complementation bonus on fusion; complementation is real (Twig 2008) but the numeric value is a model target."},
		{Key: KeyFissionAsymmetry, Target: "0 (off); v8 0.15 fraction", Source: "Reference-informed asymmetric depolarizing fission segregating damaged cargo toward mitophagy (Twig et al. 2008 EMBO J 27:433-446); magnitude is a model target."},
		{Key: KeyMitophagyRate, Target: "0 (off); v8 0.05 1/s", Source: "Reference-informed local axonal PINK1/Parkin mitophagy clearing depolarized mitochondria (Ashrafi et al. 2014 J Cell Biol 206:655-670; Evans & Holzbaur 2020 J Cell Biol 219:e201909099); rate is a model target."},
		{Key: KeyHealthDecay, Target: "0.002 1/s", Source: "kd from the mitofusion reference (lenafabr/mitofusion); not independently measured."},
		{Key: KeyPCrShuttle, Target: "0 (off); probe enables 1.0", Source: "Coarse-grained reversible creatine kinase shuttle proxy; not measured."},
		{Key: KeyPCrDiffusion, Target: "250 um^2/s", ReferenceMin: 200, ReferenceMax: 650, HasRange: true, Source: "Published intracellular phosphocreatine diffusion about 640 um^2/s in neurons (de Graaf et al. 2000, cited in J Physiol 2019) and 200-350 um^2/s in muscle cytoplasm; 250 um^2/s sits in the intracellular range."},
		{Key: KeyPCrCapacity, Target: "30 mM", Source: "Proxy for a finite phosphocreatine pool in mM; not independently measured in this axon compartment."},
		{Key: KeyPCrSetpoint, Target: "2.0 mM", Source: "Model proxy for local ATP/PCr creatine kinase equilibrium setpoint in mM; not independently measured."},
		{Key: KeyPCrDecay, Target: "0.01 1/s", Source: "Proxy pool turnover; not measured."},
		{Key: KeyGlycolysisRate, Target: "0 (off); experiment 1.5 mM/s", Source: "Coarse glycolysis proxy; no measured value in mM/s."},
		{Key: KeyGlucoseSupply, Target: "1.0 fraction", Source: "Proxy supply scale; not measured."},
		{Key: KeyLactateClearance, Target: "0.1 1/s", Source: "Proxy clearance; not measured."},
		{Key: KeyLactateDiffusion, Target: "50 um^2/s", Source: "Model proxy for cytoplasmic lactate diffusion in um^2/s; not independently measured in this compartment."},
		{Key: KeyATPProduction, Target: "6.0 mM/s", Source: "Calibration target in mM/s. Bookkeeping flux scale: a single real mitochondrion does not raise a 5 um cytosolic volume by 6 mM/s, so this value is not convertible to measured single-organelle flux."},
		{Key: KeyATPDecay, Target: "0.50 1/s", Source: "Calibration target; basal ATP turnover in neurons is not measured in these compartment units."},
		{Key: KeyATPDiffusion, Target: "125 um^2/s", ReferenceMin: 50, ReferenceMax: 500, HasRange: true, Source: "Measured intracellular ATP diffusion spans about 52-83 um^2/s in cardiomyocytes (Vendelin et al. 2008 Am J Physiol 295:C1302), about 120 um^2/s for ATP-Cy3B in A549 cytoplasm (2023), and an estimated 500 um^2/s for neuronal ATP (de Graaf et al. 2000)."},
		{Key: KeyNMJDemand, Target: "1.0 mM/s", Source: "Calibration target for synaptic ATP consumption in mM/s; not a measured value in these units."},
		{Key: KeyNMJThreshold, Target: "1.5 mM", Source: "Model survival definition in mM; not a clinical threshold."},
		{Key: KeyDyingBackRate, Target: "0.02 1/s", Source: "Model target; dying-back kinetics not measured in these units."},
		{Key: KeySpawnRate, Target: "2.0 1/s", Source: "Model target; soma supply rate not measured in these units."},
		{Key: KeyAxonLength, Target: "2000 um", ReferenceMin: 1000, ReferenceMax: 5000, HasRange: true, Source: "Model default and configuration range; human motor axon length varies, no single neuron measurement."},
		{Key: KeyLanes, Target: "8 lanes", ReferenceMin: 1, ReferenceMax: 16, HasRange: true, Source: "Model default and configuration range; not a specific axon measurement."},
		{Key: KeyMitoCount, Target: "800", ReferenceMin: 100, ReferenceMax: 5000, HasRange: true, Source: "Model default and configuration range. Measured axonal mitochondrial density is about 1.7 +/- 0.4 per 10 um (Kang 2008), which would be about 340 over 2000 um; the model runs 800 (100 per lane over 8 lanes) to keep the population dense enough for jamming, a documented modeling choice."},
		{Key: KeyBurnInS, Target: "0 s (off); 300 s equilibrated", ReferenceMin: 0, ReferenceMax: 600, HasRange: true, Source: "Model configuration range for pre-equilibration burn-in before t = 0; not a biological measurement."},
	}
	classes := map[string]string{
		KeySTMN2:               EvidenceLiteratureRange,
		KeyTrackCatastrophe:    EvidenceReferenceInformed,
		KeyTrackRepair:         EvidenceReferenceInformed,
		KeyBreakThreshold:      EvidenceModelProxy,
		KeyActivityRate:        EvidenceModelProxy,
		KeyActivityDecay:       EvidenceModelProxy,
		KeyActivityStopProb:    EvidenceModelProxy,
		KeyActivityAnchorBonus: EvidenceModelProxy,
		KeySNPHAnchor:          EvidenceLiteratureRange,
		KeySNPHRelease:         EvidenceModelProxy,
		KeySNPHDockRate:        EvidenceModelProxy,
		KeySNPHDamageShed:      EvidenceModelProxy,
		KeyLaneSwitchRate:      EvidenceModelProxy,
		KeyRecycleThreshold:    EvidenceModelProxy,
		KeyDemandStopProb:      EvidenceModelProxy,
		KeyDemandRestart:       EvidenceModelProxy,
		KeyDemandZoneUM:        EvidenceModelProxy,
		KeyKinesinFast:         EvidenceLiteratureRange,
		KeyKinesinSlow:         EvidenceLiteratureRange,
		KeyDyneinFast:          EvidenceLiteratureRange,
		KeyDyneinSlow:          EvidenceLiteratureRange,
		KeyMotorAttach:         EvidenceModelProxy,
		KeyMotorDetach:         EvidenceModelProxy,
		KeyMotorATPCost:        EvidenceReferenceInformed,
		KeyStressProduction:    EvidenceModelProxy,
		KeyStressDecay:         EvidenceModelProxy,
		KeyStressDiffusion:     EvidenceModelProxy,
		KeyStressTrackDamage:   EvidenceModelProxy,
		KeyStressMitoDamage:    EvidenceModelProxy,
		KeyROSDamageLeak:       EvidenceModelProxy,
		KeyROSTrackDamage:      EvidenceModelProxy,
		KeyROSMitoDamage:       EvidenceModelProxy,
		KeyCaInfluxRate:        EvidenceModelProxy,
		KeyCaMitoBuffer:        EvidenceModelProxy,
		KeyMiroCaArrest:        EvidenceReferenceInformed,
		KeyCaExcitotoxDamage:   EvidenceModelProxy,
		KeyATPRepairKm:         EvidenceModelProxy,
		KeyMotorATPKm:          EvidenceReferenceInformed,
		KeyNMJRetractRate:      EvidenceModelProxy,
		KeyFissionRate:         EvidenceReferenceInformed,
		KeyFusionRate:          EvidenceReferenceInformed,
		KeyFissionHealth:       EvidenceModelProxy,
		KeyFusionDistance:      EvidenceModelProxy,
		KeyMitoSizeMax:         EvidenceModelProxy,
		KeyFusionRescue:        EvidenceReferenceInformed,
		KeyFissionAsymmetry:    EvidenceReferenceInformed,
		KeyMitophagyRate:       EvidenceReferenceInformed,
		KeyHealthDecay:         EvidenceReferenceInformed,
		KeyPCrShuttle:          EvidenceModelProxy,
		KeyPCrDiffusion:        EvidenceLiteratureRange,
		KeyPCrCapacity:         EvidenceModelProxy,
		KeyPCrSetpoint:         EvidenceModelProxy,
		KeyPCrDecay:            EvidenceModelProxy,
		KeyGlycolysisRate:      EvidenceModelProxy,
		KeyGlucoseSupply:       EvidenceModelProxy,
		KeyLactateClearance:    EvidenceModelProxy,
		KeyLactateDiffusion:    EvidenceModelProxy,
		KeyATPProduction:       EvidenceOutputUnit,
		KeyATPDecay:            EvidenceOutputUnit,
		KeyATPDiffusion:        EvidenceLiteratureRange,
		KeyNMJDemand:           EvidenceOutputUnit,
		KeyNMJThreshold:        EvidenceOutputUnit,
		KeyDyingBackRate:       EvidenceModelProxy,
		KeySpawnRate:           EvidenceModelProxy,
		KeyAxonLength:          EvidenceConfigurationRange,
		KeyLanes:               EvidenceConfigurationRange,
		KeyMitoCount:           EvidenceConfigurationRange,
		KeyBurnInS:             EvidenceConfigurationRange,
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
