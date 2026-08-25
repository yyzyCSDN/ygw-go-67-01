package service

import "sync"

type Stats struct {
	mu         sync.Mutex
	dispatches int
	served     int
	alarms     int
	rescues    int
}

func (s *Stats) AddDispatch() {
	s.mu.Lock()
	s.dispatches++
	s.mu.Unlock()
}

func (s *Stats) AddServed() {
	s.mu.Lock()
	s.served++
	s.mu.Unlock()
}

func (s *Stats) AddAlarm() {
	s.mu.Lock()
	s.alarms++
	s.mu.Unlock()
}

func (s *Stats) AddRescue() {
	s.mu.Lock()
	s.rescues++
	s.mu.Unlock()
}

func (s *Stats) Snapshot() map[string]int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return map[string]int{
		"dispatches": s.dispatches,
		"served":     s.served,
		"alarms":     s.alarms,
		"rescues":    s.rescues,
	}
}
