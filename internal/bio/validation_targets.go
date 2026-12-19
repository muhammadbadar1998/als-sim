package bio

import (
	_ "embed"
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
)

//go:embed testdata/validation_targets.csv
var validationTargetsCSV string

// ValidationTarget is one published or directional phenotype target.
type ValidationTarget struct {
	ID            string  `json:"id"`
	Phenotype     string  `json:"phenotype"`
	Condition     string  `json:"condition"`
	Metric        string  `json:"metric"`
	Value         float64 `json:"value,omitempty"`
	Min           float64 `json:"min,omitempty"`
	Max           float64 `json:"max,omitempty"`
	HasValue      bool    `json:"has_value"`
	HasRange      bool    `json:"has_range"`
	Unit          string  `json:"unit"`
	Source        string  `json:"source"`
	DOI           string  `json:"doi,omitempty"`
	EvidenceClass string  `json:"evidence_class"`
	TargetKind    string  `json:"target_kind"`
	Notes         string  `json:"notes,omitempty"`
}

// ValidationTargets parses the embedded model-versus-published target table.
func ValidationTargets() ([]ValidationTarget, error) {
	reader := csv.NewReader(strings.NewReader(validationTargetsCSV))
	reader.FieldsPerRecord = 13
	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("validation target header: %w", err)
	}
	if len(header) != 13 {
		return nil, fmt.Errorf("validation target header has %d columns", len(header))
	}
	var out []ValidationTarget
	for {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("validation target row: %w", err)
		}
		t := ValidationTarget{
			ID:            row[0],
			Phenotype:     row[1],
			Condition:     row[2],
			Metric:        row[3],
			Unit:          row[7],
			Source:        row[8],
			DOI:           row[9],
			EvidenceClass: row[10],
			TargetKind:    row[11],
			Notes:         row[12],
		}
		if strings.TrimSpace(row[4]) != "" {
			t.Value, err = strconv.ParseFloat(row[4], 64)
			if err != nil {
				return nil, fmt.Errorf("validation target %s value: %w", t.ID, err)
			}
			t.HasValue = true
		}
		if strings.TrimSpace(row[5]) != "" || strings.TrimSpace(row[6]) != "" {
			if strings.TrimSpace(row[5]) == "" || strings.TrimSpace(row[6]) == "" {
				return nil, fmt.Errorf("validation target %s has a partial range", t.ID)
			}
			t.Min, err = strconv.ParseFloat(row[5], 64)
			if err != nil {
				return nil, fmt.Errorf("validation target %s min: %w", t.ID, err)
			}
			t.Max, err = strconv.ParseFloat(row[6], 64)
			if err != nil {
				return nil, fmt.Errorf("validation target %s max: %w", t.ID, err)
			}
			t.HasRange = true
		}
		out = append(out, t)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("validation target table is empty")
	}
	return out, nil
}
