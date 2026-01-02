package tests

import (
	"context"
	"testing"
	"time"

	"github.com/hr-sargazi/you-shall-not-pass/internal/repositories"
	"github.com/hr-sargazi/you-shall-not-pass/internal/usecases"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
)

func TestSlidingWindow_Limit(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"}) // Assume running.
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
