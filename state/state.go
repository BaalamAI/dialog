package state

import (
	"context"

	"github.com/baalamai/dialog/session"
)

// State holds the conversation state for a single pipeline request.
// It wraps a [session.Session] and provides convenience methods for
// checking phase flags, building summaries, and mutating state.
type State struct {
	Session  *session.Session
	Org      string
	OrgID    string
	Channel  string
	SenderID string

	// unexported
	flagCache   map[string]bool // cached boolean coercions of Session.Data.State
	memoryStore MemoryStore     // cross-session memory port
}

// initMemory loads persistent user memory from previous sessions. When
// the memory store is nil, the resulting State has an empty Memory map.
func (st *State) initMemory(ctx context.Context, orgID, userID string) {
	if st.Session.Data.State == nil {
		st.Session.Data.State = map[string]any{}
		st.Session.Data.Step = 1
	}

	if st.memoryStore == nil {
		st.Session.Data.Memory = map[string]any{}
		return
	}

	memory, err := st.memoryStore.GetUserMemory(ctx, st.Session.Data.ID, orgID, userID)
	if err != nil || memory == nil {
		st.Session.Data.Memory = map[string]any{}
		return
	}
	st.Session.Data.Memory = memory
}
