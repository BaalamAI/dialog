package session

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisStore is the Redis-backed implementation of [Store].
// It performs optimistic concurrency via a Lua CAS script keyed on
// [Data.Version].
type RedisStore struct {
	client *redis.Client
}

// NewRedisStore returns a [Store] backed by the given Redis client.
func NewRedisStore(client *redis.Client) *RedisStore {
	return &RedisStore{client: client}
}

// versionedSave only writes if the incoming version is greater than the
// stored version (or the key does not exist).
//
//	KEYS[1] = session key
//	ARGV[1] = serialized JSON
//	ARGV[2] = TTL in seconds
//	ARGV[3] = incoming version (string)
var versionedSave = redis.NewScript(`
local current = redis.call('GET', KEYS[1])
if current == false then
    redis.call('SET', KEYS[1], ARGV[1], 'EX', tonumber(ARGV[2]))
    return 1
end
local ok, doc = pcall(cjson.decode, current)
if not ok then
    redis.call('SET', KEYS[1], ARGV[1], 'EX', tonumber(ARGV[2]))
    return 1
end
local stored = tonumber(doc.version) or 0
if tonumber(ARGV[3]) > stored then
    redis.call('SET', KEYS[1], ARGV[1], 'EX', tonumber(ARGV[2]))
    return 1
end
return 0
`)

func (r *RedisStore) Load(ctx context.Context, id string) (*Data, error) {
	raw, err := r.client.Get(ctx, id).Result()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("redis store: get: %w", err)
	}
	var data Data
	if err := json.Unmarshal([]byte(raw), &data); err != nil {
		return nil, fmt.Errorf("redis store: unmarshal: %w", err)
	}
	return &data, nil
}

func (r *RedisStore) Save(ctx context.Context, id string, data *Data, ttl time.Duration) error {
	payload, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("redis store: marshal: %w", err)
	}
	result, err := versionedSave.Run(ctx, r.client, []string{id}, payload, int(ttl.Seconds()), data.Version).Int()
	if err != nil {
		return fmt.Errorf("redis store: save: %w", err)
	}
	if result == 0 {
		return ErrStale
	}
	return nil
}

func (r *RedisStore) Delete(ctx context.Context, id string) error {
	if err := r.client.Del(ctx, id).Err(); err != nil {
		return fmt.Errorf("redis store: delete: %w", err)
	}
	return nil
}

func (r *RedisStore) TTL(ctx context.Context, id string) (time.Duration, error) {
	ttl, err := r.client.TTL(ctx, id).Result()
	if err != nil {
		return 0, fmt.Errorf("redis store: ttl: %w", err)
	}
	return ttl, nil
}

func (r *RedisStore) Expire(ctx context.Context, id string, ttl time.Duration) error {
	if err := r.client.Expire(ctx, id, ttl).Err(); err != nil {
		return fmt.Errorf("redis store: expire: %w", err)
	}
	return nil
}
