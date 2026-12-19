package bio

import "github.com/muhammadbadar1998/als-sim/internal/engine"

// LaserSever breaks every microtubule lane across bins intersecting [xMinUM, xMaxUM],
// modeling a focal in vitro laser axotomy lesion.
func (m *Module) LaserSever(s *engine.State, xMinUM, xMaxUM float32) int {
	if xMaxUM < xMinUM {
		xMinUM, xMaxUM = xMaxUM, xMinUM
	}
	if xMinUM < 0 {
		xMinUM = 0
	}
	if xMaxUM > s.Geometry.LengthUM {
		xMaxUM = s.Geometry.LengthUM
	}
	bStart := s.BinOf(xMinUM)
	bEnd := s.BinOf(xMaxUM)
	bins := s.Geometry.Bins
	broken := 0
	for lane := 0; lane < s.Geometry.Lanes; lane++ {
		for b := bStart; b <= bEnd && b < bins; b++ {
			ti := lane*bins + b
			if s.Tracks.Broken[ti] == 0 {
				s.Tracks.Broken[ti] = 1
				s.Obs.BreakEvents++
				broken++
			}
			s.Tracks.Integrity[ti] = 0.15
			s.Tracks.Repair[ti] = 0
		}
	}
	return broken
}

// TetanicBurst drives an acute high-frequency firing spike at the active NMJ,
// increasing distal Ca2+ and consuming an acute ATP bolus.
func (m *Module) TetanicBurst(s *engine.State, intensity float32) {
	if intensity <= 0 {
		intensity = 1.0
	}
	if intensity > 5.0 {
		intensity = 5.0
	}
	s.Activity = 1.0
	effLen := s.Geometry.LengthUM - s.Obs.RetractedUM
	if effLen < s.Geometry.BinUM {
		effLen = s.Geometry.BinUM
	}
	last := s.BinOf(effLen)
	if last >= 0 && last < len(s.Fields.Ca) {
		s.Fields.Ca[last] += 2.5 * intensity
	}
	if last >= 0 && last < len(s.Fields.ATP) {
		drop := float32(m.p.NMJDemand) * 0.5 * intensity
		if s.Fields.ATP[last] > drop {
			s.Fields.ATP[last] -= drop
		} else {
			s.Fields.ATP[last] = 0
		}
		s.Obs.DistalATP = s.Fields.ATP[last]
	}
}
