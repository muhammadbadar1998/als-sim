package golden

import (
	"os"
	"reflect"
	"testing"

	"github.com/muhammadbadar1998/als-sim/internal/bio"
	"github.com/muhammadbadar1998/als-sim/internal/engine"
)

// TestGoldenGate verifies the committed fingerprint matrix is reproduced.
func TestGoldenGate(t *testing.T) {
	if err := Check(); err != nil {
		t.Fatalf("golden gate: %v", err)
	}
}

// TestGoldenDetectsChange proves the gate catches a model change: a parameter
// deviation from the committed als fingerprint must produce a different
// signature for the same config and seed.
func TestGoldenDetectsChange(t *testing.T) {
	committed, err := Load()
	if err != nil {
		t.Skipf("no golden file: %v", err)
	}
	als := Row{Config: "als", Seed: 1}
	base, err := runRow(als)
	if err != nil {
		t.Fatalf("baseline als: %v", err)
	}
	dev := Row{Config: "als", Seed: 1}
	m := bio.New()
	p := m.DefaultParams()
	p[bio.KeySTMN2] = 0.11
	p[bio.KeySNPHAnchor] = 0.95
	p[bio.KeySNPHRelease] = 0.02
	if err := m.SetParams(p); err != nil {
		t.Fatalf("set params: %v", err)
	}
	rng := engine.NewRNG(1)
	s := m.NewState()
	s.Seed = 1
	m.Init(s, rng)
	for i := 0; i < 12000; i++ {
		m.Step(s, rng, 0.01)
		s.Time += 0.01
		s.Step++
	}
	tel := m.Observe(s)
	sig := s.Signature()
	dev.Signature = hexEncode(sig[:])
	dev.Telemetry = tel
	if dev.Signature == base.Signature {
		t.Fatal("parameter deviation did not change the signature")
	}
	var goldenSig string
	for _, r := range committed {
		if r.Config == "als" && r.Seed == 1 {
			goldenSig = r.Signature
		}
	}
	if goldenSig == "" {
		t.Fatal("no committed als seed-1 row")
	}
	if dev.Signature == goldenSig {
		t.Fatal("deviation matched the committed golden signature")
	}
	// The unmodified als run must still match the committed row.
	if base.Signature != goldenSig {
		t.Fatalf("baseline als drifted from golden: %s vs %s", base.Signature, goldenSig)
	}
}

// TestGoldenUpdate regenerates the golden file when GOLDEN_UPDATE is set.
func TestGoldenUpdate(t *testing.T) {
	if os.Getenv("GOLDEN_UPDATE") == "" {
		t.Skip("set GOLDEN_UPDATE=1 to regenerate the golden file")
	}
	if err := Write(); err != nil {
		t.Fatalf("write golden: %v", err)
	}
	fresh, _ := Load()
	got, _ := Compute()
	if !reflect.DeepEqual(fresh, got) {
		t.Fatal("regenerated golden does not match a fresh compute")
	}
}

func hexEncode(b []byte) string {
	const digits = "0123456789abcdef"
	out := make([]byte, len(b)*2)
	for i, c := range b {
		out[i*2] = digits[c>>4]
		out[i*2+1] = digits[c&0xf]
	}
	return string(out)
}
