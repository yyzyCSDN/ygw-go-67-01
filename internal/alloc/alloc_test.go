package alloc

import (
	"testing"

	"elevatorcontrol/internal/cabin"
	"elevatorcontrol/internal/call"
	"elevatorcontrol/internal/model"
	"elevatorcontrol/internal/rescue"
)

// TestRescuingCabinExcludedFromDispatch reproduces the trapped-passenger
// scenario: a cabin that has just entered rescue must not be assigned a new
// hall call by the group controller, otherwise the rescue flow is interrupted.
func TestRescuingCabinExcludedFromDispatch(t *testing.T) {
	cabins := cabin.NewRegistry(8, 10, 1, 2)
	calls := call.NewRegistry()
	rm := rescue.New(cabins)
	a := New(calls, cabins, rm)

	// Cabin 1 receives an alarm and the rescue flow is started. Before the
	// fix, Start() never synced the rescue state into the cabin, so the
	// allocator kept treating it as an available candidate.
	if err := rm.Alarm(1); err != nil {
		t.Fatalf("Alarm(1): %v", err)
	}
	if err := rm.Start(1); err != nil {
		t.Fatalf("Start(1): %v", err)
	}

	// The cabin must reflect that it is now rescuing: this is what the cabin
	// loop (run.go) and LevelFloor rely on to leave the trapped cabin alone.
	snap, ok := cabins.Current(1)
	if !ok {
		t.Fatalf("cabins.Current(1): missing")
	}
	if !snap.Rescuing {
		t.Fatalf("cabin 1 not marked rescuing after Start(); got %+v", snap)
	}
	if !rm.Active(1) {
		t.Fatalf("rescue.Manager.Active(1) = false, want true")
	}

	// Only cabin 2 must remain an available dispatch candidate.
	cands := a.Candidates()
	for _, c := range cands {
		if c.ID == 1 {
			t.Fatalf("rescuing cabin 1 returned as a dispatch candidate")
		}
	}

	// A new hall call must never be assigned to the rescuing cabin, regardless
	// of how favorable its position is. Force cabin 1 to the call floor and
	// keep cabin 2 far away so that, prior to the fix, cabin 1 would win.
	if err := cabins.Get(1).Move(5); err != nil {
		t.Fatalf("move cabin 1: %v", err)
	}
	if err := cabins.Get(2).Move(1); err != nil {
		t.Fatalf("move cabin 2: %v", err)
	}
	cabins.UpdateCache(1)
	cabins.UpdateCache(2)

	chosen, ok := a.Choose(model.HallCall{Floor: 5, Direction: model.DirUp})
	if !ok {
		t.Fatalf("Choose: no cabin available, want cabin 2")
	}
	if chosen == 1 {
		t.Fatalf("Choose assigned call to rescuing cabin 1; rescue would be interrupted")
	}
	if chosen != 2 {
		t.Fatalf("Choose picked cabin %d, want cabin 2", chosen)
	}
}

// TestRescuingCabinAvailableAgainAfterRestore ensures the cabin re-enters the
// dispatch pool once the rescue flow concludes, so the fix does not
// permanently sideline a cabin.
func TestRescuingCabinAvailableAgainAfterRestore(t *testing.T) {
	cabins := cabin.NewRegistry(8, 10, 1)
	calls := call.NewRegistry()
	rm := rescue.New(cabins)
	a := New(calls, cabins, rm)

	if err := rm.Alarm(1); err != nil {
		t.Fatalf("Alarm(1): %v", err)
	}
	if err := rm.Start(1); err != nil {
		t.Fatalf("Start(1): %v", err)
	}
	if cands := a.Candidates(); len(cands) != 0 {
		t.Fatalf("expected no candidates while rescuing, got %d", len(cands))
	}

	// The rescue state machine goes Rescuing -> Restored (Complete) ->
	// Monitoring (Restore). Complete requires the cabin to be leveled and to
	// carry trapped load, so board a passenger and level the cabin first.
	if err := cabins.Get(1).Board(1); err != nil {
		t.Fatalf("board passenger on cabin 1: %v", err)
	}
	if err := cabins.Get(1).SetState(model.CabinIdle); err != nil {
		t.Fatalf("set cabin 1 idle: %v", err)
	}
	if err := cabins.Get(1).Move(1); err != nil {
		t.Fatalf("move cabin 1: %v", err)
	}
	cabins.UpdateCache(1)
	if err := rm.Complete(1); err != nil {
		t.Fatalf("Complete(1): %v", err)
	}
	if err := rm.Restore(1); err != nil {
		t.Fatalf("Restore(1): %v", err)
	}

	cands := a.Candidates()
	if len(cands) != 1 || cands[0].ID != 1 {
		t.Fatalf("expected cabin 1 available again after restore, got %+v", cands)
	}
	if rm.Active(1) {
		t.Fatalf("rescue.Manager.Active(1) = true after restore, want false")
	}
}
