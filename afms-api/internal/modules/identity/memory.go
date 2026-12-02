package identity

import (
	"context"
	"strings"
	"sync"
	"time"
)

// Memory adalah Repo di memori untuk pengembangan dan uji. Bukan untuk produksi.
type Memory struct {
	mu       sync.RWMutex
	users    map[string]*User
	sessions map[string]*Session
}

func NewMemory() *Memory {
	return &Memory{users: map[string]*User{}, sessions: map[string]*Session{}}
}

// AddUser menambah atau mengganti pengguna (dipakai seed & uji).
func (m *Memory) AddUser(u *User) {
	m.mu.Lock()
	defer m.mu.Unlock()
	c := *u
	c.Email = strings.ToLower(c.Email)
	m.users[c.ID] = &c
}

func (m *Memory) UserByEmail(_ context.Context, email string) (*User, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, u := range m.users {
		if u.Email == email {
			c := *u
			return &c, nil
		}
	}
	return nil, nil
}

func (m *Memory) UserByID(_ context.Context, id string) (*User, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if u, ok := m.users[id]; ok {
		c := *u
		return &c, nil
	}
	return nil, nil
}

func (m *Memory) UpdateUser(_ context.Context, u *User) error {
	m.AddUser(u)
	return nil
}

func (m *Memory) CreateSession(_ context.Context, s *Session) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	c := cloneSession(s)
	m.sessions[c.ID] = &c
	return nil
}

func (m *Memory) SessionByAccessHash(_ context.Context, hash string) (*Session, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, s := range m.sessions {
		if s.AccessHash == hash || (s.PrevAccessHash != "" && s.PrevAccessHash == hash) {
			c := cloneSession(s)
			return &c, nil
		}
	}
	return nil, nil
}

func (m *Memory) SessionByRefreshHash(_ context.Context, hash string) (*Session, bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, s := range m.sessions {
		if s.RefreshHash == hash {
			c := cloneSession(s)
			return &c, false, nil
		}
		for _, p := range s.PrevRefresh {
			if p.Hash == hash {
				c := cloneSession(s)
				return &c, true, nil
			}
		}
	}
	return nil, false, nil
}

func (m *Memory) UpdateSession(_ context.Context, s *Session) error {
	return m.CreateSession(context.Background(), s)
}

func (m *Memory) RevokeUserSessions(_ context.Context, userID string, at time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, s := range m.sessions {
		if s.UserID == userID && s.RevokedAt == nil {
			t := at
			s.RevokedAt = &t
		}
	}
	return nil
}

// cloneSession menyalin sesi termasuk irisan PrevRefresh agar penyimpanan tidak berbagi memori dengan pemanggil.
func cloneSession(s *Session) Session {
	c := *s
	c.PrevRefresh = append([]RotatedHash(nil), s.PrevRefresh...)
	return c
}
