package store

import (
	"sync"
	"time"

	"qq-video-editor/internal/model"
)

type MemoryStore struct {
	mu       sync.RWMutex
	bindCode map[string]model.BindSession
	users    map[string]model.User
	material map[string]model.Material
	tasks    map[string]model.Task
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		bindCode: make(map[string]model.BindSession),
		users:    make(map[string]model.User),
		material: make(map[string]model.Material),
		tasks:    make(map[string]model.Task),
	}
}

func (s *MemoryStore) SaveBindSession(ss model.BindSession) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.bindCode[ss.QQID] = ss
}

func (s *MemoryStore) GetBindSession(qqID string) (model.BindSession, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ss, ok := s.bindCode[qqID]
	return ss, ok
}

func (s *MemoryStore) DeleteBindSession(qqID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.bindCode, qqID)
}

func (s *MemoryStore) UpsertUser(u model.User) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.users[u.QQID] = u
}

func (s *MemoryStore) GetUser(qqID string) (model.User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.users[qqID]
	return u, ok
}

func (s *MemoryStore) SaveMaterial(m model.Material) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.material[m.ID] = m
}

func (s *MemoryStore) GetMaterial(id string) (model.Material, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	m, ok := s.material[id]
	return m, ok
}

func (s *MemoryStore) SaveTask(t model.Task) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tasks[t.ID] = t
}

func (s *MemoryStore) GetTask(id string) (model.Task, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.tasks[id]
	return t, ok
}

func (s *MemoryStore) DeleteExpired(retention time.Duration) {
	deadline := time.Now().Add(-retention)
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, m := range s.material {
		if m.CreatedAt.Before(deadline) {
			delete(s.material, id)
		}
	}
	for id, t := range s.tasks {
		if t.CreatedAt.Before(deadline) {
			delete(s.tasks, id)
		}
	}
}
