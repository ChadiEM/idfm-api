package time

import (
	"encoding/json"
	"idfm/pkg/internal/utils"
	"testing"
)

func TestSiriTimestampDecoding(t *testing.T) {
	for _, tc := range []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"empty", `{"Siri":{"ServiceDelivery":{"ResponseTimestamp":"","StopMonitoringDelivery":[{"ResponseTimestamp":"","MonitoredStopVisit":[{"RecordedAtTime":"","MonitoredVehicleJourney":{"FramedVehicleJourneyRef":{"DataFrameRef":{}},"MonitoredCall":{"ExpectedArrivalTime":"","ExpectedDepartureTime":"","AimedArrivalTime":"","AimedDepartureTime":""}}}]}]}}}`, false},
		{"valid", `{"Siri":{"ServiceDelivery":{"ResponseTimestamp":"2026-12-04T21:00:00Z"}}}`, false},
		{"invalid", `{"Siri":{"ServiceDelivery":{"ResponseTimestamp":"not-a-date"}}}`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var response StopMonitoringAPIResponse
			err := json.Unmarshal([]byte(tc.input), &response)
			if (err != nil) != tc.wantErr {
				t.Fatalf("Unmarshal error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestFindResultsMissingDepartureTime(t *testing.T) {
	entry := MonitoredStopVisit{}
	entry.MonitoredVehicleJourney.LineRef.Value = "STIF:Line::C01742:"
	entry.MonitoredVehicleJourney.DestinationName = []ValueWrapper{{Value: "Paris"}}
	stopIDs := []utils.StopId{{Id: "43191", Type: utils.Area}}

	if got := FindResults([]MonitoredStopVisit{entry}, "C01742", stopIDs, "Sartrouville", "", ""); len(got) != 0 {
		t.Fatalf("missing departure time returned %v", got)
	}
	entry.MonitoredVehicleJourney.MonitoredCall.VehicleAtStop = true
	got := FindResults([]MonitoredStopVisit{entry}, "C01742", stopIDs, "Sartrouville", "", "")
	if len(got) != 1 || got[0].Time != "onStop" {
		t.Fatalf("vehicle at stop returned %v", got)
	}
}
