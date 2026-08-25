package call_test

import (
	"fmt"
	"testing"

	"elevatorcontrol/internal/alloc"
	"elevatorcontrol/internal/cabin"
	"elevatorcontrol/internal/call"
	"elevatorcontrol/internal/rescue"
)

func TestEmptyCallQueueNoNilPanic(t *testing.T) {
	fmt.Println(t.Name())
	calls := call.NewRegistry()
	cabins := cabin.NewRegistry(8, 20, 1)
	rm := rescue.New(cabins)
	al := alloc.New(calls, cabins, rm)
	func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				t.Fatalf("panic on empty queue: %v", recovered)
			}
		}()
		if id, ok := al.AssignNext(); ok || id != 0 {
			t.Fatalf("AssignNext = (%d, %v), want (0, false)", id, ok)
		}
	}()
	if item, ok := calls.Next(); ok || item != nil {
		t.Fatalf("Next = (%v, %v), want (nil, false)", item, ok)
	}
}
