package dashboard

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/muhammadbadar1998/als-sim/internal/sim"
)

// DiscoveryProgress is one SSE progress event for a generalized discovery sweep.
type DiscoveryProgress struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Done   int    `json:"done"`
	Total  int    `json:"total"`
	Error  string `json:"error,omitempty"`
}

// DiscoveryStatus is the poll response for a discovery sweep job.
type DiscoveryStatus struct {
	ID       string               `json:"id"`
	Status   string               `json:"status"`
	Done     int                  `json:"done"`
	Total    int                  `json:"total"`
	Error    string               `json:"error,omitempty"`
	Started  string               `json:"started"`
	Finished string               `json:"finished,omitempty"`
	Result   *sim.DiscoveryResult `json:"result,omitempty"`
}

// DiscoveryJob tracks one running or completed generalized discovery sweep.
type DiscoveryJob struct {
	id          string
	total       int
	started     time.Time
	broadcaster *JobBroadcaster[DiscoveryProgress]

	mu       sync.RWMutex
	status   string
	done     int
	err      string
	finished time.Time
	result   *sim.DiscoveryResult
	cancel   context.CancelFunc
}

// DiscoveryManager runs bounded discovery jobs with SSE fan-out.
type DiscoveryManager struct {
	log  *slog.Logger
	mu   sync.Mutex
	seq  atomic.Int64
	jobs map[string]*DiscoveryJob
}

// NewDiscoveryManager creates a discovery job manager.
func NewDiscoveryManager(logger *slog.Logger) *DiscoveryManager {
	if logger == nil {
		logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	return &DiscoveryManager{
		log:  logger,
		jobs: make(map[string]*DiscoveryJob),
	}
}

// Start launches a generalized 1D/2D discovery sweep asynchronously.
func (m *DiscoveryManager) Start(cfg sim.DiscoveryConfig) *DiscoveryJob {
	cfg = cfg.Normalize()
	total := cfg.XSteps * cfg.YSteps * cfg.Replicates
	id := fmt.Sprintf("disc-%d-%d", time.Now().UnixNano(), m.seq.Add(1))
	ctx, cancel := context.WithCancel(context.Background())
	job := &DiscoveryJob{
		id:          id,
		total:       total,
		started:     time.Now().UTC(),
		status:      "running",
		broadcaster: NewJobBroadcaster[DiscoveryProgress](),
		cancel:      cancel,
	}
	m.mu.Lock()
	m.jobs[id] = job
	m.mu.Unlock()

	m.log.Info("discovery start",
		"component", "discovery",
		"event", "discovery_start",
		"job_id", id,
		"axis_x", cfg.AxisXParam,
		"axis_y", cfg.AxisYParam,
		"total", total,
	)

	go func() {
		res, err := sim.RunDiscovery(ctx, cfg, func(done, tot int) {
			job.mu.Lock()
			job.done = done
			ev := DiscoveryProgress{ID: id, Status: job.status, Done: done, Total: tot}
			job.broadcaster.Broadcast(ev)
			job.mu.Unlock()
		})
		job.mu.Lock()
		if err != nil {
			if errors.Is(err, context.Canceled) {
				job.status = "cancelled"
			} else {
				job.status = "error"
				job.err = err.Error()
			}
		} else {
			job.status = "done"
			job.done = total
			cp := res
			job.result = &cp
		}
		job.finished = time.Now().UTC()
		ev := DiscoveryProgress{ID: id, Status: job.status, Done: job.done, Total: total, Error: job.err}
		job.broadcaster.Broadcast(ev)
		job.mu.Unlock()

		m.log.Info("discovery finished",
			"component", "discovery",
			"event", "discovery_done",
			"job_id", id,
			"status", ev.Status,
			"wall_ms", res.WallMS,
		)
	}()
	return job
}

// Get retrieves a discovery job by ID.
func (m *DiscoveryManager) Get(id string) (*DiscoveryJob, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	j, ok := m.jobs[id]
	return j, ok
}

// Cancel stops a running discovery job.
func (j *DiscoveryJob) Cancel() {
	j.mu.RLock()
	cancel := j.cancel
	j.mu.RUnlock()
	if cancel != nil {
		cancel()
	}
}

// Broadcaster returns the job's SSE broadcaster.
func (j *DiscoveryJob) Broadcaster() *JobBroadcaster[DiscoveryProgress] {
	return j.broadcaster
}

// Progress returns the current progress snapshot.
func (j *DiscoveryJob) Progress() DiscoveryProgress {
	j.mu.RLock()
	defer j.mu.RUnlock()
	return DiscoveryProgress{ID: j.id, Status: j.status, Done: j.done, Total: j.total, Error: j.err}
}

// Snapshot returns the full JSON-safe job status.
func (j *DiscoveryJob) Snapshot() DiscoveryStatus {
	j.mu.RLock()
	defer j.mu.RUnlock()
	out := DiscoveryStatus{
		ID:      j.id,
		Status:  j.status,
		Done:    j.done,
		Total:   j.total,
		Error:   j.err,
		Started: j.started.Format(time.RFC3339),
		Result:  j.result,
	}
	if !j.finished.IsZero() {
		out.Finished = j.finished.Format(time.RFC3339)
	}
	return out
}
