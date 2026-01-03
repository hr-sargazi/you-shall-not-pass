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
// Architecture Decision: Header-based configuration allows dynamic rate limits
// per request without code changes or configuration reloads. This provides
// maximum flexibility for different users and endpoints.
//
// Required headers:
//   - X-User-ID: Unique identifier for the user (required)
//   - X-Limit: Maximum requests per second allowed for this user (required)
//
// Trade-off: Header-based limits mean clients must provide limits, which could
// be a security concern if not properly validated. In production, limits should
// be looked up from a database or configuration service based on user ID.
func RateLimitMiddleware(limiter usecases.Limiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID := r.Header.Get("X-User-ID")
			if userID == "" {
				http.Error(w, "Missing user ID", http.StatusBadRequest)
				return
			}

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

			if !limiter.Limit(userID, limit) {
				http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// ProtectedHandler example.
func ProtectedHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Allowed"))
}
