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
	// 拒绝陈旧快照：快照版本早于当前版本，说明它在最近的停靠变更
	// （如 AddStop 登记/移除停靠层）之前就被取出。直接回写会把刚更新的
	// 停靠表覆盖回旧状态，导致轿厢到站不停、乘客白等。
	if snap.Version < c.version {
		return errors.New("stale snapshot")
	}
	if len(snap.Stops) > 0 && snap.Stops[0] < 1 {
		return errors.New("invalid stop floor")
	}
	c.stops = append([]int(nil), snap.Stops...)
	c.plan = append([]int(nil), snap.Stops...)
	c.version++
	return nil
}
