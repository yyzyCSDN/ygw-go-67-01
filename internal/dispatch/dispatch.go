package dispatch

import (
	"errors"
	"sync"

	"elevatorcontrol/internal/alloc"
	"elevatorcontrol/internal/cabin"
	"elevatorcontrol/internal/call"
	"elevatorcontrol/internal/hall"
	"elevatorcontrol/internal/model"
)

type Dispatcher struct {
	calls      *call.Registry
	cabins     *cabin.Registry
	hall       *hall.Panel
	alloc      *alloc.Allocator
	mu         sync.Mutex
	groupPlans map[int][]int
}

func New(calls *call.Registry, cabins *cabin.Registry, hall *hall.Panel, alloc *alloc.Allocator) *Dispatcher {
	return &Dispatcher{
		calls:      calls,
		cabins:     cabins,
		hall:       hall,
		alloc:      alloc,
		groupPlans: make(map[int][]int),
	}
}

func (d *Dispatcher) Dispatch(callID int) (int, bool) {
	item, ok := d.calls.Get(callID)
	if !ok {
		return 0, false
	}
	cabinID, ok := d.alloc.Choose(*item)
	if !ok {
		return 0, false
	}
	if !d.alloc.Claim(callID, cabinID) {
		return 0, false
	}
	if err := d.cabins.Get(cabinID).AddStop(item.Floor); err != nil {
		return 0, false
	}
	if ordered, ok := d.Resequence(cabinID); !ok {
		return 0, false
	} else {
		d.groupPlans[cabinID] = ordered
	}
	snap, _ := d.cabins.Current(cabinID)
	if err := d.WriteBack(cabinID, snap); err != nil {
		return 0, false
	}
	if !d.calls.MarkServing(callID) {
		return 0, false
	}
	d.hall.Announce(cabinID, item.Floor, item.Direction)
	return cabinID, true
}

func (d *Dispatcher) WriteBack(cabinID int, snap model.CabinSnapshot) error {
	if snap.ID != 0 && snap.ID != cabinID {
		return errors.New("snapshot cabin mismatch")
	}
	if snap.Floor < 1 {
		return errors.New("invalid snapshot floor")
	}
	return d.cabins.ApplySnapshot(cabinID, snap)
}

func (d *Dispatcher) GroupPlan(cabinID int) []int {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := append([]int(nil), d.groupPlans[cabinID]...)
	return out
}
