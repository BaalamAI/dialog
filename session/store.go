package session

import (
	"context"
	"errors"
	"time"
)

// Store is the persistence port for sessions. Adapters MUST implement
// optimistic concurrency: Save fails with [ErrStale] if a newer version
// is already persisted.
type Store interface {
	// Load returns the persisted data or (nil, nil) if the session is not found.
	Load(ctx context.Context, id string) (*Data, error)

	// Save persists data with the given TTL. Returns [ErrStale] if the
	// store already holds a version >= data.Version.
	Save(ctx context.Context, id string, data *Data, ttl time.Duration) error

	// Delete removes the session from the store.
	Delete(ctx context.Context, id string) error

	// TTL returns the remaining time-to-live, or an error if the key is missing.
	TTL(ctx context.Context, id string) (time.Duration, error)

	// Expire resets the TTL on an existing session.
	Expire(ctx context.Context, id string, ttl time.Duration) error
}

// ErrStale is returned by [Store.Save] when another writer advanced the
// version. The caller should reload the session and retry.
var ErrStale = errors.New("session: stale version, reload and retry")
