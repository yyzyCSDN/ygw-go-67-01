package dispatch_test

import (
	"reflect"
	"testing"

	"elevatorcontrol/internal/alloc"
	"elevatorcontrol/internal/cabin"
	"elevatorcontrol/internal/call"
	"elevatorcontrol/internal/dispatch"
	"elevatorcontrol/internal/hall"
	"elevatorcontrol/internal/model"
	"elevatorcontrol/internal/rescue"
)

func TestResequencedStopRedispatched(t *testing.T) {
	calls := call.NewRegistry()
	cabins := cabin.NewRegistry(8, 20, 1)
	rm := rescue.New(cabins)
	al := alloc.New(calls, cabins, rm)
	panel := hall.NewPanel()
	dp := dispatch.New(calls, cabins, panel, al)
	cb := cabins.Get(1)
	if err := cb.Move(4); err != nil {
		t.Fatalf("move: %v", err)
	}
	cb.SetDirection(model.DirUp)
	if err := cb.AddStop(12); err != nil {
		t.Fatalf("add stop: %v", err)
	}
	if err := cabins.ApplySequence(1, []int{12}); err != nil {
		t.Fatalf("apply sequence: %v", err)
	}
	item := calls.Register(8, model.DirUp)
	cabinID, ok := dp.Dispatch(item.ID)
	if !ok {
		t.Fatal("dispatch failed")
	}
	plan := cabins.Get(cabinID).Plan()
	want := []int{8, 12}
	if !reflect.DeepEqual(plan, want) {
		t.Fatalf("plan = %v, want %v", plan, want)
	}
}
