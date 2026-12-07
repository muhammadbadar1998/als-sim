package dashboard

import (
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

	mu       sync.RWMutex
	status   string
	done     int
	total    int
	result   sim.SweepResult
	err      string
	finished time.Time
	subs     map[chan SweepProgress]struct{}
}

// SweepManager owns all sweep jobs.
type SweepManager struct {
	mu   sync.RWMutex
	jobs map[string]*SweepJob
	next atomic.Uint64
	log  *slog.Logger
}

// NewSweepManager creates an empty manager.
func NewSweepManager(logger *slog.Logger) *SweepManager {
	if logger == nil {
		logger = logging.Discard()
	}
	return &SweepManager{jobs: make(map[string]*SweepJob), log: logger}
}

// Start launches a sweep in the background and returns its job.
func (m *SweepManager) Start(cfg sim.SweepConfig) *SweepJob {
	cfg = cfg.Normalize()
	n := m.next.Add(1)
	id := fmt.Sprintf("sweep-%d", n)
	cells := cfg.STMN2Steps * cfg.SNPHSteps
	total := cells * cfg.Replicates
	job := &SweepJob{
		id:      id,
		config:  cfg,
		started: time.Now().UTC(),
		status:  "running",
		total:   total,
		subs:    make(map[chan SweepProgress]struct{}),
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
	)

	go func() {
		start := time.Now()
		var logged atomic.Int64
		sample := int64(total / 10)
		if sample < 1 {
			sample = 1
		}
		result := sim.RunSweep(cfg, func(done, cells int) {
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

func (j *SweepJob) broadcastLocked(ev SweepProgress) {
	for ch := range j.subs {
		select {
		case ch <- ev:
		default:
		}
	}
}

// Subscribe returns a progress channel and an unsubscribe function.
func (j *SweepJob) Subscribe() (chan SweepProgress, func()) {
	ch := make(chan SweepProgress, 32)
	j.mu.Lock()
	j.subs[ch] = struct{}{}
	j.mu.Unlock()
	return ch, func() {
		j.mu.Lock()
		if _, ok := j.subs[ch]; ok {
			delete(j.subs, ch)
			close(ch)
		}
		j.mu.Unlock()
	}
}

// Progress returns the current progress event.
func (j *SweepJob) Progress() SweepProgress {
	j.mu.RLock()
	defer j.mu.RUnlock()
	return SweepProgress{ID: j.id, Status: j.status, Done: j.done, Total: j.total, Error: j.err}
}

// WriteCSV writes a completed sweep as CSV.
func (j *SweepJob) WriteCSV(w io.Writer) error {
	j.mu.RLock()
	defer j.mu.RUnlock()
	if j.status != "done" {
		return errors.New("sweep not complete")
	}
	cw := csv.NewWriter(w)
	defer cw.Flush()
	if err := cw.Write([]string{"stmn2", "snph", "distal_atp", "track_integrity", "jam_density", "nmj_health", "dying_back", "replicates"}); err != nil {
		return err
	}
	for _, c := range j.result.Cells {
		row := []string{
			strconv.FormatFloat(c.STMN2, 'f', 6, 64),
			strconv.FormatFloat(c.SNPH, 'f', 6, 64),
			strconv.FormatFloat(c.DistalATP, 'f', 6, 64),
			strconv.FormatFloat(c.TrackIntegrity, 'f', 6, 64),
			strconv.FormatFloat(c.JamDensity, 'f', 6, 64),
			strconv.FormatFloat(c.NMJHealth, 'f', 6, 64),
			strconv.FormatFloat(c.DyingBack, 'f', 6, 64),
			strconv.Itoa(c.Replicates),
		}
		if err := cw.Write(row); err != nil {
			return err
		}
	}
	return cw.Error()
}
