package session

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testKey returns a unique Redis key for each test to avoid cross-test interference.
func testKey(t *testing.T) string {
	t.Helper()
	return fmt.Sprintf("test:%s:%d", t.Name(), time.Now().UnixNano())
}

// skipIfNotIntegration skips the test unless INTEGRATION=1 is set.
func skipIfNotIntegration(t *testing.T) {
	t.Helper()
	if os.Getenv("INTEGRATION") == "" {
		t.Skip("set INTEGRATION=1 to run integration tests (requires Redis)")
	}
}

// integrationManager returns a Manager backed by the real Redis client.
// Tests that use this require INTEGRATION=1 and REDIS_URI.
func integrationManager(t *testing.T) *Manager {
	t.Helper()
	uri := os.Getenv("REDIS_URI")
	if uri == "" {
		t.Skip("set REDIS_URI to run integration tests")
	}
	opts, err := redis.ParseURL(uri)
	require.NoError(t, err)
	return NewManager(NewRedisStore(redis.NewClient(opts)))
}

// --- Manager.GetOrCreate ---

func TestGetOrCreate_CreatesNewSession(t *testing.T) {
	skipIfNotIntegration(t)

	m := integrationManager(t)
	ctx := context.Background()
	key := testKey(t)
	sess, err := m.GetOrCreate(ctx, key)
	require.NoError(t, err)
	require.NotNil(t, sess)
	t.Cleanup(func() { _ = sess.Delete() })

	assert.Equal(t, key, sess.ID)
	assert.NotNil(t, sess.Data)
	assert.True(t, sess.Data.IsAgentActive)
	assert.Empty(t, sess.Data.Messages)
	assert.Contains(t, sess.Data.ID, key)
}

func TestGetOrCreate_LoadsExistingSession(t *testing.T) {
	skipIfNotIntegration(t)

	m := integrationManager(t)
	ctx := context.Background()
	key := testKey(t)
	original, err := m.GetOrCreate(ctx, key)
	require.NoError(t, err)
	t.Cleanup(func() { _ = original.Delete() })

	original.Data.State = map[string]any{"crop": "corn"}
	require.NoError(t, original.Save())

	loaded, err := m.GetOrCreate(ctx, key)
	require.NoError(t, err)
	assert.Equal(t, "corn", loaded.Data.State["crop"])
}

// --- Manager.Get ---

func TestGet_ReturnsNilWhenNotFound(t *testing.T) {
	skipIfNotIntegration(t)

	m := integrationManager(t)
	sess, err := m.Get(context.Background(), testKey(t))
	require.NoError(t, err)
	assert.Nil(t, sess)
}

// --- AddMessage ---

func TestAddMessage_AppendsAndPersists(t *testing.T) {
	skipIfNotIntegration(t)

	m := integrationManager(t)
	ctx := context.Background()
	key := testKey(t)
	sess, err := m.GetOrCreate(ctx, key)
	require.NoError(t, err)
	t.Cleanup(func() { _ = sess.Delete() })

	require.NoError(t, sess.AddMessage("user", "hello"))
	require.NoError(t, sess.AddMessage("model", "hi there"))

	loaded, err := m.Get(ctx, key)
	require.NoError(t, err)
	require.Len(t, loaded.Data.Messages, 2)
	assert.Equal(t, "user", loaded.Data.Messages[0].Role)
	assert.Equal(t, "hello", loaded.Data.Messages[0].Text)
	assert.Equal(t, "model", loaded.Data.Messages[1].Role)
}

// --- Delete ---

func TestDelete_RemovesSessionFromRedis(t *testing.T) {
	skipIfNotIntegration(t)

	m := integrationManager(t)
	ctx := context.Background()
	key := testKey(t)
	sess, err := m.GetOrCreate(ctx, key)
	require.NoError(t, err)

	require.NoError(t, sess.Delete())

	gone, err := m.Get(ctx, key)
	require.NoError(t, err)
	assert.Nil(t, gone)
}

// --- ExtendTTL / GetTTL ---

func TestExtendTTL_UpdatesTTL(t *testing.T) {
	skipIfNotIntegration(t)

	m := integrationManager(t)
	key := testKey(t)
	sess, err := m.GetOrCreate(context.Background(), key)
	require.NoError(t, err)
	t.Cleanup(func() { _ = sess.Delete() })

	require.NoError(t, sess.ExtendTTL(2*time.Hour))

	ttl, err := sess.GetTTL()
	require.NoError(t, err)
	assert.Greater(t, ttl, time.Hour)
}
