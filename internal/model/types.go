package model

import "time"

type Direction int

const (
	DirIdle Direction = iota
	DirUp
	DirDown
)

func (d Direction) String() string {
	switch d {
	case DirUp:
		return "up"
	case DirDown:
		return "down"
	default:
		return "idle"
	}
}

type CallState int

const (
	CallPending CallState = iota
	CallAssigned
	CallServing
	CallServed
)

func (s CallState) String() string {
	switch s {
	case CallAssigned:
		return "assigned"
	case CallServing:
		return "serving"
	case CallServed:
		return "served"
	default:
		return "pending"
	}
}

type CabinState int

const (
	CabinIdle CabinState = iota
	CabinRunning
	CabinStopping
	CabinDoorOpening
	CabinDoorClosing
)

func (s CabinState) String() string {
	switch s {
	case CabinRunning:
		return "running"
	case CabinStopping:
		return "stopping"
	case CabinDoorOpening:
		return "door-opening"
	case CabinDoorClosing:
		return "door-closing"
	default:
		return "idle"
	}
}

type RescueState int

const (
	RescueMonitoring RescueState = iota
	RescueAlarmed
	RescueRescuing
	RescueRestored
)

func (s RescueState) String() string {
	switch s {
	case RescueAlarmed:
		return "alarmed"
	case RescueRescuing:
		return "rescuing"
	case RescueRestored:
		return "restored"
	default:
		return "monitoring"
	}
}

type HallCall struct {
	ID        int
	Floor     int
	Direction Direction
	State     CallState
	Cabin     int
	Seq       int64
	CreatedAt time.Time
}

type StopRecord struct {
	Floor int
	Seq   int64
}

type CabinSnapshot struct {
	ID        int
	Floor     int
	Direction Direction
	State     CabinState
	Load      int
	Capacity  int
	Stops     []int
	Rescuing  bool
	Version   int64
	UpdatedAt time.Time
}
