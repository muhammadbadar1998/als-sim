package bio_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/muhammadbadar1998/als-sim/internal/bio"
)

var yearPattern = regexp.MustCompile(`(19|20)\d{2}`)

// sourceOK reports whether a calibration source note meets the evidence-class
// contract: literature/reference entries must cite a published anchor; proxy,
// output-unit, and configuration entries must declare the value unmeasurable in
// the model's units.
func sourceOK(class, source string) bool {
	s := strings.ToLower(source)
	switch class {
	case bio.EvidenceLiteratureRange:
		return yearPattern.MatchString(source) && (strings.Contains(s, "et al") || strings.Contains(s, "(") || strings.Contains(s, "http"))
	case bio.EvidenceReferenceInformed:
		return yearPattern.MatchString(source) || strings.Contains(s, "reference") || strings.Contains(s, "standard") || strings.Contains(s, "mitofusion")
	default:
		markers := []string{
			"not measured", "no measured", "not a measured", "proxy", "bookkeeping",
			"not convertible", "not a specific", "arbitrary", "model target",
			"not independently measured", "not a clinical", "model survival",
			"configuration range", "not a per-step",
		}
		for _, m := range markers {
			if strings.Contains(s, m) {
				return true
			}
		}
		return false
	}
}

func TestEvidenceSources(t *testing.T) {
	entries := bio.CalibrationEntries()
	if len(entries) == 0 {
		t.Fatal("no calibration entries")
	}
	for _, e := range entries {
		if strings.TrimSpace(e.Source) == "" {
			t.Fatalf("%s: empty source note", e.Key)
		}
		if !sourceOK(e.EvidenceClass, e.Source) {
			t.Fatalf("%s (%s): source note does not meet the class contract: %q", e.Key, e.EvidenceClass, e.Source)
		}
	}
}

// TestEvidenceSourcesRejectsBadEntry proves the lint is not vacuous.
func TestEvidenceSourcesRejectsBadEntry(t *testing.T) {
	cases := []struct {
		class, source string
		ok            bool
	}{
		{bio.EvidenceLiteratureRange, "Model baseline; not a measured value.", false},
		{bio.EvidenceLiteratureRange, "Klim et al. 2019 Nat Neurosci: reduced 50-85%.", true},
		{bio.EvidenceReferenceInformed, "Model target.", false},
		{bio.EvidenceReferenceInformed, "kd from the mitofusion reference.", true},
		{bio.EvidenceModelProxy, "A clean source, measured.", false},
		{bio.EvidenceModelProxy, "Model proxy; not measured in these units.", true},
		{bio.EvidenceOutputUnit, "Bookkeeping; not convertible to real ATP flux.", true},
	}
	for _, c := range cases {
		if got := sourceOK(c.class, c.source); got != c.ok {
			t.Fatalf("sourceOK(%s, %q) = %v want %v", c.class, c.source, got, c.ok)
		}
	}
}
