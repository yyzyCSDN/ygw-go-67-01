package dispatch

import (
	"time"

	"elevatorcontrol/internal/cabin"
	"elevatorcontrol/internal/model"
)

func EstimateStops(plan []int, from int, dir model.Direction) int {
	if len(plan) == 0 {
		return 0
	}
	count := 0
	for _, stop := range plan {
		if dir == model.DirUp && stop >= from {
			count++
		} else if dir == model.DirDown && stop <= from {
			count++
		} else if dir == model.DirIdle {
			count++
		}
	}
	return count
}

func EstimateArrival(reg *cabin.Registry, cabinID int, target int, perFloor time.Duration) (time.Duration, bool) {
	snap, ok := reg.Current(cabinID)
	if !ok {
		return 0, false
	}
	stops := EstimateStops(snap.Stops, snap.Floor, snap.Direction)
	delta := target - snap.Floor
	if delta < 0 {
		delta = -delta
	}
	delay := time.Duration(stops) * perFloor * 2
	return time.Duration(delta)*perFloor + delay, true
}
