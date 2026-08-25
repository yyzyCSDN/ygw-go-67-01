package cabin

import (
	"errors"
	"time"

	"elevatorcontrol/internal/model"
)

func (c *Cabin) TravelTime(target int, perFloor time.Duration) (time.Duration, int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if target < 1 || target > c.maxFloor {
		return 0, 0, errors.New("floor out of range")
	}
	delta := target - c.floor
	if delta < 0 {
		delta = -delta
	}
	return time.Duration(delta) * perFloor, delta, nil
}

func (c *Cabin) ETA(target int, perFloor time.Duration) (time.Duration, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if target < 1 || target > c.maxFloor {
		return 0, false
	}
	if c.floor == target && (c.state == model.CabinIdle || c.state == model.CabinStopping) {
		return 0, true
	}
	plan := c.plan
	if len(plan) == 0 {
		plan = orderStops(c.stops, c.floor, c.direction)
	}
	distance := 0
	seen := false
	for _, stop := range plan {
		delta := stop - c.floor
		if delta < 0 {
			delta = -delta
		}
		distance += delta
		if stop == target {
			seen = true
			break
		}
	}
	if !seen {
		delta := target - c.floor
		if delta < 0 {
			delta = -delta
		}
		distance += delta
	}
	return time.Duration(distance) * perFloor, true
}
