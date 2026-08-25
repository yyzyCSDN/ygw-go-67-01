package alloc_test

import (
	"fmt"
	"sync"
	"testing"

	"elevatorcontrol/internal/alloc"
	"elevatorcontrol/internal/cabin"
	"elevatorcontrol/internal/call"
	"elevatorcontrol/internal/model"
	"elevatorcontrol/internal/rescue"
)

func TestAllocSkipsFullCabin(t *testing.T) {
	fmt.Println(t.Name())
	calls := call.NewRegistry()
	cabins := cabin.NewRegistry(8, 20, 1, 2)
	rm := rescue.New(cabins)
	al := alloc.New(calls, cabins, rm)
	cab2 := cabins.Get(2)
	if err := cab2.Move(9); err != nil {
		t.Fatalf("move: %v", err)
	}
	cabins.UpdateCache(2)
	if err := cab2.Board(8); err != nil {
		t.Fatalf("board: %v", err)
	}
	stop := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-stop:
				return
			default:
				cabins.UpdateCache(1)
			}
		}
	}()
	req := model.HallCall{Floor: 10, Direction: model.DirUp}
	chosen := 0
	for i := 0; i < 50; i++ {
		if id, ok := al.Choose(req); ok {
			chosen = id
			if id == 2 {
				close(stop)
				wg.Wait()
				t.Fatalf("full cabin 2 was chosen")
			}
		}
	}
	close(stop)
	wg.Wait()
	if chosen == 0 {
		t.Fatal("no cabin chosen")
	}
	if chosen != 1 {
		t.Fatalf("chosen = %d, want 1", chosen)
	}
}
