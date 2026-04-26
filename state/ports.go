package state

import "context"

// MemoryStore loads persisted user memory from previous sessions.
// Adapters back this with whatever durable store the caller already
// uses (MongoDB, Postgres, etc.).
type MemoryStore interface {
	GetUserMemory(ctx context.Context, sessionID, orgID, userID string) (map[string]any, error)
}

// Option configures a [State] during construction.
type Option func(*State)

// WithMemoryStore overrides the [Builder]-supplied memory store for a
// single [Builder.Create] / [Builder.Load] call. Useful in tests.
func WithMemoryStore(ms MemoryStore) Option {
	return func(st *State) { st.memoryStore = ms }
}
