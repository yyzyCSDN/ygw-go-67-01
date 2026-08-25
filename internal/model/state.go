package model

func CabinCanMove(from, to CabinState) bool {
	switch from {
	case CabinIdle:
		return to == CabinRunning || to == CabinDoorOpening
	case CabinRunning:
		return to == CabinStopping || to == CabinIdle
	case CabinStopping:
		return to == CabinDoorOpening
	case CabinDoorOpening:
		return to == CabinDoorClosing
	case CabinDoorClosing:
		return to == CabinIdle || to == CabinRunning
	}
	return false
}

func CallCanTransition(from, to CallState) bool {
	if to < from {
		return false
	}
	if from == CallPending {
		return to == CallAssigned || to == CallServing || to == CallServed
	}
	if from == CallAssigned {
		return to == CallServing || to == CallServed
	}
	if from == CallServing {
		return to == CallServed
	}
	return false
}

func RescueCanTransition(from, to RescueState) bool {
	if from == RescueMonitoring {
		return to == RescueAlarmed
	}
	if from == RescueAlarmed {
		return to == RescueRescuing || to == RescueRestored || to == RescueMonitoring
	}
	if from == RescueRescuing {
		return to == RescueRestored || to == RescueAlarmed
	}
	if from == RescueRestored {
		return to == RescueMonitoring
	}
	return false
}

func Max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func Min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
