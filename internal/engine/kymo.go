package engine

// SpatialProfile is a downsampled 1D snapshot of continuous axonal fields
// along x (at most 100 buckets to keep live SSE payloads compact).
type SpatialProfile struct {
	Bins       int       `json:"bins"`
	ATP        []float32 `json:"atp"`
	PCr        []float32 `json:"pcr,omitempty"`
	Stress     []float32 `json:"stress,omitempty"`
	Ca         []float32 `json:"ca,omitempty"`
	ROS        []float32 `json:"ros,omitempty"`
	Lactate    []float32 `json:"lactate,omitempty"`
	BrokenFrac []float32 `json:"broken_frac,omitempty"`
}

// KymoFrame is one sampled lane-by-bin occupancy row plus the track integrity
// grid and spatial field profile used by the live axon viewport.
type KymoFrame struct {
	Step    int64          `json:"step"`
	Time    float64        `json:"time"`
	Codes   []uint8        `json:"codes"`
	Tracks  []uint8        `json:"tracks"`
	Profile SpatialProfile `json:"profile"`
}

func cloneFrame(f KymoFrame) KymoFrame {
	f.Codes = append([]uint8(nil), f.Codes...)
	f.Tracks = append([]uint8(nil), f.Tracks...)
	f.Profile.ATP = append([]float32(nil), f.Profile.ATP...)
	f.Profile.PCr = append([]float32(nil), f.Profile.PCr...)
	f.Profile.Stress = append([]float32(nil), f.Profile.Stress...)
	f.Profile.Ca = append([]float32(nil), f.Profile.Ca...)
	f.Profile.ROS = append([]float32(nil), f.Profile.ROS...)
	f.Profile.Lactate = append([]float32(nil), f.Profile.Lactate...)
	f.Profile.BrokenFrac = append([]float32(nil), f.Profile.BrokenFrac...)
	return f
}

// KymoRing is a fixed-size ring of kymograph frames.
type KymoRing struct {
	frames []KymoFrame
	start  int
	count  int
}

// NewKymoRing allocates a ring with the given capacity.
func NewKymoRing(size int) *KymoRing {
	if size < 1 {
		size = 1
	}
	return &KymoRing{frames: make([]KymoFrame, size)}
}

// Add appends a frame, overwriting the oldest when full. Slice data is copied.
func (k *KymoRing) Add(f KymoFrame) {
	f = cloneFrame(f)
	if k.count < len(k.frames) {
		idx := (k.start + k.count) % len(k.frames)
		k.frames[idx] = f
		k.count++
		return
	}
	k.frames[k.start] = f
	k.start = (k.start + 1) % len(k.frames)
}

// Len returns the number of retained frames.
func (k *KymoRing) Len() int { return k.count }

// Recent returns up to limit frames, oldest first.
func (k *KymoRing) Recent(limit int) []KymoFrame {
	if limit <= 0 || k.count == 0 {
		return nil
	}
	n := k.count
	if n > limit {
		n = limit
	}
	from := k.count - n
	out := make([]KymoFrame, 0, n)
	for i := from; i < k.count; i++ {
		out = append(out, cloneFrame(k.frames[(k.start+i)%len(k.frames)]))
	}
	return out
}

// Since returns frames with Step greater than since, oldest first.
func (k *KymoRing) Since(step int64) []KymoFrame {
	if k.count == 0 {
		return nil
	}
	out := make([]KymoFrame, 0, 8)
	for i := 0; i < k.count; i++ {
		f := k.frames[(k.start+i)%len(k.frames)]
		if f.Step <= step {
			continue
		}
		out = append(out, cloneFrame(f))
	}
	return out
}

// CaptureKymo builds directional cargo codes, a quantized track grid (0 means
// broken, 1..255 encodes intact integrity), and downsampled 1D spatial profiles.
func CaptureKymo(s *State) KymoFrame {
	codes := make([]uint8, s.Geometry.Lanes*s.Geometry.Bins)
	for i := range s.Cargo.X {
		lane := int(s.Cargo.Lane[i])
		if lane >= s.Geometry.Lanes {
			lane = s.Geometry.Lanes - 1
		}
		bin := s.BinOf(s.Cargo.X[i])
		idx := lane*s.Geometry.Bins + bin
		var code uint8 = 1
		switch CargoState(s.Cargo.State[i]) {
		case CargoRetrograde:
			code = 2
		case CargoDemand:
			code = 3
		case CargoAnchored:
			code = 4
		case CargoJammed:
			code = 5
		}
		if code > codes[idx] {
			codes[idx] = code
		}
	}
	tracks := make([]uint8, len(s.Tracks.Integrity))
	for i, v := range s.Tracks.Integrity {
		if i < len(s.Tracks.Broken) && s.Tracks.Broken[i] != 0 {
			tracks[i] = 0
		} else {
			tracks[i] = uint8(1 + Clamp01(v)*254)
		}
	}
	return KymoFrame{
		Step:    s.Step,
		Time:    s.Time,
		Codes:   codes,
		Tracks:  tracks,
		Profile: captureProfile(s),
	}
}

func captureProfile(s *State) SpatialProfile {
	bins := s.Geometry.Bins
	lanes := s.Geometry.Lanes
	if bins <= 0 || lanes <= 0 {
		return SpatialProfile{}
	}
	outBins := bins
	if outBins > 100 {
		outBins = 100
	}
	prof := SpatialProfile{
		Bins:       outBins,
		ATP:        make([]float32, outBins),
		PCr:        make([]float32, outBins),
		Stress:     make([]float32, outBins),
		Ca:         make([]float32, outBins),
		ROS:        make([]float32, outBins),
		Lactate:    make([]float32, outBins),
		BrokenFrac: make([]float32, outBins),
	}
	for k := 0; k < outBins; k++ {
		start := k * bins / outBins
		end := (k + 1) * bins / outBins
		if end <= start {
			end = start + 1
		}
		count := float32(end - start)
		var sumATP, sumPCr, sumStress, sumCa, sumROS, sumLac float32
		brokenCount := 0
		for b := start; b < end; b++ {
			if b < len(s.Fields.ATP) {
				sumATP += s.Fields.ATP[b]
			}
			if b < len(s.Fields.PCr) {
				sumPCr += s.Fields.PCr[b]
			}
			if b < len(s.Fields.Stress) {
				sumStress += s.Fields.Stress[b]
			}
			if b < len(s.Fields.Ca) {
				sumCa += s.Fields.Ca[b]
			}
			if b < len(s.Fields.ROS) {
				sumROS += s.Fields.ROS[b]
			}
			if b < len(s.Fields.Lactate) {
				sumLac += s.Fields.Lactate[b]
			}
			for ln := 0; ln < lanes; ln++ {
				ti := ln*bins + b
				if ti < len(s.Tracks.Broken) && s.Tracks.Broken[ti] != 0 {
					brokenCount++
				}
			}
		}
		prof.ATP[k] = sumATP / count
		prof.PCr[k] = sumPCr / count
		prof.Stress[k] = sumStress / count
		prof.Ca[k] = sumCa / count
		prof.ROS[k] = sumROS / count
		prof.Lactate[k] = sumLac / count
		prof.BrokenFrac[k] = float32(brokenCount) / (count * float32(lanes))
	}
	return prof
}
