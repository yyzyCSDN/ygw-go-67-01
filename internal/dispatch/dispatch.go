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
	if !d.calls.MarkServing(callID) {
		return 0, false
	}
	// Write the target floor into the cabin's stop table and plan immediately so
	// the cabin stops there on its next pass. Without this the dispatch only
	// acknowledges the hall call, and the cabin runs on its stale stops and
	// over-stations the requested floor.
	if err := d.cabins.Get(cabinID).AddStop(item.Floor); err != nil {
		return 0, false
	}
	d.hall.Announce(cabinID, item.Floor, item.Direction)
	return cabinID, true
}

// AssignNext drains the oldest pending hall call through the same write path as
// Dispatch. It is used by the engine tick to auto-dispatch calls that were
// queued (e.g. when no cabin was available at registration time). Routing the
// auto-dispatch through Dispatch guarantees the target floor is written into the
// cabin's stop table, the call advances to Serving, and the hall is announced —
// the same invariants as an explicit dispatch. Previously the auto-dispatch
// (alloc.AssignNext) only Claimed the call and returned, so the cabin ran on
// stale stops and over-stationed the requested floor.
func (d *Dispatcher) AssignNext() (int, bool) {
	item, ok := d.calls.Next()
	if !ok || item == nil {
		return 0, false
	}
	return d.Dispatch(item.ID)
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
