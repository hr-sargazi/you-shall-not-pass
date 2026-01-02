package usecases

import (
	"testing"

	"github.com/hr-sargazi/you-shall-not-pass/internal/repositories"
	"github.com/redis/go-redis/v9"
)

func BenchmarkSlidingWindow_Limit(b *testing.B) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	repo := repositories.NewRedisRepository(rdb)
	strategy := NewSlidingWindow(repo)
	userID := "benchuser"
	limit := 1000

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		strategy.Limit(userID, limit)
	}
}

func BenchmarkLeakyBucket_Limit(b *testing.B) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	repo := repositories.NewRedisRepository(rdb)
	strategy := NewLeakyBucket(repo)
	userID := "benchuser"
	limit := 1000

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		strategy.Limit(userID, limit)
	}
}
