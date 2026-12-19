package engine

// Perturbable is an optional interface implemented by simulation modules that
// support direct interactive perturbations and deterministic intervention timelines.
type Perturbable interface {
	LaserSever(s *State, xMinUM, xMaxUM float32) int
	TetanicBurst(s *State, intensity float32)
	SetSchedule(events []InterventionEvent) error
	Schedule() []InterventionEvent
}

// CargoBrief is a compact mitochondrion record returned by the zoomed microscope API.
type CargoBrief struct {
	Index    int     `json:"index"`
	X        float32 `json:"x"`
	Lane     uint8   `json:"lane"`
	Health   float32 `json:"health"`
	State    uint8   `json:"state"`
	Size     float32 `json:"size"`
	SNPH     float32 `json:"snph"`
	Motor    uint8   `json:"motor"`
	Attached uint8   `json:"attached"`
}

// CargoDetail is a full per-mitochondrion readout for click-to-inspect.
type CargoDetail struct {
	Index          int     `json:"index"`
	X              float32 `json:"x"`
	Lane           uint8   `json:"lane"`
	Health         float32 `json:"health"`
	State          uint8   `json:"state"`
	StateLabel     string  `json:"state_label"`
	Vel            float32 `json:"vel"`
	SNPH           float32 `json:"snph"`
	Motor          uint8   `json:"motor"`
	MotorLabel     string  `json:"motor_label"`
	Timer          float32 `json:"timer"`
	Attached       uint8   `json:"attached"`
	Size           float32 `json:"size"`
	LocalATP       float32 `json:"local_atp"`
	LocalCa        float32 `json:"local_ca"`
	LocalROS       float32 `json:"local_ros"`
	TrackBroken    bool    `json:"track_broken"`
	TrackIntegrity float32 `json:"track_integrity"`
	StopReason     string  `json:"stop_reason"`
}

// CargoWindow holds all mitochondria, broken track cells, and field slices inside [XMin, XMax].
type CargoWindow struct {
	XMin        float32      `json:"x_min"`
	XMax        float32      `json:"x_max"`
	LengthUM    float32      `json:"length_um"`
	Lanes       int          `json:"lanes"`
	Bins        int          `json:"bins"`
	BinUM       float32      `json:"bin_um"`
	RetractedUM float32      `json:"retracted_um"`
	Time        float64      `json:"time"`
	Step        int64        `json:"step"`
	Cargo       []CargoBrief `json:"cargo"`
	Broken      []int        `json:"broken"`
	ATP         []float32    `json:"atp"`
	Ca          []float32    `json:"ca"`
	ROS         []float32    `json:"ros"`
}

func cargoStateLabel(cs CargoState) string {
	switch cs {
	case CargoIdle:
		return "idle"
	case CargoAnterograde:
		return "anterograde"
	case CargoRetrograde:
		return "retrograde"
	case CargoAnchored:
		return "anchored"
	case CargoJammed:
		return "jammed"
	case CargoDemand:
		return "demand"
	default:
		return "unknown"
	}
}

func motorLabel(mk MotorKind) string {
	switch mk {
	case MotorKinesin:
		return "kinesin"
	case MotorDynein:
		return "dynein"
	default:
		return "none"
	}
}

// InspectCargoWindow collects cargo and track state inside [xMin, xMax].
func InspectCargoWindow(s *State, xMin, xMax float32) CargoWindow {
	length := s.Geometry.LengthUM
	if xMin < 0 {
		xMin = 0
	}
	if xMax <= xMin || xMax > length {
		if xMax <= xMin {
			xMax = xMin + 200
		}
		if xMax > length {
			xMax = length
		}
	}
	win := CargoWindow{
		XMin:        xMin,
		XMax:        xMax,
		LengthUM:    length,
		Lanes:       s.Geometry.Lanes,
		Bins:        s.Geometry.Bins,
		BinUM:       s.Geometry.BinUM,
		RetractedUM: s.Obs.RetractedUM,
		Time:        s.Time,
		Step:        s.Step,
		Cargo:       make([]CargoBrief, 0, 64),
		Broken:      make([]int, 0, 16),
	}
	for i, x := range s.Cargo.X {
		if x < xMin || x > xMax {
			continue
		}
		win.Cargo = append(win.Cargo, CargoBrief{
			Index:    i,
			X:        x,
			Lane:     s.Cargo.Lane[i],
			Health:   s.Cargo.Health[i],
			State:    s.Cargo.State[i],
			Size:     s.Cargo.Size[i],
			SNPH:     s.Cargo.SNPH[i],
			Motor:    s.Cargo.Motor[i],
			Attached: s.Cargo.Attached[i],
		})
	}
	bStart := s.BinOf(xMin)
	bEnd := s.BinOf(xMax)
	bins := s.Geometry.Bins
	for b := bStart; b <= bEnd && b < bins; b++ {
		for lane := 0; lane < s.Geometry.Lanes; lane++ {
			ti := lane*bins + b
			if ti < len(s.Tracks.Broken) && s.Tracks.Broken[ti] != 0 {
				win.Broken = append(win.Broken, ti)
			}
		}
		if b < len(s.Fields.ATP) {
			win.ATP = append(win.ATP, s.Fields.ATP[b])
		}
		if b < len(s.Fields.Ca) {
			win.Ca = append(win.Ca, s.Fields.Ca[b])
		}
		if b < len(s.Fields.ROS) {
			win.ROS = append(win.ROS, s.Fields.ROS[b])
		}
	}
	return win
}

