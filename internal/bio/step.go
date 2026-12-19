package bio

import "github.com/muhammadbadar1998/als-sim/internal/engine"

// Step advances the ALS biology by one fixed timestep.
func (m *Module) Step(s *engine.State, rng *engine.RNG, dt float64) {
	p := m.p
	ap := m.evalSchedule(s)
	s.Obs.ActiveSTMN2 = float32(ap.stmn2)
	s.Obs.ActiveSNPHAnchor = float32(ap.snphAnchor)
	s.Obs.ActiveSNPHRelease = float32(ap.snphRelease)
	dtf := float32(dt)
	lanes := s.Geometry.Lanes
	bins := s.Geometry.Bins
	length := s.Geometry.LengthUM
	effLen := length - s.Obs.RetractedUM
	if effLen < s.Geometry.BinUM {
		effLen = s.Geometry.BinUM
	}
	s.Obs.EffectiveLengthUM = effLen
	effBin := s.BinOf(effLen)
	useV7ROS := ap.rosLeak > 0 || p.ROSTrackDamage > 0 || p.ROSMitoDamage > 0
	useV7Ca := ap.caInflux > 0 || p.CaMitoBuffer > 0 || p.MiroCaArrest > 0 || p.CaExcitotoxDamage > 0

	if s.Step%10 == 0 {
		m.updateTracks(s, rng, dtf*10, ap.stmn2)
	}

	act := s.Activity
	if ap.activityRate > 0 {
		act -= float32(p.ActivityDecay) * dtf
		if rng.Float64() < ap.activityRate*dt {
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

	zone := effLen - float32(p.DemandZoneUM)
	if zone < 0 {
		zone = 0
	}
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
		if useV7ROS {
			if ap.rosLeak > 0 && bin < len(s.Fields.ROS) {
				s.Fields.ROS[bin] += float32(ap.rosLeak) * (1 - health) * s.Cargo.Size[i] * dtf
			}
			if p.ROSMitoDamage > 0 && bin < len(s.Fields.ROS) {
				if rosDmg := float32(p.ROSMitoDamage) * s.Fields.ROS[bin] * dtf; rosDmg > 0 {
					health -= rosDmg
					if health < 0 {
						health = 0
					}
					s.Cargo.Health[i] = health
				}
			}
		}
		if useV7Ca && bin < len(s.Fields.Ca) {
			ca := s.Fields.Ca[bin]
			if p.CaMitoBuffer > 0 && ca > 0 && health > 0 {
				buf := float32(p.CaMitoBuffer) * health * s.Cargo.Size[i] * ca * dtf
				if buf > ca {
					buf = ca
				}
				s.Fields.Ca[bin] -= buf
				ca -= buf
			}
			if p.CaExcitotoxDamage > 0 && ca > 1.0 {
				caDmg := float32(p.CaExcitotoxDamage) * (ca - 1.0) * dtf
				health -= caDmg
				if health < 0 {
					health = 0
				}
				s.Cargo.Health[i] = health
			}
		}
		if p.MitophagyRate > 0 && health < float32(p.RecycleThreshold) && rng.Float64() < p.MitophagyRate*dt {
			s.RemoveCargo(i)
			s.Obs.MitophagyCleared++
			continue
		}

		// Per-cargo SNPH level: damaged mitochondria shed SNPH under healthy
		// stress-response kinetics, while high SNPHAnchor (ALS lock-in) suppresses shedding.
		targetSNPH := float32(ap.snphAnchor)
		if health < float32(p.RecycleThreshold) {
			targetSNPH *= 1 - float32(p.SNPHDamageShed)*(1-float32(ap.snphAnchor))
		}
		if s.Cargo.SNPH[i] > targetSNPH {
			s.Cargo.SNPH[i] -= 0.2 * dtf * (s.Cargo.SNPH[i] - targetSNPH)
		} else if s.Cargo.SNPH[i] < targetSNPH {
			s.Cargo.SNPH[i] += 0.2 * dtf * (targetSNPH - s.Cargo.SNPH[i])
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
			effSNPH := float32(s.Cargo.SNPH[i])
			release := float32(ap.snphRelease) * (1 - 0.5*effSNPH) * dtf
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
				s.Cargo.Attached[i] = 1
				if engine.MotorKind(s.Cargo.Motor[i]) == engine.MotorDynein {
					s.Cargo.State[i] = uint8(engine.CargoRetrograde)
				} else {
					s.Cargo.State[i] = uint8(engine.CargoAnterograde)
				}
			}

		case engine.CargoDemand:
			if rng.Float64() < p.DemandRestart*dt {
				if health < float32(p.RecycleThreshold) || (x >= length-1 && rng.Float64() < 0.25) {
					s.Cargo.State[i] = uint8(engine.CargoRetrograde)
					s.Cargo.Motor[i] = uint8(engine.MotorDynein)
				} else {
					s.Cargo.State[i] = uint8(engine.CargoAnterograde)
					s.Cargo.Motor[i] = uint8(engine.MotorKinesin)
				}
				s.Cargo.Vel[i] = 0
				s.Cargo.Timer[i] = 0
				s.Cargo.Attached[i] = 1
			}

		case engine.CargoAnterograde, engine.CargoRetrograde:
			if p.MiroCaArrest > 0 && bin < len(s.Fields.Ca) && s.Fields.Ca[bin] > 0.25 {
				if rng.Float64() < p.MiroCaArrest*float64(s.Fields.Ca[bin])*dt {
					s.Cargo.State[i] = uint8(engine.CargoDemand)
					s.Cargo.Vel[i] = 0
					s.Cargo.Timer[i] = 0
					i++
					continue
				}
			}
			if state == engine.CargoAnterograde && x >= zone {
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
				dockP := p.SNPHDockRate * float64(s.Cargo.SNPH[i]) * dt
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
				s.Obs.MotorATP += float64(cost)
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
				if newLane, switched := m.trySwitchLane(s, rng, i, lane, curBin, dtf); switched {
					lane = newLane
					ti = s.TrackIndex(lane, curBin)
				}
			}
			if s.Tracks.Broken[ti] != 0 {
				speed = 0
				if rng.Float64() < p.MotorDetach*dt {
					s.Cargo.Attached[i] = 0
					s.Cargo.Vel[i] = 0
					s.Cargo.Timer[i] = float32(0.2 + 0.8*rng.Float64())
					i++
					continue
				}
				s.Cargo.State[i] = uint8(engine.CargoJammed)
				s.Cargo.Vel[i] = 0
				s.Cargo.Timer[i] = 0.15
				i++
				continue
			}

			speed *= 0.35 + 0.65*s.Tracks.Integrity[ti]
			if p.MotorATPKm > 0 && bin < len(s.Fields.ATP) {
				localATP := s.Fields.ATP[bin]
				if localATP <= 0 {
					speed = 0
				} else {
					km := float32(p.MotorATPKm)
					speed *= localATP / (km + localATP)
				}
			}
			targetX := x + dir*speed*dtf
			targetBin := s.BinOf(targetX)
			if targetBin != curBin {
				nextTI := s.TrackIndex(lane, targetBin)
				if s.Tracks.Broken[nextTI] != 0 || s.Fields.Occupancy[lane*bins+targetBin] > 0 {
					if newLane, switched := m.trySwitchLane(s, rng, i, lane, targetBin, dtf); switched {
						lane = newLane
					} else {
						s.Cargo.State[i] = uint8(engine.CargoJammed)
						s.Cargo.Vel[i] = 0
						s.Cargo.Timer[i] = 0.15
						i++
						continue
					}
				}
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

			if x >= effLen {
				s.Cargo.X[i] = effLen
				if health < float32(p.RecycleThreshold) {
					s.Cargo.State[i] = uint8(engine.CargoRetrograde)
					s.Cargo.Motor[i] = uint8(engine.MotorDynein)
					s.Cargo.Vel[i] = 0
					s.Cargo.Timer[i] = 0
					s.Cargo.Attached[i] = 1
				} else if rng.Float64() < float64(s.Cargo.SNPH[i]) {
					s.Cargo.State[i] = uint8(engine.CargoAnchored)
					s.Cargo.Motor[i] = uint8(engine.MotorNone)
					s.Cargo.Vel[i] = 0
					s.Cargo.Timer[i] = float32(0.5 + 4*rng.Float64())
					s.Cargo.Attached[i] = 0
				} else {
					s.Cargo.State[i] = uint8(engine.CargoDemand)
					s.Cargo.Vel[i] = 0
					s.Cargo.Timer[i] = 0
				}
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
	m.stepNMJ(s, dtf, ap.nmjDemand, effBin)
	m.stepStress(s, dtf)
	if useV7ROS || hasPositive(s.Fields.ROS) {
		m.solveCrankNicolson(s.Fields.ROS, p.StressDiffusion, p.StressDecay, float64(s.Geometry.BinUM), dt)
	}
	if useV7Ca || hasPositive(s.Fields.Ca) {
		if ap.caInflux > 0 && effBin >= 0 && effBin < len(s.Fields.Ca) {
			s.Fields.Ca[effBin] += float32(ap.caInflux) * s.Activity * dtf
		}
		m.solveCrankNicolson(s.Fields.Ca, 50.0, 0.5, float64(s.Geometry.BinUM), dt)
	}
}

func hasPositive(arr []float32) bool {
	for _, v := range arr {
		if v > 1e-6 {
			return true
		}
	}
	return false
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

func (m *Module) trySwitchLane(s *engine.State, rng *engine.RNG, idx, lane, targetBin int, dtf float32) (int, bool) {
	if m.p.LaneSwitchRate <= 0 || s.Geometry.Lanes < 2 {
		return lane, false
	}
	if rng.Float32() >= float32(m.p.LaneSwitchRate)*dtf {
		return lane, false
	}
	first := lane - 1
	second := lane + 1
	if rng.Float64() < 0.5 {
		first, second = second, first
	}
	bins := s.Geometry.Bins
	for _, adj := range [2]int{first, second} {
		if adj < 0 || adj >= s.Geometry.Lanes {
			continue
		}
		adjTI := s.TrackIndex(adj, targetBin)
		if s.Tracks.Broken[adjTI] == 0 && s.Fields.Occupancy[adj*bins+targetBin] == 0 {
			s.Cargo.Lane[idx] = uint8(adj)
			return adj, true
		}
	}
	return lane, false
}

func (m *Module) stepFissionFusion(s *engine.State, rng *engine.RNG, dt float64) {
	p := m.p
	maxSize := float32(p.MitoSizeMax)
	fissionP := p.FissionRate * dt
	fusionP := p.FusionRate * dt
	cap := 2 * p.MitoCount
	n := len(s.Cargo.X)
	if n == 0 {
		return
	}
	lanes := s.Geometry.Lanes
	bins := s.Geometry.Bins
	cells := lanes * bins
	if len(m.cellHead) < cells {
		m.cellHead = make([]int32, cells)
	}
	if len(m.cargoNext) < n {
		m.cargoNext = make([]int32, n)
	}
	if len(m.removed) < n {
		m.removed = make([]uint8, n)
	}
	for c := 0; c < cells; c++ {
		m.cellHead[c] = -1
	}
	clear(m.removed[:n])
	for i := 0; i < n; i++ {
		lane := int(s.Cargo.Lane[i])
		if lane >= lanes {
			lane = lanes - 1
		}
		bin := s.BinOf(s.Cargo.X[i])
		c := lane*bins + bin
		m.cargoNext[i] = m.cellHead[c]
		m.cellHead[c] = int32(i)
	}

	reach := float32(p.FusionDistance)
	span := int(reach/s.Geometry.BinUM) + 1
	liveCount := n
	for i := 0; i < n; i++ {
		if m.removed[i] != 0 || engine.CargoState(s.Cargo.State[i]) == engine.CargoDemand {
			continue
		}
		size := s.Cargo.Size[i]
		health := s.Cargo.Health[i]
		u := rng.Float64()
		if u < fissionP && health < float32(p.FissionHealth) && size > 0.5 && liveCount < cap {
			half := size / 2
			s.Cargo.Size[i] = half
			child := health + float32(p.FusionRescue)
			if p.FissionAsymmetry > 0 {
				asym := float32(p.FissionAsymmetry)
				parentH := health + asym
				if parentH > 1 {
					parentH = 1
				}
				child = health - asym
				if child < 0 {
					child = 0
				}
				// Conserve mean health across parent and daughter when clamped.
				if parentH+child > 2*health {
					child = 2*health - parentH
					if child < 0 {
						child = 0
					}
				} else if parentH+child < 2*health {
					parentH = 2*health - child
					if parentH > 1 {
						parentH = 1
					}
				}
				s.Cargo.Health[i] = parentH
			} else if child > 1 {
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
			liveCount++
			continue
		}
		if u < fissionP+fusionP && size < maxSize {
			lane := int(s.Cargo.Lane[i])
			if lane >= lanes {
				lane = lanes - 1
			}
			x := s.Cargo.X[i]
			bin := s.BinOf(x)
			bMin := bin - span
			if bMin < 0 {
				bMin = 0
			}
			bMax := bin + span
			if bMax >= bins {
				bMax = bins - 1
			}
			partner := -1
			bestDist := reach + 1
			for b := bMin; b <= bMax; b++ {
				for j := int(m.cellHead[lane*bins+b]); j >= 0; j = int(m.cargoNext[j]) {
					if j == i || m.removed[j] != 0 || engine.CargoState(s.Cargo.State[j]) == engine.CargoDemand {
						continue
					}
					d := s.Cargo.X[j] - x
					if d < 0 {
						d = -d
					}
					if d <= reach && (d < bestDist || (d == bestDist && j < partner)) {
						bestDist = d
						partner = j
					}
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
				m.removed[partner] = 1
				s.Obs.Fused++
				liveCount--
			}
		}
	}
	for idx := n - 1; idx >= 0; idx-- {
		if m.removed[idx] != 0 {
			s.RemoveCargo(idx)
		}
	}
}

func (m *Module) updateTracks(s *engine.State, rng *engine.RNG, elapsed float32, effSTMN2 float64) {
	p := m.p
	kCat := p.TrackCatastrophe * (1 + 2*(1-effSTMN2))
	kSpont := 0.0
	if effSTMN2 < 0.25 {
		deficit := (0.25 - effSTMN2) / 0.25
		kSpont = 0.25 * p.TrackCatastrophe * deficit * deficit
	}
	kRep := p.TrackRepair * effSTMN2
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
		bin := i % bins
		kRepLocal := kRep
		if p.ATPRepairKm > 0 && bin < len(s.Fields.ATP) {
			atp := float64(s.Fields.ATP[bin])
			if atp <= 0 {
				kRepLocal = 0
			} else {
				kRepLocal *= atp / (p.ATPRepairKm + atp)
			}
		}
		if s.Tracks.Broken[i] != 0 {
			repDelta := kRepLocal * float64(elapsed)
			if bin > 0 && m.load[i-1] > 0 {
				repDelta *= 1.5
			}
			s.Tracks.Repair[i] += float32(repDelta)
			if s.Tracks.Repair[i] >= 1 || rng.Float64() < kRepLocal*float64(elapsed) {
				s.Tracks.Broken[i] = 0
				s.Tracks.Integrity[i] = 0.50
				s.Tracks.Repair[i] = 0
			} else {
				s.Tracks.Integrity[i] *= 1 - 0.02*elapsed
			}
		} else {
			kCatLocal := kCat
			if p.ROSTrackDamage > 0 && bin < len(s.Fields.ROS) {
				kCatLocal *= 1 + 2*float64(s.Fields.ROS[bin])
			}
			breakRate := kSpont
			load := float32(m.load[i])
			if load >= threshold {
				excess := load / threshold
				breakRate += kCatLocal * float64(excess*excess)
			}
			if rng.Float64() < breakRate*float64(elapsed) {
				s.Tracks.Broken[i] = 1
				s.Tracks.Integrity[i] = 0.15
				s.Tracks.Repair[i] = 0
				s.Obs.BreakEvents++
			} else {
				s.Tracks.Integrity[i] += float32(kRepLocal*float64(elapsed)) * (1 - s.Tracks.Integrity[i])
			}
		}
		if len(s.Fields.Stress) > 0 {
			s.Tracks.Integrity[i] -= float32(p.StressTrackDamage) * s.Fields.Stress[i%len(s.Fields.Stress)] * elapsed
		}
		if p.ROSTrackDamage > 0 && bin < len(s.Fields.ROS) {
			s.Tracks.Integrity[i] -= float32(p.ROSTrackDamage) * s.Fields.ROS[bin] * elapsed
		}
		if p.CaExcitotoxDamage > 0 && bin < len(s.Fields.Ca) && s.Fields.Ca[bin] > 1.0 {
			s.Tracks.Integrity[i] -= float32(p.CaExcitotoxDamage) * (s.Fields.Ca[bin] - 1.0) * elapsed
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
	total := float32(0)
	for i := range s.Fields.ATP {
		deficit := 1 / (1 + s.Fields.ATP[i])
		produced := rate * supply * deficit * dt / (1 + s.Fields.Lactate[i])
		if produced < 0 {
			produced = 0
		}
		s.Fields.ATP[i] += produced
		s.Fields.Lactate[i] += produced * 0.5
		total += produced
	}
	m.solveCrankNicolson(s.Fields.Lactate, m.p.LactateDiffusion, m.p.LactateClearance, float64(s.Geometry.BinUM), float64(dt))
	s.GlycolysisATP = total / dt
}

func (m *Module) stepATP(s *engine.State, dt float32) {
	atp := s.Fields.ATP
	pcr := s.Fields.PCr
	if k := float32(m.p.PCrShuttle); k > 0 && len(pcr) == len(atp) {
		rate := k * dt
		capacity := float32(m.p.PCrCapacity)
		setpoint := float32(m.p.PCrSetpoint)
		for i := range atp {
			diff := atp[i] - setpoint
			if diff > 0 {
				moved := rate * diff
				if moved > diff {
					moved = diff
				}
				if room := capacity - pcr[i]; moved > room {
					moved = room
				}
				if moved > 0 {
					atp[i] -= moved
					pcr[i] += moved
				}
			} else if diff < 0 && pcr[i] > 0 {
				deficit := -diff
				moved := rate * deficit
				if moved > deficit {
					moved = deficit
				}
				if moved > pcr[i] {
					moved = pcr[i]
				}
				if moved > 0 {
					atp[i] += moved
					pcr[i] -= moved
				}
			}
		}
	}

	dx := float64(s.Geometry.BinUM)
	dt64 := float64(dt)
	m.solveCrankNicolson(atp, m.p.ATPDiffusion, m.p.ATPDecay, dx, dt64)
	if m.p.PCrShuttle > 0 && len(pcr) == len(atp) {
		m.solveCrankNicolson(pcr, m.p.PCrDiffusion, m.p.PCrDecay, dx, dt64)
	}
}

func (m *Module) stepNMJ(s *engine.State, dt float32, nmjDemand float64, last int) {
	if last < 0 || last >= len(s.Fields.ATP) {
		return
	}
	s.Fields.ATP[last] -= float32(nmjDemand) * dt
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
	if m.p.NMJRetractRate > 0 {
		maxRet := 0.50 * s.Geometry.LengthUM
		irrev := 0.35 * s.Geometry.LengthUM
		if s.Obs.DyingBack > 0.50 {
			s.Obs.RetractedUM += float32(m.p.NMJRetractRate) * dt
			if s.Obs.RetractedUM > maxRet {
				s.Obs.RetractedUM = maxRet
			}
		} else if s.Obs.RetractedUM > 0 && s.Obs.RetractedUM < irrev && s.Obs.NMJHealth > 0.70 {
			s.Obs.RetractedUM -= float32(0.25*m.p.NMJRetractRate) * dt
			if s.Obs.RetractedUM < 0 {
				s.Obs.RetractedUM = 0
			}
		}
		effLen := s.Geometry.LengthUM - s.Obs.RetractedUM
		if effLen < s.Geometry.BinUM {
			effLen = s.Geometry.BinUM
		}
		s.Obs.EffectiveLengthUM = effLen
	}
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
	m.solveCrankNicolson(stress, p.StressDiffusion, p.StressDecay, float64(s.Geometry.BinUM), float64(dt))
}
