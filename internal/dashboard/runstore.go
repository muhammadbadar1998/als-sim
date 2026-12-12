package dashboard

import (
	"bytes"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/muhammadbadar1998/als-sim/internal/logging"
	"github.com/muhammadbadar1998/als-sim/internal/sim"
)

// RunSchemaVersion is the on-disk run record schema.
const RunSchemaVersion = 4

// RunKind identifies a saved experiment.
type RunKind string

const (
	RunKindSweep        RunKind = "sweep"
	RunKindComparison   RunKind = "comparison"
	RunKindAblation     RunKind = "ablation"
	RunKindPCrGrid      RunKind = "pcr-grid"
	RunKindHorizon      RunKind = "horizon"
	RunKindConfirmation RunKind = "confirmation"
	RunKindGlycolysis   RunKind = "glycolysis-2x2"
	RunKindScopeGrid    RunKind = "scope-grid"
)

// ErrRunNotFound means the requested run is missing or has an invalid id.
var ErrRunNotFound = errors.New("run not found")

var runIDPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// SavedSweep is the persisted phase-map summary.
type SavedSweep struct {
	Config   sim.SweepConfig     `json:"config"`
	Cells    []sim.SweepCell     `json:"cells"`
	Boundary []sim.BoundaryPoint `json:"boundary"`
}

// SavedComparison is the persisted scenario comparison summary.
type SavedComparison struct {
	Summaries []DemoSummary  `json:"summaries"`
	Paired    []PairedEffect `json:"paired"`
}

// SavedRun is the on-disk record for one completed experiment.
type SavedRun struct {
	SchemaVersion      int                 `json:"schema_version"`
	ID                 string              `json:"id"`
	Kind               RunKind             `json:"kind"`
	Label              string              `json:"label"`
	Created            string              `json:"created"`
	Seed               int64               `json:"seed"`
	Threshold          float64             `json:"threshold"`
	NMJHealthThreshold float64             `json:"nmj_health_threshold"`
	Steps              []DemoStep          `json:"steps,omitempty"`
	Sweep              *SavedSweep         `json:"sweep,omitempty"`
	Comparison         *SavedComparison    `json:"comparison,omitempty"`
	EDA                *EDAResult          `json:"eda,omitempty"`
	PCrGrid            *PCrGridResult      `json:"pcr_grid,omitempty"`
	Horizon            *HorizonResult      `json:"horizon,omitempty"`
	Confirmation       *ConfirmationResult `json:"confirmation,omitempty"`
	Glycolysis         *GlycolysisResult   `json:"glycolysis,omitempty"`
	ScopeGrid          *ScopeResult        `json:"scope_grid,omitempty"`
	RawFile            string              `json:"raw_file,omitempty"`
	RawRows            int                 `json:"raw_rows,omitempty"`
	RawHash            string              `json:"raw_hash,omitempty"`
	ContentHash        string              `json:"content_hash"`
	Legacy             bool                `json:"legacy,omitempty"`
}

// RunSummary is the list row for a saved run.
type RunSummary struct {
	ID          string  `json:"id"`
	Kind        RunKind `json:"kind"`
	Label       string  `json:"label"`
	Created     string  `json:"created"`
	Seed        int64   `json:"seed"`
	Threshold   float64 `json:"threshold"`
	Cells       int     `json:"cells"`
	Runs        int     `json:"runs"`
	ContentHash string  `json:"content_hash"`
}

// RunStore persists completed runs under <dir>/runs/<id>/.
type RunStore struct {
	dir string
	log *slog.Logger
	mu  sync.Mutex
}

// NewRunStore creates the store and its runs directory.
func NewRunStore(dir string, logger *slog.Logger) (*RunStore, error) {
	if dir == "" {
		dir = "data"
	}
	if logger == nil {
		logger = logging.Discard()
	}
	if err := os.MkdirAll(filepath.Join(dir, "runs"), 0o755); err != nil {
		return nil, err
	}
	return &RunStore{dir: dir, log: logger}, nil
}

// Dir returns the store root.
func (s *RunStore) Dir() string { return s.dir }

