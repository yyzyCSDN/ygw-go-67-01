package dispatch

import (
	"testing"

	"elevatorcontrol/internal/alloc"
	"elevatorcontrol/internal/cabin"
	"elevatorcontrol/internal/call"
	"elevatorcontrol/internal/hall"
	"elevatorcontrol/internal/model"
)

func containsStop(stops []int, f int) bool {
	for _, s := range stops {
		if s == f {
			return true
		}
	}
	return false
}

// Regression: an up-hall-call dispatched to a cabin must keep its
// just-registered stop after the snapshot write-back, in both the live cabin
// state and the registry cache. This guards against the dispatch write-back
// using a pre-dispatch (stale) snapshot that overwrites the new stop.
func TestDispatchKeepsNewStopAfterWriteBack(t *testing.T) {
	calls := call.NewRegistry()
	cabins := cabin.NewRegistry(8, 20, 3)
	panel := hall.NewPanel()
	al := alloc.New(calls, cabins, nil)
	d := New(calls, cabins, panel, al)

	item := calls.Register(5, model.DirUp)
	id, ok := d.Dispatch(item.ID)
	if !ok {
		t.Fatalf("dispatch returned false")
	}
	if id != 3 {
		t.Fatalf("expected cabin 3, got %d", id)
	}

	live, _ := cabins.Current(3)
	if !containsStop(live.Stops, 5) {
		t.Fatalf("live stops lost floor 5 after write-back: %v", live.Stops)
	}

	cached, _ := cabins.Cached(3)
	if !containsStop(cached.Stops, 5) {
		t.Fatalf("cached stops lost floor 5 after write-back: %v", cached.Stops)
	}
}
