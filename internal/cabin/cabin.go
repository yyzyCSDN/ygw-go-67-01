package cabin

import (
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"

	"elevatorcontrol/internal/interlock"
	"elevatorcontrol/internal/model"
)

type Cabin struct {
	mu        sync.Mutex
	id        int
	floor     int
	maxFloor  int
	direction model.Direction
	state     model.CabinState
	load      int
	capacity  int
	stops     []int
	plan      []int
	records   []model.StopRecord
	seq       int64
	version   int64
	rescuing  bool
}

type Registry struct {
	mu     sync.RWMutex
	cabins map[int]*Cabin
	cache  map[int]model.CabinSnapshot
}

func NewRegistry(capacity, floors int, ids ...int) *Registry {
	r := &Registry{
		cabins: make(map[int]*Cabin),
		cache:  make(map[int]model.CabinSnapshot),
	}
	for _, id := range ids {
		c := &Cabin{
			id:        id,
			floor:     1,
			maxFloor:  floors,
			direction: model.DirIdle,
			state:     model.CabinIdle,
			capacity:  capacity,
		}
		r.cabins[id] = c
		r.refreshCacheLocked(id)
	}
	return r
}

func (r *Registry) Current(id int) (model.CabinSnapshot, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	c, ok := r.cabins[id]
	if !ok {
		return model.CabinSnapshot{}, false
	}
	return c.Snapshot(), true
}

func (r *Registry) Cached(id int) (model.CabinSnapshot, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	snap, ok := r.cache[id]
	return snap, ok
}

func (r *Registry) All() []model.CabinSnapshot {
	r.mu.RLock()
	defer r.mu.RUnlock()
	ids := make([]int, 0, len(r.cabins))
	for id := range r.cabins {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	out := make([]model.CabinSnapshot, 0, len(ids))
	for _, id := range ids {
		out = append(out, r.cabins[id].Snapshot())
	}
	return out
}

func (r *Registry) CachedAll() []model.CabinSnapshot {
	r.mu.RLock()
	defer r.mu.RUnlock()
	ids := make([]int, 0, len(r.cache))
	for id := range r.cache {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	out := make([]model.CabinSnapshot, 0, len(ids))
	for _, id := range ids {
		out = append(out, r.cache[id])
	}
	return out
}

func (r *Registry) SetRescuing(id int, rescuing bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.cabins[id]
	if !ok {
		return
	}
	c.mu.Lock()
	c.rescuing = rescuing
	c.version++
	c.mu.Unlock()
	r.refreshCacheLocked(id)
}

func (r *Registry) UpdateCache(id int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.refreshCacheLocked(id)
}

func (r *Registry) refreshCacheLocked(id int) {
	c, ok := r.cabins[id]
	if !ok {
		return
	}
	r.cache[id] = c.Snapshot()
}

func (r *Registry) ApplySequence(id int, plan []int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.cabins[id]
	if !ok {
		return errors.New("cabin missing")
	}
	if err := c.ApplySequence(plan); err != nil {
		return err
	}
	r.refreshCacheLocked(id)
	return nil
}

func (r *Registry) ApplySnapshot(id int, snap model.CabinSnapshot) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.cabins[id]
	if !ok {
		return errors.New("cabin missing")
	}
	if err := c.ApplySnapshot(snap); err != nil {
		return err
	}
	r.refreshCacheLocked(id)
	return nil
}

func (r *Registry) OrderStops(id int, floor int, dir model.Direction) []int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	c, ok := r.cabins[id]
	if !ok {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return orderStops(c.stops, floor, dir)
}

func (r *Registry) Get(id int) *Cabin {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.cabins[id]
}

func (c *Cabin) Snapshot() model.CabinSnapshot {
	c.mu.Lock()
	defer c.mu.Unlock()
	stops := make([]int, len(c.stops))
	copy(stops, c.stops)
	return model.CabinSnapshot{
		ID:        c.id,
		Floor:     c.floor,
		Direction: c.direction,
		State:     c.state,
		Load:      c.load,
		Capacity:  c.capacity,
		Stops:     stops,
		Rescuing:  c.rescuing,
		Version:   c.version,
		UpdatedAt: time.Now().UTC(),
	}
}

func (c *Cabin) Stops() []int {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]int, len(c.stops))
	copy(out, c.stops)
	return out
}

