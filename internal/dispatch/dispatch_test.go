package dispatch

import (
	"testing"

	"elevatorcontrol/internal/alloc"
	"elevatorcontrol/internal/cabin"
	"elevatorcontrol/internal/call"
	"elevatorcontrol/internal/hall"
	"elevatorcontrol/internal/model"
	"elevatorcontrol/internal/rescue"
)

// newDispatcher builds a minimal dispatcher group with the given cabin ids parked
// at floor 1, so dispatch picks the closest idle cabin for an up hall call.
func newDispatcher(t *testing.T, cabinIDs ...int) (*Dispatcher, *call.Registry, *cabin.Registry) {
	t.Helper()
	calls := call.NewRegistry()
	cabins := cabin.NewRegistry(8, 20, cabinIDs...)
	rm := rescue.New(cabins)
	al := alloc.New(calls, cabins, rm)
	panel := hall.NewPanel()
	return New(calls, cabins, panel, al), calls, cabins
}

// TestDispatchWritesStopTable reproduces the over-station bug: dispatch used to
// only acknowledge the hall call (Claim/MarkServing/Announce) without writing the
// target floor into the cabin's stop table. The cabin then ran on its stale stops
// and over-stationed the requested floor. After the fix, a successful dispatch
// must immediately place the target floor into the chosen cabin's stops and plan.
func TestDispatchWritesStopTable(t *testing.T) {
	d, calls, cabins := newDispatcher(t, 1, 2, 3)

	// Register an up hall call at floor 5 and dispatch it. Cabin 3 is the
	// farthest from floor 5 only if others are closer; here all sit at floor 1,
	// so the winner is the lowest-id closest cabin. We only care that *some*
	// cabin receives the stop, matching the group-control announcement.
	c := calls.Register(5, model.DirUp)
	cabinID, ok := d.Dispatch(c.ID)
	if !ok {
		t.Fatalf("dispatch failed to assign call %d", c.ID)
	}

	snap, ok := cabins.Current(cabinID)
	if !ok {
		t.Fatalf("cabin %d missing after dispatch", cabinID)
	}

	if !contains(snap.Stops, 5) {
		t.Fatalf("dispatch did not write target floor into stops: got %v, want floor 5 present (cabin %d)", snap.Stops, cabinID)
	}

	// NextStop must also resolve the dispatched floor so the cabin actually stops
	// there on its next pass, rather than over-stationing it.
	next, has := cabins.Get(cabinID).NextStop(snap.Floor, snap.Direction)
	if !has {
		t.Fatalf("NextStop returned no stop after dispatch; stops=%v plan=%v", snap.Stops, cabins.Get(cabinID).Plan())
	}
	if next != 5 {
		t.Fatalf("NextStop = %d, want 5 (the dispatched floor); stops=%v", next, snap.Stops)
	}
}

// TestDispatchStopPersistsAcrossCache ensures the written stop survives a cache
// refresh, i.e. it landed in the real cabin state, not a transient value.
func TestDispatchStopPersistsAcrossCache(t *testing.T) {
	d, calls, cabins := newDispatcher(t, 1, 2, 3)

	c := calls.Register(8, model.DirUp)
	cabinID, ok := d.Dispatch(c.ID)
	if !ok {
		t.Fatalf("dispatch failed")
	}

	cabins.UpdateCache(cabinID)
	cached, _ := cabins.Cached(cabinID)
	if !contains(cached.Stops, 8) {
		t.Fatalf("cached stops missing target floor after refresh: got %v", cached.Stops)
	}
}

