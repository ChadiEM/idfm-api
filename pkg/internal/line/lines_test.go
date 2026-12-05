package line

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestMalformedLineAndInjection(t *testing.T) {
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	calls := 0
	http.DefaultTransport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"total_count":1,"results":[]}`)), Header: make(http.Header)}, nil
	})
	if _, err := GetLineDetailsOrCache(context.Background(), "bus", "test-malformed", ""); err == nil {
		t.Fatal("missing result accepted")
	}
	if _, err := GetLineDetailsOrCache(context.Background(), "bus", `x" OR true`, ""); err == nil || calls != 1 {
		t.Fatal("injection accepted")
	}
}
