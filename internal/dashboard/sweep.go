package dashboard

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/muhammadbadar1998/als-sim/internal/logging"
	"github.com/muhammadbadar1998/als-sim/internal/sim"
)

// SweepProgress is one progress event.
type SweepProgress struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Done   int    `json:"done"`
	Total  int    `json:"total"`
	Error  string `json:"error,omitempty"`
}

// SweepStatus is the poll response.
type SweepStatus struct {
	ID       string           `json:"id"`
	Status   string           `json:"status"`
	Done     int              `json:"done"`
	Total    int              `json:"total"`
	Config   sim.SweepConfig  `json:"config"`
	Result   *sim.SweepResult `json:"result,omitempty"`
	Error    string           `json:"error,omitempty"`
	Started  string           `json:"started"`
	Finished string           `json:"finished,omitempty"`
}

// SweepJob is one running or completed sweep.
type SweepJob struct {
	id      string
	config  sim.SweepConfig
	started time.Time
	cancel  context.CancelFunc

	mu          sync.RWMutex
	status      string
	done        int
	total       int
	result      sim.SweepResult
	err         string
	finished    time.Time
	broadcaster *JobBroadcaster[SweepProgress]
}

// SweepManager owns all sweep jobs.
type SweepManager struct {
	mu    sync.RWMutex
	jobs  map[string]*SweepJob
	next  atomic.Uint64
	store *RunStore
	log   *slog.Logger
}

// NewSweepManager creates an empty manager with an optional run store.
func NewSweepManager(store *RunStore, logger *slog.Logger) *SweepManager {
	if logger == nil {
		logger = logging.Discard()
	}
	return &SweepManager{jobs: make(map[string]*SweepJob), store: store, log: logger}
}

// Start launches a sweep in the background and returns its job.
func (m *SweepManager) Start(cfg sim.SweepConfig) *SweepJob {
	cfg = cfg.Normalize()
	n := m.next.Add(1)
	id := fmt.Sprintf("sweep-%d", n)
	cells := cfg.STMN2Steps * cfg.SNPHSteps
	total := cells * cfg.Replicates
	ctx, cancel := context.WithCancel(context.Background())
	job := &SweepJob{
		id:          id,
		config:      cfg,
		started:     time.Now().UTC(),
		cancel:      cancel,
		status:      "running",
		total:       total,
		broadcaster: NewJobBroadcaster[SweepProgress](),
	}
	m.mu.Lock()
	m.jobs[id] = job
	m.mu.Unlock()

	m.log.Info("sweep started",
		"component", "sweep",
		"event", "sweep_start",
		"sweep_id", id,
		"stmn2_steps", cfg.STMN2Steps,
		"snph_steps", cfg.SNPHSteps,
		"cells", cells,
		"runs", total,
		"replicates", cfg.Replicates,
		"duration_s", cfg.DurationS,
		"seed", cfg.Seed,
		"mito_count", cfg.MitoCount,
		"threshold", cfg.Threshold,
		"nmj_health_threshold", cfg.NMJHealthThreshold,
	)

	go func() {
		start := time.Now()
		var logged atomic.Int64
		sample := int64(total / 10)
		if sample < 1 {
			sample = 1
		}
		result, err := sim.RunSweepContext(ctx, cfg, func(done, cells int) {
			job.setProgress(done, cells)
			if done <= 0 || done >= cells {
				return
			}
			next := int64(done)
			prev := logged.Load()
			if next-prev < sample || !logged.CompareAndSwap(prev, next) {
				return
			}
			m.log.Info("sweep progress",
				"component", "sweep",
				"event", "sweep_progress",
				"sweep_id", id,
				"done", done,
				"total", cells,
			)
		})
		if err != nil {
			if errors.Is(err, context.Canceled) {
				job.cancelled()
				m.log.Info("sweep cancelled",
					"component", "sweep",
					"event", "sweep_cancel",
					"sweep_id", id,
					"done", job.Progress().Done,
					"total", total,
				)
				return
			}
			job.fail(err)
			m.log.Error("sweep failed",
				"component", "sweep",
				"event", "sweep_error",
				"sweep_id", id,
				"err", err,
			)
			return
		}
		if m.store != nil {
			if _, err := m.store.SaveSweep(id, result.Config, result); err != nil {
				m.log.Warn("run save failed",
					"component", "sweep",
					"event", "run_save_error",
					"sweep_id", id,
					"err", err,
				)
			}
		}
		job.finish(result)
		m.log.Info("sweep done",
			"component", "sweep",
			"event", "sweep_done",
			"sweep_id", id,
			"done", total,
			"total", total,
			"duration_ms", float64(time.Since(start).Microseconds())/1000,
		)
	}()
	return job
}

