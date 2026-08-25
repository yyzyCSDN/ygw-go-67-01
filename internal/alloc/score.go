package alloc

import "elevatorcontrol/internal/model"

func distance(snap model.CabinSnapshot, floor int) int {
	delta := snap.Floor - floor
	if delta < 0 {
		return -delta
	}
	return delta
}

func directionPenalty(snap model.CabinSnapshot, floor int, dir model.Direction) int {
	if snap.Direction == model.DirIdle {
		return 0
	}
	if snap.Direction == dir {
		return 0
	}
	if dir == model.DirUp && snap.Floor < floor {
		return 0
	}
	if dir == model.DirDown && snap.Floor > floor {
		return 0
	}
	return 12
}

func score(snap model.CabinSnapshot, floor int, dir model.Direction) int {
	return distance(snap, floor) + directionPenalty(snap, floor, dir)
}

func pickBest(cands []model.CabinSnapshot, floor int, dir model.Direction) (model.CabinSnapshot, bool) {
	if len(cands) == 0 {
		return model.CabinSnapshot{}, false
	}
	best := cands[0]
	bestScore := score(best, floor, dir)
	for _, cand := range cands[1:] {
		cur := score(cand, floor, dir)
		if cur < bestScore || (cur == bestScore && cand.ID < best.ID) {
			best = cand
			bestScore = cur
		}
	}
	return best, true
}
