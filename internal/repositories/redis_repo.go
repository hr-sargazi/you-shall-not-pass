package repositories

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

// RateRepo defines the interface for rate limiting storage operations.
// This abstraction allows swapping Redis implementation with other storage backends
// (e.g., in-memory for testing, or other distributed stores).
type RateRepo interface {
	// Pipeline operations for atomic batch execution
	Pipeline() redis.Pipeliner
	ExecPipeline(pipe redis.Pipeliner) ([]redis.Cmder, error)
	
	// Sorted set operations for sliding window algorithm
	ZRemRangeByScore(key, min, max string) *redis.IntCmd // Remove old entries
	ZAdd(key string, z redis.Z) *redis.IntCmd            // Add request timestamp
	ZCard(key string) *redis.IntCmd                      // Count requests in window
	ZRem(key string, members ...interface{}) *redis.IntCmd // Remove specific entry
	
	// Key management
	Expire(key string, expiration time.Duration) *redis.BoolCmd // Set TTL
	
	// Lua script execution (for leaky bucket algorithm)
	Eval(script string, keys []string, args ...interface{}) *redis.Cmd
}

// redisRepo implements RateRepo using Redis as the storage backend.
type redisRepo struct {
	client *redis.Client
}

// NewRedisRepository creates a new Redis-based rate limiting repository.
func NewRedisRepository(client *redis.Client) RateRepo {
	return &redisRepo{client: client}
}

// Pipeline creates a new Redis pipeline for batch operations.
func (r *redisRepo) Pipeline() redis.Pipeliner {
	return r.client.Pipeline()
}

// ExecPipeline executes a Redis pipeline atomically.
func (r *redisRepo) ExecPipeline(pipe redis.Pipeliner) ([]redis.Cmder, error) {
	return pipe.Exec(context.Background())
}

// ZRemRangeByScore removes sorted set members with scores in the specified range.
// Used to clean up old request timestamps outside the sliding window.
func (r *redisRepo) ZRemRangeByScore(key, min, max string) *redis.IntCmd {
	return r.client.ZRemRangeByScore(context.Background(), key, min, max)
}

// ZAdd adds a member with score to the sorted set.
// Used to record request timestamps in the sliding window.
func (r *redisRepo) ZAdd(key string, z redis.Z) *redis.IntCmd {
	return r.client.ZAdd(context.Background(), key, z)
}

// ZCard returns the cardinality (count) of the sorted set.
// Used to count requests within the current sliding window.
func (r *redisRepo) ZCard(key string) *redis.IntCmd {
	return r.client.ZCard(context.Background(), key)
}

// Expire sets the expiration time for a key.
// Used to automatically clean up rate limit keys after they're no longer needed.
func (r *redisRepo) Expire(key string, expiration time.Duration) *redis.BoolCmd {
	return r.client.Expire(context.Background(), key, expiration)
}

// ZRem removes one or more members from the sorted set.
// Used to clean up when a request exceeds the rate limit.
func (r *redisRepo) ZRem(key string, members ...interface{}) *redis.IntCmd {
	return r.client.ZRem(context.Background(), key, members...)
}

// Eval executes a Lua script in Redis.
// Used by the leaky bucket algorithm for atomic operations.
func (r *redisRepo) Eval(script string, keys []string, args ...interface{}) *redis.Cmd {
	return r.client.Eval(context.Background(), script, keys, args...)
}
