package logging_test

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/muhammadbadar1998/als-sim/internal/logging"
)

func TestNewJSONProducesStructuredEvent(t *testing.T) {
	var buf bytes.Buffer
	logger := logging.New(&buf, "info", "json")
	logger.Info("hello", "component", "test", "event", "unit_event", "request_id", "abc")

	var event map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(buf.Bytes()), &event); err != nil {
		t.Fatalf("log line is not JSON: %v (%q)", err, buf.String())
	}
	if event["msg"] != "hello" || event["level"] != "INFO" {
		t.Fatalf("unexpected event: %+v", event)
	}
	if event["component"] != "test" || event["event"] != "unit_event" || event["request_id"] != "abc" {
		t.Fatalf("missing required fields: %+v", event)
	}
	if _, ok := event["ts"]; !ok {
		t.Fatalf("structured event missing ts field: %+v", event)
	}
}

func TestLevelFiltering(t *testing.T) {
	var buf bytes.Buffer
	logger := logging.New(&buf, "warn", "text")
	logger.Info("hidden")
	logger.Warn("shown", "err", "boom")
	out := buf.String()
	if strings.Contains(out, "hidden") {
		t.Fatalf("info leaked through warn level: %q", out)
	}
	if !strings.Contains(out, "shown") || !strings.Contains(out, "err=boom") {
		t.Fatalf("warn event missing: %q", out)
	}
}

func TestRequestIDContext(t *testing.T) {
	id := logging.NewRequestID()
	if len(id) != 16 {
		t.Fatalf("request id length: got %d want 16 (%q)", len(id), id)
	}
	ctx := logging.WithRequestID(context.Background(), id)
	if got := logging.RequestID(ctx); got != id {
		t.Fatalf("request id roundtrip: got %q want %q", got, id)
	}
	if got := logging.RequestID(context.Background()); got != "" {
		t.Fatalf("empty context should have no request id: %q", got)
	}
	if got := logging.RequestID(nil); got != "" {
		t.Fatalf("nil context should have no request id: %q", got)
	}
}

func TestParseLevel(t *testing.T) {
	cases := map[string]string{
		"debug":   "DEBUG",
		"INFO":    "INFO",
		"warning": "WARN",
		"error":   "ERROR",
		"other":   "INFO",
	}
	for in, want := range cases {
		if got := logging.ParseLevel(in).String(); got != want {
			t.Errorf("ParseLevel(%q): got %s want %s", in, got, want)
		}
	}
}
