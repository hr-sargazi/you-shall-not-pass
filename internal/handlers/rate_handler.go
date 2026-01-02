package handlers

import (
	"net/http"
	"strconv"

	"github.com/hr-sargazi/you-shall-not-pass/internal/usecases"
)

// RateLimitMiddleware creates HTTP middleware that enforces rate limiting per user.
// It extracts user ID and rate limit from request headers (X-User-ID and X-Limit),
// checks against the limiter, and returns 429 (Too Many Requests) if limit is exceeded.
//
// Required headers:
//   - X-User-ID: Unique identifier for the user
//   - X-Limit: Maximum requests per second allowed for this user
func RateLimitMiddleware(limiter usecases.Limiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Extract user ID from header
			userID := r.Header.Get("X-User-ID")
			if userID == "" {
				http.Error(w, "Missing user ID", http.StatusBadRequest)
				return
			}

			// Extract rate limit from header
			limitStr := r.Header.Get("X-Limit")
			if limitStr == "" {
				http.Error(w, "Missing limit", http.StatusBadRequest)
				return
			}
			limit, err := strconv.Atoi(limitStr)
			if err != nil {
				http.Error(w, "Invalid limit", http.StatusBadRequest)
				return
			}

			// Check rate limit - reject if exceeded
			if !limiter.Limit(userID, limit) {
				http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
				return
			}

			// Allow request to proceed
			next.ServeHTTP(w, r)
		})
	}
}

// ProtectedHandler is an example protected endpoint handler.
// In production, this would contain the actual business logic.
func ProtectedHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Allowed"))
}
