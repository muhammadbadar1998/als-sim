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

	act := s.Activity
	if p.ActivityRate > 0 {
		act -= float32(p.ActivityDecay) * dtf
		if rng.Float64() < p.ActivityRate*dt {
			act += 1
		}
		if act < 0 {
			act = 0
		}
		if act > 1 {
			act = 1
		}
	} else {
		act = 0
	}
	s.Activity = act

	zone := length - float32(p.DemandZoneUM)
	docked := 0
	clear(s.Fields.Occupancy)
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
		if s.Cargo.X[i] >= zone {
			docked++
		}
	}
	s.Obs.DockedCount = int32(docked)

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
		if stressDamage := float32(p.StressMitoDamage) * s.Fields.Stress[bin] * dtf; stressDamage > 0 {
			health -= stressDamage
			if health < 0 {
				health = 0
			}
			s.Cargo.Health[i] = health
		}
		atpProduced := float32(p.ATPProduction) * health * dtf * s.Cargo.Size[i]
		s.Fields.ATP[bin] += atpProduced
		s.Fields.Stress[bin] += float32(p.StressProduction) * atpProduced
		if s.Fields.ATP[bin] > 1e6 {
			s.Fields.ATP[bin] = 1e6
		}

		switch state {
		case engine.CargoIdle:
			s.Cargo.State[i] = uint8(engine.CargoAnterograde)
			s.Cargo.Motor[i] = uint8(engine.MotorKinesin)
			s.Cargo.Vel[i] = 0
			s.Cargo.Timer[i] = 0
			s.Cargo.Attached[i] = 1

		case engine.CargoAnchored:
			if s.Cargo.Timer[i] > 0 {
				s.Cargo.Timer[i] -= dtf
				break
			}
			release := float32(p.SNPHRelease) * (1 - 0.5*float32(p.SNPHAnchor)) * dtf
			if x >= zone && s.Activity > 0 {
				release *= 1 - float32(p.ActivityAnchorBonus)*s.Activity
				if release < 0 {
					release = 0
				}
			}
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
			s.Cargo.Attached[i] = 1

		case engine.CargoJammed:
			s.Cargo.Timer[i] -= dtf
			if s.Cargo.Timer[i] <= 0 {
				s.Cargo.Timer[i] = 0
				s.Cargo.Vel[i] = 0
				s.Cargo.Attached[i] = 0
				if engine.MotorKind(s.Cargo.Motor[i]) == engine.MotorDynein {
					s.Cargo.State[i] = uint8(engine.CargoRetrograde)
				} else {
					s.Cargo.State[i] = uint8(engine.CargoAnterograde)
				}
			}

		case engine.CargoDemand:
			if rng.Float64() < p.DemandRestart*dt {
				s.Cargo.State[i] = uint8(engine.CargoAnterograde)
				s.Cargo.Motor[i] = uint8(engine.MotorKinesin)
				s.Cargo.Vel[i] = 0
				s.Cargo.Timer[i] = 0
				s.Cargo.Attached[i] = 1
			}

		case engine.CargoAnterograde, engine.CargoRetrograde:
			if state == engine.CargoAnterograde && x >= length-float32(p.DemandZoneUM) {
				if s.Activity > 0 && rng.Float64() < p.ActivityStopProb*float64(s.Activity)*dt {
					s.Cargo.State[i] = uint8(engine.CargoAnchored)
					s.Cargo.Motor[i] = uint8(engine.MotorNone)
					s.Cargo.Vel[i] = 0
					s.Cargo.Timer[i] = float32(0.5 + 4*rng.Float64())
					s.Cargo.Attached[i] = 0
					i++
					continue
				}
				if p.DemandStopProb > 0 && rng.Float64() < p.DemandStopProb*dt {
					s.Cargo.State[i] = uint8(engine.CargoDemand)
					s.Cargo.Vel[i] = 0
					s.Cargo.Timer[i] = 0
					i++
					continue
				}
			}
			if p.SNPHDockRate > 0 && x > 0 && x < zone {
				dockP := p.SNPHDockRate * p.SNPHAnchor * dt
				if rng.Float64() < dockP {
					s.Cargo.State[i] = uint8(engine.CargoAnchored)
					s.Cargo.Motor[i] = uint8(engine.MotorNone)
					s.Cargo.Vel[i] = 0
					s.Cargo.Timer[i] = 0
					s.Cargo.Attached[i] = 0
					i++
					continue
				}
			}
			if s.Cargo.Attached[i] == 0 {
				if s.Cargo.Timer[i] > 0 {
					s.Cargo.Timer[i] -= dtf
				}
				attachP := p.MotorAttach
				if x >= zone && s.Activity > 0 {
					attachP *= 1 - 0.5*float64(s.Activity)
				}
				if s.Cargo.Timer[i] <= 0 && rng.Float64() < attachP*dt {
					s.Cargo.Attached[i] = 1
					s.Cargo.Vel[i] = 0
					s.Cargo.Timer[i] = 0
				}
				i++
				continue
			}

			dir := float32(1)
			if state == engine.CargoRetrograde {
				dir = -1
			}
			cost := float32(p.MotorATPCost) * dtf
			if cost > 0 {
				if s.Fields.ATP[bin] <= cost {
					s.Fields.ATP[bin] = 0
					s.Cargo.Attached[i] = 0
					s.Cargo.Vel[i] = 0
					s.Cargo.Timer[i] = float32(0.2 + 0.8*rng.Float64())
					i++
					continue
				}
				s.Fields.ATP[bin] -= cost
				s.Obs.MotorATP += cost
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
			base := speed
			curBin := bin
			ti := s.TrackIndex(lane, curBin)
			if s.Tracks.Broken[ti] != 0 {
				speed = 0
				if rng.Float64() < p.MotorDetach*dt {
					s.Cargo.Attached[i] = 0
					s.Cargo.Vel[i] = 0
					s.Cargo.Timer[i] = float32(0.2 + 0.8*rng.Float64())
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
			// Store the base run speed, not the track-scaled speed, so the track
			// factor applies fresh each tick instead of compounding multiplicatively.
			// A block zeroes it so the cargo re-rolls velocity after the pause.
			if speed == 0 {
				s.Cargo.Vel[i] = 0
			} else {
				s.Cargo.Vel[i] = base
			}

			if x >= length {
				s.Cargo.X[i] = length
				s.Cargo.State[i] = uint8(engine.CargoAnchored)
				s.Cargo.Motor[i] = uint8(engine.MotorNone)
				s.Cargo.Vel[i] = 0
				s.Cargo.Timer[i] = float32(0.5 + 4*rng.Float64())
				s.Cargo.Attached[i] = 0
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
				s.Cargo.Attached[i] = 1
			}
		}
		i++
	}

	if len(s.Cargo.X) < target && rng.Float64() < p.SpawnRate*dt {
		m.spawnFresh(s, rng)
	}

	m.stepFissionFusion(s, rng, dt)
	m.stepGlycolysis(s, dtf)
	m.stepATP(s, dtf)
	m.stepNMJ(s, dtf)
	m.stepStress(s, dtf)
}

func (m *Module) spawnFresh(s *engine.State, rng *engine.RNG) {
	if len(s.Cargo.X) >= m.p.MitoCount {
		return
	}
	lanes := s.Geometry.Lanes
	s.AddCargo(engine.Cargo{
		X:        rng.Float32() * 0.5,
		Lane:     uint8(rng.IntN(lanes)),
		Health:   0.90 + 0.10*rng.Float32(),
		State:    engine.CargoAnterograde,
		Vel:      0,
		SNPH:     float32(m.p.SNPHAnchor),
		Motor:    engine.MotorKinesin,
		Timer:    0,
		Attached: 1,
		Size:     1,
	})
	s.Obs.Spawned++
}

func (m *Module) stepFissionFusion(s *engine.State, rng *engine.RNG, dt float64) {
	p := m.p
	maxSize := float32(p.MitoSizeMax)
	fissionP := p.FissionRate * dt
	fusionP := p.FusionRate * dt
	cap := 2 * p.MitoCount
	n := len(s.Cargo.X)
	for i := 0; i < n; {
		if engine.CargoState(s.Cargo.State[i]) == engine.CargoDemand {
			i++
			continue
		}
		size := s.Cargo.Size[i]
		health := s.Cargo.Health[i]
		u := rng.Float64()
		if u < fissionP && health < float32(p.FissionHealth) && size > 0.5 && n < cap {
			half := size / 2
			s.Cargo.Size[i] = half
			child := health + float32(p.FusionRescue)
			if child > 1 {
				child = 1
			}
			s.AddCargo(engine.Cargo{
				X:        s.Cargo.X[i],
				Lane:     s.Cargo.Lane[i],
				Health:   child,
				State:    engine.CargoState(s.Cargo.State[i]),
				Vel:      s.Cargo.Vel[i],
				SNPH:     s.Cargo.SNPH[i],
				Motor:    engine.MotorKind(s.Cargo.Motor[i]),
				Timer:    s.Cargo.Timer[i],
				Attached: s.Cargo.Attached[i],
				Size:     half,
			})
			s.Obs.Fissioned++
			n++
			i++
			continue
		}
		if u < fissionP+fusionP && size < maxSize {
			partner := -1
			lane := s.Cargo.Lane[i]
			x := s.Cargo.X[i]
			reach := float32(p.FusionDistance)
			for j := 0; j < n; j++ {
				if j == i || s.Cargo.Lane[j] != lane || engine.CargoState(s.Cargo.State[j]) == engine.CargoDemand {
					continue
				}
				d := s.Cargo.X[j] - x
				if d < 0 {
					d = -d
				}
				if d <= reach {
					partner = j
					break
				}
			}
			if partner >= 0 {
				sA := size
				sB := s.Cargo.Size[partner]
				total := sA + sB
				if total > 0 {
					merged := (health*sA + s.Cargo.Health[partner]*sB) / total
					merged += float32(p.FusionRescue)
					if merged > 1 {
						merged = 1
					}
					s.Cargo.Health[i] = merged
					iAnchored := engine.CargoState(s.Cargo.State[i]) == engine.CargoAnchored
					jAnchored := engine.CargoState(s.Cargo.State[partner]) == engine.CargoAnchored
					if iAnchored || jAnchored {
						// Anchored cargo are the stationary pool: a fusion keeps the
						// merged mitochondrion at the anchored position and anchored.
						if !iAnchored {
							s.Cargo.X[i] = s.Cargo.X[partner]
							s.Cargo.State[i] = uint8(engine.CargoAnchored)
							s.Cargo.Motor[i] = uint8(engine.MotorNone)
							s.Cargo.Vel[i] = 0
							s.Cargo.Attached[i] = 0
							s.Cargo.Timer[i] = s.Cargo.Timer[partner]
						}
					} else {
						s.Cargo.X[i] = (x*sA + s.Cargo.X[partner]*sB) / total
					}
				}
				newSize := total
				if newSize > maxSize {
					newSize = maxSize
				}
				s.Cargo.Size[i] = newSize
				s.RemoveCargo(partner)
				s.Obs.Fused++
				n--
			}
		}
		i++
	}
}

func (m *Module) updateTracks(s *engine.State, rng *engine.RNG, elapsed float32) {
	p := m.p
	kCat := p.TrackCatastrophe * (1 + 2*(1-p.STMN2))
	kRep := p.TrackRepair * p.STMN2
	threshold := float32(p.BreakThreshold)
	lanes := s.Geometry.Lanes
	bins := s.Geometry.Bins
	clear(m.load)
	for i := range s.Cargo.X {
		lane := int(s.Cargo.Lane[i])
		if lane >= lanes {
			lane = lanes - 1
		}
		bin := s.BinOf(s.Cargo.X[i])
		if bin >= bins {
			bin = bins - 1
		}
		m.load[lane*bins+bin]++
	}
	for i := range s.Tracks.Integrity {
		if s.Tracks.Broken[i] != 0 {
			if rng.Float64() < kRep*float64(elapsed) {
				s.Tracks.Broken[i] = 0
				s.Tracks.Integrity[i] = 0.45
			} else {
				s.Tracks.Integrity[i] *= 1 - 0.02*elapsed
			}
		} else {
			load := float32(m.load[i])
			if load >= threshold {
				excess := load / threshold
				if rng.Float64() < kCat*float64(excess*excess)*float64(elapsed) {
					s.Tracks.Broken[i] = 1
					s.Tracks.Integrity[i] = 0.15
					s.Obs.BreakEvents++
				} else {
					s.Tracks.Integrity[i] += float32(kRep*float64(elapsed)) * (1 - s.Tracks.Integrity[i])
				}
			} else {
				s.Tracks.Integrity[i] += float32(kRep*float64(elapsed)) * (1 - s.Tracks.Integrity[i])
			}
		}
		if len(s.Fields.Stress) > 0 {
			s.Tracks.Integrity[i] -= float32(p.StressTrackDamage) * s.Fields.Stress[i%len(s.Fields.Stress)] * elapsed
		}
		s.Tracks.Integrity[i] = engine.Clamp01(s.Tracks.Integrity[i])
	}
}

func (m *Module) stepGlycolysis(s *engine.State, dt float32) {
	rate := float32(m.p.GlycolysisRate)
	if rate <= 0 || len(s.Fields.Lactate) != len(s.Fields.ATP) || dt <= 0 {
		s.GlycolysisATP = 0
		return
	}
	supply := float32(m.p.GlucoseSupply)
	clearance := float32(m.p.LactateClearance) * dt
	total := float32(0)
	for i := range s.Fields.ATP {
		deficit := 1 / (1 + s.Fields.ATP[i])
		produced := rate * supply * deficit * dt / (1 + s.Fields.Lactate[i])
		if produced < 0 {
			produced = 0
		}
		s.Fields.ATP[i] += produced
		s.Fields.Lactate[i] += produced * 0.5
		if clearance > 0 {
			s.Fields.Lactate[i] -= clearance * s.Fields.Lactate[i]
			if s.Fields.Lactate[i] < 0 {
				s.Fields.Lactate[i] = 0
			}
		}
		total += produced
	}
	s.GlycolysisATP = total / dt
}

func (m *Module) stepATP(s *engine.State, dt float32) {
	atp := s.Fields.ATP
	pcr := s.Fields.PCr
	if k := float32(m.p.PCrShuttle); k > 0 && len(pcr) == len(atp) {
		load := k * dt
		capacity := float32(m.p.PCrCapacity)
		for i := range atp {
			excess := atp[i] - 1
			if excess > 0 {
				moved := load * excess
				if room := capacity - pcr[i]; moved > room {
					moved = room
				}
				if moved > 0 {
					atp[i] -= moved
					pcr[i] += moved
				}
			}
		}
	}

	D := float32(m.p.ATPDiffusion) * dt
	decay := float32(m.p.ATPDecay) * dt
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

	if k := float32(m.p.PCrShuttle); k > 0 && len(pcr) == n && n > 0 {
		Dp := float32(m.p.PCrDiffusion) * dt
		ptmp := s.Fields.PCrTemp
		for i := 0; i < n; i++ {
			left := pcr[i]
			right := pcr[i]
			if i > 0 {
				left = pcr[i-1]
			}
			if i < n-1 {
				right = pcr[i+1]
			}
			v := pcr[i] + Dp*(left+right-2*pcr[i]) - float32(m.p.PCrDecay)*dt*pcr[i]
			if v < 0 {
				v = 0
			}
			ptmp[i] = v
		}
		copy(pcr, ptmp)
	}
}

func (m *Module) stepNMJ(s *engine.State, dt float32) {
	last := len(s.Fields.ATP) - 1
	if last < 0 {
		return
	}
	if k := float32(m.p.PCrShuttle); k > 0 && last < len(s.Fields.PCr) {
		if s.Fields.ATP[last] < float32(m.p.NMJThreshold) {
			moved := k * dt * s.Fields.PCr[last]
			if moved > s.Fields.PCr[last] {
				moved = s.Fields.PCr[last]
			}
			s.Fields.ATP[last] += moved
			s.Fields.PCr[last] -= moved
		}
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

func (m *Module) stepStress(s *engine.State, dt float32) {
	p := m.p
	stress := s.Fields.Stress
	n := len(stress)
	if n == 0 {
		return
	}
	stress[n-1] += float32(p.StressProduction) * float32(p.NMJDemand) * dt
	D := float32(p.StressDiffusion) * dt
	decay := float32(p.StressDecay) * dt
	tmp := s.Fields.StressTemp
	for i := 0; i < n; i++ {
		left := stress[i]
		right := stress[i]
		if i > 0 {
			left = stress[i-1]
		}
		if i < n-1 {
			right = stress[i+1]
		}
		v := stress[i] + D*(left+right-2*stress[i]) - decay*stress[i]
		if v < 0 {
			v = 0
		}
		tmp[i] = v
	}
	copy(stress, tmp)
}