// SaveSweep persists a completed sweep and its raw per-run rows.
func (s *RunStore) SaveSweep(jobID string, cfg sim.SweepConfig, res sim.SweepResult) (RunSummary, error) {
	label := fmt.Sprintf("%d x %d sweep", cfg.STMN2Steps, cfg.SNPHSteps)
	record := SavedRun{
		SchemaVersion:      RunSchemaVersion,
		Kind:               RunKindSweep,
		Label:              label,
		Created:            time.Now().UTC().Format(time.RFC3339Nano),
		Seed:               cfg.Seed,
		Threshold:          cfg.Threshold,
		NMJHealthThreshold: cfg.NMJHealthThreshold,
		Sweep: &SavedSweep{
			Config:   cfg,
			Cells:    res.Cells,
			Boundary: res.Boundary,
		},
	}
	raw, err := sweepRunsCSV(res.Runs)
	if err != nil {
		return RunSummary{}, err
	}
	return s.save(record, jobID, raw)
}

// SaveAblation persists a completed mechanism ablation and its raw per-run rows.
func (s *RunStore) SaveAblation(jobID string, st DemoStatus) (RunSummary, error) {
	if len(st.Results) == 0 {
		return RunSummary{}, errors.New("ablation has no results")
	}
	threshold := st.Results[0].Threshold
	seed := int64(0)
	if len(st.Steps) > 0 {
		seed = st.Steps[0].Seed
	}
	eda := st.EDA
	if eda == nil {
		summarized := SummarizeEDA(st.Results)
		eda = &summarized
	}
	record := SavedRun{
		SchemaVersion:      RunSchemaVersion,
		Kind:               RunKindAblation,
		Label:              st.Label,
		Created:            time.Now().UTC().Format(time.RFC3339Nano),
		Seed:               seed,
		Threshold:          threshold,
		NMJHealthThreshold: sim.SweepDefaultNMJThreshold,
		Steps:              append([]DemoStep(nil), st.Steps...),
		EDA:                eda,
	}
	raw, err := demoRunsCSV(st.Results)
	if err != nil {
		return RunSummary{}, err
	}
	return s.save(record, jobID, raw)
}

// SavePCrGrid persists a completed PCr grid and its raw per-run rows.
func (s *RunStore) SavePCrGrid(jobID string, st DemoStatus) (RunSummary, error) {
	if len(st.Results) == 0 {
		return RunSummary{}, errors.New("pcr grid has no results")
	}
	threshold := st.Results[0].Threshold
	seed := int64(0)
	if len(st.Steps) > 0 {
		seed = st.Steps[0].Seed
	}
	grid := st.PCrGrid
	if grid == nil {
		summarized := SummarizePCrGrid(st.Steps, st.Results)
		grid = &summarized
	}
	record := SavedRun{
		SchemaVersion:      RunSchemaVersion,
		Kind:               RunKindPCrGrid,
		Label:              st.Label,
		Created:            time.Now().UTC().Format(time.RFC3339Nano),
		Seed:               seed,
		Threshold:          threshold,
		NMJHealthThreshold: sim.SweepDefaultNMJThreshold,
		Steps:              append([]DemoStep(nil), st.Steps...),
		PCrGrid:            grid,
	}
	raw, err := demoRunsCSV(st.Results)
	if err != nil {
		return RunSummary{}, err
	}
	return s.save(record, jobID, raw)
}

// SaveScopeGrid persists a completed pre-registered scope grid and its raw per-run rows.
func (s *RunStore) SaveScopeGrid(jobID string, st DemoStatus) (RunSummary, error) {
	if len(st.Results) == 0 {
		return RunSummary{}, errors.New("scope grid has no results")
	}
	threshold := st.Results[0].Threshold
	seed := int64(0)
	if len(st.Steps) > 0 {
		seed = st.Steps[0].Seed
	}
	grid := st.ScopeGrid
	if grid == nil {
		summarized := SummarizeScope(ScopeStageH5Core, st.Steps, st.Results)
		grid = &summarized
	}
	record := SavedRun{
		SchemaVersion:      RunSchemaVersion,
		Kind:               RunKindScopeGrid,
		Label:              st.Label,
		Created:            time.Now().UTC().Format(time.RFC3339Nano),
		Seed:               seed,
		Threshold:          threshold,
		NMJHealthThreshold: sim.SweepDefaultNMJThreshold,
		Steps:              append([]DemoStep(nil), st.Steps...),
		ScopeGrid:          grid,
	}
	raw, err := demoRunsCSV(st.Results)
	if err != nil {
		return RunSummary{}, err
	}
	return s.save(record, jobID, raw)
}

