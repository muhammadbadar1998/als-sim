package dashboard

import (
	"encoding/json"
	"sync"
)

// StreamEvent is one SSE event ready for writing.
type StreamEvent struct {
	Name string
	Data []byte
}

// Hub fans out SSE events without blocking the simulation loop. Slow clients
// drop events instead of stalling the engine.
type Hub struct {
	mu      sync.Mutex
	clients map[chan StreamEvent]struct{}
}

// NewHub creates an empty hub.
func NewHub() *Hub {
	return &Hub{clients: make(map[chan StreamEvent]struct{})}
}

// Subscribe registers a client channel.
func (h *Hub) Subscribe() chan StreamEvent {
	ch := make(chan StreamEvent, 128)
	h.mu.Lock()
	h.clients[ch] = struct{}{}
	h.mu.Unlock()
	return ch
}

// Unsubscribe removes and closes a client channel.
func (h *Hub) Unsubscribe(ch chan StreamEvent) {
	h.mu.Lock()
	if _, ok := h.clients[ch]; ok {
		delete(h.clients, ch)
		close(ch)
	}
	h.mu.Unlock()
}

// Publish marshals v and sends it to every current client. Full client buffers
// drop the event.
func (h *Hub) Publish(name string, v any) {
	data, err := json.Marshal(v)
	if err != nil {
		return
	}
	ev := StreamEvent{Name: name, Data: data}
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.clients {
		select {
		case ch <- ev:
		default:
		}
	}
}

// Clients returns the current subscriber count.
func (h *Hub) Clients() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.clients)
}
