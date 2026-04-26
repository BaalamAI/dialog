package session

import (
	"context"
	"fmt"
	"time"
)

// Manager creates and loads sessions using a [Store]. It carries no
// global state — construct one per service via [NewManager].
type Manager struct {
	store Store
}

// NewManager returns a [Manager] backed by the given [Store].
func NewManager(store Store) *Manager {
	return &Manager{store: store}
}

// Option configures a [Session] at creation/load time.
type Option func(*Session)

// WithHooks attaches lifecycle hooks to the session.
func WithHooks(h *Hooks) Option {
	return func(s *Session) { s.hooks = h }
}

// WithTTL overrides the session's TTL on subsequent saves.
// If unset, [DefaultTTL] is used.
func WithTTL(ttl time.Duration) Option {
	return func(s *Session) { s.ttl = ttl }
}

// GetOrCreate loads the session from the store, or creates a new one if
// it does not exist. New sessions are saved immediately so subsequent
// loads see them.
func (m *Manager) GetOrCreate(ctx context.Context, id string, opts ...Option) (*Session, error) {
	sess, err := m.load(ctx, id)
	if err != nil {
		return nil, err
	}
	if sess != nil {
		for _, opt := range opts {
			opt(sess)
		}
		return sess, nil
	}

	sess = &Session{
		ID:    id,
		store: m.store,
		Data: &Data{
			ID:            id + "$" + time.Now().Format("20060102150405"),
			IsAgentActive: true,
			Messages:      []Message{},
		},
	}
	for _, opt := range opts {
		opt(sess)
	}
	if err := sess.Save(); err != nil {
		return nil, err
	}
	return sess, nil
}

// Get returns the session if it exists, or (nil, nil) if not found.
func (m *Manager) Get(ctx context.Context, id string, opts ...Option) (*Session, error) {
	sess, err := m.load(ctx, id)
	if err != nil || sess == nil {
		return sess, err
	}
	for _, opt := range opts {
		opt(sess)
	}
	return sess, nil
}

// load fetches a session from the store. Returns (nil, nil) when missing.
func (m *Manager) load(ctx context.Context, id string) (*Session, error) {
	data, err := m.store.Load(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("session: load: %w", err)
	}
	if data == nil {
		return nil, nil
	}
	return &Session{
		ID:    id,
		store: m.store,
		Data:  data,
	}, nil
}
