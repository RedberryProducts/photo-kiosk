package deploy

import (
	"testing"
	"time"
)

func TestOnlyOneDeployRunsAtATime(t *testing.T) {
	if err := start(t.Context(), "sleep", "0.3"); err != nil {
		t.Fatal(err)
	}
	if err := start(t.Context(), "true"); err == nil {
		t.Error("a second deploy started while the first was running")
	}

	for deadline := time.Now().Add(5 * time.Second); running.Load(); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the first deploy never ended")
		}
	}
	if err := start(t.Context(), "/no/such/script"); err == nil {
		t.Error("a missing script started")
	}
	if running.Load() {
		t.Error("a deploy that never started blocks the next one")
	}
}
