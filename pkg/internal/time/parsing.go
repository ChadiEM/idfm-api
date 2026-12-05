package time

import (
	"encoding/json"
	"fmt"
	"idfm/pkg/data"
	"idfm/pkg/internal/utils"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/jellydator/ttlcache/v3"
)

// Result represents a transport timing result
type Result struct {
	Dest     string `json:"dest"`
	Time     int    `json:"-"`
	Status   string `json:"status"`
	Platform string `json:"platform,omitempty"`
}

func (r Result) MarshalJSON() ([]byte, error) {
	timeText := "onStop"
	if r.Time > 0 {
		timeText = fmt.Sprintf("%d mn", r.Time)
	}
	return json.Marshal(struct {
		Dest     string `json:"dest"`
		Time     string `json:"time"`
		Status   string `json:"status"`
		Platform string `json:"platform,omitempty"`
	}{r.Dest, timeText, r.Status, r.Platform})
}

// FindResults processes entries and requests to find matching results
func FindResults(entries []MonitoredStopVisit, lineId string, stopIds []utils.StopId, stopName string, destination string, platform string) []Result {
	results := make([]Result, 0)

	for _, requestedStopId := range stopIds {
		for _, entry := range entries {
			// Check LineRef
			lineRefValue := entry.MonitoredVehicleJourney.LineRef.Value
			if lineRefValue != fmt.Sprintf("STIF:Line::%s:", lineId) {
				continue
			}

			// Check Platform
			if platform != "" && platform != entry.MonitoredVehicleJourney.MonitoredCall.ArrivalPlatformName.Value {
				continue
			}

			// Check Direction
			dirRefValue := entry.MonitoredVehicleJourney.DirectionRef.Value
			var dir string

			// Unambiguous explicit suffixes take highest priority
			if strings.HasSuffix(dirRefValue, ":A") {
				dir = "A"
			} else if strings.HasSuffix(dirRefValue, ":R") {
				dir = "R"
			} else {
				// For rail services (RER/Transilien), DirectionRef is always "Aller" for every
				// train regardless of travel direction. Use mission number parity instead:
				//   even last digit → ascending / eastbound / toward Paris  (A)
				//   odd  last digit → descending / westbound / away from Paris (R)
				if names := entry.MonitoredVehicleJourney.VehicleJourneyName; len(names) > 0 {
					if name := names[0].Value; len(name) > 0 {
						if last := name[len(name)-1]; last >= '0' && last <= '9' {
							if (last-'0')%2 == 0 {
								dir = "A"
							} else {
								dir = "R"
							}
						}
					}
				}
				// Fall back to text-based direction when parity is not applicable (buses, tram)
				if dir == "" {
					switch dirRefValue {
					case "Aller":
						dir = "A"
					case "Retour":
						dir = "R"
					default:
						if len(entry.MonitoredVehicleJourney.DirectionName) > 0 {
							switch entry.MonitoredVehicleJourney.DirectionName[0].Value {
							case "Aller":
								dir = "A"
							case "Retour":
								dir = "R"
							}
						}
					}
				}
			}

			if destination != "" && destination != dir {
				continue
			}

			// Check stop ID
			stopIDFull := entry.MonitoringRef.Value
			stopID := utils.OnlyNumberRegex.FindString(stopIDFull)

			// there's a bug where the returned stop id is different from the requested one...
			// workaround this bug by assuming it is the same if the number of requested stops is 1
			// example: /api/idfm/timings/rail/A/Auber?direction=A
			if len(stopIds) > 1 {
				if stopID != requestedStopId.Id {
					continue
				}
			}

			// Calculate remaining time
			remainingTime := 0
			if !entry.MonitoredVehicleJourney.MonitoredCall.VehicleAtStop {
				upcoming := entry.MonitoredVehicleJourney.MonitoredCall.ExpectedDepartureTime
				if upcoming.IsZero() {
					continue
				}
				remainingTime = int(math.Max(0, math.Floor(upcoming.Sub(time.Now()).Minutes())))
			}

			// Store result
			results = append(results, Result{
				Dest:     entry.MonitoredVehicleJourney.DestinationName[0].Value,
				Time:     remainingTime,
				Status:   entry.MonitoredVehicleJourney.MonitoredCall.DepartureStatus,
				Platform: entry.MonitoredVehicleJourney.MonitoredCall.ArrivalPlatformName.Value,
			})

			// Update cache
			if destination != "" || platform != "" {
				stopCacheKey := data.StopCacheKey{
					LineId:    lineId,
					StopName:  stopName,
					Direction: destination,
					Platform:  platform,
				}
				data.StopIdForDirectionCache.Set(stopCacheKey, requestedStopId, ttlcache.DefaultTTL)
			}
		}
	}

	sort.SliceStable(results, func(i, j int) bool {
		return results[i].Time < results[j].Time
	})
	return results
}
