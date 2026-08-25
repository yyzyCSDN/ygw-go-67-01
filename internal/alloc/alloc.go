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
	item, ok := a.calls.Get(callID)
	if !ok || item == nil {
		return false
	}
	// Delegate the pending→assigned transition to the registry, which
	// serializes it under its own lock. Two cabins that race to claim the
	// same call both read CallPending here, but only the first to take the
	// lock performs the transition; the second observes CallAssigned and
	// is rejected.
	return a.calls.Claim(callID, cabinID)
}
func (a *Allocator) AssignNext() (int, bool) {
	item, ok := a.calls.Next()
	if !ok || item == nil {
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
