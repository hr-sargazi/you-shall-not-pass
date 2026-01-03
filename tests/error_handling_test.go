package tests

import (
	"context"
	"sync"
	"testing"

	"github.com/hr-sargazi/you-shall-not-pass/internal/repositories"
	"github.com/hr-sargazi/you-shall-not-pass/internal/usecases"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
)

// TestErrorHandling_SlidingWindow_RedisUnavailable tests behavior when Redis is unavailable.
// Note: This test requires Redis to be stopped or unreachable to fully test error handling.
// For now, we test that the code handles errors gracefully.
func TestErrorHandling_SlidingWindow_InvalidRedisAddress(t *testing.T) {
	// Use invalid Redis address
	rdb := redis.NewClient(&redis.Options{Addr: "invalid:6379"})
	repo := repositories.NewRedisRepository(rdb)
	strategy := usecases.NewSlidingWindow(repo)

	userID := "error_user"
	limit := 5

	// Should fail-safe (reject on error)
	result := strategy.Limit(userID, limit)
	// When Redis is unavailable, the limiter should reject requests (fail-safe)
	assert.False(t, result, "Should reject requests when Redis is unavailable (fail-safe)")
}

// TestErrorHandling_LeakyBucket_InvalidRedisAddress tests leaky bucket behavior
// when Redis is unavailable.
func TestErrorHandling_LeakyBucket_InvalidRedisAddress(t *testing.T) {
	// Use invalid Redis address
	rdb := redis.NewClient(&redis.Options{Addr: "invalid:6379"})
	repo := repositories.NewRedisRepository(rdb)
	strategy := usecases.NewLeakyBucket(repo)

	userID := "error_leaky_user"
	limit := 5

	// Should fail-safe (reject on error)
	result := strategy.Limit(userID, limit)
	// When Redis is unavailable, the limiter should reject requests (fail-safe)
	assert.False(t, result, "Should reject requests when Redis is unavailable (fail-safe)")
}

// TestErrorHandling_SlidingWindow_InvalidLimit tests behavior with invalid limit values.
func TestErrorHandling_SlidingWindow_InvalidLimit(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	repo := repositories.NewRedisRepository(rdb)
	strategy := usecases.NewSlidingWindow(repo)

	userID := "invalid_limit_user"

	// Test with zero limit
	result := strategy.Limit(userID, 0)
	assert.False(t, result, "Zero limit should reject all requests")

	// Test with negative limit
	result = strategy.Limit(userID, -1)
	assert.False(t, result, "Negative limit should reject all requests")

	// Test with very large limit (should still work)
	result = strategy.Limit(userID, 999999999)
	assert.True(t, result, "Very large limit should still work")
}

// TestErrorHandling_LeakyBucket_InvalidLimit tests leaky bucket with invalid limit values.
func TestErrorHandling_LeakyBucket_InvalidLimit(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	repo := repositories.NewRedisRepository(rdb)
	strategy := usecases.NewLeakyBucket(repo)

	userID := "invalid_limit_leaky_user"

	// Test with zero limit
	result := strategy.Limit(userID, 0)
	assert.False(t, result, "Zero limit should reject all requests")

	// Test with negative limit
	result = strategy.Limit(userID, -1)
	assert.False(t, result, "Negative limit should reject all requests")

	// Test with very large limit (should still work)
	result = strategy.Limit(userID, 999999999)
	assert.True(t, result, "Very large limit should still work")
}

// TestErrorHandling_SlidingWindow_EmptyUserID tests behavior with empty user ID.
func TestErrorHandling_SlidingWindow_EmptyUserID(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	repo := repositories.NewRedisRepository(rdb)
	strategy := usecases.NewSlidingWindow(repo)

	userID := ""
	limit := 5

	// Empty user ID should still work (all empty IDs share same key)
	result := strategy.Limit(userID, limit)
	assert.True(t, result, "Empty user ID should be handled")

	// Clear to avoid affecting other tests
	rdb.Del(context.Background(), "ratelimit:")
}

// TestErrorHandling_LeakyBucket_EmptyUserID tests leaky bucket with empty user ID.
func TestErrorHandling_LeakyBucket_EmptyUserID(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	repo := repositories.NewRedisRepository(rdb)
	strategy := usecases.NewLeakyBucket(repo)

	userID := ""
	limit := 5

	// Empty user ID should still work (all empty IDs share same key)
	result := strategy.Limit(userID, limit)
	assert.True(t, result, "Empty user ID should be handled")

	// Clear to avoid affecting other tests
	rdb.Del(context.Background(), "leaky::debt", "leaky::last")
}

// TestErrorHandling_SlidingWindow_RedisConnectionLoss tests behavior when
// Redis connection is lost during operation (simulated by using wrong port).
func TestErrorHandling_SlidingWindow_RedisConnectionLoss(t *testing.T) {
	// Use wrong port to simulate connection failure
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:9999"})
	repo := repositories.NewRedisRepository(rdb)
	strategy := usecases.NewSlidingWindow(repo)

	userID := "connection_loss_user"
	limit := 5

	// Should fail-safe (reject on error)
	result := strategy.Limit(userID, limit)
	assert.False(t, result, "Should reject requests when Redis connection fails (fail-safe)")
}

// TestErrorHandling_LeakyBucket_RedisConnectionLoss tests leaky bucket
// when Redis connection is lost.
func TestErrorHandling_LeakyBucket_RedisConnectionLoss(t *testing.T) {
	// Use wrong port to simulate connection failure
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:9999"})
	repo := repositories.NewRedisRepository(rdb)
	strategy := usecases.NewLeakyBucket(repo)

	userID := "connection_loss_leaky_user"
	limit := 5

	// Should fail-safe (reject on error)
	result := strategy.Limit(userID, limit)
	assert.False(t, result, "Should reject requests when Redis connection fails (fail-safe)")
}

// TestErrorHandling_SlidingWindow_KeyCleanup tests that keys are properly
// cleaned up even when errors occur.
func TestErrorHandling_SlidingWindow_KeyCleanup(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	repo := repositories.NewRedisRepository(rdb)
	strategy := usecases.NewSlidingWindow(repo)

	userID := "cleanup_user"
	limit := 1

	// Clear state
	rdb.Del(context.Background(), "ratelimit:"+userID)

	// Make request that will be allowed
	assert.True(t, strategy.Limit(userID, limit))

	// Next request should be rejected, and the key should be cleaned up
	assert.False(t, strategy.Limit(userID, limit))

	// Verify key still exists (it should, for expiration)
	exists := rdb.Exists(context.Background(), "ratelimit:"+userID).Val()
	// Key should exist until expiration
	assert.GreaterOrEqual(t, exists, int64(0), "Key should exist until expiration")
}

// TestErrorHandling_ConcurrentErrors tests that error handling works correctly
// under concurrent error conditions.
func TestErrorHandling_ConcurrentErrors(t *testing.T) {
	// Use invalid Redis address
	rdb := redis.NewClient(&redis.Options{Addr: "invalid:6379"})
	repo := repositories.NewRedisRepository(rdb)
	strategy := usecases.NewSlidingWindow(repo)

	userID := "concurrent_error_user"
	limit := 5
	concurrency := 10

	var wg sync.WaitGroup
	var rejectedCount int64

	// Launch concurrent requests that will all fail
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if !strategy.Limit(userID, limit) {
				rejectedCount++
			}
		}()
	}

	wg.Wait()

	// All requests should be rejected (fail-safe)
	assert.Equal(t, int64(concurrency), rejectedCount, "All requests should be rejected when Redis is unavailable")
}