// TestAddStopInsertsIntoStopsAndPlan guards the cabin.AddStop no-op regression:
// AddStop previously bumped version without touching stops/plan, so even an
// explicit AddStop left the cabin running on stale tables.
func TestAddStopInsertsIntoStopsAndPlan(t *testing.T) {
	cabins := cabin.NewRegistry(8, 20, 1)
	cab := cabins.Get(1)

	if err := cab.AddStop(7); err != nil {
		t.Fatalf("AddStop(7) = %v", err)
	}
	if !contains(cab.Stops(), 7) {
		t.Fatalf("AddStop did not insert into stops: %v", cab.Stops())
	}
	if !contains(cab.Plan(), 7) {
		t.Fatalf("AddStop did not insert into plan: %v", cab.Plan())
	}

	// Adding an already-present floor must stay idempotent (no duplicate, no error).
	if err := cab.AddStop(7); err != nil {
		t.Fatalf("idempotent AddStop(7) = %v", err)
	}
	count := 0
	for _, f := range cab.Stops() {
		if f == 7 {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("AddStop duplicated floor 7: stops=%v", cab.Stops())
	}
}

// TestAddStopRejectsOutOfRangeFloor keeps the floor-bounds guarantee intact.
func TestAddStopRejectsOutOfRangeFloor(t *testing.T) {
	cabins := cabin.NewRegistry(8, 20, 1)
	cab := cabins.Get(1)
	for _, f := range []int{0, -1, 21, 100} {
		if err := cab.AddStop(f); err == nil {
			t.Fatalf("AddStop(%d) succeeded, want out-of-range error", f)
		}
	}
}

// TestAssignNextWritesStopTable reproduces the over-station bug on the
// auto-dispatch path. The engine tick drains queued pending hall calls via
// AssignNext; that path used to go through alloc.AssignNext, which only Claimed
// the call (and never wrote the target floor into the cabin's stop table, never
// advanced the call to Serving, never announced the hall). The cabin therefore
// ran on its stale stops and over-stationed the requested floor. After the fix,
// AssignNext routes through Dispatch and must place the target floor into the
// chosen cabin's stops and plan and advance the call to Serving.
func TestAssignNextWritesStopTable(t *testing.T) {
	d, calls, cabins := newDispatcher(t, 1, 2, 3)

	// Register an up hall call at floor 6 but leave it pending (do not call
	// Dispatch directly); AssignNext is what the engine tick uses to drain it.
	c := calls.Register(6, model.DirUp)

	cabinID, ok := d.AssignNext()
	if !ok {
		t.Fatalf("AssignNext failed to drain pending call %d", c.ID)
	}

	snap, ok := cabins.Current(cabinID)
	if !ok {
		t.Fatalf("cabin %d missing after AssignNext", cabinID)
	}
	if !contains(snap.Stops, 6) {
		t.Fatalf("AssignNext did not write target floor into stops: got %v, want floor 6 (cabin %d)", snap.Stops, cabinID)
	}

	// AssignNext must also advance the call to Serving so serveFloor can later
	// complete it; otherwise the cabin stops at the floor but the hall call and
	// light are never released.
	got, ok := calls.Get(c.ID)
	if !ok {
		t.Fatalf("call %d disappeared after AssignNext", c.ID)
	}
	if got.State != model.CallServing {
		t.Fatalf("call state = %v, want serving after AssignNext", got.State)
	}

	// NextStop must resolve the dispatched floor so the cabin actually stops
	// there on its next pass, rather than over-stationing it.
	next, has := cabins.Get(cabinID).NextStop(snap.Floor, snap.Direction)
	if !has || next != 6 {
		t.Fatalf("NextStop = (%d, %v), want (6, true); stops=%v plan=%v", next, has, snap.Stops, cabins.Get(cabinID).Plan())
	}
}

// TestAssignNextDrainsOldestFirst ensures AssignNext picks the oldest pending
// call (lowest Seq), so a queued call is not starved or reordered by a later
// one.
func TestAssignNextDrainsOldestFirst(t *testing.T) {
	d, calls, cabins := newDispatcher(t, 1, 2, 3)

	first := calls.Register(4, model.DirUp)
	second := calls.Register(9, model.DirUp)

	// First AssignNext must handle the oldest call (floor 4), not floor 9.
	cabinID, ok := d.AssignNext()
	if !ok {
		t.Fatalf("AssignNext failed")
	}
	snap, _ := cabins.Current(cabinID)
	if !contains(snap.Stops, first.Floor) {
		t.Fatalf("AssignNext did not serve oldest call first: stops=%v", snap.Stops)
	}
	if contains(snap.Stops, 9) {
		t.Fatalf("AssignNext leaked the later call into stops before its turn: %v", snap.Stops)
	}

	// The second call must still be pending and drain on the next AssignNext.
	if got, _ := calls.Get(second.ID); got.State != model.CallPending {
		t.Fatalf("second call should remain pending, got %v", got.State)
	}
}

func contains(stops []int, floor int) bool {
	for _, f := range stops {
		if f == floor {
			return true
		}
	}
	return false
}
