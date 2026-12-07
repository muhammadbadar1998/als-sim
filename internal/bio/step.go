package bio

import "github.com/muhammadbadar1998/als-sim/internal/engine"

// Step advances the ALS biology by one fixed timestep.
func (m *Module) Step(s *engine.State, rng *engine.RNG, dt float64) {
	p := m.p
	dtf := float32(dt)
	lanes := s.Geometry.Lanes
	bins := s.Geometry.Bins
	length := s.Geometry.LengthUM

	if s.Step%10 == 0 {
		m.updateTracks(s, rng, dtf*10)
	}

	for i := range s.Fields.Occupancy {
		s.Fields.Occupancy[i] = 0
	}
	for i := range s.Cargo.X {
		if engine.CargoState(s.Cargo.State[i]) != engine.CargoAnchored {
			continue
		}
		lane := int(s.Cargo.Lane[i])
		if lane >= lanes {
			lane = lanes - 1
		}
		bin := s.BinOf(s.Cargo.X[i])
		s.Fields.Occupancy[lane*bins+bin]++
	}

	target := p.MitoCount
	for i := 0; i < len(s.Cargo.X); {
		health := s.Cargo.Health[i] - float32(p.HealthDecay)*dtf
		if health < 0 {
			health = 0
		}
		s.Cargo.Health[i] = health

		state := engine.CargoState(s.Cargo.State[i])
		lane := int(s.Cargo.Lane[i])
		if lane >= lanes {
			lane = lanes - 1
			s.Cargo.Lane[i] = uint8(lane)
		}
		x := s.Cargo.X[i]
		bin := s.BinOf(x)
		s.Fields.ATP[bin] += float32(p.ATPProduction) * health * dtf
		if s.Fields.ATP[bin] > 1e6 {
			s.Fields.ATP[bin] = 1e6
		}

		switch state {
		case engine.CargoIdle:
			s.Cargo.State[i] = uint8(engine.CargoAnterograde)
			s.Cargo.Motor[i] = uint8(engine.MotorKinesin)
			s.Cargo.Vel[i] = 0
			s.Cargo.Timer[i] = 0

		case engine.CargoAnchored:
			if s.Cargo.Timer[i] > 0 {
				s.Cargo.Timer[i] -= dtf
				break
			}
			release := float32(p.SNPHRelease) * (1 - 0.5*float32(p.SNPHAnchor)) * dtf
			if rng.Float32() >= release {
				break
			}
			if health < float32(p.RecycleThreshold) {
				s.Cargo.State[i] = uint8(engine.CargoRetrograde)
				s.Cargo.Motor[i] = uint8(engine.MotorDynein)
			} else {
				s.Cargo.State[i] = uint8(engine.CargoAnterograde)
				s.Cargo.Motor[i] = uint8(engine.MotorKinesin)
			}
			s.Cargo.Vel[i] = 0
			s.Cargo.Timer[i] = 0

		case engine.CargoJammed:
			s.Cargo.Timer[i] -= dtf
			if s.Cargo.Timer[i] <= 0 {
				s.Cargo.Timer[i] = 0
				s.Cargo.Vel[i] = 0
				if engine.MotorKind(s.Cargo.Motor[i]) == engine.MotorDynein {
					s.Cargo.State[i] = uint8(engine.CargoRetrograde)
				} else {
					s.Cargo.State[i] = uint8(engine.CargoAnterograde)
				}
			}

		case engine.CargoAnterograde, engine.CargoRetrograde:
			dir := float32(1)
			if state == engine.CargoRetrograde {
				dir = -1
			}
			if s.Cargo.Timer[i] > 0 {
				s.Cargo.Timer[i] -= dtf
				if s.Cargo.Timer[i] <= 0 {
					s.Cargo.Timer[i] = 0
					s.Cargo.Vel[i] = 0
				}
			}
			if s.Cargo.Timer[i] <= 0 && s.Cargo.Vel[i] == 0 {
				if rng.Float64() < 0.08 {
					s.Cargo.Timer[i] = float32(0.2 + 0.8*rng.Float64())
				} else {
					fast, slow := p.KinesinFast, p.KinesinSlow
					if state == engine.CargoRetrograde {
						fast, slow = p.DyneinFast, p.DyneinSlow
					}
					v := slow
					if rng.Float64() < 0.5 {
						v = fast
					}
					s.Cargo.Vel[i] = float32(v)
					s.Cargo.Timer[i] = float32(0.5 + 2.5*rng.Float64())
				}
			}

			speed := s.Cargo.Vel[i]
			curBin := s.BinOf(x)
			ti := s.TrackIndex(lane, curBin)
			if s.Tracks.Broken[ti] != 0 {
				speed *= 0.2
				if rng.Float64() < 0.5*float64(dt) {
					s.Cargo.State[i] = uint8(engine.CargoJammed)
					s.Cargo.Vel[i] = 0
					s.Cargo.Timer[i] = float32(0.4 + 0.8*rng.Float64())
					i++
					continue
				}
			} else {
				speed *= 0.35 + 0.65*s.Tracks.Integrity[ti]
			}

			targetX := x + dir*speed*dtf
			targetBin := s.BinOf(targetX)
			if targetBin != curBin && s.Fields.Occupancy[lane*bins+targetBin] > 0 {
				speed = 0
				s.Cargo.Timer[i] = 0.15
			}
			if speed > 0 {
				x = targetX
				s.Cargo.X[i] = x
			}
			s.Cargo.Vel[i] = speed

			if x >= length {
				s.Cargo.X[i] = length
				s.Cargo.State[i] = uint8(engine.CargoAnchored)
				s.Cargo.Motor[i] = uint8(engine.MotorNone)
				s.Cargo.Vel[i] = 0
				s.Cargo.Timer[i] = float32(0.5 + 4*rng.Float64())
			} else if x <= 0 {
				if state == engine.CargoRetrograde {
					s.RemoveCargo(i)
					s.Obs.Recycled++
					m.spawnFresh(s, rng)
					continue
				}
				s.Cargo.X[i] = 0
				s.Cargo.State[i] = uint8(engine.CargoAnterograde)
				s.Cargo.Motor[i] = uint8(engine.MotorKinesin)
				s.Cargo.Vel[i] = 0
				s.Cargo.Timer[i] = 0
			}
		}
		i++
	}

	if len(s.Cargo.X) < target && rng.Float64() < p.SpawnRate*dt {
		m.spawnFresh(s, rng)
	}

	m.stepATP(s, dtf)
	m.stepNMJ(s, dtf)
	m.updateObservables(s)
}

