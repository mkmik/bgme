package session

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sync"
)

// Manager maintains the registry of active sessions.
type Manager struct {
	mu       sync.RWMutex
	sessions map[string]*Session
}

// NewManager creates a new session manager.
func NewManager() *Manager {
	return &Manager{
		sessions: make(map[string]*Session),
	}
}

// Create creates a new session and adds it to the registry.
func (m *Manager) Create(name string, argv []string) (*Session, error) {
	id, err := generateID()
	if err != nil {
		return nil, err
	}

	if name == "" {
		name = id[:8]
	}

	s := &Session{
		ID:   id,
		Name: name,
		Argv: argv,
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	// Check for name collision
	for _, existing := range m.sessions {
		if existing.Name == name {
			return nil, fmt.Errorf("session with name %q already exists", name)
		}
	}

	m.sessions[id] = s
	return s, nil
}

// Get retrieves a session by ID.
func (m *Manager) Get(id string) *Session {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.sessions[id]
}

// GetByName retrieves a session by name.
func (m *Manager) GetByName(name string) *Session {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, s := range m.sessions {
		if s.Name == name {
			return s
		}
	}
	return nil
}

// Find retrieves a session by ID or name.
func (m *Manager) Find(idOrName string) *Session {
	if s := m.Get(idOrName); s != nil {
		return s
	}
	return m.GetByName(idOrName)
}

// List returns all sessions.
func (m *Manager) List() []*Session {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make([]*Session, 0, len(m.sessions))
	for _, s := range m.sessions {
		result = append(result, s)
	}
	return result
}

// Remove removes a session from the registry.
func (m *Manager) Remove(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.sessions, id)
}

func generateID() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
