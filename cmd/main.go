package main

import (
	"net/http"

	"github.com/hr-sargazi/you-shall-not-pass/internal/config"
	"github.com/hr-sargazi/you-shall-not-pass/internal/handlers"
	"github.com/hr-sargazi/you-shall-not-pass/internal/repositories"
	"github.com/hr-sargazi/you-shall-not-pass/internal/usecases"
	"github.com/redis/go-redis/v9"
)

// main initializes and starts the HTTP server with rate limiting middleware.
// It sets up Redis connection, creates a rate limiter (sliding window algorithm),
// and configures the /api/protected endpoint with rate limiting.
func main() {
	cfg := config.Load()

	// Initialize Redis client for distributed rate limiting state
	rdb := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})
	repo := repositories.NewRedisRepository(rdb)

	// Use sliding window algorithm for rate limiting
	// Alternative: usecases.NewLeakyBucket(repo) for leaky bucket algorithm
	limiter := usecases.NewSlidingWindow(repo)

	// Setup HTTP server with rate limiting middleware
	mux := http.NewServeMux()
	protected := handlers.RateLimitMiddleware(limiter)(http.HandlerFunc(handlers.ProtectedHandler))
	mux.HandleFunc("/api/protected", protected.ServeHTTP)

	// Start HTTP server
	http.ListenAndServe(":"+cfg.Port, mux)
}
