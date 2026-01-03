package handlers

import (
	"net/http"
	"strconv"

	"github.com/hr-sargazi/you-shall-not-pass/internal/usecases"
)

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
