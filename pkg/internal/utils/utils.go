package utils

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const RequestTimeout = 15 * time.Second
const MaxResponseBytes = 2 << 20

var upstreamClient = &http.Client{Timeout: 5 * time.Second}

// ValidateQueryValue rejects syntax whose interpretation in the upstream query is uncertain.
func ValidateQueryValue(name, value string, optional bool) error {
	if (!optional && strings.TrimSpace(value) == "") || len(value) > 256 || !utf8.ValidString(value) {
		return &RequestError{Message: fmt.Sprintf("invalid %s", name)}
	}
	for _, r := range value {
		if unicode.IsControl(r) || unicode.In(r, unicode.Cf, unicode.Zl, unicode.Zp) || r == '"' || r == '\\' {
			return &RequestError{Message: fmt.Sprintf("invalid %s", name)}
		}
	}
	return nil
}

func GetJSON(ctx context.Context, endpoint string, headers http.Header, result any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header = headers.Clone()
	resp, err := upstreamClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("upstream returned status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, MaxResponseBytes+1))
	if err != nil {
		return err
	}
	if len(body) > MaxResponseBytes {
		return fmt.Errorf("upstream response exceeds size limit")
	}
	return json.Unmarshal(body, result)
}

var OnlyNumberRegex = regexp.MustCompile(`[0-9]+`)

var AllowedTransportTypes = []string{"metro", "bus", "rail", "tram"}

// RequestError represents request-related errors that should return 400 Bad request
type RequestError struct {
	Message string
}

func (e *RequestError) Error() string {
	return e.Message
}

type StopType int

const (
	Point StopType = iota
	Area
)

var stateName = map[StopType]string{
	Point: "point",
	Area:  "area",
}

func (stopType StopType) String() string {
	return stateName[stopType]
}

type StopId struct {
	Id   string
	Type StopType
}
