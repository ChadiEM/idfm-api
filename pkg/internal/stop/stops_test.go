package stop

import (
	"context"
	"fmt"
	"idfm/pkg/data"
	"idfm/pkg/internal/utils"
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestStopPaginationAndValidation(t *testing.T) {
	data.StopIDsCache.DeleteAll()
	t.Cleanup(data.StopIDsCache.DeleteAll)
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
	ids, err = GetStopIDs(context.Background(), "C123", "Gare de Lyon")
	if err != nil || len(ids) != 101 || ids[100].Id != "101" || calls != 2 {
		t.Fatalf("cached pagination: ids=%d calls=%d err=%v", len(ids), calls, err)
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

func TestStopIDsCacheCompleteResultsAndIsolateKeys(t *testing.T) {
	data.StopIDsCache.DeleteAll()
	t.Cleanup(data.StopIDsCache.DeleteAll)
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	calls := 0
	http.DefaultTransport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"total_count":2,"results":[{"stop_id":"stop:1"},{"stop_id":"stop:2"}]}`)), Header: make(http.Header)}, nil
	})
	first, err := GetStopIDs(context.Background(), "cache-line", "cache-stop")
	if err != nil || len(first) != 2 {
		t.Fatalf("first lookup: %v, %v", first, err)
	}
	first[0].Id = "modified"
	second, err := GetStopIDs(context.Background(), "cache-line", "cache-stop")
	if err != nil || len(second) != 2 || second[0].Id != "1" || second[1].Id != "2" || calls != 1 {
		t.Fatalf("cached lookup: %v, calls=%d, err=%v", second, calls, err)
	}
	if _, err := GetStopIDs(context.Background(), "other-line", "cache-stop"); err != nil || calls != 2 {
		t.Fatalf("different line: calls=%d, err=%v", calls, err)
	}
	if _, err := GetStopIDs(context.Background(), "cache-line", "other-stop"); err != nil || calls != 3 {
		t.Fatalf("different stop: calls=%d, err=%v", calls, err)
	}
}

func TestStopIDsDoesNotCacheErrors(t *testing.T) {
	data.StopIDsCache.DeleteAll()
	t.Cleanup(data.StopIDsCache.DeleteAll)
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	calls := 0
	http.DefaultTransport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		body := `{"total_count":2,"results":[]}`
		if calls > 1 {
			body = `{"total_count":1,"results":[{"stop_id":"stop:9"}]}`
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	})
	if _, err := GetStopIDs(context.Background(), "error-line", "error-stop"); err == nil {
		t.Fatal("expected incomplete response error")
	}
	ids, err := GetStopIDs(context.Background(), "error-line", "error-stop")
	if err != nil || len(ids) != 1 || ids[0].Id != "9" || calls != 2 {
		t.Fatalf("retry: %v, calls=%d, err=%v", ids, calls, err)
	}
}

func TestStopIDsExpiredAndCanceled(t *testing.T) {
	data.StopIDsCache.DeleteAll()
	t.Cleanup(data.StopIDsCache.DeleteAll)
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	key := data.StopCacheKey{LineID: "expiry-line", StopName: "expiry-stop"}
	data.StopIDsCache.Set(key, []utils.StopId{{Id: "old"}}, time.Millisecond)
	time.Sleep(5 * time.Millisecond)
	calls := 0
	http.DefaultTransport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"total_count":1,"results":[{"stop_id":"stop:9"}]}`)), Header: make(http.Header)}, nil
	})
	ids, err := GetStopIDs(context.Background(), key.LineID, key.StopName)
	if err != nil || len(ids) != 1 || ids[0].Id != "9" || calls != 1 {
		t.Fatalf("expired lookup: %v, calls=%d, err=%v", ids, calls, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := GetStopIDs(ctx, key.LineID, key.StopName); err != context.Canceled || calls != 1 {
		t.Fatalf("canceled lookup: calls=%d, err=%v", calls, err)
	}
}
