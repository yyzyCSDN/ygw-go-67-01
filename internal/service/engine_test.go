package service

import (
	"os"
	"path/filepath"
	"testing"

	"elevatorcontrol/internal/config"
	"elevatorcontrol/internal/model"
)

// newEngine builds a small engine (4 cabins, 20 floors) using a temp data dir
// so the door cycle file writes don't collide with the real ./data directory.
func newEngine(t *testing.T) *Engine {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "data")
	cfg := config.Default()
	cfg.DataDir = dir
	cfg.TravelPer = 0 // make the cabin advance one floor per Step() tick
	cfg.Floors = 20
	cfg.Cabins = 4
	e, err := New(cfg)
	if err != nil {
		t.Fatalf("engine: %v", err)
	}
	return e
}

// TestQueuedDispatchStopsAtTargetFloor reproduces the over-station bug end to
// end. A hall call is registered and dispatched; previously the auto-dispatch
// (alloc.AssignNext, driven by Step) only Claimed the call and never wrote the
// target floor into the cabin's stop table, so the cabin over-stationed the
// requested floor and the passenger waited in vain. After the fix, stepping the
// engine must drive the chosen cabin to the requested floor and stop there.
func TestQueuedDispatchStopsAtTargetFloor(t *testing.T) {
	e := newEngine(t)
	t.Cleanup(func() { _ = os.RemoveAll(e.cfg.DataDir) })

	const target = 7
	cabinID, ok := e.Dispatch(target, model.DirUp)
	if !ok {
		t.Fatalf("Dispatch returned no cabin; call should be immediately assignable with 4 idle cabins")
	}

	// The dispatched cabin must already carry the target floor in its stop table.
	snap, _ := e.cabins.Current(cabinID)
	if !containsFloor(snap.Stops, target) {
		t.Fatalf("dispatch did not write target floor %d into stops: %v", target, snap.Stops)
	}

	// Step the engine until the cabin reaches the target floor and opens its
	// doors, or we give up after enough ticks. Before the fix the cabin would
	// never register target as a stop, so it would blow past floor 7.
	reached := false
	for i := 0; i < 200; i++ {
		_ = e.Step()
		s, _ := e.cabins.Current(cabinID)
		if s.Floor == target && (s.State == model.CabinDoorOpening || s.State == model.CabinStopping) {
			reached = true
			break
		}
		// If the cabin passed the target floor while running upward, that is the
		// over-station bug: it should have transitioned to Stopping at target.
		if s.State == model.CabinRunning && s.Floor > target {
			t.Fatalf("cabin %d over-stationed target floor %d (now at %d, stops=%v)",
				cabinID, target, s.Floor, s.Stops)
		}
	}
	if !reached {
		s, _ := e.cabins.Current(cabinID)
		t.Fatalf("cabin %d never stopped at target floor %d (final floor=%d state=%v stops=%v)",
			cabinID, target, s.Floor, s.State, s.Stops)
	}
}

// TestQueuedCallAutoDispatchedStopsAtTarget exercises the pure auto-dispatch
// path: a call is registered but not dispatched directly, so it stays pending
// until the engine tick's AssignNext drains it. This is the path that was
// broken (alloc.AssignNext only Claimed, never wrote the stop table).
func TestQueuedCallAutoDispatchedStopsAtTarget(t *testing.T) {
	e := newEngine(t)
	t.Cleanup(func() { _ = os.RemoveAll(e.cfg.DataDir) })

	const target = 9
	// Register directly on the registry so the call is NOT dispatched yet; the
	// engine tick's AssignNext must pick it up.
	item := e.calls.Register(target, model.DirUp)

	// Step until the pending call is claimed by some cabin (auto-dispatched).
	var cabinID int
	for i := 0; i < 5; i++ {
		_ = e.Step()
		got, ok := e.calls.Get(item.ID)
		if !ok {
			t.Fatalf("registered call disappeared")
		}
		if got.Cabin != 0 {
			cabinID = got.Cabin
			break
		}
	}
	if cabinID == 0 {
		t.Fatalf("auto-dispatch never claimed the queued call")
	}

	// The auto-dispatched cabin must carry the target floor in its stop table.
	snap, _ := e.cabins.Current(cabinID)
	if !containsFloor(snap.Stops, target) {
		t.Fatalf("auto-dispatch did not write target floor %d into stops: %v", target, snap.Stops)
	}

	// And the call must have advanced to Serving so serveFloor can complete it.
	got, _ := e.calls.Get(item.ID)
	if got.State != model.CallServing {
		t.Fatalf("auto-dispatched call state = %v, want serving", got.State)
	}

	// Drive the cabin to the target floor and confirm it stops there.
	for i := 0; i < 200; i++ {
		_ = e.Step()
		s, _ := e.cabins.Current(cabinID)
		if s.Floor == target && (s.State == model.CabinDoorOpening || s.State == model.CabinStopping) {
			return // success
		}
		if s.State == model.CabinRunning && s.Floor > target {
			t.Fatalf("cabin %d over-stationed target floor %d (now at %d, stops=%v)",
				cabinID, target, s.Floor, s.Stops)
		}
	}
	s, _ := e.cabins.Current(cabinID)
	t.Fatalf("cabin %d never stopped at target floor %d (final floor=%d state=%v stops=%v)",
		cabinID, target, s.Floor, s.State, s.Stops)
}

func containsFloor(stops []int, floor int) bool {
	for _, f := range stops {
		if f == floor {
			return true
		}
	}
	return false
}
