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

// available reports whether a cabin may accept a new hall call right now.
// It reads the live snapshot (not the registry cache) so that a cabin that
// just reached full load is removed from the candidate set immediately,
// before the cache has been refreshed.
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

// Candidates returns the cabins eligible to take a new hall call.
//
// It reads live snapshots via All() rather than CachedAll(): the cache is only
// refreshed on explicit UpdateCache calls (e.g. during an HTTP cabins request),
// so a cabin that just became full would still appear light in the cache until
// the next refresh. That stale load let the dispatcher pick a full cabin,
// stranding passengers at peak. Reading live state makes a full cabin drop out
// of the candidate set the instant its load reaches capacity, and return once
// load frees up — matching the available() check above.
func (a *Allocator) Candidates() []model.CabinSnapshot {
	live := a.cabins.All()
	out := make([]model.CabinSnapshot, 0, len(live))
	for _, snap := range live {
		if !a.available(snap) {
			continue
		}
		out = append(out, snap)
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