// InspectCargoByIndex builds a detailed causal readout for one cargo index.
func InspectCargoByIndex(s *State, idx int) (CargoDetail, bool) {
	if idx < 0 || idx >= len(s.Cargo.X) {
		return CargoDetail{}, false
	}
	x := s.Cargo.X[idx]
	lane := int(s.Cargo.Lane[idx])
	if lane >= s.Geometry.Lanes {
		lane = s.Geometry.Lanes - 1
	}
	bin := s.BinOf(x)
	ti := s.TrackIndex(lane, bin)
	cs := CargoState(s.Cargo.State[idx])
	mk := MotorKind(s.Cargo.Motor[idx])
	var localATP, localCa, localROS, integrity float32
	var broken bool
	if bin < len(s.Fields.ATP) {
		localATP = s.Fields.ATP[bin]
	}
	if bin < len(s.Fields.Ca) {
		localCa = s.Fields.Ca[bin]
	}
	if bin < len(s.Fields.ROS) {
		localROS = s.Fields.ROS[bin]
	}
	if ti < len(s.Tracks.Broken) {
		broken = s.Tracks.Broken[ti] != 0
	}
	if ti < len(s.Tracks.Integrity) {
		integrity = s.Tracks.Integrity[ti]
	}

	effLen := s.Geometry.LengthUM - s.Obs.RetractedUM
	if effLen < s.Geometry.BinUM {
		effLen = s.Geometry.BinUM
	}
	reason := "moving"
	switch cs {
	case CargoAnchored:
		if x >= effLen-25 {
			reason = "anchored_at_nmj"
		} else {
			reason = "snph_mid_axon_docked"
		}
	case CargoJammed:
		if broken {
			reason = "blocked_by_broken_track"
		} else {
			reason = "blocked_by_occupied_lane"
		}
	case CargoDemand:
		if localCa > 0.5 {
			reason = "miro_ca_arrest"
		} else {
			reason = "demand_stopped"
		}
	case CargoAnterograde, CargoRetrograde:
		if s.Cargo.Attached[idx] == 0 {
			if broken {
				reason = "detached_at_break"
			} else if localATP < 0.05 {
				reason = "detached_low_atp"
			} else {
				reason = "detached_paused"
			}
		} else if s.Cargo.Vel[idx] == 0 {
			reason = "stochastic_pause"
		}
	case CargoIdle:
		reason = "idle"
	}

	return CargoDetail{
		Index:          idx,
		X:              x,
		Lane:           s.Cargo.Lane[idx],
		Health:         s.Cargo.Health[idx],
		State:          s.Cargo.State[idx],
		StateLabel:     cargoStateLabel(cs),
		Vel:            s.Cargo.Vel[idx],
		SNPH:           s.Cargo.SNPH[idx],
		Motor:          s.Cargo.Motor[idx],
		MotorLabel:     motorLabel(mk),
		Timer:          s.Cargo.Timer[idx],
		Attached:       s.Cargo.Attached[idx],
		Size:           s.Cargo.Size[idx],
		LocalATP:       localATP,
		LocalCa:        localCa,
		LocalROS:       localROS,
		TrackBroken:    broken,
		TrackIntegrity: integrity,
		StopReason:     reason,
	}, true
}
