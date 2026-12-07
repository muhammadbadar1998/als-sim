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
	if s.Geometry.Bins > 0 && len(s.Fields.Occupancy) > 0 {
		occupied := make([]uint8, s.Geometry.Bins)
		for lane := 0; lane < s.Geometry.Lanes; lane++ {
			base := lane * s.Geometry.Bins
			for bin := 0; bin < s.Geometry.Bins; bin++ {
				if s.Fields.Occupancy[base+bin] > 0 {
					occupied[bin] = 1
				}
			}
		}
		for _, v := range occupied {
			jam += int(v)
		}
	}
	jamDensity := float32(0)
	if s.Geometry.Bins > 0 {
		jamDensity = float32(jam) / float32(s.Geometry.Bins)
	}

	s.Obs.MeanTrackIntegrity = meanTrack
	s.Obs.MeanMitoHealth = meanHealth
	s.Obs.JamDensity = jamDensity

	tel := Telemetry{
		Time:               s.Time,
		Step:               s.Step,
		DistalATP:          float64(s.Obs.DistalATP),
		NMJHealth:          float64(s.Obs.NMJHealth),
		DyingBack:          float64(s.Obs.DyingBack),
		MeanTrackIntegrity: float64(meanTrack),
		JamDensity:         float64(jamDensity),
		MeanMitoHealth:     float64(meanHealth),
		MitoCount:          len(s.Cargo.X),
		Recycled:           int(s.Obs.Recycled),
		Spawned:            int(s.Obs.Spawned),
	}
	tel.Metrics = []Metric{
		{Key: "distal_atp", Label: "Distal NMJ ATP", Unit: "ATP", Value: tel.DistalATP},
		{Key: "nmj_health", Label: "NMJ health", Unit: "fraction", Value: tel.NMJHealth},
		{Key: "dying_back", Label: "Dying-back", Unit: "fraction", Value: tel.DyingBack},
		{Key: "track_integrity", Label: "Mean track integrity", Unit: "fraction", Value: tel.MeanTrackIntegrity},
		{Key: "jam_density", Label: "Jam density", Unit: "fraction", Value: tel.JamDensity},
		{Key: "mito_health", Label: "Mean mitochondrial health", Unit: "fraction", Value: tel.MeanMitoHealth},
		{Key: "mito_count", Label: "Mitochondria", Unit: "count", Value: float64(tel.MitoCount)},
		{Key: "recycled", Label: "Recycled at soma", Unit: "count", Value: float64(tel.Recycled)},
	}
	return tel
}
