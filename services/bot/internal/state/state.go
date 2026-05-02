package state

import "sync"

type Draft struct {
	TelegramUserID int64
	Title          string
	ActivityGroupID string
	AuthToken      string
	RoomIDs        map[string]bool
}

type Store interface {
	Get(userID int64) (Draft, bool)
	Set(userID int64, d Draft)
	Delete(userID int64)
}

type inMemory struct {
	mu sync.Mutex
	m  map[int64]Draft
}

func NewInMemory() Store {
	return &inMemory{m: make(map[int64]Draft)}
}

func (s *inMemory) Get(userID int64) (Draft, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	d, ok := s.m[userID]
	return d, ok
}

func (s *inMemory) Set(userID int64, d Draft) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[userID] = d
}

func (s *inMemory) Delete(userID int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.m, userID)
}