// Get returns a job by id.
func (m *SweepManager) Get(id string) (*SweepJob, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	j, ok := m.jobs[id]
	return j, ok
}

// Snapshot returns a JSON-safe job status.
func (j *SweepJob) Snapshot() SweepStatus {
	j.mu.RLock()
	defer j.mu.RUnlock()
	out := SweepStatus{
		ID:      j.id,
		Status:  j.status,
		Done:    j.done,
		Total:   j.total,
		Config:  j.config,
		Error:   j.err,
		Started: j.started.Format(time.RFC3339),
	}
	if !j.finished.IsZero() {
		out.Finished = j.finished.Format(time.RFC3339)
	}
	if j.status == "done" {
		r := j.result
		out.Result = &r
	}
	return out
}

func (j *SweepJob) setProgress(done, total int) {
	j.mu.Lock()
	j.done = done
	j.total = total
	ev := SweepProgress{ID: j.id, Status: j.status, Done: j.done, Total: j.total}
	j.broadcastLocked(ev)
	j.mu.Unlock()
}

func (j *SweepJob) finish(result sim.SweepResult) {
	j.mu.Lock()
	j.result = result
	j.status = "done"
	j.done = j.total
	j.finished = time.Now().UTC()
	ev := SweepProgress{ID: j.id, Status: j.status, Done: j.done, Total: j.total}
	j.broadcastLocked(ev)
	j.mu.Unlock()
}

func (j *SweepJob) fail(err error) {
	j.mu.Lock()
	j.status = "error"
	j.err = err.Error()
	j.finished = time.Now().UTC()
	ev := SweepProgress{ID: j.id, Status: j.status, Done: j.done, Total: j.total, Error: j.err}
	j.broadcastLocked(ev)
	j.mu.Unlock()
}

func (j *SweepJob) cancelled() {
	j.mu.Lock()
	if j.status == "running" {
		j.status = "cancelled"
		j.finished = time.Now().UTC()
		ev := SweepProgress{ID: j.id, Status: j.status, Done: j.done, Total: j.total}
		j.broadcastLocked(ev)
	}
	j.mu.Unlock()
}

// Cancel stops a running sweep. It is safe to call after completion.
func (j *SweepJob) Cancel() {
	j.mu.RLock()
	cancel := j.cancel
	j.mu.RUnlock()
	if cancel != nil {
		cancel()
	}
}

func (j *SweepJob) broadcastLocked(ev SweepProgress) {
	if j.broadcaster != nil {
		j.broadcaster.Broadcast(ev)
	}
}

// Broadcaster returns the job's progress broadcaster.
func (j *SweepJob) Broadcaster() *JobBroadcaster[SweepProgress] {
	return j.broadcaster
}

// Subscribe returns a progress channel and an unsubscribe function.
func (j *SweepJob) Subscribe() (chan SweepProgress, func()) {
	return j.broadcaster.Subscribe()
}

// Progress returns the current progress event.
func (j *SweepJob) Progress() SweepProgress {
	j.mu.RLock()
	defer j.mu.RUnlock()
	return SweepProgress{ID: j.id, Status: j.status, Done: j.done, Total: j.total, Error: j.err}
}

