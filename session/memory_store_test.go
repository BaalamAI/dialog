package session

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// memoryStore is an in-memory Store for tests. It honors the same
// optimistic-versioning contract as RedisStore: Save fails with
// ErrStale if the persisted version is >= the incoming version.
type memoryStore struct {
	mu    sync.Mutex
	items map[string]*memoryEntry
}

type memoryEntry struct {
	data    Data
	expires time.Time
}

func newMemoryStore() *memoryStore {
	return &memoryStore{items: map[string]*memoryEntry{}}
}

func (m *memoryStore) Load(_ context.Context, id string) (*Data, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	entry, ok := m.items[id]
	if !ok {
		return nil, nil
	}
	if !entry.expires.IsZero() && time.Now().After(entry.expires) {
		delete(m.items, id)
		return nil, nil
	}
	cp := entry.data
	return &cp, nil
}

func (m *memoryStore) Save(_ context.Context, id string, data *Data, ttl time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if existing, ok := m.items[id]; ok {
		if data.Version <= existing.data.Version {
			return ErrStale
		}
	}
	m.items[id] = &memoryEntry{
		data:    *data,
		expires: time.Now().Add(ttl),
	}
	return nil
}

func (m *memoryStore) Delete(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.items, id)
	return nil
}

func (m *memoryStore) TTL(_ context.Context, id string) (time.Duration, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	entry, ok := m.items[id]
	if !ok {
		return 0, nil
	}
	return time.Until(entry.expires), nil
}

func (m *memoryStore) Expire(_ context.Context, id string, ttl time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if entry, ok := m.items[id]; ok {
		entry.expires = time.Now().Add(ttl)
	}
	return nil
}

// --- Manager tests (no Redis required) ---

func TestManager_GetOrCreate_NewSession(t *testing.T) {
	m := NewManager(newMemoryStore())
	sess, err := m.GetOrCreate(context.Background(), "org:user")
	require.NoError(t, err)
	require.NotNil(t, sess)
	assert.Equal(t, "org:user", sess.ID)
	assert.True(t, sess.Data.IsAgentActive)
	assert.Empty(t, sess.Data.Messages)
}

func TestManager_GetOrCreate_LoadsExisting(t *testing.T) {
	store := newMemoryStore()
	m := NewManager(store)

	first, err := m.GetOrCreate(context.Background(), "org:user")
	require.NoError(t, err)
	require.NoError(t, first.UpdateState(map[string]any{"crop": "corn"}))

	loaded, err := m.GetOrCreate(context.Background(), "org:user")
	require.NoError(t, err)
	assert.Equal(t, "corn", loaded.Data.State["crop"])
}

func TestManager_Get_ReturnsNilWhenMissing(t *testing.T) {
	m := NewManager(newMemoryStore())
	sess, err := m.Get(context.Background(), "missing")
	require.NoError(t, err)
	assert.Nil(t, sess)
}

func TestSession_Save_StaleVersion(t *testing.T) {
	store := newMemoryStore()
	m := NewManager(store)

	a, err := m.GetOrCreate(context.Background(), "org:user")
	require.NoError(t, err)
	b, err := m.GetOrCreate(context.Background(), "org:user")
	require.NoError(t, err)

	require.NoError(t, a.UpdateState(map[string]any{"first": true}))

	err = b.UpdateState(map[string]any{"second": true})
	assert.ErrorIs(t, err, ErrStale)
}

func TestSession_WithTTL_Override(t *testing.T) {
	store := newMemoryStore()
	m := NewManager(store)

	sess, err := m.GetOrCreate(context.Background(), "org:user", WithTTL(2*time.Hour))
	require.NoError(t, err)

	ttl, err := sess.GetTTL()
	require.NoError(t, err)
	assert.Greater(t, ttl, time.Hour)
	assert.Less(t, ttl, 3*time.Hour)
}

func TestSession_EvalSuffix_ShortTTL(t *testing.T) {
	store := newMemoryStore()
	m := NewManager(store)

	sess, err := m.GetOrCreate(context.Background(), "org:user-eval")
	require.NoError(t, err)

	ttl, err := sess.GetTTL()
	require.NoError(t, err)
	assert.LessOrEqual(t, ttl, EvalTTL)
}

func TestSession_AddMessage_PersistsViaStore(t *testing.T) {
	store := newMemoryStore()
	m := NewManager(store)

	sess, err := m.GetOrCreate(context.Background(), "org:user")
	require.NoError(t, err)
	require.NoError(t, sess.AddMessage("user", "hola"))

	reloaded, err := m.Get(context.Background(), "org:user")
	require.NoError(t, err)
	require.NotNil(t, reloaded)
	require.Len(t, reloaded.Data.Messages, 1)
	assert.Equal(t, "hola", reloaded.Data.Messages[0].Text)
}

func TestSession_Delete_RemovesFromStore(t *testing.T) {
	store := newMemoryStore()
	m := NewManager(store)

	sess, err := m.GetOrCreate(context.Background(), "org:user")
	require.NoError(t, err)
	require.NoError(t, sess.Delete())

	gone, err := m.Get(context.Background(), "org:user")
	require.NoError(t, err)
	assert.Nil(t, gone)
}

func TestSession_Hooks_FireAfterSave(t *testing.T) {
	store := newMemoryStore()
	m := NewManager(store)

	var calls []SaveEvent
	hooks := &Hooks{
		AfterSave: []SaveHook{
			func(e SaveEvent) { calls = append(calls, e) },
		},
	}

	sess, err := m.GetOrCreate(context.Background(), "org:user", WithHooks(hooks))
	require.NoError(t, err)
	require.NoError(t, sess.UpdateState(map[string]any{"k": "v"}))

	require.GreaterOrEqual(t, len(calls), 1)
	assert.Equal(t, "org:user", calls[len(calls)-1].SessionID)
	assert.NoError(t, calls[len(calls)-1].Err)
}
