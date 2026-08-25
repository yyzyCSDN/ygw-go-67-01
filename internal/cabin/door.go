package cabin

import (
	"os"
	"strings"
	"sync"
)

type DoorSession struct {
	path   string
	handle *os.File
	closed bool
}

var sessionMu sync.Mutex
var sessionCount int
var liveSessions = make(map[*DoorSession]bool)

func OpenDoorSession(dir string) (*DoorSession, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	handle, err := os.CreateTemp(dir, "door-*")
	if err != nil {
		return nil, err
	}
	session := &DoorSession{path: handle.Name(), handle: handle}
	sessionMu.Lock()
	sessionCount++
	liveSessions[session] = true
	sessionMu.Unlock()
	return session, nil
}

func (s *DoorSession) Close() error {
    if s == nil {
        return nil
    }
    sessionMu.Lock()
    defer sessionMu.Unlock()
    if s.closed {
        return nil
    }
    s.closed = true
    return s.handle.Close()
}
func (s *DoorSession) Closed() bool {
	sessionMu.Lock()
	defer sessionMu.Unlock()
	return s.closed
}

func OpenCount() int {
	sessionMu.Lock()
	defer sessionMu.Unlock()
	return sessionCount
}

func auditOpenSessions(dir string) (int, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0, err
	}
	count := 0
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), "door-") {
			count++
		}
	}
	return count, nil
}
