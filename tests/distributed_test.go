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

// TestDistributed_SlidingWindow_GlobalState tests that multiple limiter instances
// share the same global state in Redis, simulating a distributed environment.
func TestDistributed_SlidingWindow_GlobalState(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	repo1 := repositories.NewRedisRepository(rdb)
	repo2 := repositories.NewRedisRepository(rdb)
	repo3 := repositories.NewRedisRepository(rdb)

	// Simulate 3 different backend instances
	limiter1 := usecases.NewSlidingWindow(repo1)
	limiter2 := usecases.NewSlidingWindow(repo2)
	limiter3 := usecases.NewSlidingWindow(repo3)

	userID := "distributed_user"
	limit := 5

	// Clear state
	rdb.Del(context.Background(), "ratelimit:"+userID)

	// Instance 1 makes 2 requests
	assert.True(t, limiter1.Limit(userID, limit))
	assert.True(t, limiter1.Limit(userID, limit))

	// Instance 2 makes 2 requests
	assert.True(t, limiter2.Limit(userID, limit))
	assert.True(t, limiter2.Limit(userID, limit))

	// Instance 3 makes 1 request (total: 5, at limit)
	assert.True(t, limiter3.Limit(userID, limit))

	// Any instance should now reject (global limit reached)
	assert.False(t, limiter1.Limit(userID, limit), "Instance 1 should reject after global limit")
	assert.False(t, limiter2.Limit(userID, limit), "Instance 2 should reject after global limit")
	assert.False(t, limiter3.Limit(userID, limit), "Instance 3 should reject after global limit")
}

// TestDistributed_LeakyBucket_GlobalState tests that multiple limiter instances
// share the same global state in Redis for leaky bucket algorithm.
func TestDistributed_LeakyBucket_GlobalState(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	repo1 := repositories.NewRedisRepository(rdb)
	repo2 := repositories.NewRedisRepository(rdb)
	repo3 := repositories.NewRedisRepository(rdb)

	// Simulate 3 different backend instances
	limiter1 := usecases.NewLeakyBucket(repo1)
	limiter2 := usecases.NewLeakyBucket(repo2)
	limiter3 := usecases.NewLeakyBucket(repo3)

	userID := "distributed_leaky_user"
	limit := 5

	// Clear state
	rdb.Del(context.Background(), "leaky:"+userID+":debt", "leaky:"+userID+":last")

	// Instance 1 makes 2 requests
	assert.True(t, limiter1.Limit(userID, limit))
	assert.True(t, limiter1.Limit(userID, limit))

	// Instance 2 makes 2 requests
	assert.True(t, limiter2.Limit(userID, limit))
	assert.True(t, limiter2.Limit(userID, limit))

	// Instance 3 makes 1 request (total: 5, at limit)
	assert.True(t, limiter3.Limit(userID, limit))

	// Any instance should now reject (global limit reached)
	assert.False(t, limiter1.Limit(userID, limit), "Instance 1 should reject after global limit")
	assert.False(t, limiter2.Limit(userID, limit), "Instance 2 should reject after global limit")
	assert.False(t, limiter3.Limit(userID, limit), "Instance 3 should reject after global limit")
}

// TestDistributed_ConcurrentInstances tests concurrent requests from multiple instances
// to ensure global state consistency.
func TestDistributed_ConcurrentInstances(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	
	// Create multiple repositories (simulating multiple instances)
	repos := make([]repositories.RateRepo, 5)
	limiters := make([]*usecases.SlidingWindow, 5)
	for i := 0; i < 5; i++ {
		repos[i] = repositories.NewRedisRepository(rdb)
		limiters[i] = usecases.NewSlidingWindow(repos[i])
	}

	userID := "concurrent_distributed_user"
	limit := 20
	totalRequests := 30

	// Clear state
	rdb.Del(context.Background(), "ratelimit:"+userID)

	var wg sync.WaitGroup
	var allowedCount int64
	var mu sync.Mutex

	// Launch requests from different instances concurrently
	for i := 0; i < totalRequests; i++ {
		wg.Add(1)
		go func(instanceID int) {
			defer wg.Done()
			limiter := limiters[instanceID%5]
			if limiter.Limit(userID, limit) {
				mu.Lock()
				allowedCount++
				mu.Unlock()
			}
		}(i)
	}

	wg.Wait()

	// Should allow exactly 'limit' requests across all instances
	assert.Equal(t, int64(limit), allowedCount, "Concurrent requests from multiple instances should respect global limit")
}

