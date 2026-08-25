package alloc

import (
	"sync"
	"testing"

	"elevatorcontrol/internal/cabin"
	"elevatorcontrol/internal/call"
	"elevatorcontrol/internal/model"
	"elevatorcontrol/internal/rescue"
)

// TestAssignNextEmptyQueueNoPanic guards the group-control idle path. At night,
// when no hall calls are registered, the engine tick calls AssignNext on an
// empty queue. The head fetch must return an explicit empty result instead of
// dereferencing a missing head and panicking.
func TestAssignNextEmptyQueueNoPanic(t *testing.T) {
	calls := call.NewRegistry()
	cabins := cabin.NewRegistry(8, 20, 1, 2, 3, 4)
	al := New(calls, cabins, rescue.New(cabins))

	// Empty queue: must report "nothing to assign", never panic.
	for i := 0; i < 100; i++ {
		if cabinID, ok := al.AssignNext(); ok {
			t.Fatalf("empty queue assigned to cabin %d", cabinID)
		}
	}

	// A pending call that no cabin can serve still leaves the queue head
	// fetch safe: AssignNext returns false rather than panicking.
	calls.Register(5, model.DirUp)
	for i := 0; i < 100; i++ {
		al.AssignNext()
	}
}

// TestAssignNextConcurrentIdleNoPanic mirrors the live engine: the idle tick
// runs AssignNext while HTTP readers snapshot the registry.
func TestAssignNextConcurrentIdleNoPanic(t *testing.T) {
	calls := call.NewRegistry()
	cabins := cabin.NewRegistry(8, 20, 1, 2, 3, 4)
	al := New(calls, cabins, rescue.New(cabins))

	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 2000; i++ {
				al.AssignNext()
				_ = calls.Snapshot()
				_ = calls.Count()
			}
		}()
	}
	wg.Wait()
}
