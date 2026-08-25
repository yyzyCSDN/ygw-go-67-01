package service

import (
	"sync"
	"time"

	"elevatorcontrol/internal/call"
)

type Event struct {
	ID      uint64
	Kind    string
	Message string
	At      time.Time
}

type Events struct {
	mu     sync.Mutex
	buffer []Event
	limit  int
	count  int
}

func NewEvents(limit int) *Events {
	return &Events{limit: limit}
}

func (e *Events) Add(kind, message string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.count++
	ev := Event{
		ID:      call.CallKey(e.count),
		Kind:    kind,
		Message: message,
		At:      time.Now().UTC(),
	}
	e.buffer = append(e.buffer, ev)
	if len(e.buffer) > e.limit {
		e.buffer = e.buffer[len(e.buffer)-e.limit:]
	}
}

func (e *Events) Recent() []Event {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := make([]Event, len(e.buffer))
	copy(out, e.buffer)
	return out
}
