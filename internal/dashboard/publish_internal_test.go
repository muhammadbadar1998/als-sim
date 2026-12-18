package dashboard

import (
	"encoding/json"
	"testing"

	"github.com/muhammadbadar1998/als-sim/internal/bio"
	"github.com/muhammadbadar1998/als-sim/internal/engine"
)

func TestPublishCoalescesKymoBurst(t *testing.T) {
	cfg := engine.DefaultConfig(1)
	cfg.StartPlaying = false
	runner, err := engine.NewRunner(bio.New(), cfg)
	if err != nil {
		t.Fatalf("runner: %v", err)
	}
	srv := New(runner, Config{WorkDir: t.TempDir(), DataDir: t.TempDir()})
	ch := srv.hub.Subscribe()
	defer srv.hub.Unsubscribe(ch)

	// Drain initial state if any and advance 200 ticks (10 kymograph frames at 20 ticks/frame).
	runner.StepTicks(200)
	srv.publish()

	var kymoSteps []int64
	for len(ch) > 0 {
		ev := <-ch
		if ev.Name != "kymo" {
			continue
		}
		var frame engine.KymoFrame
		if err := json.Unmarshal(ev.Data, &frame); err != nil {
			t.Fatalf("unmarshal kymo: %v", err)
		}
		kymoSteps = append(kymoSteps, frame.Step)
	}
	if len(kymoSteps) == 0 {
		t.Fatal("expected at least 1 kymo event after 200 ticks")
	}
	if len(kymoSteps) > 2 {
		t.Fatalf("expected coalesced <= 2 kymo events on burst, got %d (%v)", len(kymoSteps), kymoSteps)
	}
	wantLast := int64(200)
	if kymoSteps[len(kymoSteps)-1] != wantLast {
		t.Fatalf("last coalesced kymo step: got %d want %d", kymoSteps[len(kymoSteps)-1], wantLast)
	}
}