// WriteCSV writes a completed sweep summary as CSV.
func (j *SweepJob) WriteCSV(w io.Writer) error {
	j.mu.RLock()
	defer j.mu.RUnlock()
	if j.status != "done" {
		return errors.New("sweep not complete")
	}
	cw := csv.NewWriter(w)
	defer cw.Flush()
	header := []string{
		"stmn2", "snph", "n", "distal_atp", "distal_atp_sd", "distal_atp_ci95_low",
		"distal_atp_ci95_high", "survival_count", "survival_fraction", "survival_ci95_low",
		"survival_ci95_high", "track_integrity", "jam_density", "true_jam_fraction", "stationary_fraction", "nmj_health", "dying_back",
		"motor_atp", "attached_fraction", "mean_stress", "mean_size", "fused", "fissioned", "replicates",
	}
	if err := cw.Write(header); err != nil {
		return err
	}
	for _, c := range j.result.Cells {
		row := []string{
			csvFloat(c.STMN2),
			csvFloat(c.SNPH),
			strconv.Itoa(c.Stats.N),
			csvFloat(c.DistalATP),
			csvFloat(c.Stats.DistalATPSD),
			csvFloat(c.Stats.DistalATPCI95Low),
			csvFloat(c.Stats.DistalATPCI95High),
			strconv.Itoa(c.Stats.SurvivalCount),
			csvFloat(c.Stats.SurvivalFraction),
			csvFloat(c.Stats.SurvivalCI95Low),
			csvFloat(c.Stats.SurvivalCI95High),
			csvFloat(c.TrackIntegrity),
			csvFloat(c.JamDensity),
			csvFloat(c.TrueJamFraction),
			csvFloat(c.StationaryFraction),
			csvFloat(c.NMJHealth),
			csvFloat(c.DyingBack),
			csvFloat(c.MotorATP),
			csvFloat(c.AttachedFraction),
			csvFloat(c.MeanStress),
			csvFloat(c.MeanSize),
			csvFloat(c.Fused),
			csvFloat(c.Fissioned),
			strconv.Itoa(c.Replicates),
		}
		if err := cw.Write(row); err != nil {
			return err
		}
	}
	return cw.Error()
}

// WriteRunsCSV writes one row per raw simulation run.
func (j *SweepJob) WriteRunsCSV(w io.Writer) error {
	j.mu.RLock()
	defer j.mu.RUnlock()
	if j.status != "done" {
		return errors.New("sweep not complete")
	}
	cw := csv.NewWriter(w)
	defer cw.Flush()
	header := []string{
		"cell", "rep", "seed", "stmn2", "snph", "distal_atp", "track_integrity",
		"jam_density", "stationary_fraction", "nmj_health", "dying_back", "motor_atp", "attached_fraction", "mean_stress", "mean_size", "fused", "fissioned",
	}
	if err := cw.Write(header); err != nil {
		return err
	}
	for _, r := range j.result.Runs {
		row := []string{
			strconv.Itoa(r.Cell),
			strconv.Itoa(r.Rep),
			strconv.FormatInt(r.Seed, 10),
			csvFloat(r.STMN2),
			csvFloat(r.SNPH),
			csvFloat(r.DistalATP),
			csvFloat(r.TrackIntegrity),
			csvFloat(r.JamDensity),
			csvFloat(r.StationaryFraction),
			csvFloat(r.NMJHealth),
			csvFloat(r.DyingBack),
			csvFloat(r.MotorATP),
			csvFloat(r.AttachedFraction),
			csvFloat(r.MeanStress),
			csvFloat(r.MeanSize),
			csvFloat(r.Fused),
			csvFloat(r.Fissioned),
		}
		if err := cw.Write(row); err != nil {
			return err
		}
	}
	return cw.Error()
}

func csvFloat(v float64) string {
	return strconv.FormatFloat(v, 'f', 6, 64)
}
