package dashboard_test

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/muhammadbadar1998/als-sim/internal/dashboard"
)

type testJobEvent struct {
	Status string `json:"status"`
	Done   int    `json:"done"`
}

func TestJobBroadcasterFanOutAndUnsubscribe(t *testing.T) {
	b := dashboard.NewJobBroadcaster[testJobEvent]()
	if b.Len() != 0 {
		t.Fatalf("initial Len = %d want 0", b.Len())
	}

	ch1, unsub1 := b.Subscribe()
	ch2, unsub2 := b.Subscribe()
	if b.Len() != 2 {
		t.Fatalf("Len after 2 subscribes = %d want 2", b.Len())
	}

	b.Broadcast(testJobEvent{Status: "running", Done: 1})

	select {
	case got := <-ch1:
		if got.Done != 1 {
			t.Fatalf("ch1 got %+v", got)
		}
	case <-time.After(time.Second):
		t.Fatal("ch1 timed out")
	}
	select {
	case got := <-ch2:
		if got.Done != 1 {
			t.Fatalf("ch2 got %+v", got)
		}
	case <-time.After(time.Second):
		t.Fatal("ch2 timed out")
	}

	// Fill ch2 buffer (>32) and verify Broadcast never blocks.
	doneBroadcast := make(chan struct{})
	go func() {
		for i := 0; i < 64; i++ {
			b.Broadcast(testJobEvent{Status: "running", Done: i + 2})
		}
		close(doneBroadcast)
	}()
	select {
	case <-doneBroadcast:
	case <-time.After(time.Second):
		t.Fatal("Broadcast blocked on slow subscriber")
	}

	unsub1()
	unsub1() // idempotent
	if b.Len() != 1 {
		t.Fatalf("Len after unsub1 = %d want 1", b.Len())
	}
	for {
		if _, open := <-ch1; !open {
			break
		}
	}
	unsub2()
	if b.Len() != 0 {
		t.Fatalf("Len after unsub2 = %d want 0", b.Len())
	}
}

func TestServeJobSSETerminalAndStreaming(t *testing.T) {
	isTerm := func(e testJobEvent) bool { return e.Status != "running" }

	// Case 1: Initial event is already terminal; emits one frame and closes immediately.
	termRec := httptest.NewRecorder()
	termReq := httptest.NewRequest(http.MethodGet, "/events", nil)
	b1 := dashboard.NewJobBroadcaster[testJobEvent]()
	dashboard.ServeJobSSE(termRec, termReq, testJobEvent{Status: "done", Done: 5}, isTerm, b1)
	if termRec.Code != http.StatusOK {
		t.Fatalf("terminal status = %d want 200", termRec.Code)
	}
	if ct := termRec.Header().Get("Content-Type"); !strings.Contains(ct, "text/event-stream") {
		t.Fatalf("Content-Type = %q", ct)
	}
	if !strings.Contains(termRec.Body.String(), `"status":"done"`) {
		t.Fatalf("terminal body missing event: %q", termRec.Body.String())
	}

	// Case 2: Initial event is running; streams live events until terminal event arrives.
	b2 := dashboard.NewJobBroadcaster[testJobEvent]()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		dashboard.ServeJobSSE(w, r, testJobEvent{Status: "running", Done: 0}, isTerm, b2)
	}))
	defer ts.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, ts.URL, nil)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	resp, err := ts.Client().Do(req)
	if err != nil {
		t.Fatalf("GET SSE: %v", err)
	}
	defer resp.Body.Close()

	go func() {
		time.Sleep(40 * time.Millisecond)
		b2.Broadcast(testJobEvent{Status: "running", Done: 1})
		time.Sleep(20 * time.Millisecond)
		b2.Broadcast(testJobEvent{Status: "done", Done: 2})
	}()

	var events []testJobEvent
	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "data: ") {
			var ev testJobEvent
			if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &ev); err != nil {
				t.Fatalf("unmarshal SSE data: %v", err)
			}
			events = append(events, ev)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("SSE scanner err: %v", err)
	}
	if len(events) < 2 || events[len(events)-1].Status != "done" || events[len(events)-1].Done != 2 {
		t.Fatalf("unexpected SSE events: %+v", events)
	}
}
