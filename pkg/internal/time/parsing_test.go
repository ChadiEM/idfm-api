package time

import (
	"encoding/json"
	"idfm/pkg/internal/utils"
	"testing"
	"time"
)

func TestFindResultsSortedAndFormatted(t *testing.T) {
	now := time.Now()
	makeEntry := func(dest string, departure time.Time, atStop bool) MonitoredStopVisit {
		entry := MonitoredStopVisit{}
		entry.MonitoredVehicleJourney.LineRef.Value = "STIF:Line::123:"
		entry.MonitoredVehicleJourney.DestinationName = []ValueWrapper{{Value: dest}}
		entry.MonitoredVehicleJourney.MonitoredCall.ExpectedDepartureTime = SiriTime{departure}
		entry.MonitoredVehicleJourney.MonitoredCall.VehicleAtStop = atStop
		entry.MonitoredVehicleJourney.MonitoredCall.DepartureStatus = "onTime"
		return entry
	}
	entries := []MonitoredStopVisit{
		makeEntry("later", now.Add(14*time.Minute+30*time.Second), false),
		makeEntry("soon", now.Add(2*time.Minute+30*time.Second), false),
		makeEntry("stopped", time.Time{}, true),
		makeEntry("past", now.Add(-time.Minute), false),
	}
	entries[0].MonitoredVehicleJourney.MonitoredCall.ArrivalPlatformName.Value = "1"
	results := FindResults(entries, "123", []utils.StopId{{Id: "1"}}, "stop", "", "")
	if len(results) != 4 {
		t.Fatalf("got %d results, want 4", len(results))
	}
	for i, want := range []int{0, 0, 2, 14} {
		if results[i].Time != want {
			t.Fatalf("result %d time = %d, want %d", i, results[i].Time, want)
		}
	}
	got, err := json.Marshal(results)
	if err != nil {
		t.Fatal(err)
	}
	want := `[{"dest":"stopped","time":"onStop","status":"onTime"},{"dest":"past","time":"onStop","status":"onTime"},{"dest":"soon","time":"2 mn","status":"onTime"},{"dest":"later","time":"14 mn","status":"onTime","platform":"1"}]`
	if string(got) != want {
		t.Fatalf("JSON = %s, want %s", got, want)
	}
}

func TestFindResultsMultipleStopsAcrossObservations(t *testing.T) {
	makeEntry := func(id, direction, platform string) MonitoredStopVisit {
		entry := MonitoredStopVisit{}
		entry.MonitoringRef.Value = "STIF:StopPoint:Q:" + id + ":"
		entry.MonitoredVehicleJourney.LineRef.Value = "STIF:Line::123:"
		entry.MonitoredVehicleJourney.DirectionRef.Value = "direction:" + direction
		entry.MonitoredVehicleJourney.DestinationName = []ValueWrapper{{Value: id}}
		entry.MonitoredVehicleJourney.MonitoredCall.VehicleAtStop = true
		entry.MonitoredVehicleJourney.MonitoredCall.ArrivalPlatformName.Value = platform
		return entry
	}
	stops := []utils.StopId{{Id: "1"}, {Id: "2"}}
	for _, tc := range []struct {
		name    string
		entries []MonitoredStopVisit
		want    []string
	}{
		{"partial", []MonitoredStopVisit{makeEntry("1", "A", "1")}, []string{"1"}},
		{"both", []MonitoredStopVisit{makeEntry("1", "A", "1"), makeEntry("2", "A", "1"), makeEntry("3", "A", "1"), makeEntry("2", "R", "1"), makeEntry("2", "A", "2")}, []string{"1", "2"}},
		{"other stop later", []MonitoredStopVisit{makeEntry("2", "A", "1")}, []string{"2"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			results := FindResults(tc.entries, "123", stops, "partial", "A", "1")
			if len(results) != len(tc.want) {
				t.Fatalf("got %d results, want %d", len(results), len(tc.want))
			}
			for i, want := range tc.want {
				if results[i].Dest != want {
					t.Errorf("result %d destination = %q, want %q", i, results[i].Dest, want)
				}
			}
		})
	}
}
