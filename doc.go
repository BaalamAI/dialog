// Package dialog provides hexagonal session and state management for
// agent-driven conversational pipelines.
//
// Two sub-packages:
//
//   - [github.com/baalamai/dialog/session] — Redis-backed (or pluggable)
//     session persistence with optimistic concurrency.
//   - [github.com/baalamai/dialog/state] — conversation state on top of
//     a session: phase flags, mutation rules, prompt-ready summaries,
//     cross-session memory.
//
// Both packages follow the ports-and-adapters pattern: pure business
// logic in the lib, real-world adapters (Redis, MongoDB) wired by the
// caller at composition root.
package dialog
