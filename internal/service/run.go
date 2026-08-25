package service

import (
	"errors"

	"elevatorcontrol/internal/model"
)

func (e *Engine) stepCabin(id int) error {
	snap, ok := e.cabins.Current(id)
	if !ok {
		return errors.New("cabin missing")
	}
	if snap.Rescuing {
		return nil
	}
	switch snap.State {
	case model.CabinIdle:
		next, has := e.cabins.Get(id).NextStop(snap.Floor, snap.Direction)
		if !has {
			return nil
		}
		dir := model.DirUp
		if next < snap.Floor {
			dir = model.DirDown
		}
		e.cabins.Get(id).SetDirection(dir)
		_ = e.cabins.Get(id).SetState(model.CabinRunning)
		return nil
	case model.CabinRunning:
		snap, _ = e.cabins.Current(id)
		next, _ := e.cabins.Get(id).NextStop(snap.Floor, snap.Direction)
		segment := e.interlock.SegmentFor(snap.Floor)
		if err := e.cabins.Get(id).EnterSegment(e.interlock, segment); err != nil {
			_ = e.cabins.Get(id).SetState(model.CabinStopping)
			return err
		}
		if next == snap.Floor {
			_ = e.cabins.Get(id).SetState(model.CabinStopping)
			return nil
		}
		target := snap.Floor - 1
		if snap.Direction == model.DirUp {
			target = model.Min(snap.Floor+1, e.cfg.Floors)
		} else {
			target = model.Max(snap.Floor-1, 1)
		}
		_ = e.cabins.Get(id).Move(target)
		return nil
	case model.CabinStopping:
		return e.cabins.Get(id).SetState(model.CabinDoorOpening)
	case model.CabinDoorOpening:
		e.hall.SetDoor(snap.Floor, "opening")
		return e.cabins.Get(id).DoorCycle(e.cfg.DataDir)
	case model.CabinDoorClosing:
		snap, _ = e.cabins.Current(id)
		_ = e.serveFloor(id, snap.Floor)
		return e.cabins.Get(id).SetState(model.CabinIdle)
	}
	return nil
}

func (e *Engine) serveFloor(id int, floor int) error {
	calls := e.calls.Snapshot()
	for i := range calls {
		c := &calls[i]
		if c.State == model.CallServing && c.Floor == floor {
			if e.calls.Complete(c.ID) {
				e.stats.AddServed()
				e.hall.Release(floor, c.Direction)
			}
		}
	}
	cab := e.cabins.Get(id)
	if !cab.IsFull() {
		_ = cab.Board(1)
	}
	_ = cab.Unload(1)
	// Refresh the registry cache after load changes so any consumer that reads
	// cached snapshots (e.g. CachedCabins) sees the current load rather than a
	// stale pre-boarding value. This keeps a cabin that just filled up from
	// being advertised as still having capacity.
	e.cabins.UpdateCache(id)
	segment := e.interlock.SegmentFor(floor)
	e.interlock.Release(id, segment)
	cab.RemoveStop(floor)
	return nil
}
