package cabin

import "elevatorcontrol/internal/model"

func hasFloor(stops []int, floor int) bool {
	for _, f := range stops {
		if f == floor {
			return true
		}
	}
	return false
}

func insertSorted(stops []int, floor int) []int {
	pos := 0
	for pos < len(stops) && stops[pos] < floor {
		pos++
	}
	out := make([]int, 0, len(stops)+1)
	out = append(out, stops[:pos]...)
	out = append(out, floor)
	out = append(out, stops[pos:]...)
	return out
}

func removeFloor(stops []int, floor int) []int {
	out := make([]int, 0, len(stops))
	for _, f := range stops {
		if f != floor {
			out = append(out, f)
		}
	}
	return out
}

func insertPlanned(plan []int, floor int, current int, dir model.Direction) []int {
	if len(plan) == 0 {
		return []int{floor}
	}
	out := make([]int, 0, len(plan)+1)
	inserted := false
	if dir == model.DirUp {
		for _, f := range plan {
			if !inserted && f > floor {
				out = append(out, floor)
				inserted = true
			}
			out = append(out, f)
		}
	} else {
		for _, f := range plan {
			if !inserted && f < floor {
				out = append(out, floor)
				inserted = true
			}
			out = append(out, f)
		}
	}
	if !inserted {
		out = append(out, floor)
	}
	return out
}

func orderStops(stops []int, current int, dir model.Direction) []int {
	out := make([]int, 0, len(stops))
	if dir == model.DirDown {
		for i := len(stops) - 1; i >= 0; i-- {
			if stops[i] < current {
				out = append(out, stops[i])
			}
		}
		for _, f := range stops {
			if f >= current {
				out = append(out, f)
			}
		}
		return out
	}
	for _, f := range stops {
		if f > current {
			out = append(out, f)
		}
	}
	for _, f := range stops {
		if f <= current {
			out = append(out, f)
		}
	}
	return out
}
