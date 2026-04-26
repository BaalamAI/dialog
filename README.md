# dialog

Hexagonal session and state management for agent-driven conversational pipelines.

Two packages:

- **`session/`** — session persistence with optimistic concurrency (`Manager`, `Session`, `Store` port, `RedisStore` adapter).
- **`state/`** — conversation state layered on top of a session: phase flags, mutation rules, prompt-ready summaries, cross-session memory (`Builder`, `State`, `MemoryStore` port).

## Quick start

```go
import (
    "github.com/baalamai/dialog/session"
    "github.com/baalamai/dialog/state"
    "github.com/redis/go-redis/v9"
)

// Composition root.
redisClient := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
sessions := session.NewManager(session.NewRedisStore(redisClient))
builder := state.NewBuilder(sessions, myMemoryStore) // myMemoryStore: state.MemoryStore

// Build a conversation state.
st, err := builder.Create(ctx, state.ConversationID{
    OrgID: "acme", SenderID: "user-123", Channel: "whatsapp",
})
```

## Design

- **No globals.** Construct `Manager` and `Builder` once at startup and pass them down.
- **Ports in lib, adapters in caller.** `Store` and `MemoryStore` interfaces live here. The Redis adapter ships as a default; bring your own for Postgres, in-memory tests, etc.
- **Optimistic concurrency.** `Store.Save` returns `ErrStale` when a newer version is already persisted. Callers reload and retry.
