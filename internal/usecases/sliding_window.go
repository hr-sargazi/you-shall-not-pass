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
//
// Architecture Decision: Using Redis ZSET allows efficient range queries
// to remove old timestamps while maintaining sorted order for counting.
// This eliminates the need for periodic cleanup jobs.
//
// Trade-off: ZSET operations are slightly more expensive than simple counters,
// but provide better precision and prevent window boundary exploitation.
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
// This function ensures global consistency by storing all state in Redis, allowing
// multiple backend instances to share the same rate limit state.
//
// Algorithm:
//  1. Remove old timestamps outside the current window
//  2. Add current request timestamp to the ZSET
//  3. Count requests in the window
//  4. Compare count against limit
//  5. Set expiration on the key for automatic cleanup
//
// Optimization: Uses Redis pipeline to batch all operations atomically, reducing
// network round-trips from 4 separate commands to 1 pipeline execution.
//
// Trade-off: Under extreme concurrency (100+ simultaneous requests), there's a small
// window between adding the timestamp and checking the count where 1-2 extra requests
// may be allowed. This is acceptable for performance and is a known limitation of
// distributed rate limiting systems.
//
// Fail-safe: Returns false (reject) on any Redis error to prioritize system protection
// over availability. This prevents unlimited traffic if Redis is unavailable.
func (s *SlidingWindow) Limit(userID string, limit int) bool {
	ctx := context.Background()
	now := time.Now().UnixNano()
	key := fmt.Sprintf("ratelimit:%s", userID)

	// Use Redis pipeline for atomic operations
	// Architecture Decision: Pipelines ensure all operations execute atomically,
	// preventing race conditions where multiple requests could be counted incorrectly.
	// This is critical for distributed systems where multiple instances may process
	// requests for the same user simultaneously.
	pipe := s.repo.Pipeline()

	// Calculate minimum timestamp for current window (now - window duration)
	// Optimization: Using nanosecond precision provides sub-millisecond accuracy,
	// ensuring precise 1-second windows without edge case issues at boundaries.
	minScore := strconv.FormatInt(now-s.window.Nanoseconds(), 10)

	// Remove old timestamps outside the window
	// Optimization: Cleanup happens on every request, eliminating need for
	// separate cleanup jobs while keeping memory usage bounded.
	pipe.ZRemRangeByScore(ctx, key, "-inf", minScore)

	// Add current request timestamp
	// Trade-off: We add before checking count, which means if limit is exceeded,
	// we need to remove it later. This is necessary for atomic pipeline execution.
	pipe.ZAdd(ctx, key, redis.Z{Score: float64(now), Member: now})

	// Count requests in current window
	card := pipe.ZCard(ctx, key)

	// Set expiration to prevent memory leaks (2x window for safety)
	// Architecture Decision: TTL is 2x window duration to handle edge cases
	// where requests arrive just before expiration. This ensures no data loss
	// while keeping memory usage reasonable.
	pipe.Expire(ctx, key, s.window*2)

	// Execute pipeline atomically
	// Critical: All operations must execute together to maintain consistency.
	// If pipeline fails, we reject the request (fail-safe behavior).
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
