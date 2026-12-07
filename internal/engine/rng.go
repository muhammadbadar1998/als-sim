package engine

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"math/rand/v2"
)

// RNG wraps a seeded ChaCha8 source. It is the only randomness source for a
// simulation run.
type RNG struct {
	src *rand.ChaCha8
	r   *rand.Rand
}

// NewRNG derives a ChaCha8 seed from an integer seed.
func NewRNG(seed int64) *RNG {
	var raw [8]byte
	binary.LittleEndian.PutUint64(raw[:], uint64(seed))
	derived := sha256.Sum256(raw[:])
	return newRNG(derived)
}

func newRNG(seed [32]byte) *RNG {
	src := rand.NewChaCha8(seed)
	return &RNG{src: src, r: rand.New(src)}
}

// NewRNGFromBytes restores an RNG from MarshalBinary bytes.
func NewRNGFromBytes(b []byte) (*RNG, error) {
	var src rand.ChaCha8
	if err := src.UnmarshalBinary(b); err != nil {
		return nil, err
	}
	return &RNG{src: &src, r: rand.New(&src)}, nil
}

// Float64 returns a uniform value in [0, 1).
func (r *RNG) Float64() float64 { return r.r.Float64() }

// Float32 returns a uniform value in [0, 1).
func (r *RNG) Float32() float32 { return float32(r.r.Float64()) }

// IntN returns a uniform integer in [0, n).
func (r *RNG) IntN(n int) int {
	if n <= 0 {
		return 0
	}
	return r.r.IntN(n)
}

// NormFloat64 returns a standard normal value.
func (r *RNG) NormFloat64() float64 { return r.r.NormFloat64() }

// Bytes serializes the ChaCha8 state for snapshots.
func (r *RNG) Bytes() []byte {
	b, err := r.src.MarshalBinary()
	if err != nil {
		return nil
	}
	return b
}

// Clone returns an independent copy with the same state.
func (r *RNG) Clone() *RNG {
	c, err := NewRNGFromBytes(r.Bytes())
	if err != nil {
		return NewRNG(0)
	}
	return c
}

// Restore replaces the generator state from snapshot bytes.
func (r *RNG) Restore(b []byte) error {
	if len(b) == 0 {
		return errors.New("engine: empty RNG state")
	}
	c, err := NewRNGFromBytes(b)
	if err != nil {
		return err
	}
	*r = *c
	return nil
}
