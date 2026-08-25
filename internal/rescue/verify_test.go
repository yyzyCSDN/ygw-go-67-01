package rescue_test

import (
	"testing"

	"elevatorcontrol/internal/cabin"
	"elevatorcontrol/internal/model"
	"elevatorcontrol/internal/rescue"
)

func TestRescueTimeoutNotSwallowed(t *testing.T) {
	cabins := cabin.NewRegistry(8, 20, 1)
	cb := cabins.Get(1)
	rm := rescue.New(cabins)
	if err := rm.Alarm(1); err != nil {
		t.Fatalf("alarm: %v", err)
	}
	if err := rm.Start(1); err != nil {
		t.Fatalf("start: %v", err)
	}
	if err := cb.Board(1); err != nil {
		t.Fatalf("board: %v", err)
	}
	if err := cb.SetState(model.CabinRunning); err != nil {
		t.Fatalf("state: %v", err)
	}
	err := rm.Complete(1)
	if err == nil {
		t.Fatal("rescue timeout error was swallowed")
	}
	if st := rm.State(1); st == model.RescueRestored {
		t.Fatal("rescue marked restored despite level failure")
	}
}