func (c *Cabin) Plan() []int {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]int, len(c.plan))
	copy(out, c.plan)
	return out
}

func (c *Cabin) StopRecords() []model.StopRecord {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]model.StopRecord, len(c.records))
	copy(out, c.records)
	return out
}

func (c *Cabin) AddStop(floor int) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if floor < 1 || floor > c.maxFloor {
		return errors.New("floor out of range")
	}
	// Keep the stop table (stops) and the execution plan (plan) in sync so the
	// cabin picks up the new floor regardless of whether a plan is set: NextStop
	// consults plan first, then falls back to ordering stops.
	if !hasFloor(c.stops, floor) {
		c.stops = insertSorted(c.stops, floor)
	}
	if !hasFloor(c.plan, floor) {
		c.plan = insertPlanned(c.plan, floor, c.floor, c.direction)
	}
	c.seq++
	c.version++
	return nil
}
func (c *Cabin) RemoveStop(floor int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.stops = removeFloor(c.stops, floor)
	c.plan = removeFloor(c.plan, floor)
	c.seq++
	c.version++
}

func (c *Cabin) SetDirection(dir model.Direction) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.direction = dir
	c.version++
}

func (c *Cabin) SetState(state model.CabinState) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.state != state && !model.CabinCanMove(c.state, state) {
		return fmt.Errorf("invalid cabin transition %v -> %v", c.state, state)
	}
	c.state = state
	c.version++
	return nil
}

func (c *Cabin) Move(floor int) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if floor < 1 || floor > c.maxFloor {
		return errors.New("floor out of range")
	}
	c.floor = floor
	c.version++
	return nil
}

func (c *Cabin) NextStop(current int, dir model.Direction) (int, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	plan := c.plan
	if len(plan) == 0 {
		plan = orderStops(c.stops, current, dir)
	}
	for _, floor := range plan {
		if dir == model.DirUp && floor >= current {
			return floor, true
		}
		if dir == model.DirDown && floor <= current {
			return floor, true
		}
		if dir == model.DirIdle {
			return floor, true
		}
	}
	return 0, false
}

func (c *Cabin) DoorCycle(dir string) error {
	session, err := OpenDoorSession(dir)
	if err != nil {
		return err
	}
	if err := c.SetState(model.CabinDoorClosing); err != nil {
		_ = session.Close()
		return err
	}
	if err := session.Close(); err != nil {
		return err
	}
	if !session.Closed() {
		return errors.New("door session not closed")
	}
	if OpenCount() != 0 {
		return errors.New("door session registry leak")
	}
	left, err := auditOpenSessions(dir)
	if err != nil {
		return err
	}
	if left != 0 {
		return fmt.Errorf("door session leak detected: %d open", left)
	}
	return nil
}

func (c *Cabin) EnterSegment(ix *interlock.Interlock, segment string) error {
	c.mu.Lock()
	if c.state != model.CabinRunning {
		c.mu.Unlock()
		return errors.New("cabin not running")
	}
	c.mu.Unlock()
	if err := ix.CanEnter(c.id, segment); err != nil {
		_ = c.SetState(model.CabinStopping)
		return err
	}
	if err := ix.Acquire(c.id, segment); err != nil {
		_ = c.SetState(model.CabinStopping)
		return err
	}
	owner := ix.Occupant(segment)
	if owner != c.id {
		return errors.New("segment ownership lost")
	}
	return nil
}

func (c *Cabin) LevelFloor() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.floor < 1 || c.floor > c.maxFloor {
		return errors.New("cabin floor out of range")
	}
	if c.state != model.CabinIdle && c.state != model.CabinStopping {
		return errors.New("cabin not leveled")
	}
	if c.rescuing && c.load == 0 {
		return errors.New("cabin has no trapped load")
	}
	return nil
}
