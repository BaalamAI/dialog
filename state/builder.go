package state

import (
	"context"
	"fmt"
	"strings"

	"github.com/baalamai/dialog/session"
)

// ConversationID identifies a conversation. It carries the minimum
// fields the state layer needs, replacing transport-specific webhook
// types as input so the package stays transport-agnostic.
type ConversationID struct {
	OrgID    string // organization ID
	SenderID string // user identifier (phone, IG ID, etc.)
	Channel  string // whatsapp, instagram, ...
	Org      string // organization display name
}

// SessionKey returns the composite key for this conversation.
func (c ConversationID) SessionKey() string {
	return c.OrgID + ":" + c.SenderID
}

// Builder constructs [State] instances from explicit inputs. It carries
// no global state — construct one per service via [NewBuilder].
type Builder struct {
	sessions *session.Manager
	memory   MemoryStore
}

// NewBuilder returns a Builder that uses the given session manager and
// [MemoryStore]. Pass nil memory to skip cross-session memory loading.
func NewBuilder(sessions *session.Manager, memory MemoryStore) *Builder {
	return &Builder{sessions: sessions, memory: memory}
}

// Create initializes a new [State] for the given conversation. The
// underlying session is loaded or created via the session manager, and
// cross-session memory is loaded via the [MemoryStore].
func (b *Builder) Create(ctx context.Context, id ConversationID, opts ...Option) (*State, error) {
	sess, err := b.initSession(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("state: init session: %w", err)
	}
	st := &State{
		Session:     sess,
		Org:         id.Org,
		OrgID:       id.OrgID,
		Channel:     id.Channel,
		SenderID:    id.SenderID,
		memoryStore: b.memory,
	}
	for _, opt := range opts {
		opt(st)
	}
	st.initMemory(ctx, id.OrgID, id.SenderID)
	return st, nil
}

// Load reconstructs a [State] from a composite session key
// ("orgID:senderID"). Channel and Org are not recoverable from the key
// alone — callers that need them should use [Builder.Create] with a
// full [ConversationID].
func (b *Builder) Load(ctx context.Context, sessionID string, opts ...Option) (*State, error) {
	sess, err := b.sessions.GetOrCreate(ctx, sessionID)
	if err != nil {
		return nil, fmt.Errorf("state: load session: %w", err)
	}
	senderID := sessionID
	if parts := strings.SplitN(sessionID, ":", 2); len(parts) == 2 {
		senderID = parts[1]
	}
	st := &State{
		Session:     sess,
		OrgID:       sess.Data.OrgID,
		SenderID:    senderID,
		memoryStore: b.memory,
	}
	for _, opt := range opts {
		opt(st)
	}
	st.initMemory(ctx, sess.Data.OrgID, senderID)
	return st, nil
}

// initSession loads or creates the underlying session and stamps the
// OrgID on first use, so subsequent loads can recover it.
func (b *Builder) initSession(ctx context.Context, id ConversationID) (*session.Session, error) {
	sess, err := b.sessions.GetOrCreate(ctx, id.SessionKey())
	if err != nil {
		return nil, err
	}
	if sess.Data.OrgID == "" {
		sess.Data.OrgID = id.OrgID
		if err := sess.Save(); err != nil {
			return nil, err
		}
	}
	return sess, nil
}
