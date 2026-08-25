package cabin

import (
	"errors"

	"elevatorcontrol/internal/model"
)

func (c *Cabin) ApplySequence(plan []int) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	next := make([]int, 0, len(plan))
	for _, floor := range plan {
		if floor < 1 || floor > c.maxFloor {
			return errors.New("plan floor out of range")
		}
		if !hasFloor(next, floor) {
			next = append(next, floor)
		}
	}
	c.plan = next
	c.seq++
	c.version++
	return nil
}

func (c *Cabin) ApplySnapshot(snap model.CabinSnapshot) error {
    c.mu.Lock()
    defer c.mu.Unlock()
    if len(snap.Stops) > 0 && snap.Stops[0] < 1 {
        return errors.New("invalid stop floor")
    }
    c.stops = append([]int(nil), snap.Stops...)
    c.plan = append([]int(nil), snap.Stops...)
    c.version++
    return nil
}
