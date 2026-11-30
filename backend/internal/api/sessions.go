package api

import (
	"sync"
	"time"

	"thaione/backend/internal/model"
)

// sessionStore keeps short-lived chat context for anonymous users in memory only,
// so form filling works across turns without persisting anonymous data.
type sessionStore struct {
	mu       sync.Mutex
	max      int
	ttl      time.Duration
	sessions map[string]*memSession
}

type memSession struct {
	messages []model.ChatMessage
	touched  time.Time
}

func newSessionStore(max int, ttl time.Duration) *sessionStore {
	return &sessionStore{max: max, ttl: ttl, sessions: map[string]*memSession{}}
}

func (s *sessionStore) get(id string) []model.ChatMessage {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, ok := s.sessions[id]
	if !ok || time.Since(sess.touched) > s.ttl {
		return nil
	}
	return append([]model.ChatMessage(nil), sess.messages...)
}

func (s *sessionStore) append(id string, msgs ...model.ChatMessage) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, ok := s.sessions[id]
	if !ok {
		s.evictLocked()
		sess = &memSession{}
		s.sessions[id] = sess
	}
	sess.messages = append(sess.messages, msgs...)
	if n := len(sess.messages); n > historyTurns {
		sess.messages = sess.messages[n-historyTurns:]
	}
	sess.touched = time.Now()
}

// evictLocked drops expired sessions, then the oldest one when still full.
func (s *sessionStore) evictLocked() {
	var oldestID string
	var oldest time.Time
	for id, sess := range s.sessions {
		if time.Since(sess.touched) > s.ttl {
			delete(s.sessions, id)
			continue
		}
		if oldestID == "" || sess.touched.Before(oldest) {
			oldestID, oldest = id, sess.touched
		}
	}
	if len(s.sessions) >= s.max && oldestID != "" {
		delete(s.sessions, oldestID)
	}
}
