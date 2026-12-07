package engine

// KymoFrame is one sampled lane-by-bin occupancy row plus the track integrity
// grid used by the live axon viewport.
type KymoFrame struct {
	Step   int64   `json:"step"`
	Time   float64 `json:"time"`
	Codes  []uint8 `json:"codes"`
	Tracks []uint8 `json:"tracks"`
}

func cloneFrame(f KymoFrame) KymoFrame {
	f.Codes = append([]uint8(nil), f.Codes...)
	f.Tracks = append([]uint8(nil), f.Tracks...)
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

// CaptureKymo builds an occupancy code row and a quantized track grid from the
// current state.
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
		case CargoAnchored:
			code = 2
		case CargoJammed:
			code = 3
		}
		if code > codes[idx] {
			codes[idx] = code
		}
	}
	tracks := make([]uint8, len(s.Tracks.Integrity))
	for i, v := range s.Tracks.Integrity {
		tracks[i] = uint8(Clamp01(v) * 255)
	}
	return KymoFrame{Step: s.Step, Time: s.Time, Codes: codes, Tracks: tracks}
}
