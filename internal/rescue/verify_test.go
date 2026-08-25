package rescue_test

import (
	"fmt"
	"testing"

	"elevatorcontrol/internal/alloc"
	"elevatorcontrol/internal/cabin"
	"elevatorcontrol/internal/call"
	"elevatorcontrol/internal/model"
	"elevatorcontrol/internal/rescue"
)

func TestRescueExcludesCabinFromAlloc(t *testing.T) {
	fmt.Println(t.Name())
	calls := call.NewRegistry()
	cabins := cabin.NewRegistry(8, 20, 1, 2)
	rm := rescue.New(cabins)
	al := alloc.New(calls, cabins, rm)
	if err := cabins.Get(2).Move(11); err != nil {
		t.Fatalf("move: %v", err)
	}
	if err := rm.Alarm(2); err != nil {
		t.Fatalf("alarm: %v", err)
	}
	done := make(chan struct{})
	go func() {
		_ = rm.Start(2)
		close(done)
	}()
	<-done
	if !rm.Active(2) {
		t.Fatal("rescue not active after start")
	}
	req := model.HallCall{Floor: 12, Direction: model.DirUp}
	for i := 0; i < 20; i++ {
		if id, ok := al.Choose(req); ok && id == 2 {
			t.Fatalf("rescuing cabin 2 was chosen")
		}
	}
	chosen, ok := al.Choose(req)
	if !ok {
		t.Fatal("no cabin chosen")
	}
	if chosen != 1 {
		t.Fatalf("chosen = %d, want 1", chosen)
	}
}
