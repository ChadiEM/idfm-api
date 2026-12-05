package line

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/jellydator/ttlcache/v3"
	"idfm/pkg/data"
	"idfm/pkg/internal/utils"
	"net/url"
)

const (
	lineRecordsEndpoint = "https://data.iledefrance-mobilites.fr/api/explore/v2.1/catalog/datasets/referentiel-des-lignes/records"
)

type linesAPIResponse struct {
	TotalCount int `json:"total_count"`
	Results    []struct {
		IDLine string `json:"id_line"`
	} `json:"results"`
}

type allLinesAPIResponse struct {
	TotalCount int `json:"total_count"`
	Results    []struct {
		NameLine string `json:"name_line"`
	} `json:"results"`
}

// GetLineDetailsOrCache retrieves line details from the cache/API
func GetLineDetailsOrCache(ctx context.Context, lineType string, lineId string, operator string) (string, error) {
	for _, field := range []struct {
		name, value string
		optional    bool
	}{{"transport type", lineType, false}, {"line", lineId, false}, {"operator", operator, true}} {
		if err := utils.ValidateQueryValue(field.name, field.value, field.optional); err != nil {
			return "", err
		}
	}
	lineCacheKey := data.LineCacheKey{LineType: lineType, LineId: lineId, Operator: operator}
	cacheItem := data.TypeAndNumberToLineNameCache.Get(lineCacheKey)
	if cacheItem != nil && !cacheItem.IsExpired() {
		return cacheItem.Value(), nil
	}

	// Prepare query parameters
	params := url.Values{}
	params.Add("select", "id_line")
	params.Add("where",
		fmt.Sprintf("transportmode=\"%s\" AND name_line=\"%s\" AND %s", lineType, lineId, operatorQuery(operator)))

	var apiResp linesAPIResponse
	if err := utils.GetJSON(ctx, lineRecordsEndpoint+"?"+params.Encode(), nil, &apiResp); err != nil {
		return "", err
	}
	if apiResp.TotalCount < 0 || (apiResp.TotalCount == 0 && len(apiResp.Results) != 0) {
		return "", fmt.Errorf("invalid line lookup response")
	}

	if apiResp.TotalCount == 0 {
		allLines, err := getAllLines(ctx, lineType, operator)
		if err != nil {
			return "", err
		}

		lineIds := make([]string, len(allLines.Results))

		for index, result := range allLines.Results {
			lineIds[index] = result.NameLine
		}

		marshal, err := json.Marshal(lineIds)
		if err != nil {
			return "", err
		}
		return "", &utils.RequestError{Message: fmt.Sprintf("%s \"%s\" not found. Available lines: %s", lineType, lineId, marshal)}
	} else if apiResp.TotalCount == 1 {
		if len(apiResp.Results) != 1 || apiResp.Results[0].IDLine == "" {
			return "", fmt.Errorf("invalid line lookup response")
		}
		resLineId := apiResp.Results[0].IDLine
		if err := utils.ValidateQueryValue("line ID", resLineId, false); err != nil {
			return "", fmt.Errorf("invalid upstream line ID")
		}
		data.TypeAndNumberToLineNameCache.Set(lineCacheKey, resLineId, ttlcache.DefaultTTL)
		return resLineId, nil
	}

	return "", &utils.RequestError{Message: fmt.Sprintf("Invalid transport %s %s", lineType, lineId)}
}

// getAllLines retrieves all lines for that type
func getAllLines(ctx context.Context, lineType string, operator string) (allLinesAPIResponse, error) {
	// Prepare query parameters
	params := url.Values{}
	params.Add("select", "name_line")
	params.Add("where",
		fmt.Sprintf("transportmode=\"%s\" AND %s", lineType, operatorQuery(operator)))
	params.Add("limit", "100")

	var apiResp allLinesAPIResponse
	if err := utils.GetJSON(ctx, lineRecordsEndpoint+"?"+params.Encode(), nil, &apiResp); err != nil {
		return apiResp, err
	}

	return apiResp, nil
}

func operatorQuery(operator string) string {
	var operatorQuery string
	if operator != "" {
		operatorQuery = fmt.Sprintf("operatorname=\"%s\"", operator)
	} else {
		operatorQuery = "(operatorname=\"RATP\" OR operatorname=\"SNCF\")"
	}
	return operatorQuery
}
