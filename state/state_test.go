package state

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/baalamai/dialog/session"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- in-memory session.Store + mock MemoryStore for tests ---

type memSessionStore struct {
	mu    sync.Mutex
	items map[string]*session.Data
}

func newMemSessionStore() *memSessionStore {
	return &memSessionStore{items: map[string]*session.Data{}}
}

func (m *memSessionStore) Load(_ context.Context, id string) (*session.Data, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	d, ok := m.items[id]
	if !ok {
		return nil, nil
	}
	cp := *d
	return &cp, nil
}

func (m *memSessionStore) Save(_ context.Context, id string, data *session.Data, _ time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if existing, ok := m.items[id]; ok && data.Version <= existing.Version {
		return session.ErrStale
	}
	cp := *data
	m.items[id] = &cp
	return nil
}

func (m *memSessionStore) Delete(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.items, id)
	return nil
}

func (m *memSessionStore) TTL(_ context.Context, _ string) (time.Duration, error) {
	return time.Hour, nil
}

func (m *memSessionStore) Expire(_ context.Context, _ string, _ time.Duration) error {
	return nil
}

type mockMemoryStore struct {
	memory map[string]any
	err    error
	calls  int
}

func (m *mockMemoryStore) GetUserMemory(_ context.Context, _, _, _ string) (map[string]any, error) {
	m.calls++
	return m.memory, m.err
}

// newTestState creates a minimal State for unit testing without a Builder.
func newTestState(stateMap map[string]any) *State {
	if stateMap == nil {
		stateMap = map[string]any{}
	}
	sess := &session.Session{}
	sess.Data = &session.Data{
		State:    stateMap,
		Messages: []session.Message{},
	}
	return &State{
		Org:     "test-org",
		OrgID:   "test-org-id",
		Session: sess,
	}
}

// --- Builder.Create ---

func TestBuilder_Create_NewState(t *testing.T) {
	mem := &mockMemoryStore{memory: map[string]any{"phone": "555"}}
	b := NewBuilder(session.NewManager(newMemSessionStore()), mem)

	st, err := b.Create(context.Background(), ConversationID{
		OrgID:    "org-1",
		SenderID: "user-1",
		Channel:  "whatsapp",
		Org:      "Acme",
	})
	require.NoError(t, err)
	require.NotNil(t, st)

	assert.Equal(t, "Acme", st.Org)
	assert.Equal(t, "org-1", st.OrgID)
	assert.Equal(t, "whatsapp", st.Channel)
	assert.Equal(t, "user-1", st.SenderID)
	assert.Equal(t, "org-1:user-1", st.Session.ID)
	assert.Equal(t, "555", st.Session.Data.Memory["phone"])
	assert.Equal(t, 1, mem.calls)
}

func TestBuilder_Create_StampsOrgIDOnFirstUse(t *testing.T) {
	store := newMemSessionStore()
	b := NewBuilder(session.NewManager(store), &mockMemoryStore{})

	_, err := b.Create(context.Background(), ConversationID{OrgID: "org-1", SenderID: "user-1"})
	require.NoError(t, err)

	saved, _ := store.Load(context.Background(), "org-1:user-1")
	require.NotNil(t, saved)
	assert.Equal(t, "org-1", saved.OrgID)
}

func TestBuilder_Create_PreservesExistingState(t *testing.T) {
	store := newMemSessionStore()
	store.items["org-1:user-1"] = &session.Data{
		ID:    "preexisting",
		OrgID: "org-1",
		State: map[string]any{"crop": "maíz"},
		Step:  3,
	}
	b := NewBuilder(session.NewManager(store), &mockMemoryStore{})

	st, err := b.Create(context.Background(), ConversationID{OrgID: "org-1", SenderID: "user-1"})
	require.NoError(t, err)
	assert.Equal(t, "maíz", st.Session.Data.State["crop"])
	assert.Equal(t, int32(3), st.Session.Data.Step)
}

func TestBuilder_Create_OptOverridesMemoryStore(t *testing.T) {
	defaultMem := &mockMemoryStore{memory: map[string]any{"phone": "default"}}
	overrideMem := &mockMemoryStore{memory: map[string]any{"phone": "override"}}
	b := NewBuilder(session.NewManager(newMemSessionStore()), defaultMem)

	st, err := b.Create(context.Background(),
		ConversationID{OrgID: "org-1", SenderID: "user-1"},
		WithMemoryStore(overrideMem),
	)
	require.NoError(t, err)
	assert.Equal(t, "override", st.Session.Data.Memory["phone"])
	assert.Equal(t, 0, defaultMem.calls)
	assert.Equal(t, 1, overrideMem.calls)
}

func TestBuilder_Create_MemoryStoreError_FallsBack(t *testing.T) {
	failing := &mockMemoryStore{err: errors.New("mongo down")}
	b := NewBuilder(session.NewManager(newMemSessionStore()), failing)

	st, err := b.Create(context.Background(), ConversationID{OrgID: "org-1", SenderID: "user-1"})
	require.NoError(t, err)
	assert.NotNil(t, st.Session.Data.Memory)
	assert.Empty(t, st.Session.Data.Memory)
}

// --- Builder.Load ---

