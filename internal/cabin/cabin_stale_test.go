package cabin

import "testing"

func containsStop(stops []int, f int) bool {
	for _, s := range stops {
		if s == f {
			return true
		}
	}
	return false
}

// A pre-mutation snapshot must be rejected by ApplySnapshot so that an
// accidental write-back can never overwrite a freshly registered stop
// (the root cause of the "cabin skips the assigned stop" bug).
func TestApplySnapshotRejectsStale(t *testing.T) {
	r := NewRegistry(8, 20, 1)

	before, _ := r.Current(1)
	if err := r.Get(1).AddStop(7); err != nil {
		t.Fatalf("AddStop: %v", err)
	}
	// `before` was captured before AddStop, so it lacks floor 7 and is stale.
	if err := r.ApplySnapshot(1, before); err == nil {
		t.Fatalf("ApplySnapshot accepted stale snapshot")
	}
	live, _ := r.Current(1)
	if !containsStop(live.Stops, 7) {
		t.Fatalf("stale write-back dropped floor 7: %v", live.Stops)
	}
}

// A current (non-stale) snapshot must still be accepted so legitimate
// write-backs keep working.
func TestApplySnapshotAcceptsCurrent(t *testing.T) {
	r := NewRegistry(8, 20, 1)

	if err := r.Get(1).AddStop(7); err != nil {
		t.Fatalf("AddStop: %v", err)
	}
	cur, _ := r.Current(1)
	if err := r.ApplySnapshot(1, cur); err != nil {
		t.Fatalf("ApplySnapshot rejected current snapshot: %v", err)
	}
	live, _ := r.Current(1)
	if !containsStop(live.Stops, 7) {
		t.Fatalf("current write-back dropped floor 7: %v", live.Stops)
	}
}
