package sim

import (
	"context"
	"testing"
)

func BenchmarkRunCell120s(b *testing.B) {
	cfg := SweepConfig{
		STMN2Min: 0.35, STMN2Max: 0.35, STMN2Steps: 2,
		SNPHMin: 0.6, SNPHMax: 0.6, SNPHSteps: 2,
		DurationS: 120, Seed: 7, MitoCount: 800, Replicates: 1,
	}.Normalize()
	job := sweepJob{cell: 0, run: 0, rep: 0, stmn2: 0.35, snph: 0.6}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		runCell(context.Background(), cfg, job)
	}
}
