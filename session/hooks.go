package session

import (
	"time"
)

// SaveEvent contains the context of a Save() call.
type SaveEvent struct {
	SessionID string
	Err       error
	Duration  time.Duration
}

// SaveHook is called after every Save() attempt.
type SaveHook func(event SaveEvent)

// Hooks holds registered hooks for session lifecycle events.
type Hooks struct {
	AfterSave []SaveHook
}

// fireAfterSave runs all registered AfterSave hooks. Nil-safe.
func (s *Session) fireAfterSave(event SaveEvent) {
	if s.hooks == nil {
		return
	}
	for _, hook := range s.hooks.AfterSave {
		hook(event)
	}
}
