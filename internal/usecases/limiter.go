package usecases

// Limiter defines the interface for rate limiting algorithms.
// Implementations include SlidingWindow and LeakyBucket.
// This interface allows swapping algorithms without changing calling code.
type Limiter interface {
	// Limit checks if a request should be allowed for the given user.
	// Returns true if the request is within the rate limit, false if exceeded.
	Limit(userID string, limit int) bool
}
