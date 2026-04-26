// Package state provides conversation state management on top of a
// session. A [State] wraps a [session.Session] and adds higher-level
// operations: phase flag evaluation, declarative state mutation rules,
// cross-session memory loading, and prompt-ready summaries.
//
// Construct a [Builder] once at startup with your session manager and
// memory store; use [Builder.Create] / [Builder.Load] to obtain
// [State] instances per request.
package state
