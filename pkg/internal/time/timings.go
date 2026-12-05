package time

import (
	"context"
	"fmt"
	"idfm/pkg/env"
	"idfm/pkg/internal/utils"
	"net/http"
	"net/url"
)

const (
	stopMonitoringEndpoint = "https://prim.iledefrance-mobilites.fr/marketplace/stop-monitoring"
)

// StopMonitoringAPIResponse represents the structure of the API response
type StopMonitoringAPIResponse struct {
	Siri Siri `json:"Siri"`
}

// GetAllTimings retrieves all timings for the given stop IDs with typed data
func GetAllTimings(ctx context.Context, stopIDs []utils.StopId) ([]MonitoredStopVisit, error) {
	if len(stopIDs) > 1000 {
		return nil, fmt.Errorf("too many stop IDs")
	}
	var allTimings []MonitoredStopVisit

	for _, stopID := range stopIDs {
		if data, err := requestInfo(ctx, stopID); err == nil {
			allTimings = append(allTimings, data...)
		} else {
			return nil, err
		}
	}

	return allTimings, nil
}

// requestInfo fetches information for a specific stop ID
func requestInfo(ctx context.Context, stopID utils.StopId) ([]MonitoredStopVisit, error) {
	params := url.Values{}
	if stopID.Type == utils.Area {
		params.Add("MonitoringRef", fmt.Sprintf("STIF:StopArea:SP:%s:", stopID.Id))
	} else if stopID.Type == utils.Point {
		params.Add("MonitoringRef", fmt.Sprintf("STIF:StopPoint:Q:%s:", stopID.Id))
	} else {
		return nil, fmt.Errorf("invalid stop ID type: %s", stopID.Type)
	}

	var result StopMonitoringAPIResponse
	headers := http.Header{"Accept": {"application/json"}, "Apikey": {env.IDFM_API_KEY}}
	if err := utils.GetJSON(ctx, stopMonitoringEndpoint+"?"+params.Encode(), headers, &result); err != nil {
		return nil, err
	}

	if len(result.Siri.ServiceDelivery.StopMonitoringDelivery) == 0 {
		return nil, fmt.Errorf("no stop monitoring delivery data found")
	}

	return result.Siri.ServiceDelivery.StopMonitoringDelivery[0].MonitoredStopVisit, nil
}
