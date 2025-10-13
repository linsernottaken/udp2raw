package converter

import (
	"errors"
	"strconv"
	"sync"
)

type Session struct {
	ID   int
	IP   string // Source address (IP or hostname)
	Port int    // Source port
}

func makeKey(IP string, Port int) string {
	return IP + ":" + strconv.Itoa(Port)
}

type SessionManager struct {
	mu            sync.RWMutex
	sessionsByID  map[int]*Session
	sessionsByKey map[string]*Session
	nextID        int // Atomic counter for session IDs
}

func NewSessionManager() *SessionManager {
	return &SessionManager{
		sessionsByID:  make(map[int]*Session),
		sessionsByKey: make(map[string]*Session),
		nextID:        0,
	}
}

func (sm *SessionManager) GetOrCreate(IP string, Port int) *Session {
	key := makeKey(IP, Port)

	if session, ok := sm.sessionsByKey[key]; ok {
		return session
	}

	sm.mu.Lock()
	defer sm.mu.Unlock()

	// Generate new session ID
	id := sm.nextID
	sm.nextID++
	session := Session{
		ID:   id,
		IP:   IP,
		Port: Port,
	}
	sm.sessionsByKey[key] = &session
	sm.sessionsByID[id] = &session
	return &session
}

func (sm *SessionManager) Get(id int) (*Session, error) {
	session, ok := sm.sessionsByID[id]
	if !ok {
		return nil, errors.New("accessed non existing id")
	}
	return session, nil
}
