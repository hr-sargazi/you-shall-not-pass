package usecases

import (
	"fmt"
	"time"

	"github.com/hr-sargazi/you-shall-not-pass/internal/repositories"
)

type LeakyBucket struct {
	repo repositories.RateRepo
}

func NewLeakyBucket(repo repositories.RateRepo) *LeakyBucket {
	return &LeakyBucket{repo: repo}
}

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