// SaveHorizon persists a completed horizon probe and its raw per-run rows.
func (s *RunStore) SaveHorizon(jobID string, st DemoStatus) (RunSummary, error) {
	if len(st.Results) == 0 {
		return RunSummary{}, errors.New("horizon probe has no results")
	}
	threshold := st.Results[0].Threshold
	seed := int64(0)
	if len(st.Steps) > 0 {
		seed = st.Steps[0].Seed
	}
	horizon := st.Horizon
	if horizon == nil {
		summarized := SummarizeHorizon(st.Steps, st.Results)
		horizon = &summarized
	}
	record := SavedRun{
		SchemaVersion:      RunSchemaVersion,
		Kind:               RunKindHorizon,
		Label:              st.Label,
		Created:            time.Now().UTC().Format(time.RFC3339Nano),
		Seed:               seed,
		Threshold:          threshold,
		NMJHealthThreshold: sim.SweepDefaultNMJThreshold,
		Steps:              append([]DemoStep(nil), st.Steps...),
		Horizon:            horizon,
	}
	raw, err := demoRunsCSV(st.Results)
	if err != nil {
		return RunSummary{}, err
	}
	return s.save(record, jobID, raw)
}

// SaveConfirmation persists a completed held-out confirmation run.
func (s *RunStore) SaveConfirmation(jobID string, st DemoStatus) (RunSummary, error) {
	if len(st.Results) == 0 {
		return RunSummary{}, errors.New("confirmation has no results")
	}
	threshold := st.Results[0].Threshold
	seed := int64(0)
	if len(st.Steps) > 0 {
		seed = st.Steps[0].Seed
	}
	confirmation := st.Confirmation
	if confirmation == nil {
		summarized := SummarizeConfirmation(st.Steps, st.Results)
		confirmation = &summarized
	}
	record := SavedRun{
		SchemaVersion:      RunSchemaVersion,
		Kind:               RunKindConfirmation,
		Label:              st.Label,
		Created:            time.Now().UTC().Format(time.RFC3339Nano),
		Seed:               seed,
		Threshold:          threshold,
		NMJHealthThreshold: sim.SweepDefaultNMJThreshold,
		Steps:              append([]DemoStep(nil), st.Steps...),
		Confirmation:       confirmation,
	}
	raw, err := demoRunsCSV(st.Results)
	if err != nil {
		return RunSummary{}, err
	}
	return s.save(record, jobID, raw)
}

// SaveGlycolysis persists a completed exploratory 2x2.
func (s *RunStore) SaveGlycolysis(jobID string, st DemoStatus) (RunSummary, error) {
	if len(st.Results) == 0 {
		return RunSummary{}, errors.New("glycolysis run has no results")
	}
	threshold := st.Results[0].Threshold
	seed := int64(0)
	if len(st.Steps) > 0 {
		seed = st.Steps[0].Seed
	}
	gly := st.Glycolysis
	if gly == nil {
		summarized := SummarizeGlycolysis(st.Steps, st.Results)
		gly = &summarized
	}
	record := SavedRun{
		SchemaVersion:      RunSchemaVersion,
		Kind:               RunKindGlycolysis,
		Label:              st.Label,
		Created:            time.Now().UTC().Format(time.RFC3339Nano),
		Seed:               seed,
		Threshold:          threshold,
		NMJHealthThreshold: sim.SweepDefaultNMJThreshold,
		Steps:              append([]DemoStep(nil), st.Steps...),
		Glycolysis:         gly,
	}
	raw, err := demoRunsCSV(st.Results)
	if err != nil {
		return RunSummary{}, err
	}
	return s.save(record, jobID, raw)
}

// SaveDemo persists a completed comparison and its raw per-run rows.
func (s *RunStore) SaveDemo(jobID string, st DemoStatus) (RunSummary, error) {
	if len(st.Results) == 0 {
		return RunSummary{}, errors.New("demo has no results")
	}
	threshold := st.Results[0].Threshold
	seed := int64(0)
	if len(st.Steps) > 0 {
		seed = st.Steps[0].Seed
	}
	record := SavedRun{
		SchemaVersion:      RunSchemaVersion,
		Kind:               RunKindComparison,
		Label:              st.Label,
		Created:            time.Now().UTC().Format(time.RFC3339Nano),
		Seed:               seed,
		Threshold:          threshold,
		NMJHealthThreshold: sim.SweepDefaultNMJThreshold,
		Steps:              append([]DemoStep(nil), st.Steps...),
		Comparison: &SavedComparison{
			Summaries: st.Summaries,
			Paired:    st.Paired,
		},
	}
	raw, err := demoRunsCSV(st.Results)
	if err != nil {
		return RunSummary{}, err
	}
	return s.save(record, jobID, raw)
}

