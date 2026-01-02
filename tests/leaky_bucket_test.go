package tests

import (
	"testing"
	"time"

	"github.com/hr-sargazi/you-shall-not-pass/internal/repositories"
	"github.com/hr-sargazi/you-shall-not-pass/internal/usecases"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
)

func TestLeakyBucket_Limit(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	repo := repositories.NewRedisRepository(rdb)
	strategy := usecases.NewLeakyBucket(repo)

	userID := "testuser"
	limit := 3

	for i := 0; i < limit; i++ {
		assert.True(t, strategy.Limit(userID, limit))
	}
	assert.False(t, strategy.Limit(userID, limit))

	time.Sleep(time.Second)
	assert.True(t, strategy.Limit(userID, limit))
}
