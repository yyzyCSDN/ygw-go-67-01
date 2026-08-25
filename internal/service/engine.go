package service

import (
	"context"
	"sync"
	"time"

	"elevatorcontrol/internal/alloc"
	"elevatorcontrol/internal/cabin"
	"elevatorcontrol/internal/call"
	"elevatorcontrol/internal/config"
	"elevatorcontrol/internal/dispatch"
	"elevatorcontrol/internal/hall"
	"elevatorcontrol/internal/interlock"
	"elevatorcontrol/internal/model"
	"elevatorcontrol/internal/rescue"
)

type Engine struct {
	cfg       config.Config
	calls     *call.Registry
	cabins    *cabin.Registry
	alloc     *alloc.Allocator
	dispatch  *dispatch.Dispatcher
	interlock *interlock.Interlock
	rescue    *rescue.Manager
	hall      *hall.Panel
	events    *Events
	stats     *Stats
	journeys  []model.JourneyRecord
	mu        sync.Mutex
	running   bool
}

func New(cfg config.Config) (*Engine, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	calls := call.NewRegistry()
	ids := make([]int, 0, cfg.Cabins)
	for i := 1; i <= cfg.Cabins; i++ {
		ids = append(ids, i)
	}
	cabins := cabin.NewRegistry(cfg.Capacity, cfg.Floors, ids...)
	rm := rescue.New(cabins)
	al := alloc.New(calls, cabins, rm)
	panel := hall.NewPanel()
	dp := dispatch.New(calls, cabins, panel, al)
	ix := interlock.New(cfg.Segments)
	e := &Engine{
		cfg:       cfg,
		calls:     calls,
		cabins:    cabins,
		alloc:     al,
		dispatch:  dp,
		interlock: ix,
		rescue:    rm,
		hall:      panel,
		events:    NewEvents(200),
		stats:     &Stats{},
	}
	return e, nil
}

func (e *Engine) Run(ctx context.Context) error {
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			_ = e.Step()
		}
	}
}

func (e *Engine) Step() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.running {
		e.running = true
	}
	// Route the auto-dispatch through the Dispatcher so the target floor is
	// written into the cabin's stop table, the call advances to Serving, and the
	// hall is announced — the same invariants as an explicit dispatch. Going
	// through alloc.AssignNext instead only Claimed the call, so the cabin ran on
	// stale stops and over-stationed the requested floor.
	if _, ok := e.dispatch.AssignNext(); ok {
		e.stats.AddDispatch()
		e.events.Add("dispatch", "queued hall call assigned")
	}
	for _, snap := range e.cabins.All() {
		_ = e.stepCabin(snap.ID)
	}
	return nil
}

func (e *Engine) Dispatch(floor int, dir model.Direction) (int, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	callItem := e.calls.Register(floor, dir)
	cabinID, ok := e.dispatch.Dispatch(callItem.ID)
	if ok {
		e.stats.AddDispatch()
		e.events.Add("hall", "call dispatched to cabin")
		e.recordJourney(cabinID, floor)
	} else {
		e.events.Add("hall", "call queued for later dispatch")
	}
	return cabinID, ok
}

func (e *Engine) Recommend(floor int, dir model.Direction) (int, bool) {
	snap, ok := e.alloc.BestFor(model.HallCall{Floor: floor, Direction: dir})
	if !ok {
		return 0, false
	}
	return snap.ID, true
}

func (e *Engine) Alarm(cabinID int) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := e.rescue.Alarm(cabinID); err != nil {
		return err
	}
	e.stats.AddAlarm()
	e.events.Add("rescue", "trapped alarm registered")
	return nil
}

func (e *Engine) StartRescue(cabinID int) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := e.rescue.Start(cabinID); err != nil {
		return err
	}
	e.stats.AddRescue()
	e.events.Add("rescue", "rescue flow started")
	return nil
}

func (e *Engine) CompleteRescue(cabinID int) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := e.rescue.Complete(cabinID); err != nil {
		return err
	}
	e.events.Add("rescue", "rescue flow completed")
	return nil
}

func (e *Engine) RestoreRescue(cabinID int) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := e.rescue.Restore(cabinID); err != nil {
		return err
	}
	e.events.Add("rescue", "rescue state restored")
	return nil
}

func (e *Engine) Calls() []model.HallCall {
	return e.calls.Snapshot()
}

func (e *Engine) Cabins() []model.CabinSnapshot {
	return e.cabins.All()
}

func (e *Engine) CachedCabins() []model.CabinSnapshot {
	return e.cabins.CachedAll()
}

func (e *Engine) CachedCabin(id int) (model.CabinSnapshot, bool) {
	return e.cabins.Cached(id)
}

func (e *Engine) RefreshCache(id int) {
	e.cabins.UpdateCache(id)
}

func (e *Engine) GroupPlan(cabinID int) []int {
	return e.dispatch.GroupPlan(cabinID)
}

func (e *Engine) OrderOnly(cabinID int) ([]int, bool) {
	return e.dispatch.OrderOnly(cabinID)
}

func (e *Engine) CabinLoad(id int) (int, int, int, bool) {
	c := e.cabins.Get(id)
	if c == nil {
		return 0, 0, 0, false
	}
	return c.Load(), c.Capacity(), c.LoadPercent(), c.IsFull()
}

func (e *Engine) Events() []Event {
	return e.events.Recent()
}

func (e *Engine) Stats() map[string]int {
	return e.stats.Snapshot()
}

func (e *Engine) RescueStates() map[int]string {
	return e.rescue.Snapshot()
}

func (e *Engine) Hall() *hall.Panel {
	return e.hall
}
