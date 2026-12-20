package line

import (
	"encoding/json"
	"fmt"
	"github.com/jellydator/ttlcache/v3"
	"idfm/pkg/data"
	"idfm/pkg/internal/utils"
	"io"
	"net/http"
	"net/url"
)

const (
	lineRecordsEndpoint = "https://data.iledefrance-mobilites.fr/api/explore/v2.1/catalog/datasets/referentiel-des-lignes/records"
)

const (
	availableLinesLimit = 100
)

type linesAPIResponse struct {
	TotalCount int `json:"total_count"`
	Results    []struct {
		IDLine       string `json:"id_line"`
		OperatorName string `json:"operatorname"`
	} `json:"results"`
}

type allLinesAPIResponse struct {
	TotalCount int `json:"total_count"`
	Results    []struct {
		NameLine string `json:"name_line"`
	} `json:"results"`
}

// GetLineDetailsOrCache retrieves line details from the cache/API
func GetLineDetailsOrCache(lineType string, lineId string, operator string) (string, error) {
	lineCacheKey := data.LineCacheKey{LineType: lineType, LineId: lineId, Operator: operator}
	cacheItem := data.TypeAndNumberToLineNameCache.Get(lineCacheKey)
	if cacheItem != nil && !cacheItem.IsExpired() {
		return cacheItem.Value(), nil
	}

	// Prepare query parameters
	params := url.Values{}
	params.Add("select", "id_line,operatorname")
	params.Add("where",
		fmt.Sprintf("transportmode=\"%s\" AND name_line=\"%s\"%s", lineType, lineId, operatorQuery(operator)))

	resp, err := http.Get(lineRecordsEndpoint + "?" + params.Encode())
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var apiResp linesAPIResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return "", err
	}

	if apiResp.TotalCount == 0 {
		allLines, err := getAllLines(lineType, operator)
		if err != nil {
			return "", err
		}

		// Listing every line is only useful when the list is complete (e.g. not for buses without an operator)
		if allLines.TotalCount > availableLinesLimit {
			return "", &utils.RequestError{Message: fmt.Sprintf("%s \"%s\" not found", lineType, lineId)}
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
		resLineId := apiResp.Results[0].IDLine
		data.TypeAndNumberToLineNameCache.Set(lineCacheKey, resLineId, ttlcache.DefaultTTL)
		return resLineId, nil
	}

	if operator == "" {
		operators := make([]string, 0, len(apiResp.Results))
		for _, result := range apiResp.Results {
			operators = append(operators, result.OperatorName)
		}
		marshal, err := json.Marshal(operators)
		if err != nil {
			return "", err
		}
		return "", &utils.RequestError{Message: fmt.Sprintf("%s \"%s\" is run by several operators, please specify one with the operator parameter: %s", lineType, lineId, marshal)}
	}

	return "", &utils.RequestError{Message: fmt.Sprintf("Invalid transport %s %s", lineType, lineId)}
}

// getAllLines retrieves all lines for that type
func getAllLines(lineType string, operator string) (allLinesAPIResponse, error) {
	// Prepare query parameters
	params := url.Values{}
	params.Add("select", "name_line")
	params.Add("where",
		fmt.Sprintf("transportmode=\"%s\"%s", lineType, operatorQuery(operator)))
	params.Add("limit", fmt.Sprint(availableLinesLimit))

	resp, err := http.Get(lineRecordsEndpoint + "?" + params.Encode())
	if err != nil {
		return allLinesAPIResponse{}, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return allLinesAPIResponse{}, err
	}

	var apiResp allLinesAPIResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return apiResp, err
	}

	return apiResp, nil
}

// operatorQuery returns the where clause restricting the lines to an operator, or nothing when no operator is given
func operatorQuery(operator string) string {
	if operator == "" {
		return ""
	}
	return fmt.Sprintf(" AND operatorname=\"%s\"", operator)
}
