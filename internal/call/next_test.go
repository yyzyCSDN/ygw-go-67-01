package call

import (
	"testing"

	"elevatorcontrol/internal/model"
)

// TestNextEmptyQueueReturnsExplicitEmpty is the direct regression for the
// overnight panic: Next must return an explicit empty result (nil, false) when
// the queue holds no pending calls, not a pointer the caller would
// dereference.
func TestNextEmptyQueueReturnsExplicitEmpty(t *testing.T) {
	r := NewRegistry()

	// Brand-new registry: no calls at all.
	if c, ok := r.Next(); ok {
		t.Fatalf("empty registry Next returned (%v, true), want (nil, false)", c)
	}

	// Calls that are not pending must not be treated as the queue head.
	// Register one call and advance it past pending so the queue is empty
	// again, then assert Next still reports an explicit empty result.
	c := r.Register(3, model.DirUp)
	if !r.Claim(c.ID, 1) {
		t.Fatal("claim failed")
	}
	if got, ok := r.Next(); ok {
		t.Fatalf("Next on non-pending-only queue returned (%v, true), want (nil, false)", got)
	}
}

// TestNextReturnsOldestPending confirms the non-empty path still yields the
// oldest pending call as the queue head.
func TestNextReturnsOldestPending(t *testing.T) {
	r := NewRegistry()
	first := r.Register(2, model.DirDown)
	r.Register(7, model.DirUp)

	got, ok := r.Next()
	if !ok {
		t.Fatal("Next returned false on a non-empty pending queue")
	}
	if got.ID != first.ID {
		t.Fatalf("Next returned call %d, want oldest pending %d", got.ID, first.ID)
	}
}
