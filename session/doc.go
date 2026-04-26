// Package session provides session persistence for agent-driven
// conversations. A [Manager] loads or creates a [Session] backed by a
// pluggable [Store]; a default Redis adapter ([RedisStore]) ships with
// the package.
//
// All session data lives in [Data]: the message history, phase flags,
// per-step capture schema, and async task tracking. Saves use optimistic
// concurrency — the [Store] returns [ErrStale] when another writer
// advanced the version, prompting the caller to reload.
//
// The package carries no global state. Construct one [Manager] per
// service at startup and pass it where needed.
package session