func (s *RunStore) save(record SavedRun, jobID string, raw []byte) (RunSummary, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	record.ID = newRunID(record.Kind, jobID)
	record.ContentHash = contentHash(record)
	record.RawFile = "runs.csv"
	record.RawRows = csvDataRows(raw)
	record.RawHash = sha256Hex(raw)

	meta, err := json.MarshalIndent(record, "", "  ")
	if err != nil {
		return RunSummary{}, err
	}
	tmp := filepath.Join(s.dir, "runs", "."+record.ID+".tmp")
	final := filepath.Join(s.dir, "runs", record.ID)
	if err := os.MkdirAll(tmp, 0o755); err != nil {
		return RunSummary{}, err
	}
	cleanup := func() { _ = os.RemoveAll(tmp) }
	if err := os.WriteFile(filepath.Join(tmp, "runs.csv"), raw, 0o644); err != nil {
		cleanup()
		return RunSummary{}, err
	}
	if err := os.WriteFile(filepath.Join(tmp, "meta.json"), meta, 0o644); err != nil {
		cleanup()
		return RunSummary{}, err
	}
	if err := os.Rename(tmp, final); err != nil {
		cleanup()
		return RunSummary{}, err
	}
	s.log.Info("run saved",
		"component", "runs",
		"event", "run_saved",
		"run_id", record.ID,
		"kind", string(record.Kind),
		"job_id", jobID,
		"rows", record.RawRows,
	)
	return summaryOf(record), nil
}

// List returns stored run summaries, newest first. Corrupt records are skipped.
func (s *RunStore) List() ([]RunSummary, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entries, err := os.ReadDir(filepath.Join(s.dir, "runs"))
	if err != nil {
		return nil, err
	}
	out := make([]RunSummary, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		rec, err := s.loadMetaLocked(e.Name(), false)
		if err != nil {
			s.log.Warn("run metadata skipped",
				"component", "runs",
				"event", "run_meta_error",
				"run_id", e.Name(),
				"err", err,
			)
			continue
		}
		out = append(out, summaryOf(rec))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Created > out[j].Created })
	return out, nil
}

// LatestKind returns the newest saved run of one kind.
func (s *RunStore) LatestKind(kind RunKind) (SavedRun, bool) {
	runs, err := s.List()
	if err != nil {
		return SavedRun{}, false
	}
	for _, run := range runs {
		if run.Kind != kind {
			continue
		}
		rec, err := s.Load(run.ID)
		if err == nil {
			return rec, true
		}
	}
	return SavedRun{}, false
}

// LatestAblation returns the newest saved ablation run.
func (s *RunStore) LatestAblation() (SavedRun, bool) {
	return s.LatestKind(RunKindAblation)
}

// Load returns one saved run and verifies its hashes.
func (s *RunStore) Load(id string) (SavedRun, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.loadMetaLocked(id, true)
}

func (s *RunStore) loadMetaLocked(id string, verifyRaw bool) (SavedRun, error) {
	if !runIDPattern.MatchString(id) {
		return SavedRun{}, ErrRunNotFound
	}
	data, err := os.ReadFile(filepath.Join(s.dir, "runs", id, "meta.json"))
	if err != nil {
		if os.IsNotExist(err) {
			return SavedRun{}, ErrRunNotFound
		}
		return SavedRun{}, err
	}
	var rec SavedRun
	if err := json.Unmarshal(data, &rec); err != nil {
		return SavedRun{}, fmt.Errorf("decode meta: %w", err)
	}
	if rec.SchemaVersion > RunSchemaVersion {
		return SavedRun{}, fmt.Errorf("unsupported run schema %d", rec.SchemaVersion)
	}
	if rec.SchemaVersion < RunSchemaVersion {
		rec.Legacy = true
		rec.SchemaVersion = RunSchemaVersion
		rec.ContentHash = contentHash(rec)
		s.log.Warn("run record migrated",
			"component", "runs",
			"event", "run_migrated",
			"run_id", id,
		)
	} else if rec.ContentHash == "" || rec.ContentHash != contentHash(rec) {
		return SavedRun{}, errors.New("run content hash mismatch")
	}
	if rec.ID == "" {
		rec.ID = id
	}
	if verifyRaw && rec.RawHash != "" {
		raw, err := os.ReadFile(filepath.Join(s.dir, "runs", id, rec.RawFile))
		if err != nil {
			return SavedRun{}, fmt.Errorf("read raw runs: %w", err)
		}
		if sha256Hex(raw) != rec.RawHash {
			return SavedRun{}, errors.New("run raw hash mismatch")
		}
	}
	return rec, nil
}

