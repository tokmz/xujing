package captcha

import (
	"sync"
	"time"
)

type challengeState struct {
	Type          Type
	Prompts       []string
	ClickTargets  []clickTarget
	SlideTarget   *Point
	RotateTarget  int
	VerifyPadding int
	CreatedAt     time.Time
	ExpiresAt     time.Time
	Attempts      int // 验证尝试次数
}

type clickTarget struct {
	X      int
	Y      int
	Width  int
	Height int
}

type memoryStore struct {
	mu          sync.Mutex
	maxEntries  int
	maxAttempts int
	items       map[string]challengeState
}

func newMemoryStore(maxEntries, maxAttempts int) *memoryStore {
	if maxEntries <= 0 {
		maxEntries = 10000
	}
	if maxAttempts <= 0 {
		maxAttempts = 5
	}
	return &memoryStore{
		maxEntries:  maxEntries,
		maxAttempts: maxAttempts,
		items:       make(map[string]challengeState),
	}
}

func (s *memoryStore) save(id string, state challengeState) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cleanupExpiredLocked(time.Now())
	if len(s.items) >= s.maxEntries {
		s.evictOldestLocked()
	}
	s.items[id] = state
}

func (s *memoryStore) load(id string) (challengeState, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	state, ok := s.items[id]
	if !ok {
		return challengeState{}, false
	}
	if time.Now().After(state.ExpiresAt) {
		delete(s.items, id)
		return challengeState{}, false
	}
	return state, true
}

func (s *memoryStore) delete(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.items, id)
}

func (s *memoryStore) replace(oldID, newID string, state challengeState) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	oldState, ok := s.items[oldID]
	if !ok || time.Now().After(oldState.ExpiresAt) {
		delete(s.items, oldID)
		return false
	}
	delete(s.items, oldID)
	s.cleanupExpiredLocked(time.Now())
	if len(s.items) >= s.maxEntries {
		s.evictOldestLocked()
	}
	s.items[newID] = state
	return true
}

func (s *memoryStore) verifyAndDeleteOnSuccess(id string, verify func(challengeState) (bool, error)) (bool, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	state, ok := s.items[id]
	if !ok {
		return false, false, nil
	}
	if time.Now().After(state.ExpiresAt) {
		delete(s.items, id)
		return false, false, nil
	}

	// 检查尝试次数是否超限
	if state.Attempts >= s.maxAttempts {
		delete(s.items, id)
		return true, false, ErrTooManyAttempts
	}

	// 增加尝试次数
	state.Attempts++
	s.items[id] = state

	valid, err := verify(state)
	if err != nil {
		return true, false, err
	}
	if !valid {
		return true, false, nil
	}
	delete(s.items, id)
	return true, true, nil
}

func (s *memoryStore) setMaxEntries(maxEntries int) {
	if maxEntries <= 0 {
		maxEntries = defaultMaxEntries
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.maxEntries = maxEntries
	s.cleanupExpiredLocked(time.Now())
	for len(s.items) > s.maxEntries {
		s.evictOldestLocked()
	}
}

func (s *memoryStore) cleanup() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cleanupExpiredLocked(time.Now())
}

func (s *memoryStore) cleanupExpiredLocked(now time.Time) {
	for id, state := range s.items {
		if now.After(state.ExpiresAt) {
			delete(s.items, id)
		}
	}
}

func (s *memoryStore) evictOldestLocked() {
	var oldestID string
	var oldest time.Time
	first := true
	for id, state := range s.items {
		if first || state.CreatedAt.Before(oldest) {
			oldestID = id
			oldest = state.CreatedAt
			first = false
		}
	}
	if oldestID != "" {
		delete(s.items, oldestID)
	}
}
