package time

import (
	"encoding/json"
	"fmt"
	"html"
	"idfm/pkg/env"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/jellydator/ttlcache/v3"
)

const (
	lineReportsEndpoint = "https://prim.iledefrance-mobilites.fr/marketplace/v2/navitia/line_reports/lines/"

	// activeStatus is the Navitia status of a disruption that is currently in effect
	activeStatus = "active"

	// lineObjectType is the Navitia type of an impacted object that is a whole line (as opposed to e.g. a stop area for lift outages)
	lineObjectType = "line"

	disruptionCacheTTL = time.Minute
)

var (
	disruptionCache = ttlcache.New[string, []LineDisruption](
		ttlcache.WithTTL[string, []LineDisruption](disruptionCacheTTL),
	)

	lineBreakRegex = regexp.MustCompile(`(?i)<br\s*/?>|</p>`)
	htmlTagRegex   = regexp.MustCompile(`<[^>]*>`)
	blankLineRegex = regexp.MustCompile(`\n{3,}`)
)

// LineDisruption is an active disruption affecting a whole line
type LineDisruption struct {
	Title   string `json:"title"`
	Message string `json:"message"`
}

// LineReportsAPIResponse represents the structure of the Navitia line_reports API response
type LineReportsAPIResponse struct {
	Disruptions []Disruption `json:"disruptions"`
}

type Disruption struct {
	Status          string           `json:"status"`
	ImpactedObjects []ImpactedObject `json:"impacted_objects"`
	Messages        []Message        `json:"messages"`
}

type Message struct {
	Text    string  `json:"text"`
	Channel Channel `json:"channel"`
}

type Channel struct {
	Types []string `json:"types"`
}

type ImpactedObject struct {
	PtObject PtObject `json:"pt_object"`
}

type PtObject struct {
	ID           string `json:"id"`
	EmbeddedType string `json:"embedded_type"`
}

// GetLineDisruptions returns the active disruptions affecting the given line itself (e.g. "C01742")
func GetLineDisruptions(lineID string) ([]LineDisruption, error) {
	if item := disruptionCache.Get(lineID); item != nil {
		return item.Value(), nil
	}

	params := url.Values{}
	params.Add("disable_geojson", "true")

	client := &http.Client{
		Timeout: 5 * time.Second,
		Transport: &http.Transport{
			TLSHandshakeTimeout: 5 * time.Second,
		},
	}

	req, err := http.NewRequest("GET", lineReportsEndpoint+navitiaLineID(lineID)+"/line_reports?"+params.Encode(), nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("accept", "application/json")
	req.Header.Set("apiKey", env.IDFM_API_KEY)

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var result LineReportsAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	disruptions := lineDisruptions(result, lineID)
	disruptionCache.Set(lineID, disruptions, ttlcache.DefaultTTL)
	return disruptions, nil
}

func navitiaLineID(lineID string) string {
	return fmt.Sprintf("line:IDFM:%s", lineID)
}

// lineDisruptions returns the active disruptions impacting the line itself.
// Disruptions only impacting stops (e.g. lift outages) are ignored.
func lineDisruptions(response LineReportsAPIResponse, lineID string) []LineDisruption {
	disruptions := make([]LineDisruption, 0)
	for _, disruption := range response.Disruptions {
		if disruption.Status != activeStatus || !impactsLine(disruption, lineID) {
			continue
		}
		disruptions = append(disruptions, LineDisruption{
			Title:   messageText(disruption.Messages, "title"),
			Message: messageText(disruption.Messages, "web", "email"),
		})
	}
	return disruptions
}

func impactsLine(disruption Disruption, lineID string) bool {
	for _, object := range disruption.ImpactedObjects {
		if object.PtObject.EmbeddedType == lineObjectType && object.PtObject.ID == navitiaLineID(lineID) {
			return true
		}
	}
	return false
}

// messageText returns the plain text of the first message found for the given channel types (in order of preference)
func messageText(messages []Message, channelTypes ...string) string {
	for _, channelType := range channelTypes {
		for _, message := range messages {
			for _, t := range message.Channel.Types {
				if t == channelType {
					return htmlToText(message.Text)
				}
			}
		}
	}
	return ""
}

// htmlToText converts the HTML of a disruption message to plain text
func htmlToText(s string) string {
	s = lineBreakRegex.ReplaceAllString(s, "\n")
	s = htmlTagRegex.ReplaceAllString(s, "")
	s = html.UnescapeString(s)
	s = blankLineRegex.ReplaceAllString(s, "\n\n")
	return strings.TrimSpace(s)
}
