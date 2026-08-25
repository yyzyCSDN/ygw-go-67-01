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

func TestHallCallAssignedOnce(t *testing.T) {
	fmt.Println(t.Name())
	calls := call.NewRegistry()
	cabins := cabin.NewRegistry(8, 20, 1, 2, 3, 4)
	rm := rescue.New(cabins)
	al := alloc.New(calls, cabins, rm)
	item := calls.Register(6, model.DirUp)
	const workers = 8
	results := make([]bool, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			results[id] = al.Claim(item.ID, id+1)
		}(i)
	}
	wg.Wait()
	wins := 0
	for _, ok := range results {
		if ok {
			wins++
		}
	}
	if wins != 1 {
		t.Fatalf("claim wins = %d, want 1", wins)
	}
	after, ok := calls.Get(item.ID)
	if !ok {
		t.Fatal("call missing after claim")
	}
	if after.State != model.CallAssigned {
		t.Fatalf("call state = %v, want assigned", after.State)
	}
	if after.Cabin == 0 {
		t.Fatal("call has no assigned cabin")
	}
}