func (m *Module) spawnFresh(s *engine.State, rng *engine.RNG) {
	if len(s.Cargo.X) >= m.p.MitoCount {
		return
	}
	lanes := s.Geometry.Lanes
	s.AddCargo(engine.Cargo{
		X:      rng.Float32() * 0.5,
		Lane:   uint8(rng.IntN(lanes)),
		Health: 0.90 + 0.10*rng.Float32(),
		State:  engine.CargoAnterograde,
		Vel:    0,
		SNPH:   float32(m.p.SNPHAnchor),
		Motor:  engine.MotorKinesin,
		Timer:  0,
	})
	s.Obs.Spawned++
}

func (m *Module) updateTracks(s *engine.State, rng *engine.RNG, elapsed float32) {
	p := m.p
	kCat := p.TrackCatastrophe * (1 + 2*(1-p.STMN2))
	kRep := p.TrackRepair * p.STMN2
	for i := range s.Tracks.Integrity {
		if s.Tracks.Broken[i] != 0 {
			if rng.Float64() < kRep*float64(elapsed) {
				s.Tracks.Broken[i] = 0
				s.Tracks.Integrity[i] = 0.45
			} else {
				s.Tracks.Integrity[i] *= 1 - 0.02*elapsed
			}
		} else if rng.Float64() < kCat*float64(elapsed) {
			s.Tracks.Broken[i] = 1
			s.Tracks.Integrity[i] = 0.15
		} else {
			s.Tracks.Integrity[i] += float32(kRep*float64(elapsed)) * (1 - s.Tracks.Integrity[i])
		}
		s.Tracks.Integrity[i] = engine.Clamp01(s.Tracks.Integrity[i])
	}
}

func (m *Module) stepATP(s *engine.State, dt float32) {
	D := float32(m.p.ATPDiffusion) * dt
	decay := float32(m.p.ATPDecay) * dt
	atp := s.Fields.ATP
	tmp := s.Fields.ATPTemp
	n := len(atp)
	for i := 0; i < n; i++ {
		left := atp[i]
		right := atp[i]
		if i > 0 {
			left = atp[i-1]
		}
		if i < n-1 {
			right = atp[i+1]
		}
		v := atp[i] + D*(left+right-2*atp[i]) - decay*atp[i]
		if v < 0 {
			v = 0
		}
		tmp[i] = v
	}
	copy(atp, tmp)
}

func (m *Module) stepNMJ(s *engine.State, dt float32) {
	last := len(s.Fields.ATP) - 1
	if last < 0 {
		return
	}
	s.Fields.ATP[last] -= float32(m.p.NMJDemand) * dt
	if s.Fields.ATP[last] < 0 {
		s.Fields.ATP[last] = 0
	}
	if s.Fields.ATP[last] < float32(m.p.NMJThreshold) {
		s.Obs.DyingBack += float32(m.p.DyingBackRate) * dt
		s.Obs.NMJHealth -= float32(0.5*m.p.DyingBackRate) * dt
	} else {
		s.Obs.DyingBack -= float32(0.25*m.p.DyingBackRate) * dt
		s.Obs.NMJHealth += float32(0.25*m.p.DyingBackRate) * dt
	}
	s.Obs.DyingBack = engine.Clamp01(s.Obs.DyingBack)
	s.Obs.NMJHealth = engine.Clamp01(s.Obs.NMJHealth)
	s.Obs.DistalATP = s.Fields.ATP[last]
}

func (m *Module) updateObservables(s *engine.State) {
	var trackSum float32
	for _, v := range s.Tracks.Integrity {
		trackSum += v
	}
	if len(s.Tracks.Integrity) > 0 {
		s.Obs.MeanTrackIntegrity = trackSum / float32(len(s.Tracks.Integrity))
	}

	var healthSum float32
	for _, v := range s.Cargo.Health {
		healthSum += v
	}
	if len(s.Cargo.Health) > 0 {
		s.Obs.MeanMitoHealth = healthSum / float32(len(s.Cargo.Health))
	}

	lanes := s.Geometry.Lanes
	bins := s.Geometry.Bins
	jamBins := 0
	for bin := 0; bin < bins; bin++ {
		occupied := false
		for lane := 0; lane < lanes; lane++ {
			if s.Fields.Occupancy[lane*bins+bin] > 0 {
				occupied = true
				break
			}
		}
		if occupied {
			jamBins++
		}
	}
	if bins > 0 {
		s.Obs.JamDensity = float32(jamBins) / float32(bins)
	}
}
