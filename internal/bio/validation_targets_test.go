package bio_test

import (
	"strings"
	"testing"

	"github.com/muhammadbadar1998/als-sim/internal/bio"
)

func TestValidationTargets(t *testing.T) {
	targets, err := bio.ValidationTargets()
	if err != nil {
		t.Fatalf("targets: %v", err)
	}
	if len(targets) < 9 {
		t.Fatalf("targets: %d", len(targets))
	}
	seen := map[string]bool{}
	directional := 0
	for _, target := range targets {
		if target.ID == "" || target.Phenotype == "" || target.Condition == "" || target.Metric == "" {
			t.Fatalf("incomplete target: %+v", target)
		}
		if target.Unit == "" || target.Source == "" {
			t.Fatalf("target %s missing unit or source", target.ID)
		}
		if seen[target.ID] {
			t.Fatalf("duplicate target id %q", target.ID)
		}
		seen[target.ID] = true
		if target.HasRange && target.Min > target.Max {
			t.Fatalf("target %s range %v > %v", target.ID, target.Min, target.Max)
		}
		if target.EvidenceClass == "directional" {
			directional++
		}
	}
	if directional == 0 {
		t.Fatal("no directional STMN2 target")
	}
	if !seen["density_healthy"] || !seen["stmn2_recovery"] {
		t.Fatal("missing density or STMN2 recovery target")
	}
	for _, target := range targets {
		if strings.Contains(target.Notes, "TODO") {
			t.Fatalf("target %s has TODO notes", target.ID)
		}
	}
}
