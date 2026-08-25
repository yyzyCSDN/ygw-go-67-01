package alloc

import (
	"testing"

	"elevatorcontrol/internal/cabin"
	"elevatorcontrol/internal/call"
	"elevatorcontrol/internal/model"
	"elevatorcontrol/internal/rescue"
)

// TestFullCabinExcludedFromCandidates guards against the regression where the
// allocator read a stale cached load and selected a cabin that had just become
// full. The cabin must drop out of the candidate set the instant it reaches
// capacity, even when the registry cache has not yet been refreshed.
func TestFullCabinExcludedFromCandidates(t *testing.T) {
	const capacity = 2
	const floors = 10
	calls := call.NewRegistry()
	cabins := cabin.NewRegistry(capacity, floors, 1, 2)
	rm := rescue.New(cabins)
	a := New(calls, cabins, rm)

	// Fill cabin 1 to capacity. Board() updates live load and bumps the
	// version, but does NOT touch the registry cache — reproducing the
	// original staleness window.
	c1 := cabins.Get(1)
	for i := 0; i < capacity; i++ {
		if err := c1.Board(1); err != nil {
			t.Fatalf("board cabin 1: %v", err)
		}
	}
	// Leave the cache deliberately stale: do not call cabins.UpdateCache(1).

	cands := a.Candidates()
	for _, c := range cands {
		if c.ID == 1 {
			t.Fatalf("full cabin 1 should not be a candidate; got %+v", c)
		}
	}

	// A hall call must not be assigned to the full cabin, even though cabin 1
	// is on floor 1 (closest) and the call is for floor 1 up.
	callItem := calls.Register(1, model.DirUp)
	choice, ok := a.Choose(*callItem)
	if !ok {
		t.Fatalf("expected an available cabin, got none")
	}
	if choice == 1 {
		t.Fatalf("full cabin 1 must not be chosen; got %d", choice)
	}

	// Free up capacity: cabin 1 must return to the candidate set.
	if err := c1.Unload(1); err != nil {
		t.Fatalf("unload cabin 1: %v", err)
	}
	found := false
	for _, c := range a.Candidates() {
		if c.ID == 1 {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("cabin 1 should be a candidate again after freeing load")
	}
}
