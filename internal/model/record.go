package model

import "time"

type JourneyRecord struct {
	Cabin      int
	From       int
	To         int
	Direction  Direction
	Stops      []int
	StartedAt  time.Time
	FinishedAt time.Time
	Distance   int
}

type Diagnostics struct {
	Cabin     int
	State     CabinState
	Rescue    RescueState
	Interlock string
	StopCount int
	Plan      []int
	Records   []StopRecord
	Version   int64
}

type SystemReport struct {
	GeneratedAt time.Time
	Cabins      int
	Floors      int
	Calls       int
	Served      int
	Alarms      int
	Rescues     int
}
