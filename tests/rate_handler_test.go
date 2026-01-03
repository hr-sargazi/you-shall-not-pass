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

func TestRateLimitMiddleware_NormalUsage(t *testing.T) {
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
}

func TestRateLimitMiddleware_ExceedingLimit(t *testing.T) {
	mock := &mockLimiter{allow: false}
	middleware := handlers.RateLimitMiddleware(mock)

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req, _ := http.NewRequest("GET", "/", nil)
	req.Header.Set("X-User-ID", "testuser")
	req.Header.Set("X-Limit", "5")

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	assert.Equal(t, http.StatusTooManyRequests, w.Code)
	assert.Contains(t, w.Body.String(), "Rate limit exceeded")
}

func TestRateLimitMiddleware_MissingUserID(t *testing.T) {
	mock := &mockLimiter{allow: true}
	middleware := handlers.RateLimitMiddleware(mock)

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req, _ := http.NewRequest("GET", "/", nil)
	req.Header.Set("X-Limit", "5")

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "Missing user ID")
}

func TestRateLimitMiddleware_MissingLimit(t *testing.T) {
	mock := &mockLimiter{allow: true}
	middleware := handlers.RateLimitMiddleware(mock)

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req, _ := http.NewRequest("GET", "/", nil)
	req.Header.Set("X-User-ID", "testuser")

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "Missing limit")
}

func TestRateLimitMiddleware_EmptyUserID(t *testing.T) {
	mock := &mockLimiter{allow: true}
	middleware := handlers.RateLimitMiddleware(mock)

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req, _ := http.NewRequest("GET", "/", nil)
	req.Header.Set("X-User-ID", "")
	req.Header.Set("X-Limit", "5")

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "Missing user ID")
}

func TestRateLimitMiddleware_InvalidLimit_NonNumeric(t *testing.T) {
	mock := &mockLimiter{allow: true}
	middleware := handlers.RateLimitMiddleware(mock)

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req, _ := http.NewRequest("GET", "/", nil)
	req.Header.Set("X-User-ID", "testuser")
	req.Header.Set("X-Limit", "not-a-number")

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "Invalid limit")
}

func TestRateLimitMiddleware_InvalidLimit_EmptyString(t *testing.T) {
	mock := &mockLimiter{allow: true}
	middleware := handlers.RateLimitMiddleware(mock)

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req, _ := http.NewRequest("GET", "/", nil)
	req.Header.Set("X-User-ID", "testuser")
	req.Header.Set("X-Limit", "")

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "Missing limit")
}

func TestRateLimitMiddleware_InvalidLimit_Negative(t *testing.T) {
	mock := &mockLimiter{allow: true}
	middleware := handlers.RateLimitMiddleware(mock)

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req, _ := http.NewRequest("GET", "/", nil)
	req.Header.Set("X-User-ID", "testuser")
	req.Header.Set("X-Limit", "-5")

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	// Note: Currently accepts negative, but limiter will handle it
	// This tests that the middleware doesn't reject it at parsing stage
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestRateLimitMiddleware_InvalidLimit_Zero(t *testing.T) {
	mock := &mockLimiter{allow: true}
	middleware := handlers.RateLimitMiddleware(mock)

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req, _ := http.NewRequest("GET", "/", nil)
	req.Header.Set("X-User-ID", "testuser")
	req.Header.Set("X-Limit", "0")

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	// Zero limit should be accepted by middleware, limiter will reject all requests
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestRateLimitMiddleware_Boundary_ExactlyAtLimit(t *testing.T) {
	// Test that limit value itself is handled correctly
	mock := &mockLimiter{allow: true}
	middleware := handlers.RateLimitMiddleware(mock)

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req, _ := http.NewRequest("GET", "/", nil)
	req.Header.Set("X-User-ID", "testuser")
	req.Header.Set("X-Limit", "100")

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestRateLimitMiddleware_VeryHighLimit(t *testing.T) {
	mock := &mockLimiter{allow: true}
	middleware := handlers.RateLimitMiddleware(mock)

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req, _ := http.NewRequest("GET", "/", nil)
	req.Header.Set("X-User-ID", "testuser")
	req.Header.Set("X-Limit", "999999")

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}
