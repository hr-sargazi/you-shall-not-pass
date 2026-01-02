package tests

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hr-sargazi/you-shall-not-pass/internal/handlers"
	"github.com/stretchr/testify/assert"
)

type mockLimiter struct {
	allow bool
}

func (m *mockLimiter) Limit(_ string, _ int) bool { return m.allow }

func TestRateLimitMiddleware(t *testing.T) {
	mock := &mockLimiter{allow: true}
	middleware := handlers.RateLimitMiddleware(mock)

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req, _ := http.NewRequest("GET", "/", nil)
	req.Header.Set("X-User-ID", "testuser")
	req.Header.Set("X-Limit", "5")

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)

	mock.allow = false
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	assert.Equal(t, http.StatusTooManyRequests, w.Code)

	// Test missing user ID.
	req.Header.Del("X-User-ID")
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
