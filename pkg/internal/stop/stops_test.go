package stop

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestStopPaginationAndValidation(t *testing.T) {
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	calls := 0
	http.DefaultTransport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
		count := 100
		if offset == 100 {
			count = 1
		}
		items := make([]string, count)
		for i := range items {
			items[i] = fmt.Sprintf(`{"stop_id":"stop:%d"}`, offset+i+1)
		}
		body := fmt.Sprintf(`{"total_count":101,"results":[%s]}`, strings.Join(items, ","))
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	})
	ids, err := GetStopIDs(context.Background(), "C123", "Gare de Lyon")
	if err != nil || len(ids) != 101 || ids[100].Id != "101" || calls != 2 {
		t.Fatalf("ids=%d calls=%d err=%v", len(ids), calls, err)
	}
	_, err = GetStopIDs(context.Background(), "C123", `x" OR 1=1`)
	if err == nil || calls != 2 {
		t.Fatalf("unsafe query accepted: %v", err)
	}
}

func TestStopRejectsIncompleteOrExcessivePages(t *testing.T) {
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	for _, body := range []string{`{"total_count":101,"results":[]}`, `{"total_count":1001,"results":[]}`} {
		http.DefaultTransport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
		})
		if _, err := GetStopIDs(context.Background(), "C123", "test"); err == nil {
			t.Fatalf("accepted %s", body)
		}
	}
}
