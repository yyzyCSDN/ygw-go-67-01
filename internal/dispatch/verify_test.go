package dispatch_test

import (
	"fmt"
	"testing"

	"elevatorcontrol/internal/alloc"
	"elevatorcontrol/internal/cabin"
	"elevatorcontrol/internal/call"
	"elevatorcontrol/internal/dispatch"
	"elevatorcontrol/internal/hall"
	"elevatorcontrol/internal/model"
	"elevatorcontrol/internal/rescue"
)

func TestStopTableNotOverwrittenByStaleSnapshot(t *testing.T) {
	fmt.Println(t.Name())
	calls := call.NewRegistry()
	cabins := cabin.NewRegistry(8, 20, 1)
	rm := rescue.New(cabins)
	al := alloc.New(calls, cabins, rm)
	panel := hall.NewPanel()
	dp := dispatch.New(calls, cabins, panel, al)
	item := calls.Register(8, model.DirUp)
	cabinID, ok := dp.Dispatch(item.ID)
	if !ok {
		t.Fatal("dispatch failed")
	}
	stops := cabins.Get(cabinID).Stops()
	found := false
	for _, floor := range stops {
		if floor == 8 {
			found = true
		}
	}
	if !found {
		t.Fatalf("stop table overwritten by stale snapshot: %v", stops)
	}
}
