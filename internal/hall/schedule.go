package hall

import (
	"time"

	"elevatorcontrol/internal/model"
)

type Schedule struct {
	PeakStart time.Duration
	PeakEnd   time.Duration
}

func DefaultSchedule() Schedule {
	return Schedule{
		PeakStart: 7 * time.Hour,
		PeakEnd:   10 * time.Hour,
	}
}

func (s Schedule) IsPeak(now time.Time) bool {
	clock := time.Duration(now.Hour())*time.Hour + time.Duration(now.Minute())*time.Minute
	return clock >= s.PeakStart && clock < s.PeakEnd
}

func (s Schedule) Priority(floor int, dir model.Direction, peak bool) int {
	base := 1
	if peak {
		base = 3
	}
	if dir == model.DirUp && floor >= 10 {
		base += 2
	}
	if dir == model.DirDown && floor <= 5 {
		base += 2
	}
	return base
}
