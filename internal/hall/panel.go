package hall

import (
	"sync"
	"time"

	"elevatorcontrol/internal/call"
	"elevatorcontrol/internal/model"
)

type Announcement struct {
	ID    uint64
	Cabin int
	Floor int
	Dir   model.Direction
	At    time.Time
}

type Panel struct {
	mu     sync.Mutex
	lights map[string]model.Direction
	doors  map[int]string
	recent []Announcement
}

func NewPanel() *Panel {
	return &Panel{
		lights: make(map[string]model.Direction),
		doors:  make(map[int]string),
	}
}

func (p *Panel) Announce(cabinID int, floor int, dir model.Direction) {
	p.mu.Lock()
	defer p.mu.Unlock()
	key := lightKey(floor, dir)
	p.lights[key] = dir
	p.recent = append(p.recent, Announcement{
		ID:    call.Fingerprint(floor, dir),
		Cabin: cabinID,
		Floor: floor,
		Dir:   dir,
		At:    time.Now().UTC(),
	})
	if len(p.recent) > 50 {
		p.recent = p.recent[len(p.recent)-50:]
	}
}

func (p *Panel) Release(floor int, dir model.Direction) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.lights, lightKey(floor, dir))
	p.doors[floor] = "closed"
}

func (p *Panel) SetDoor(floor int, state string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.doors[floor] = state
}

func (p *Panel) Light(floor int, dir model.Direction) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	_, ok := p.lights[lightKey(floor, dir)]
	return ok
}

func (p *Panel) Recent() []Announcement {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]Announcement, len(p.recent))
	copy(out, p.recent)
	return out
}
