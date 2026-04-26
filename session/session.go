package session

import (
	"context"
	"strings"
	"sync"
	"time"
)

const (
	// DefaultTTL is the time-to-live applied to a session save when no
	// per-session TTL is set via [WithTTL].
	DefaultTTL = 24 * time.Hour
	// EvalTTL is the short TTL applied to sessions whose ID ends in
	// "-eval" — used by evaluation harnesses to avoid polluting prod TTLs.
	EvalTTL = 5 * time.Minute
)

// Session holds the persisted state for a single conversation. All
// methods that read or write Data are protected by mu.
type Session struct {
	ID    string
	store Store
	Data  *Data
	mu    sync.RWMutex // protects Data against concurrent goroutines
	hooks *Hooks
	ttl   time.Duration // 0 means use [DefaultTTL]
}

// Save persists the session via the configured [Store] with optimistic
// versioning. Increments Version and returns [ErrStale] if another
// writer advanced the version. Safe for concurrent use.
func (s *Session) Save() error {
	return s.saveLocked()
}

// saveLocked increments version and writes through the [Store].
// Acquires mu.Lock internally — callers must NOT hold mu.
func (s *Session) saveLocked() error {
	s.mu.Lock()
	s.Data.Version++
	s.mu.Unlock()

	ttl := s.effectiveTTL()
	start := time.Now()
	err := s.store.Save(context.Background(), s.ID, s.Data, ttl)
	duration := time.Since(start)

	s.fireAfterSave(SaveEvent{SessionID: s.ID, Err: err, Duration: duration})
	return err
}

// effectiveTTL returns the TTL to use for the next save. Per-session
// override (set via [WithTTL]) takes precedence over the legacy "-eval"
// suffix convention, which itself overrides [DefaultTTL].
func (s *Session) effectiveTTL() time.Duration {
	if s.ttl > 0 {
		return s.ttl
	}
	if strings.HasSuffix(s.ID, "-eval") {
		return EvalTTL
	}
	return DefaultTTL
}

// UpdateState merges new fields into the session state and persists.
// Existing keys are NOT overwritten by empty strings or empty arrays.
// Safe for concurrent use.
func (s *Session) UpdateState(state map[string]any) error {
	s.mu.Lock()
	if s.Data.State == nil {
		s.Data.State = map[string]any{}
	}

	for k, val := range state {
		if val == nil {
			continue
		}
		if str, ok := val.(string); ok && str == "" {
			if _, exists := s.Data.State[k]; !exists {
				s.Data.State[k] = ""
			}
			continue
		}
		// Don't let an empty array clobber a non-empty existing value.
		if arr, ok := val.([]any); ok && len(arr) == 0 {
			if _, exists := s.Data.State[k]; exists {
				continue
			}
		}
		s.Data.State[k] = val
	}
	s.mu.Unlock()

	return s.saveLocked()
}

// DeleteStateKey removes one key from the session state and persists.
// Safe for concurrent use.
func (s *Session) DeleteStateKey(key string) error {
	s.mu.Lock()
	if s.Data.State != nil {
		delete(s.Data.State, key)
	}
	s.mu.Unlock()

	return s.saveLocked()
}

// AddMessage appends a message to the session and persists it. If text
// is empty, a placeholder is used to prompt re-capture.
// Safe for concurrent use.
func (s *Session) AddMessage(role, text string) error {
	if text == "" {
		text = "[TEXTO-NO-CAPTURADO] [VOLVER A PREGUNTAR]"
	}

	s.mu.Lock()
	s.Data.Messages = append(s.Data.Messages, Message{
		Role: role,
		Text: text,
	})
	s.mu.Unlock()

	return s.saveLocked()
}

// GetMessages returns a copy of all messages in the session.
// Safe for concurrent use.
func (s *Session) GetMessages() []Message {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.Data == nil {
		return []Message{}
	}
	cp := make([]Message, len(s.Data.Messages))
	copy(cp, s.Data.Messages)
	return cp
}

// GetTTL returns the remaining time-to-live of the session in the store.
func (s *Session) GetTTL() (time.Duration, error) {
	return s.store.TTL(context.Background(), s.ID)
}

// ExtendTTL resets the session TTL to the given duration.
func (s *Session) ExtendTTL(duration time.Duration) error {
	return s.store.Expire(context.Background(), s.ID, duration)
}

// Delete removes the session from the store.
func (s *Session) Delete() error {
	return s.store.Delete(context.Background(), s.ID)
}

// DefineState sets a named sub-map in the session state and persists it.
// Safe for concurrent use.
func (s *Session) DefineState(name string, state map[string]any) error {
	s.mu.Lock()
	if s.Data.State == nil {
		s.Data.State = map[string]any{}
	}
	s.Data.State[name] = state
	s.mu.Unlock()

	return s.saveLocked()
}

// ReplaceStateAndMessages replaces the session state and message history,
// then persists. Safe for concurrent use.
func (s *Session) ReplaceStateAndMessages(state map[string]any, messages []Message) error {
	s.mu.Lock()

	if state == nil {
		s.Data.State = make(map[string]any)
	} else {
		s.Data.State = make(map[string]any, len(state))
		for k, v := range state {
			s.Data.State[k] = v
		}
	}

	if messages == nil {
		s.Data.Messages = nil
	} else {
		s.Data.Messages = make([]Message, len(messages))
		copy(s.Data.Messages, messages)
	}

	s.mu.Unlock()

	return s.saveLocked()
}
