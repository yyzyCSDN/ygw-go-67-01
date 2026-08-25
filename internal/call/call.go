package call

import (
	"sync"
	"time"

	"elevatorcontrol/internal/model"
)

type Registry struct {
	mu     sync.Mutex
	calls  map[int]*model.HallCall
	nextID int
	seq    int64
}

func NewRegistry() *Registry {
	return &Registry{
		calls:  make(map[int]*model.HallCall),
		nextID: 1,
	}
}

func (r *Registry) Register(floor int, dir model.Direction) *model.HallCall {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.seq++
	c := &model.HallCall{
		ID:        r.nextID,
		Floor:     floor,
		Direction: dir,
		State:     model.CallPending,
		Seq:       r.seq,
		CreatedAt: time.Now().UTC(),
	}
	r.nextID++
	r.calls[c.ID] = c
	return c
}

func (r *Registry) Get(id int) (*model.HallCall, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.calls[id]
	return c, ok
}

func (r *Registry) Next() (*model.HallCall, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var oldest *model.HallCall
	for _, c := range r.calls {
		if c.State != model.CallPending {
			continue
		}
		if oldest == nil || c.Seq < oldest.Seq {
			oldest = c
		}
	}
	// An empty queue has no head. Return an explicit empty result rather than
	// a nil pointer the caller would dereference: the group-control idle
	// tick calls Next overnight, when there are no pending calls, and must
	// not panic on an empty-queue dequeue.
	if oldest == nil {
		return nil, false
	}
	return oldest, true
}
func (r *Registry) Claim(id int, cabin int) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.calls[id]
	if !ok || c.State != model.CallPending {
		return false
	}
	c.State = model.CallAssigned
	c.Cabin = cabin
	return true
}

func (r *Registry) MarkServing(id int) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.calls[id]
	if !ok || !model.CallCanTransition(c.State, model.CallServing) {
		return false
	}
	c.State = model.CallServing
	return true
}

func (r *Registry) Complete(id int) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.calls[id]
	if !ok || !model.CallCanTransition(c.State, model.CallServed) {
		return false
	}
	c.State = model.CallServed
	return true
}

func (r *Registry) Snapshot() []model.HallCall {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]model.HallCall, 0, len(r.calls))
	for _, c := range r.calls {
		out = append(out, *c)
	}
	return out
}

func (r *Registry) Count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.calls)
}
