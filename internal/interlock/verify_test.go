package interlock_test

import (
	"testing"

	"elevatorcontrol/internal/cabin"
	"elevatorcontrol/internal/interlock"
	"elevatorcontrol/internal/model"
)

func TestInterlockErrorNotSwallowed(t *testing.T) {
	ix := interlock.New(20)
	segment := ix.SegmentFor(5)
	if err := ix.Acquire(1, segment); err != nil {
		t.Fatalf("first acquire: %v", err)
	}
	cabins := cabin.NewRegistry(8, 20, 2)
	cb := cabins.Get(2)
	if err := cb.SetState(model.CabinRunning); err != nil {
		t.Fatalf("state: %v", err)
	}
	err := cb.EnterSegment(ix, segment)
	if err == nil {
		t.Fatal("second cabin entered occupied segment without error")
	}
	if owner := ix.Occupant(segment); owner != 1 {
		t.Fatalf("occupant = %d, want 1", owner)
	}
}
