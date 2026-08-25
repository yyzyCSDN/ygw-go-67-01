package service

import (
	"sort"
	"time"

	"elevatorcontrol/internal/model"
)

func (e *Engine) SortedCabinIDs() []int {
	cabins := e.cabins.All()
	ids := make([]int, 0, len(cabins))
	for _, snap := range cabins {
		ids = append(ids, snap.ID)
	}
	sort.Ints(ids)
	return ids
}

func (e *Engine) Diagnostics() []model.Diagnostics {
	ids := e.SortedCabinIDs()
	out := make([]model.Diagnostics, 0, len(ids))
	for _, id := range ids {
		snap, ok := e.cabins.Current(id)
		if !ok {
			continue
		}
		out = append(out, model.Diagnostics{
			Cabin:     id,
			State:     snap.State,
			Rescue:    e.rescue.State(id),
			Interlock: e.interlock.SegmentFor(snap.Floor),
			StopCount: len(snap.Stops),
			Plan:      snap.Stops,
			Records:   e.cabins.Get(id).StopRecords(),
			Version:   snap.Version,
		})
	}
	return out
}

func (e *Engine) SystemReport() model.SystemReport {
	stats := e.stats.Snapshot()
	return model.SystemReport{
		GeneratedAt: time.Now().UTC(),
		Cabins:      len(e.cabins.All()),
		Floors:      e.cfg.Floors,
		Calls:       e.calls.Count(),
		Served:      stats["served"],
		Alarms:      stats["alarms"],
		Rescues:     stats["rescues"],
	}
}

func (e *Engine) InterlockStatus(floor int) map[string]any {
	segments := e.interlock.AdjacentSegments(floor)
	out := make(map[string]any)
	for _, segment := range segments {
		out[segment] = e.interlock.Occupant(segment)
	}
	out["occupied"] = e.interlock.OccupiedCount()
	return out
}
