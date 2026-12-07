package bio_test

import (
	"testing"

	"github.com/muhammadbadar1998/als-sim/internal/bio"
)

func TestCalibrationEntriesCoverEveryParameter(t *testing.T) {
	entries := bio.CalibrationEntries()
	specs := (&bio.Module{}).ParamSpecs()
	if len(entries) != len(specs) {
		t.Fatalf("entries: got %d want %d", len(entries), len(specs))
	}
	byKey := make(map[string]bio.CalibrationEntry, len(entries))
	for _, e := range entries {
		if e.Key == "" || e.Label == "" || e.Source == "" || e.EvidenceClass == "" {
			t.Fatalf("entry missing required fields: %+v", e)
		}
		switch e.EvidenceClass {
		case bio.EvidenceLiteratureRange, bio.EvidenceReferenceInformed, bio.EvidenceModelProxy, bio.EvidenceOutputUnit, bio.EvidenceConfigurationRange:
		default:
			t.Fatalf("entry has an unknown evidence class: %+v", e)
		}
		if e.Validated {
			t.Fatalf("entry claims validation before external validation: %+v", e)
		}
		if e.HasRange && e.ReferenceMin >= e.ReferenceMax {
			t.Fatalf("entry has an invalid range: %+v", e)
		}
		byKey[e.Key] = e
	}
	for _, s := range specs {
		if _, ok := byKey[s.Key]; !ok {
			t.Fatalf("parameter %q has no calibration entry", s.Key)
		}
	}
}
