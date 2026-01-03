package usecases

import (
	"fmt"
	"time"

	"github.com/hr-sargazi/you-shall-not-pass/internal/repositories"
)

// LeakyBucket implements rate limiting using a leaky bucket algorithm.
// It tracks request debt and allows smooth traffic flow with burst capacity.
//
// Architecture Decision: Uses Lua scripts for atomic operations, ensuring
// debt calculation and update happen atomically on the Redis server.
// This eliminates race conditions without requiring client-side coordination.
//
// Trade-off: Leaky bucket allows some burst traffic (up to the limit) but
// smooths out traffic over time. This is different from sliding window which
// is more strict about per-second limits.
type LeakyBucket struct {
	repo repositories.RateRepo
}

func NewLeakyBucket(repo repositories.RateRepo) *LeakyBucket {
	return &LeakyBucket{repo: repo}
}

// Limit checks if a request should be allowed based on the leaky bucket algorithm.
// It uses a Lua script to atomically calculate debt and update state in Redis.
// Returns true if request is allowed, false if rate limit exceeded.
//
// This function ensures global consistency by storing all state in Redis, allowing
// multiple backend instances to share the same rate limit state.
//
// Optimization: Lua script executes atomically on Redis server, reducing network
// round-trips and ensuring consistency without client-side coordination.
//
// Fail-safe: Returns false (reject) on any Redis error to prioritize system protection.
func (l *LeakyBucket) Limit(userID string, limit int) bool {
	key := fmt.Sprintf("leaky:%s", userID)
	now := time.Now().Unix()

	script := `
	local debtKey = KEYS[1] .. ':debt'
	local lastKey = KEYS[1] .. ':last'
	local now = tonumber(ARGV[1])
	local limit = tonumber(ARGV[2])

	local debt = tonumber(redis.call('GET', debtKey) or 0)
	local last = tonumber(redis.call('GET', lastKey) or now)

	local elapsed = now - last
	debt = math.max(0, debt - elapsed)

	if debt < limit then
		debt = debt + 1
		redis.call('SET', debtKey, debt)
		redis.call('SET', lastKey, now)
		return 1
	else
		return 0
	end
	`

	cmd := l.repo.Eval(script, []string{key}, now, limit)
	res, err := cmd.Int()
	if err != nil {
		return false
	}
	return res == 1
}
