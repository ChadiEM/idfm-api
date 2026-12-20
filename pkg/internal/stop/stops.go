package stop

import (
	"context"
	"encoding/json"
	"fmt"
	"idfm/pkg/data"
	"idfm/pkg/internal/utils"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/jellydator/ttlcache/v3"
)

const (
	stopRecordsEndpoint = "https://data.iledefrance-mobilites.fr/api/explore/v2.1/catalog/datasets/arrets-lignes/records"
)

type stopIdsAPIResponse struct {
	TotalCount int `json:"total_count"`
	Results    []struct {
		StopID string `json:"stop_id"`
	} `json:"results"`
}

type stopNamesAPIResponse struct {
	TotalCount int `json:"total_count"`
	Results    []struct {
		StopName string `json:"stop_name"`
	} `json:"results"`
}

// GetStopIDs retrieves stop IDs for the given stop from IDFM API
func GetStopIDs(ctx context.Context, lineId string, stopName string) ([]utils.StopId, error) {
	if err := utils.ValidateQueryValue("line ID", lineId, false); err != nil {
		return nil, err
	}
	if err := utils.ValidateQueryValue("stop", stopName, false); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	key := data.StopCacheKey{LineID: lineId, StopName: stopName}
	if item := data.StopIDsCache.Get(key); item != nil && !item.IsExpired() {
		return slices.Clone(item.Value()), nil
	}
	stopIdsResponse, err := requestStopIds(ctx, lineId, stopName)
	if err != nil {
		return nil, err
	}

	if stopIdsResponse.TotalCount > 0 {
		stopIDs := make([]utils.StopId, len(stopIdsResponse.Results))

		for index, result := range stopIdsResponse.Results {
			stopId := result.StopID
			numericPart := utils.OnlyNumberRegex.FindString(stopId)
			if numericPart == "" {
				return nil, fmt.Errorf("invalid upstream stop ID")
			}

			if strings.Contains(stopId, "monomodalStopPlace") {
				// monomodal means that we should query the area instead of the stop...
				stopIDs[index] = utils.StopId{
					Id:   numericPart,
					Type: utils.Area,
				}
			} else {
				stopIDs[index] = utils.StopId{
					Id:   numericPart,
					Type: utils.Point,
				}
			}
		}

		data.StopIDsCache.Set(key, slices.Clone(stopIDs), ttlcache.DefaultTTL)
		return stopIDs, nil
	} else {
		// Help the user by providing stop names
		allStopNamesResponse, err := requestAllStopNames(ctx, lineId)
		if err != nil {
			return nil, err
		}

		stopNames := make([]string, len(allStopNamesResponse.Results))

		for index, result := range allStopNamesResponse.Results {
			stopNames[index] = result.StopName
		}

		marshal, err := json.Marshal(stopNames)
		if err != nil {
			return nil, err
		}
		return nil, &utils.RequestError{Message: fmt.Sprintf("Stop \"%s\" not found. Available stops: %s", stopName, marshal)}
	}
}

func requestStopIds(ctx context.Context, lineId string, stopName string) (stopIdsAPIResponse, error) {
	// Prepare query parameters
	params := url.Values{}
	params.Add("select", "stop_id")
	params.Add("where", fmt.Sprintf("id=\"IDFM:%s\" AND stop_name=\"%s\"", lineId, stopName))

	var apiResp stopIdsAPIResponse
	for offset := 0; ; offset += 100 {
		params.Set("limit", "100")
		params.Set("offset", strconv.Itoa(offset))
		var page stopIdsAPIResponse
		if err := utils.GetJSON(ctx, stopRecordsEndpoint+"?"+params.Encode(), nil, &page); err != nil {
			return apiResp, err
		}
		if page.TotalCount < 0 || page.TotalCount > 1000 || (offset > 0 && page.TotalCount != apiResp.TotalCount) || len(page.Results) > 100 || offset+len(page.Results) > page.TotalCount {
			return apiResp, fmt.Errorf("invalid or excessive stop results")
		}
		apiResp.TotalCount = page.TotalCount
		apiResp.Results = append(apiResp.Results, page.Results...)
		if len(apiResp.Results) == page.TotalCount {
			return apiResp, nil
		}
		if len(page.Results) != 100 {
			return apiResp, fmt.Errorf("incomplete stop results")
		}
	}
}

func requestAllStopNames(ctx context.Context, lineId string) (stopNamesAPIResponse, error) {
	// Prepare query parameters
	params := url.Values{}
	params.Add("select", "stop_name")
	params.Add("where", fmt.Sprintf("id=\"IDFM:%s\"", lineId))
	params.Add("limit", "100")
	var apiResp stopNamesAPIResponse
	for offset := 0; ; offset += 100 {
		params.Set("offset", strconv.Itoa(offset))
		var page stopNamesAPIResponse
		if err := utils.GetJSON(ctx, stopRecordsEndpoint+"?"+params.Encode(), nil, &page); err != nil {
			return apiResp, err
		}
		if page.TotalCount < 0 || page.TotalCount > 1000 || (offset > 0 && page.TotalCount != apiResp.TotalCount) || len(page.Results) > 100 || offset+len(page.Results) > page.TotalCount {
			return apiResp, fmt.Errorf("invalid or excessive stop names")
		}
		apiResp.TotalCount = page.TotalCount
		apiResp.Results = append(apiResp.Results, page.Results...)
		if len(apiResp.Results) == page.TotalCount {
			return apiResp, nil
		}
		if len(page.Results) != 100 {
			return apiResp, fmt.Errorf("incomplete stop names")
		}
	}
}
