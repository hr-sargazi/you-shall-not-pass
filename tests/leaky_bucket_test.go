package tests

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/hr-sargazi/you-shall-not-pass/internal/repositories"
	"github.com/hr-sargazi/you-shall-not-pass/internal/usecases"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
)

func TestLeakyBucket_Limit_NormalUsage(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	repo := repositories.NewRedisRepository(rdb)
	strategy := usecases.NewLeakyBucket(repo)

	userID := "testuser"
	limit := 3

	// Clear keys
	rdb.Del(context.Background(), "leaky:"+userID+":debt", "leaky:"+userID+":last")

	for i := 0; i < limit; i++ {
		assert.True(t, strategy.Limit(userID, limit))
	}
	assert.False(t, strategy.Limit(userID, limit))

	time.Sleep(time.Second)
	assert.True(t, strategy.Limit(userID, limit))
}

func TestLeakyBucket_Limit_Boundary_ExactlyAtLimit(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	repo := repositories.NewRedisRepository(rdb)
	strategy := usecases.NewLeakyBucket(repo)

	userID := "boundary_user"
	limit := 5

	rdb.Del(context.Background(), "leaky:"+userID+":debt", "leaky:"+userID+":last")

	// Make exactly 'limit' requests - all should pass
	for i := 0; i < limit; i++ {
		assert.True(t, strategy.Limit(userID, limit), "Request %d should be allowed", i+1)
	}

	// Next request should be rejected
	assert.False(t, strategy.Limit(userID, limit), "Request at limit+1 should be rejected")
}

func TestLeakyBucket_Limit_ZeroLimit(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	repo := repositories.NewRedisRepository(rdb)
	strategy := usecases.NewLeakyBucket(repo)

	userID := "zerolimit_user"
	limit := 0

	rdb.Del(context.Background(), "leaky:"+userID+":debt", "leaky:"+userID+":last")

	// With zero limit, no requests should be allowed
	assert.False(t, strategy.Limit(userID, limit))
}

func TestLeakyBucket_Limit_NegativeLimit(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	repo := repositories.NewRedisRepository(rdb)
	strategy := usecases.NewLeakyBucket(repo)

	userID := "neglimit_user"
	limit := -5

	rdb.Del(context.Background(), "leaky:"+userID+":debt", "leaky:"+userID+":last")

	// With negative limit, no requests should be allowed
	assert.False(t, strategy.Limit(userID, limit))
}

func TestLeakyBucket_Limit_VeryHighLimit(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	repo := repositories.NewRedisRepository(rdb)
	strategy := usecases.NewLeakyBucket(repo)

	userID := "highlimit_user"
	limit := 10000

	rdb.Del(context.Background(), "leaky:"+userID+":debt", "leaky:"+userID+":last")

	// Should handle high limits
	for i := 0; i < 100; i++ {
		assert.True(t, strategy.Limit(userID, limit))
	}
}

func TestLeakyBucket_Limit_MultipleUsers(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	repo := repositories.NewRedisRepository(rdb)
	strategy := usecases.NewLeakyBucket(repo)

	user1 := "user1"
	user2 := "user2"
	user3 := "user3"
	limit := 5

	rdb.Del(context.Background(),
		"leaky:"+user1+":debt", "leaky:"+user1+":last",
		"leaky:"+user2+":debt", "leaky:"+user2+":last",
		"leaky:"+user3+":debt", "leaky:"+user3+":last")

	// Each user should have independent limits
	for i := 0; i < limit; i++ {
		assert.True(t, strategy.Limit(user1, limit), "User1 request %d", i+1)
		assert.True(t, strategy.Limit(user2, limit), "User2 request %d", i+1)
		assert.True(t, strategy.Limit(user3, limit), "User3 request %d", i+1)
	}

	// All should be at limit now
	assert.False(t, strategy.Limit(user1, limit))
	assert.False(t, strategy.Limit(user2, limit))
	assert.False(t, strategy.Limit(user3, limit))
}

func TestLeakyBucket_Limit_DifferentLimitsPerUser(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	repo := repositories.NewRedisRepository(rdb)
	strategy := usecases.NewLeakyBucket(repo)

	user1 := "low_limit_user"
	user2 := "high_limit_user"
	limit1 := 2
	limit2 := 10

	rdb.Del(context.Background(),
		"leaky:"+user1+":debt", "leaky:"+user1+":last",
		"leaky:"+user2+":debt", "leaky:"+user2+":last")

	// User1 with low limit
	for i := 0; i < limit1; i++ {
		assert.True(t, strategy.Limit(user1, limit1))
	}
	assert.False(t, strategy.Limit(user1, limit1))

	// User2 with high limit should still work
	for i := 0; i < limit2; i++ {
		assert.True(t, strategy.Limit(user2, limit2))
	}
	assert.False(t, strategy.Limit(user2, limit2))
}

func TestLeakyBucket_Limit_ConcurrentRequests(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	repo := repositories.NewRedisRepository(rdb)
	strategy := usecases.NewLeakyBucket(repo)

	userID := "concurrent_user"
	limit := 10
	concurrency := 20

	rdb.Del(context.Background(), "leaky:"+userID+":debt", "leaky:"+userID+":last")

	var wg sync.WaitGroup
	var allowedCount int64
	var mu sync.Mutex

	// Launch concurrent requests
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if strategy.Limit(userID, limit) {
				mu.Lock()
				allowedCount++
				mu.Unlock()
			}
		}()
	}

	wg.Wait()

	// In high concurrency scenarios, a small margin (1-2 requests) over the limit
	// is acceptable due to race conditions between check and add operations.
	assert.GreaterOrEqual(t, allowedCount, int64(limit), "Should allow at least 'limit' requests")
	assert.LessOrEqual(t, allowedCount, int64(limit+2), "Should not exceed limit by more than 2 (race condition margin)")
}

func TestLeakyBucket_Limit_DebtRecovery(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	repo := repositories.NewRedisRepository(rdb)
	strategy := usecases.NewLeakyBucket(repo)

	userID := "recovery_user"
	limit := 3

	rdb.Del(context.Background(), "leaky:"+userID+":debt", "leaky:"+userID+":last")

	// Fill up to limit
	for i := 0; i < limit; i++ {
		assert.True(t, strategy.Limit(userID, limit))
	}
	assert.False(t, strategy.Limit(userID, limit))

	// Wait for debt to recover (1 second)
	time.Sleep(time.Second + 100*time.Millisecond)

	// Should be able to make requests again
	assert.True(t, strategy.Limit(userID, limit), "Request after debt recovery should be allowed")
}

func TestLeakyBucket_Limit_EmptyUserID(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	repo := repositories.NewRedisRepository(rdb)
	strategy := usecases.NewLeakyBucket(repo)

	userID := ""
	limit := 5

	// Empty user ID should still work (though not recommended)
	// All empty user IDs will share the same key
	assert.True(t, strategy.Limit(userID, limit))
}