// RawCSV returns the path to a saved run's raw per-run CSV.
func (s *RunStore) RawCSV(id string) (string, error) {
	if !runIDPattern.MatchString(id) {
		return "", ErrRunNotFound
	}
	rec, err := s.Load(id)
	if err != nil {
		return "", err
	}
	name := rec.RawFile
	if name == "" {
		name = "runs.csv"
	}
	path := filepath.Join(s.dir, "runs", id, name)
	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			return "", ErrRunNotFound
		}
		return "", err
	}
	return path, nil
}

// Delete removes one saved run.
func (s *RunStore) Delete(id string) error {
	if !runIDPattern.MatchString(id) {
		return ErrRunNotFound
	}
	s.mu.Lock()
	final := filepath.Join(s.dir, "runs", id)
	if _, err := os.Stat(final); err != nil {
		s.mu.Unlock()
		if os.IsNotExist(err) {
			return ErrRunNotFound
		}
		return err
	}
	err := os.RemoveAll(final)
	s.mu.Unlock()
	if err != nil {
		return err
	}
	s.log.Info("run deleted",
		"component", "runs",
		"event", "run_delete",
		"run_id", id,
	)
	return nil
}

func summaryOf(rec SavedRun) RunSummary {
	out := RunSummary{
		ID:          rec.ID,
		Kind:        rec.Kind,
		Label:       rec.Label,
		Created:     rec.Created,
		Seed:        rec.Seed,
		Threshold:   rec.Threshold,
		Runs:        rec.RawRows,
		ContentHash: rec.ContentHash,
	}
	if rec.Sweep != nil {
		out.Cells = len(rec.Sweep.Cells)
	}
	if rec.Comparison != nil {
		out.Cells = len(rec.Comparison.Summaries)
	}
	if rec.EDA != nil {
		out.Cells = len(rec.EDA.Groups)
	}
	if rec.PCrGrid != nil {
		out.Cells = len(rec.PCrGrid.Cells)
	}
	if rec.Horizon != nil {
		out.Cells = len(rec.Horizon.Cells)
	}
	if rec.Confirmation != nil {
		out.Cells = len(rec.Confirmation.Effects)
	}
	if rec.Glycolysis != nil {
		out.Cells = len(rec.Glycolysis.Cells)
	}
	if rec.ScopeGrid != nil {
		out.Cells = len(rec.ScopeGrid.Cells)
	}
	return out
}

func newRunID(kind RunKind, jobID string) string {
	safe := strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_', r == '.':
			return r
		default:
			return '-'
		}
	}, jobID)
	return fmt.Sprintf("%s-%d-%s", kind, time.Now().UTC().UnixNano(), safe)
}

type hashPayload struct {
	Kind               RunKind             `json:"kind"`
	Seed               int64               `json:"seed"`
	Threshold          float64             `json:"threshold"`
	NMJHealthThreshold float64             `json:"nmj_health_threshold"`
	Steps              []DemoStep          `json:"steps,omitempty"`
	Sweep              *SavedSweep         `json:"sweep,omitempty"`
	Comparison         *SavedComparison    `json:"comparison,omitempty"`
	EDA                *EDAResult          `json:"eda,omitempty"`
	PCrGrid            *PCrGridResult      `json:"pcr_grid,omitempty"`
	Horizon            *HorizonResult      `json:"horizon,omitempty"`
	Confirmation       *ConfirmationResult `json:"confirmation,omitempty"`
	Glycolysis         *GlycolysisResult   `json:"glycolysis,omitempty"`
	ScopeGrid          *ScopeResult        `json:"scope_grid,omitempty"`
}

