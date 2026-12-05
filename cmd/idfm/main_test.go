package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

func TestOperationalRoutesBypassAPIRateLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	original := limiter
	limiter = rate.NewLimiter(0, 1)
	t.Cleanup(func() { limiter = original })
	router := newRouter()

	request := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		return w
	}

	for _, path := range []string{"/health", "/metrics", "/health", "/metrics"} {
		if got := request(path).Code; got != http.StatusOK {
			t.Errorf("%s: got status %d, want %d", path, got, http.StatusOK)
		}
	}
	// An invalid API request still reaches its handler once and is then limited.
	if got := request("/api/idfm/lines/invalid/invalid").Code; got == http.StatusTooManyRequests {
		t.Errorf("first API request was rate limited")
	}
	if got := request("/api/idfm/lines/invalid/invalid").Code; got != http.StatusTooManyRequests {
		t.Errorf("second API request: got status %d, want %d", got, http.StatusTooManyRequests)
	}
	if got := request("/health").Code; got != http.StatusOK {
		t.Errorf("health after API limit: got status %d, want %d", got, http.StatusOK)
	}
}

func TestServerConfiguration(t *testing.T) {
	for _, tc := range []struct {
		port string
		addr string
	}{
		{"", ":8080"},
		{"9090", ":9090"},
	} {
		t.Run(tc.addr, func(t *testing.T) {
			t.Setenv("PORT", tc.port)
			server := newServer()
			if server.Addr != tc.addr {
				t.Errorf("address = %q, want %q", server.Addr, tc.addr)
			}
			if server.Handler == nil || server.ReadHeaderTimeout != 5*time.Second || server.ReadTimeout != 15*time.Second || server.WriteTimeout != 30*time.Second || server.IdleTimeout != 60*time.Second {
				t.Errorf("unexpected server configuration: %+v", server)
			}
		})
	}
}
