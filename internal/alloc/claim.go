package alloc

import "elevatorcontrol/internal/model"

func (a *Allocator) BestFor(req model.HallCall) (model.CabinSnapshot, bool) {
	cands := a.Candidates()
	if len(cands) == 0 {
		return model.CabinSnapshot{}, false
	}
	return pickBest(cands, req.Floor, req.Direction)
}
