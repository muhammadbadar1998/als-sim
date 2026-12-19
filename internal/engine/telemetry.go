package engine

// ObserveState derives the dashboard telemetry from the SoA state.
func ObserveState(s *State) Telemetry {
	var trackSum float32
	for _, v := range s.Tracks.Integrity {
		trackSum += v
	}
	meanTrack := float32(0)
	if len(s.Tracks.Integrity) > 0 {
		meanTrack = trackSum / float32(len(s.Tracks.Integrity))
	}

	var healthSum float32
	for _, v := range s.Cargo.Health {
		healthSum += v
	}
	meanHealth := float32(0)
	if len(s.Cargo.Health) > 0 {
		meanHealth = healthSum / float32(len(s.Cargo.Health))
	}

	jam := 0
	if bins := s.Geometry.Bins; bins > 0 && len(s.Fields.Occupancy) >= s.Geometry.Lanes*bins {
		for bin := 0; bin < bins; bin++ {
			for lane := 0; lane < s.Geometry.Lanes; lane++ {
				if s.Fields.Occupancy[lane*bins+bin] > 0 {
					jam++
					break
				}
			}
		}
	}
	jamDensity := float32(0)
	if s.Geometry.Bins > 0 {
		jamDensity = float32(jam) / float32(s.Geometry.Bins)
	}

	broken := 0
	for _, b := range s.Tracks.Broken {
		if b != 0 {
			broken++
		}
	}
	breakFraction := float32(0)
	if total := s.Geometry.Lanes * s.Geometry.Bins; total > 0 {
		breakFraction = float32(broken) / float32(total)
	}

	lactate := 0.0
	for _, v := range s.Fields.Lactate {
		lactate += float64(v)
	}
	if len(s.Fields.Lactate) > 0 {
		lactate /= float64(len(s.Fields.Lactate))
	}

	demand := 0
	for _, st := range s.Cargo.State {
		if CargoState(st) == CargoDemand {
			demand++
		}
	}

	attached := 0
	for _, a := range s.Cargo.Attached {
		if a != 0 {
			attached++
		}
	}
	attachFraction := float32(0)
	if len(s.Cargo.Attached) > 0 {
		attachFraction = float32(attached) / float32(len(s.Cargo.Attached))
	}

	anchored := 0
	jammed := 0
	active := 0
	motile := 0
	detached := 0
	for i, st := range s.Cargo.State {
		cs := CargoState(st)
		switch cs {
		case CargoAnchored:
			anchored++
		case CargoJammed:
			jammed++
			active++
		case CargoAnterograde, CargoRetrograde:
			active++
			if i < len(s.Cargo.Attached) && s.Cargo.Attached[i] != 0 {
				motile++
			} else {
				detached++
			}
		}
	}
	stationaryFraction := 0.0
	motileFraction := 0.0
	detachedFraction := 0.0
	demandFraction := 0.0
	if total := len(s.Cargo.State); total > 0 {
		ft := float64(total)
		stationaryFraction = float64(anchored) / ft
		motileFraction = float64(motile) / ft
		detachedFraction = float64(detached) / ft
		demandFraction = float64(demand) / ft
	}
	trueJamFraction := 0.0
	if active > 0 {
		trueJamFraction = float64(jammed) / float64(active)
	}

	var stressSum float32
	for _, v := range s.Fields.Stress {
		stressSum += v
	}
	meanStress := float32(0)
	if len(s.Fields.Stress) > 0 {
		meanStress = stressSum / float32(len(s.Fields.Stress))
	}

	var caSum float32
	for _, v := range s.Fields.Ca {
		caSum += v
	}
	meanCa := float32(0)
	if len(s.Fields.Ca) > 0 {
		meanCa = caSum / float32(len(s.Fields.Ca))
	}
	effLen := s.Geometry.LengthUM - s.Obs.RetractedUM
	if effLen < s.Geometry.BinUM {
		effLen = s.Geometry.BinUM
	}
	distalCa := float32(0)
	if len(s.Fields.Ca) > 0 {
		distalCa = s.Fields.Ca[s.BinOf(effLen)]
	}

	var rosSum float32
	for _, v := range s.Fields.ROS {
		rosSum += v
	}
	meanROS := float32(0)
	if len(s.Fields.ROS) > 0 {
		meanROS = rosSum / float32(len(s.Fields.ROS))
	}

	var sizeSum float32
	for _, v := range s.Cargo.Size {
		sizeSum += v
	}
	meanSize := float32(0)
	if len(s.Cargo.Size) > 0 {
		meanSize = sizeSum / float32(len(s.Cargo.Size))
	}

	s.Obs.MeanTrackIntegrity = meanTrack
	s.Obs.BreakFraction = breakFraction
	s.Obs.ActivityState = s.Activity
	s.Obs.MeanMitoHealth = meanHealth
	s.Obs.JamDensity = jamDensity
	s.Obs.TrueJamFraction = float32(trueJamFraction)
	s.Obs.AttachedFraction = attachFraction
	s.Obs.MeanStress = meanStress
	s.Obs.MeanCa = meanCa
	s.Obs.DistalCa = distalCa
	s.Obs.MeanROS = meanROS
	s.Obs.EffectiveLengthUM = effLen
	s.Obs.MeanSize = meanSize

	tel := Telemetry{
		Time:               s.Time,
		Step:               s.Step,
		DistalATP:          float64(s.Obs.DistalATP),
		NMJHealth:          float64(s.Obs.NMJHealth),
		DyingBack:          float64(s.Obs.DyingBack),
		MeanTrackIntegrity: float64(meanTrack),
		BreakFraction:      float64(breakFraction),
		JamDensity:         float64(jamDensity),
		TrueJamFraction:    trueJamFraction,
		StationaryFraction: stationaryFraction,
		MotileFraction:     motileFraction,
		DetachedFraction:   detachedFraction,
		DemandFraction:     demandFraction,
		MeanMitoHealth:     float64(meanHealth),
		MotorATP:           s.Obs.MotorATP,
		AttachedFraction:   float64(attachFraction),
		MeanStress:         float64(meanStress),
		MeanCa:             float64(meanCa),
		DistalCa:           float64(distalCa),
		MeanROS:            float64(meanROS),
		RetractedUM:        float64(s.Obs.RetractedUM),
		EffectiveLengthUM:  float64(effLen),
		ActiveSTMN2:        float64(s.Obs.ActiveSTMN2),
		ActiveSNPHAnchor:   float64(s.Obs.ActiveSNPHAnchor),
		ActiveSNPHRelease:  float64(s.Obs.ActiveSNPHRelease),
		MeanSize:           float64(meanSize),
		DemandStopped:      demand,
		GlycolysisATP:      float64(s.GlycolysisATP),
		MeanLactate:        lactate,
		Fused:              int(s.Obs.Fused),
		Fissioned:          int(s.Obs.Fissioned),
		MitoCount:          len(s.Cargo.X),
		Recycled:           int(s.Obs.Recycled),
		MitophagyCleared:   int(s.Obs.MitophagyCleared),
		Spawned:            int(s.Obs.Spawned),
		BreakEvents:        int(s.Obs.BreakEvents),
		ActivityState:      float64(s.Activity),
		DockedCount:        int(s.Obs.DockedCount),
	}
	tel.Metrics = []Metric{
		{Key: "distal_atp", Label: "Distal NMJ ATP", Unit: "ATP", Value: tel.DistalATP},
		{Key: "nmj_health", Label: "NMJ health", Unit: "fraction", Value: tel.NMJHealth},
		{Key: "dying_back", Label: "Dying-back", Unit: "fraction", Value: tel.DyingBack},
		{Key: "track_integrity", Label: "Mean track integrity", Unit: "fraction", Value: tel.MeanTrackIntegrity},
		{Key: "break_fraction", Label: "Track break fraction", Unit: "fraction", Value: tel.BreakFraction},
		{Key: "break_events", Label: "Track break events", Unit: "count", Value: float64(tel.BreakEvents)},
		{Key: "activity_state", Label: "Distal activity", Unit: "fraction", Value: tel.ActivityState},
		{Key: "docked_count", Label: "Docked mitochondria", Unit: "count", Value: float64(tel.DockedCount)},
		{Key: "jam_density", Label: "Jam density", Unit: "fraction", Value: tel.JamDensity},
		{Key: "true_jam_fraction", Label: "True jam fraction", Unit: "fraction", Value: tel.TrueJamFraction},
		{Key: "stationary_fraction", Label: "Stationary fraction", Unit: "fraction", Value: tel.StationaryFraction},
		{Key: "mito_health", Label: "Mean mitochondrial health", Unit: "fraction", Value: tel.MeanMitoHealth},
		{Key: "motor_atp", Label: "Motor ATP use", Unit: "ATP", Value: tel.MotorATP},
		{Key: "motor_attach", Label: "Motor attachment", Unit: "fraction", Value: tel.AttachedFraction},
		{Key: "mean_stress", Label: "Mean stress", Unit: "a.u.", Value: tel.MeanStress},
		{Key: "mean_ca", Label: "Mean Ca2+", Unit: "uM", Value: tel.MeanCa},
		{Key: "distal_ca", Label: "Distal Ca2+", Unit: "uM", Value: tel.DistalCa},
		{Key: "mean_ros", Label: "Mean ROS", Unit: "a.u.", Value: tel.MeanROS},
		{Key: "retracted_um", Label: "NMJ retraction", Unit: "um", Value: tel.RetractedUM},
		{Key: "mean_size", Label: "Mean mitochondrial size", Unit: "relative", Value: tel.MeanSize},
		{Key: "demand_stopped", Label: "Demand-stopped mitochondria", Unit: "count", Value: float64(tel.DemandStopped)},
		{Key: "glycolysis_atp", Label: "Glycolysis ATP production", Unit: "ATP/s", Value: tel.GlycolysisATP},
		{Key: "mean_lactate", Label: "Mean lactate", Unit: "a.u.", Value: tel.MeanLactate},
		{Key: "fused", Label: "Fusion events", Unit: "count", Value: float64(tel.Fused)},
		{Key: "fissioned", Label: "Fission events", Unit: "count", Value: float64(tel.Fissioned)},
		{Key: "mito_count", Label: "Mitochondria", Unit: "count", Value: float64(tel.MitoCount)},
		{Key: "recycled", Label: "Recycled at soma", Unit: "count", Value: float64(tel.Recycled)},
		{Key: "mitophagy_cleared", Label: "Mitophagy cleared", Unit: "count", Value: float64(tel.MitophagyCleared)},
	}
	return tel
}
