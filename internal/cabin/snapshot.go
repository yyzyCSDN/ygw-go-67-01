package cabin

import (
	"errors"

	"elevatorcontrol/internal/model"
)

func (c *Cabin) ApplySequence(plan []int) error {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.seq++
    return nil
}
func (c *Cabin) ApplySnapshot(snap model.CabinSnapshot) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if snap.Version > 0 && snap.Version < c.version {
		return errors.New("stale snapshot")
	}
	if snap.Floor < 1 || snap.Floor > c.maxFloor {
		return errors.New("snapshot floor out of range")
	}
	merged := append([]int(nil), c.stops...)
	for _, floor := range snap.Stops {
		if floor < 1 || floor > c.maxFloor {
			return errors.New("snapshot stop out of range")
		}
		if !hasFloor(merged, floor) {
			merged = insertSorted(merged, floor)
		}
	}
	c.stops = merged
	c.version++
	return nil
}