func TestBuilder_Load_RecoversOrgIDFromSession(t *testing.T) {
	store := newMemSessionStore()
	store.items["org-1:user-1"] = &session.Data{
		ID:    "preexisting",
		OrgID: "org-1",
		State: map[string]any{},
	}
	b := NewBuilder(session.NewManager(store), &mockMemoryStore{})

	st, err := b.Load(context.Background(), "org-1:user-1")
	require.NoError(t, err)
	assert.Equal(t, "org-1", st.OrgID)
	assert.Equal(t, "user-1", st.SenderID)
}

func TestBuilder_Load_NoColon_FallsBackToWholeAsSenderID(t *testing.T) {
	store := newMemSessionStore()
	b := NewBuilder(session.NewManager(store), &mockMemoryStore{})

	st, err := b.Load(context.Background(), "no-colon-key")
	require.NoError(t, err)
	assert.Equal(t, "no-colon-key", st.SenderID)
}

// --- ConversationID ---

func TestConversationID_SessionKey(t *testing.T) {
	id := ConversationID{OrgID: "org-1", SenderID: "user-1"}
	assert.Equal(t, "org-1:user-1", id.SessionKey())
}

// --- Mutation ---

func TestMutateState_FlagCacheSyncsWithSessionState(t *testing.T) {
	st := newTestState(map[string]any{"a": true, "b": true})
	rules := map[string][]string{"rule_ab": {"a", "b"}}

	st.MutateState(rules)

	assert.True(t, st.flagCache["rule_ab"])
	assert.Equal(t, true, st.Session.Data.State["rule_ab"])
}

func TestUpdateState_DoesNotOverwriteFalse(t *testing.T) {
	st := newTestState(map[string]any{"flag": false})
	st.UpdateState(map[string]any{"flag": true})
	// false is not nil and not "", so it won't be overwritten.
	assert.Equal(t, false, st.Session.Data.State["flag"])
}

func TestUpdateState_MultipleCallsAccumulate(t *testing.T) {
	st := newTestState(map[string]any{})
	st.UpdateState(map[string]any{"a": "first"})
	st.UpdateState(map[string]any{"b": "second"})
	st.UpdateState(map[string]any{"a": "ignored"}) // a already has value
	assert.Equal(t, "first", st.Session.Data.State["a"])
	assert.Equal(t, "second", st.Session.Data.State["b"])
}

func TestStepConstants(t *testing.T) {
	assert.Equal(t, int32(10), StepPaymentLink)
	assert.Equal(t, int32(2), StepTransfer)
}

// --- Summaries ---

func TestState_NoSummaryOrHistoryFields(t *testing.T) {
	st := newTestState(map[string]any{"crop": "maíz"})
	st.SenderID = "12345"
	st.Channel = "whatsapp"

	summary := st.GetStateSummary()
	assert.Contains(t, summary, "crop: maíz")

	st.Session.Data.Memory = map[string]any{"phone": "99999"}
	memory := st.GetMemorySummary()
	assert.Contains(t, memory, "phone: 99999")

	st.Session.Data.Messages = []session.Message{{Role: "user", Text: "hola"}}
	history := st.GetConversationHistory()
	assert.Contains(t, history, "user: hola")

	assert.NotEqual(t, summary, memory)
	assert.NotEqual(t, summary, history)
}

func TestGetConversationHistory_LargeHistory(t *testing.T) {
	st := newTestState(nil)
	msgs := make([]session.Message, 100)
	for i := range msgs {
		role := "user"
		if i%2 == 1 {
			role = "model"
		}
		msgs[i] = session.Message{Role: role, Text: "message"}
	}
	st.Session.Data.Messages = msgs

	result := st.GetConversationHistory()
	assert.Contains(t, result, "Historia de la conversación")
	count := 0
	for i := 0; i < len(result); i++ {
		if i+7 <= len(result) && result[i:i+7] == "message" {
			count++
		}
	}
	assert.Equal(t, 100, count)
}

func TestState_FlagCacheIsUnexported(t *testing.T) {
	st := newTestState(map[string]any{"a": true, "b": false})

	assert.Nil(t, st.flagCache)

	st.State2Bool()
	assert.NotNil(t, st.flagCache)
	assert.True(t, st.flagCache["a"])
	assert.False(t, st.flagCache["b"])
}

// --- Phase flags ---

func TestPhaseFlags_IsXxxComplete(t *testing.T) {
	st := newTestState(map[string]any{
		KeyDiagnosticComplete: true,
		KeyCatalogComplete:    false,
		KeyChosenPayment:      true,
	})
	assert.True(t, st.IsDiagnosticComplete())
	assert.False(t, st.IsCatalogComplete())
	assert.True(t, st.IsPaymentChosen())
}

// --- Order ---

func TestParseOrderItems_FromAnySlice(t *testing.T) {
	raw := []any{
		map[string]any{"product_name": "Bio BTBP", "quantity": "2", "unit_price": "150"},
	}
	items := ParseOrderItems(raw)
	require.Len(t, items, 1)
	assert.Equal(t, "Bio BTBP", items[0].ProductName)
	assert.Equal(t, "2", items[0].Quantity)
}
