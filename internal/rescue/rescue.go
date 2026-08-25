package rescue

import (
	"errors"
	"fmt"
	"sync"

	"elevatorcontrol/internal/cabin"
	"elevatorcontrol/internal/model"
)

type Manager struct {
	mu     sync.Mutex
	states map[int]model.RescueState
	cabins *cabin.Registry
}

func New(cabins *cabin.Registry) *Manager {
	return &Manager{
		states: make(map[int]model.RescueState),
		cabins: cabins,
	}
}

func (m *Manager) Alarm(cabinID int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	cur := m.states[cabinID]
	if !model.RescueCanTransition(cur, model.RescueAlarmed) {
		return fmt.Errorf("cannot alarm from %v", cur)
	}
	m.states[cabinID] = model.RescueAlarmed
	return nil
}

func (m *Manager) Start(cabinID int) error {
	m.mu.Lock()
	cur := m.states[cabinID]
	if !model.RescueCanTransition(cur, model.RescueRescuing) {
		m.mu.Unlock()
		return fmt.Errorf("cannot start rescue from %v", cur)
	}
	m.states[cabinID] = model.RescueRescuing
	m.mu.Unlock()
	// Sync the rescue state into the cabin so the allocator treats it as
	// unavailable and the cabin loop leaves it alone while rescuing.
	m.cabins.SetRescuing(cabinID, true)
	return nil
}
func (m *Manager) Complete(cabinID int) error {
	m.mu.Lock()
	if m.states[cabinID] != model.RescueRescuing {
		m.mu.Unlock()
		return errors.New("rescue not in progress")
	}
	m.mu.Unlock()
	cab := m.cabins.Get(cabinID)
	if cab == nil {
		return errors.New("cabin missing")
	}
	if err := cab.LevelFloor(); err != nil {
		return fmt.Errorf("level failed: %w", err)
	}
	snap, ok := m.cabins.Current(cabinID)
	if !ok || snap.Floor < 1 {
		return errors.New("cabin not reachable after leveling")
	}
	m.mu.Lock()
	m.states[cabinID] = model.RescueRestored
	m.mu.Unlock()
	m.cabins.SetRescuing(cabinID, false)
	return nil
}

func (m *Manager) Restore(cabinID int) error {
	m.mu.Lock()
	cur := m.states[cabinID]
	if !model.RescueCanTransition(cur, model.RescueMonitoring) {
		m.mu.Unlock()
		return fmt.Errorf("cannot restore from %v", cur)
	}
	m.states[cabinID] = model.RescueMonitoring
	m.mu.Unlock()
	m.cabins.SetRescuing(cabinID, false)
	return nil
}

func (m *Manager) State(cabinID int) model.RescueState {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.states[cabinID]
}

func (m *Manager) Active(cabinID int) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.states[cabinID] == model.RescueRescuing
}

func (m *Manager) Snapshot() map[int]string {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make(map[int]string)
	for id, state := range m.states {
		out[id] = state.String()
	}
	return out
}