func contentHash(rec SavedRun) string {
	payload := hashPayload{
		Kind:               rec.Kind,
		Seed:               rec.Seed,
		Threshold:          rec.Threshold,
		NMJHealthThreshold: rec.NMJHealthThreshold,
		Steps:              rec.Steps,
		Sweep:              rec.Sweep,
		Comparison:         rec.Comparison,
		EDA:                rec.EDA,
		PCrGrid:            rec.PCrGrid,
		Horizon:            rec.Horizon,
		Confirmation:       rec.Confirmation,
		Glycolysis:         rec.Glycolysis,
		ScopeGrid:          rec.ScopeGrid,
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return ""
	}
	return sha256Hex(data)
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func csvDataRows(data []byte) int {
	n := bytes.Count(data, []byte("\n"))
	if n > 0 {
		n--
	}
	if n < 0 {
		n = 0
	}
	return n
}

func sweepRunsCSV(runs []sim.SweepRun) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write([]string{
		"cell", "rep", "seed", "stmn2", "snph", "distal_atp", "track_integrity",
		"jam_density", "true_jam_fraction", "stationary_fraction", "nmj_health", "dying_back", "motor_atp", "attached_fraction", "mean_stress", "mean_size", "demand_stopped", "fused", "fissioned",
	}); err != nil {
		return nil, err
	}
	for _, r := range runs {
		row := []string{
			strconv.Itoa(r.Cell),
			strconv.Itoa(r.Rep),
			strconv.FormatInt(r.Seed, 10),
			csvFloat(r.STMN2),
			csvFloat(r.SNPH),
			csvFloat(r.DistalATP),
			csvFloat(r.TrackIntegrity),
			csvFloat(r.JamDensity),
			csvFloat(r.TrueJamFraction),
			csvFloat(r.StationaryFraction),
			csvFloat(r.NMJHealth),
			csvFloat(r.DyingBack),
			csvFloat(r.MotorATP),
			csvFloat(r.AttachedFraction),
			csvFloat(r.MeanStress),
			csvFloat(r.MeanSize),
			csvFloat(r.DemandStopped),
			csvFloat(r.Fused),
			csvFloat(r.Fissioned),
		}
		if err := w.Write(row); err != nil {
			return nil, err
		}
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}

func demoRunsCSV(results []DemoResult) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	header := []string{
		"scenario", "preset", "config", "seed", "duration_s", "distal_atp", "nmj_health", "dying_back",
		"track_integrity", "jam_density", "true_jam_fraction", "stationary_fraction", "mean_mito_health", "mito_count", "threshold",
		"time_to_threshold", "crossed_threshold", "verdict",
		"motor_atp", "attached_fraction", "mean_stress", "mean_size", "demand_stopped", "fused", "fissioned",
	}
	if err := w.Write(header); err != nil {
		return nil, err
	}
	for _, r := range results {
		row := []string{
			r.Label,
			r.Preset,
			r.Config,
			strconv.FormatInt(r.Seed, 10),
			csvFloat(r.DurationS),
			csvFloat(r.DistalATP),
			csvFloat(r.NMJHealth),
			csvFloat(r.DyingBack),
			csvFloat(r.MeanTrackIntegrity),
			csvFloat(r.JamDensity),
			csvFloat(r.TrueJamFraction),
			csvFloat(r.StationaryFraction),
			csvFloat(r.MeanMitoHealth),
			strconv.Itoa(r.MitoCount),
			csvFloat(r.Threshold),
			csvFloat(r.TimeToThreshold),
			strconv.FormatBool(r.CrossedThreshold),
			r.Verdict,
			csvFloat(r.MotorATP),
			csvFloat(r.AttachedFraction),
			csvFloat(r.MeanStress),
			csvFloat(r.MeanSize),
			strconv.Itoa(r.DemandStopped),
			strconv.Itoa(r.Fused),
			strconv.Itoa(r.Fissioned),
		}
		if err := w.Write(row); err != nil {
			return nil, err
		}
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}

// WriteRawCSV copies a saved raw CSV to w.
func (s *RunStore) WriteRawCSV(w io.Writer, id string) error {
	path, err := s.RawCSV(id)
	if err != nil {
		return err
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = io.Copy(w, f)
	return err
}
