package tests

import (
	"testing"

	"github.com/hr-sargazi/you-shall-not-pass/internal/repositories"
	"github.com/hr-sargazi/you-shall-not-pass/internal/usecases"
	"github.com/redis/go-redis/v9"
)

// BenchmarkSlidingWindow_Limit benchmarks the performance of the Sliding Window rate limiting algorithm.
// It measures how long it takes to execute the Limit() method for a single user with a rate limit of 1000 requests.
// This benchmark helps compare the performance characteristics of the sliding window implementation.
//
// Usage: go test -bench=BenchmarkSlidingWindow -benchmem ./tests/
//
// Note: Requires a running Redis instance at localhost:6379
func BenchmarkSlidingWindow_Limit(b *testing.B) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	repo := repositories.NewRedisRepository(rdb)
	strategy := usecases.NewSlidingWindow(repo)
	userID := "benchuser"
	limit := 1000

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		strategy.Limit(userID, limit)
	}
}

// BenchmarkLeakyBucket_Limit benchmarks the performance of the Leaky Bucket rate limiting algorithm.
// It measures how long it takes to execute the Limit() method for a single user with a rate limit of 1000 requests.
// This benchmark helps compare the performance characteristics of the leaky bucket implementation.
//
// Usage: go test -bench=BenchmarkLeakyBucket -benchmem ./tests/
//
// Note: Requires a running Redis instance at localhost:6379
func BenchmarkLeakyBucket_Limit(b *testing.B) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	repo := repositories.NewRedisRepository(rdb)
	strategy := usecases.NewLeakyBucket(repo)
	userID := "benchuser"
	limit := 1000

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		strategy.Limit(userID, limit)
	}
}
