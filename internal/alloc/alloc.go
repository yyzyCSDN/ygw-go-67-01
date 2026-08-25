package alloc

import (
	"elevatorcontrol/internal/cabin"
	"elevatorcontrol/internal/call"
	"elevatorcontrol/internal/model"
	"elevatorcontrol/internal/rescue"
)

type Allocator struct {
	calls  *call.Registry
	cabins *cabin.Registry
	rescue *rescue.Manager
}

func New(calls *call.Registry, cabins *cabin.Registry, rescue *rescue.Manager) *Allocator {
	return &Allocator{calls: calls, cabins: cabins, rescue: rescue}
}

func (a *Allocator) available(snap model.CabinSnapshot) bool {
	if snap.Rescuing {
		return false
	}
	if snap.Load >= snap.Capacity {
		return false
	}
	if snap.State == model.CabinDoorOpening || snap.State == model.CabinDoorClosing {
		return false
	}
	return true
}

func (a *Allocator) Candidates() []model.CabinSnapshot {
	live := a.cabins.All()
	out := make([]model.CabinSnapshot, 0, len(live))
	for _, snap := range live {
		if a.available(snap) {
			out = append(out, snap)
		}
	}
	return out
}

func (a *Allocator) Choose(req model.HallCall) (int, bool) {
	cands := a.Candidates()
	if len(cands) == 0 {
		return 0, false
	}
	best, ok := pickBest(cands, req.Floor, req.Direction)
	if !ok {
		return 0, false
	}
	if a.rescue != nil && a.rescue.Active(best.ID) {
		return 0, false
	}
	return best.ID, true
}

func (a *Allocator) Claim(callID int, cabinID int) bool {
	return a.calls.Claim(callID, cabinID)
}

// AssignNext pulls the head of the pending-call queue and assigns it to the
// best available cabin. When the queue is empty Next reports an explicit
// empty result (ok == false); AssignNext propagates that as (0, false) instead
// of dereferencing a missing head, so the idle group-control tick no longer
// panics when there are no hall calls (e.g. overnight).
func (a *Allocator) AssignNext() (int, bool) {
	item, ok := a.calls.Next()
	if !ok {
		return 0, false
	}
	cabinID, ok := a.Choose(*item)
	if !ok {
		return 0, false
	}
	if !a.Claim(item.ID, cabinID) {
		return 0, false
	}
	return cabinID, true
}
