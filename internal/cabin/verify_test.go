package cabin_test

import (
	"testing"

	"elevatorcontrol/internal/cabin"
	"elevatorcontrol/internal/model"
)

func TestDoorHandleClosed(t *testing.T) {
	dir := t.TempDir()
	reg := cabin.NewRegistry(8, 20, 1)
	cb := reg.Get(1)
	if err := cb.SetState(model.CabinDoorOpening); err != nil {
		t.Fatalf("door opening state: %v", err)
	}
	if err := cb.DoorCycle(dir); err != nil {
		t.Fatalf("first door cycle: %v", err)
	}
	if err := cb.DoorCycle(dir); err != nil {
		t.Fatalf("second door cycle: %v", err)
	}
	if got := cabin.OpenCount(); got != 0 {
		t.Fatalf("open door sessions = %d, want 0 (handle leak)", got)
	}
}
