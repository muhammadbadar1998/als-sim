package dashboard

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)

const jobSubscriberBuffer = 32

// JobBroadcaster fans out typed job progress events to active subscribers
// without blocking the job goroutine on slow consumers.
type JobBroadcaster[T any] struct {
	mu   sync.RWMutex
	subs map[chan T]struct{}
}

// NewJobBroadcaster constructs an empty broadcaster.
func NewJobBroadcaster[T any]() *JobBroadcaster[T] {
	return &JobBroadcaster[T]{
		subs: make(map[chan T]struct{}),
	}
}

// Subscribe registers a buffered event channel and returns an idempotent
// unsubscribe function that removes and closes the channel.
func (b *JobBroadcaster[T]) Subscribe() (chan T, func()) {
	ch := make(chan T, jobSubscriberBuffer)
	b.mu.Lock()
	if b.subs == nil {
		b.subs = make(map[chan T]struct{})
	}
	b.subs[ch] = struct{}{}
	b.mu.Unlock()

	return ch, func() {
		b.mu.Lock()
		if _, ok := b.subs[ch]; ok {
			delete(b.subs, ch)
			close(ch)
		}
		b.mu.Unlock()
	}
}

// Broadcast delivers an event to all current subscribers without blocking.
func (b *JobBroadcaster[T]) Broadcast(ev T) {
	b.mu.RLock()
	for ch := range b.subs {
		select {
		case ch <- ev:
		default:
		}
	}
	b.mu.RUnlock()
}

// Len returns the number of active subscribers.
func (b *JobBroadcaster[T]) Len() int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return len(b.subs)
}

// ServeJobSSE streams an initial progress event followed by live broadcaster
// updates over Server-Sent Events until a terminal event, channel close, or
// request cancellation.
func ServeJobSSE[T any](w http.ResponseWriter, r *http.Request, initial T, isTerminal func(T) bool, b *JobBroadcaster[T]) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, fmt.Errorf("streaming unsupported"))
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.WriteHeader(http.StatusOK)

	if b == nil {
		_ = writeSSE(w, flusher, "progress", initial)
		return
	}
	ch, unsubscribe := b.Subscribe()
	defer unsubscribe()

	if err := writeSSE(w, flusher, "progress", initial); err != nil {
		return
	}
	if isTerminal != nil && isTerminal(initial) {
		return
	}

	keepalive := time.NewTicker(15 * time.Second)
	defer keepalive.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case ev, ok := <-ch:
			if !ok {
				return
			}
			if err := writeSSE(w, flusher, "progress", ev); err != nil {
				return
			}
			if isTerminal != nil && isTerminal(ev) {
				return
			}
		case <-keepalive.C:
			if _, err := fmt.Fprint(w, ": keepalive\n\n"); err != nil {
				return
			}
			flusher.Flush()
		}
	}
}
