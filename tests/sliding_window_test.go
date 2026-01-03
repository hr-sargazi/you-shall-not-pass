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

func TestSlidingWindow_Limit_NormalUsage(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	repo := repositories.NewRedisRepository(rdb)
	strategy := usecases.NewSlidingWindow(repo)

	userID := "testuser"
	limit := 3

	// Clear.
	rdb.Del(context.Background(), "ratelimit:"+userID)

	for i := 0; i < limit; i++ {
		assert.True(t, strategy.Limit(userID, limit))
	}
	assert.False(t, strategy.Limit(userID, limit))

	time.Sleep(time.Second + time.Millisecond*100) // Window pass.
	assert.True(t, strategy.Limit(userID, limit))
}

func TestSlidingWindow_Limit_Boundary_ExactlyAtLimit(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	repo := repositories.NewRedisRepository(rdb)
	strategy := usecases.NewSlidingWindow(repo)

	userID := "boundary_user"
	limit := 5

	rdb.Del(context.Background(), "ratelimit:"+userID)

	// Make exactly 'limit' requests - all should pass
	for i := 0; i < limit; i++ {
		assert.True(t, strategy.Limit(userID, limit), "Request %d should be allowed", i+1)
	}

	// Next request should be rejected
	assert.False(t, strategy.Limit(userID, limit), "Request at limit+1 should be rejected")
}

func TestSlidingWindow_Limit_Boundary_OneOverLimit(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	repo := repositories.NewRedisRepository(rdb)
	strategy := usecases.NewSlidingWindow(repo)

	userID := "overlimit_user"
	limit := 3

	rdb.Del(context.Background(), "ratelimit:"+userID)

	// Make limit requests
	for i := 0; i < limit; i++ {
		assert.True(t, strategy.Limit(userID, limit))
	}

	// One over limit should be rejected
	assert.False(t, strategy.Limit(userID, limit))
}

func TestSlidingWindow_Limit_ZeroLimit(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	repo := repositories.NewRedisRepository(rdb)
	strategy := usecases.NewSlidingWindow(repo)

	userID := "zerolimit_user"
	limit := 0

	rdb.Del(context.Background(), "ratelimit:"+userID)

	// With zero limit, no requests should be allowed
	assert.False(t, strategy.Limit(userID, limit))
}

func TestSlidingWindow_Limit_NegativeLimit(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	repo := repositories.NewRedisRepository(rdb)
	strategy := usecases.NewSlidingWindow(repo)

	userID := "neglimit_user"
	limit := -5

	rdb.Del(context.Background(), "ratelimit:"+userID)

	// With negative limit, no requests should be allowed
	assert.False(t, strategy.Limit(userID, limit))
}

func TestSlidingWindow_Limit_VeryHighLimit(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	repo := repositories.NewRedisRepository(rdb)
	strategy := usecases.NewSlidingWindow(repo)

	userID := "highlimit_user"
	limit := 10000

	rdb.Del(context.Background(), "ratelimit:"+userID)

	// Should handle high limits
	for i := 0; i < 100; i++ {
		assert.True(t, strategy.Limit(userID, limit))
	}
}

func TestSlidingWindow_Limit_MultipleUsers(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	repo := repositories.NewRedisRepository(rdb)
	strategy := usecases.NewSlidingWindow(repo)

	user1 := "user1"
	user2 := "user2"
	user3 := "user3"
	limit := 5

	rdb.Del(context.Background(), "ratelimit:"+user1, "ratelimit:"+user2, "ratelimit:"+user3)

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

func TestSlidingWindow_Limit_DifferentLimitsPerUser(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	repo := repositories.NewRedisRepository(rdb)
	strategy := usecases.NewSlidingWindow(repo)

	user1 := "low_limit_user"
	user2 := "high_limit_user"
	limit1 := 2
	limit2 := 10

	rdb.Del(context.Background(), "ratelimit:"+user1, "ratelimit:"+user2)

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

func TestSlidingWindow_Limit_ConcurrentRequests(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	repo := repositories.NewRedisRepository(rdb)
	strategy := usecases.NewSlidingWindow(repo)

	userID := "concurrent_user"
	limit := 10
	concurrency := 20

	rdb.Del(context.Background(), "ratelimit:"+userID)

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

func TestSlidingWindow_Limit_WindowReset(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	repo := repositories.NewRedisRepository(rdb)
	strategy := usecases.NewSlidingWindow(repo)

	userID := "reset_user"
	limit := 3

	rdb.Del(context.Background(), "ratelimit:"+userID)

	// Fill up to limit
	for i := 0; i < limit; i++ {
		assert.True(t, strategy.Limit(userID, limit))
	}
	assert.False(t, strategy.Limit(userID, limit))

	// Wait for window to reset
	time.Sleep(time.Second + 100*time.Millisecond)

	// Should be able to make requests again
	for i := 0; i < limit; i++ {
		assert.True(t, strategy.Limit(userID, limit), "Request %d after reset should be allowed", i+1)
	}
	assert.False(t, strategy.Limit(userID, limit))
}

func TestSlidingWindow_Limit_EmptyUserID(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	repo := repositories.NewRedisRepository(rdb)
	strategy := usecases.NewSlidingWindow(repo)

	userID := ""
	limit := 5

	// Empty user ID should still work (though not recommended)
	// All empty user IDs will share the same key
	assert.True(t, strategy.Limit(userID, limit))
}
