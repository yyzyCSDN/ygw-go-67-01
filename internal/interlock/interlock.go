package interlock

import (
	"fmt"
	"sync"
)

type Interlock struct {
	mu       sync.Mutex
	occupied map[string]int
	segments int
}

func New(segments int) *Interlock {
	return &Interlock{
		occupied: make(map[string]int),
		segments: segments,
	}
}

func (ix *Interlock) CanEnter(cabinID int, segment string) error {
	if cabinID <= 0 {
		return fmt.Errorf("invalid cabin id %d", cabinID)
	}
	if segment == "" {
		return fmt.Errorf("empty segment")
	}
	ix.mu.Lock()
	owner, ok := ix.occupied[segment]
	ix.mu.Unlock()
	if !ok {
		return nil
	}
	if owner == cabinID {
		return nil
	}
	return fmt.Errorf("segment %s occupied by cabin %d, cannot enter", segment, owner)
}

func (ix *Interlock) Acquire(cabinID int, segment string) error {
	if err := ix.CanEnter(cabinID, segment); err != nil {
		return err
	}
	ix.mu.Lock()
	ix.occupied[segment] = cabinID
	ix.mu.Unlock()
	return nil
}

func (ix *Interlock) Release(cabinID int, segment string) {
	ix.mu.Lock()
	defer ix.mu.Unlock()
	owner, ok := ix.occupied[segment]
	if ok && owner == cabinID {
		delete(ix.occupied, segment)
	}
}

func (ix *Interlock) Occupant(segment string) int {
	ix.mu.Lock()
	defer ix.mu.Unlock()
	return ix.occupied[segment]
}

func (ix *Interlock) OccupiedCount() int {
	ix.mu.Lock()
	defer ix.mu.Unlock()
	return len(ix.occupied)
}