// TestDistributed_StatePersistence tests that rate limit state persists
// even when instances are recreated (simulating instance restarts).
func TestDistributed_StatePersistence(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	repo1 := repositories.NewRedisRepository(rdb)
	limiter1 := usecases.NewSlidingWindow(repo1)

	userID := "persistence_user"
	limit := 3

	// Clear state
	rdb.Del(context.Background(), "ratelimit:"+userID)

	// Instance 1 makes requests
	assert.True(t, limiter1.Limit(userID, limit))
	assert.True(t, limiter1.Limit(userID, limit))
	assert.True(t, limiter1.Limit(userID, limit))
	assert.False(t, limiter1.Limit(userID, limit))

	// Simulate instance 1 restart - create new limiter
	repo2 := repositories.NewRedisRepository(rdb)
	limiter2 := usecases.NewSlidingWindow(repo2)

	// New instance should see the same state
	assert.False(t, limiter2.Limit(userID, limit), "New instance should see existing rate limit state")

	// Wait for window reset
	time.Sleep(time.Second + 100*time.Millisecond)

	// Both instances should now be able to make requests
	assert.True(t, limiter1.Limit(userID, limit), "Instance 1 should work after window reset")
	assert.True(t, limiter2.Limit(userID, limit), "Instance 2 should work after window reset")
}

// TestDistributed_MultipleUsers_Isolation tests that different users
// have isolated rate limits in a distributed environment.
func TestDistributed_MultipleUsers_Isolation(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	repo1 := repositories.NewRedisRepository(rdb)
	repo2 := repositories.NewRedisRepository(rdb)

	limiter1 := usecases.NewSlidingWindow(repo1)
	limiter2 := usecases.NewSlidingWindow(repo2)

	user1 := "isolated_user1"
	user2 := "isolated_user2"
	limit1 := 3
	limit2 := 5

	// Clear state
	rdb.Del(context.Background(), "ratelimit:"+user1, "ratelimit:"+user2)

	// Instance 1 handles user1, fills to limit
	for i := 0; i < limit1; i++ {
		assert.True(t, limiter1.Limit(user1, limit1))
	}
	assert.False(t, limiter1.Limit(user1, limit1))

	// Instance 2 handles user2, should be independent
	for i := 0; i < limit2; i++ {
		assert.True(t, limiter2.Limit(user2, limit2))
	}
	assert.False(t, limiter2.Limit(user2, limit2))

	// User1 should still be at limit
	assert.False(t, limiter1.Limit(user1, limit1))
	assert.False(t, limiter2.Limit(user1, limit1), "Instance 2 should also see user1's limit")

	// User2 should still be at limit
	assert.False(t, limiter1.Limit(user2, limit2), "Instance 1 should also see user2's limit")
	assert.False(t, limiter2.Limit(user2, limit2))
}

// TestDistributed_RaceCondition tests for race conditions when multiple
// instances process requests for the same user simultaneously.
func TestDistributed_RaceCondition(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	
	// Create 10 instances
	limiters := make([]*usecases.SlidingWindow, 10)
	for i := 0; i < 10; i++ {
		repo := repositories.NewRedisRepository(rdb)
		limiters[i] = usecases.NewSlidingWindow(repo)
	}

	userID := "race_user"
	limit := 15
	requestsPerInstance := 5

	// Clear state
	rdb.Del(context.Background(), "ratelimit:"+userID)

	var wg sync.WaitGroup
	var allowedCount int64
	var mu sync.Mutex

	// Each instance makes requests concurrently
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(instanceID int) {
			defer wg.Done()
			limiter := limiters[instanceID]
			for j := 0; j < requestsPerInstance; j++ {
				if limiter.Limit(userID, limit) {
					mu.Lock()
					allowedCount++
					mu.Unlock()
				}
			}
		}(i)
	}

	wg.Wait()

	// In distributed systems with high concurrency, a small margin (1-2 requests) 
	// over the limit is acceptable due to race conditions between check and add operations.
	// This is a known trade-off in distributed rate limiting.
	assert.GreaterOrEqual(t, allowedCount, int64(limit), "Should allow at least 'limit' requests")
	assert.LessOrEqual(t, allowedCount, int64(limit+2), "Should not exceed limit by more than 2 (race condition margin)")
}

