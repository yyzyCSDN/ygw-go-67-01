package call

import "elevatorcontrol/internal/model"

func PendingCalls(calls []model.HallCall) []model.HallCall {
	out := make([]model.HallCall, 0)
	for _, c := range calls {
		if c.State == model.CallPending {
			out = append(out, c)
		}
	}
	return out
}

func CallsAtFloor(calls []model.HallCall, floor int) []model.HallCall {
	out := make([]model.HallCall, 0)
	for _, c := range calls {
		if c.Floor == floor {
			out = append(out, c)
		}
	}
	return out
}

func CallsByDirection(calls []model.HallCall, dir model.Direction) []model.HallCall {
	out := make([]model.HallCall, 0)
	for _, c := range calls {
		if c.Direction == dir {
			out = append(out, c)
		}
	}
	return out
}

func HasActive(calls []model.HallCall, floor int, dir model.Direction) bool {
	for _, c := range calls {
		if c.Floor == floor && c.Direction == dir && c.State != model.CallServed {
			return true
		}
	}
	return false
}
