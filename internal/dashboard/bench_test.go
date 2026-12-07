package dashboard_test

import (
	"encoding/json"
	"testing"

	"github.com/muhammadbadar1998/als-sim/internal/engine"
)

func BenchmarkKymoFrameJSON(b *testing.B) {
	frame := engine.KymoFrame{
		Step:   100,
		Time:   1,
		Codes:  make([]uint8, 3200),
		Tracks: make([]uint8, 3200),
	}
	for i := range frame.Codes {
		frame.Codes[i] = uint8(i % 4)
	}
	for i := range frame.Tracks {
		frame.Tracks[i] = uint8(128 + i%64)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := json.Marshal(frame); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkTelemetryJSON(b *testing.B) {
	tel := engine.Telemetry{
		Time:               120,
		Step:               12000,
		DistalATP:          1.5,
		NMJHealth:          0.8,
		DyingBack:          0.2,
		MeanTrackIntegrity: 0.7,
		JamDensity:         0.3,
		MeanMitoHealth:     0.6,
		MitoCount:          800,
		Recycled:           12,
		Spawned:            812,
		Metrics: []engine.Metric{
			{Key: "distal_atp", Label: "Distal NMJ ATP", Unit: "ATP", Value: 1.5},
			{Key: "nmj_health", Label: "NMJ health", Unit: "fraction", Value: 0.8},
			{Key: "dying_back", Label: "Dying-back", Unit: "fraction", Value: 0.2},
			{Key: "track_integrity", Label: "Mean track integrity", Unit: "fraction", Value: 0.7},
			{Key: "jam_density", Label: "Jam density", Unit: "fraction", Value: 0.3},
			{Key: "mito_health", Label: "Mean mitochondrial health", Unit: "fraction", Value: 0.6},
			{Key: "mito_count", Label: "Mitochondria", Unit: "count", Value: 800},
			{Key: "recycled", Label: "Recycled at soma", Unit: "count", Value: 12},
		},
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := json.Marshal(tel); err != nil {
			b.Fatal(err)
		}
	}
}
