package usecases

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/hr-sargazi/you-shall-not-pass/internal/repositories"
	"github.com/redis/go-redis/v9"
)

// SlidingWindow implements rate limiting using a sliding window algorithm.
// It stores request timestamps in a Redis sorted set (ZSET) and counts
// requests within a 1-second window. This provides precise rate limiting
// that prevents burst traffic from exploiting fixed windows.
type SlidingWindow struct {
	repo   repositories.RateRepo
	window time.Duration
}

// NewSlidingWindow creates a new sliding window rate limiter.
// The window duration is fixed at 1 second for per-second rate limiting.
func NewSlidingWindow(repo repositories.RateRepo) *SlidingWindow {
	return &SlidingWindow{
		repo:   repo,
		window: time.Second,
	}
}

// Limit checks if a request should be allowed based on the sliding window algorithm.
// It uses Redis ZSET to store request timestamps (nanosecond precision) and counts
// requests within the current window. Returns true if request is allowed, false if rate limit exceeded.
//
// Algorithm:
//  1. Remove old timestamps outside the current window
//  2. Add current request timestamp to the ZSET
//  3. Count requests in the window
//  4. Compare count against limit
//  5. Set expiration on the key for automatic cleanup
func (s *SlidingWindow) Limit(userID string, limit int) bool {
	ctx := context.Background()
	now := time.Now().UnixNano()
	key := fmt.Sprintf("ratelimit:%s", userID)

	// Use Redis pipeline for atomic operations
	pipe := s.repo.Pipeline()
	
	// Calculate minimum timestamp for current window (now - window duration)
	minScore := strconv.FormatInt(now-s.window.Nanoseconds(), 10)
	
	// Remove old timestamps outside the window
	pipe.ZRemRangeByScore(ctx, key, "-inf", minScore)
	
	// Add current request timestamp
	pipe.ZAdd(ctx, key, redis.Z{Score: float64(now), Member: now})
	
	// Count requests in current window
	card := pipe.ZCard(ctx, key)
	
	// Set expiration to prevent memory leaks (2x window for safety)
	pipe.Expire(ctx, key, s.window*2)

	// Execute pipeline atomically
	_, err := s.repo.ExecPipeline(pipe)
	if err != nil {
		return false // Fail-safe: reject on error
	}

	// Get the count of requests in the window
	count, err := card.Result()
	if err != nil {
		return false
	}

	// Check if count exceeds limit
	allowed := count <= int64(limit)
	if !allowed {
		// Cleanup: remove the request we just added since it exceeded the limit
		s.repo.ZRem(key, now)
	}
	return allowed
}
