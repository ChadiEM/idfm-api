package time

import (
	"context"
	"idfm/pkg/internal/utils"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestTimingUpstream(t *testing.T) {
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	http.DefaultTransport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Query().Get("MonitoringRef") != "STIF:StopPoint:Q:123:" {
			t.Errorf("unexpected query: %s", r.URL.RawQuery)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"Siri":{"ServiceDelivery":{"StopMonitoringDelivery":[{"MonitoredStopVisit":[]}]}}}`)), Header: make(http.Header)}, nil
	})
	if _, err := GetAllTimings(context.Background(), []utils.StopId{{Id: "123", Type: utils.Point}}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	// The transport must honor cancellation; the shared client forwards the context.
	http.DefaultTransport = roundTripFunc(func(r *http.Request) (*http.Response, error) { return nil, r.Context().Err() })
	if _, err := GetAllTimings(ctx, []utils.StopId{{Id: "123", Type: utils.Point}}); err == nil {
		t.Fatal("canceled request succeeded")
	}
}

func TestMissingDestination(t *testing.T) {
	entry := MonitoredStopVisit{}
	entry.MonitoredVehicleJourney.LineRef.Value = "STIF:Line::123:"
	entry.MonitoredVehicleJourney.MonitoredCall.VehicleAtStop = true
	if got := FindResults([]MonitoredStopVisit{entry}, "123", []utils.StopId{{Id: "1"}}, "", "", ""); len(got) != 0 {
		t.Fatalf("unexpected results: %v", got)
	}
}
