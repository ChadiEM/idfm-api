package utils

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGetJSONLimitsAndCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/error":
			w.WriteHeader(http.StatusBadGateway)
		case "/large":
			_, _ = w.Write([]byte(strings.Repeat("x", MaxResponseBytes+1)))
		default:
			_, _ = w.Write([]byte(`{"ok":true}`))
		}
	}))
	defer server.Close()
	var result struct {
		OK bool `json:"ok"`
	}
	if err := GetJSON(context.Background(), server.URL, nil, &result); err != nil || !result.OK {
		t.Fatalf("result=%+v err=%v", result, err)
	}
	for _, path := range []string{"/error", "/large"} {
		if err := GetJSON(context.Background(), server.URL+path, nil, &result); err == nil {
			t.Errorf("%s accepted", path)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := GetJSON(ctx, server.URL, nil, &result); err == nil {
		t.Fatal("canceled request succeeded")
	}
}
