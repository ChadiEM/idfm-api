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
