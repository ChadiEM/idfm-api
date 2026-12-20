package time

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestLineDisruptions(t *testing.T) {
	const lineImpact = `"impacted_objects":[{"pt_object":{"id":"line:IDFM:C01742","embedded_type":"line"}}]`
	const messages = `"messages":[{"text":"<p>Trafic perturb&#233;<br>Motif : panne</p>","channel":{"types":["web"]}},{"text":"Titre","channel":{"types":["title"]}}]`

	for _, tc := range []struct {
		name  string
		input string
		want  []LineDisruption
	}{
		{"active line disruption", `{"disruptions":[{"status":"active",` + lineImpact + `,` + messages + `}]}`, []LineDisruption{{Title: "Titre", Message: "Trafic perturbé\nMotif : panne"}}},
		{"lift outage only", `{"disruptions":[{"status":"active","impacted_objects":[{"pt_object":{"id":"stop_area:IDFM:1","embedded_type":"stop_area"}}]}]}`, []LineDisruption{}},
		{"future line disruption", `{"disruptions":[{"status":"future",` + lineImpact + `}]}`, []LineDisruption{}},
		{"other line", `{"disruptions":[{"status":"active","impacted_objects":[{"pt_object":{"id":"line:IDFM:C01743","embedded_type":"line"}}]}]}`, []LineDisruption{}},
		{"no disruptions", `{"disruptions":[]}`, []LineDisruption{}},
		{"empty", `{}`, []LineDisruption{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var response LineReportsAPIResponse
			if err := json.Unmarshal([]byte(tc.input), &response); err != nil {
				t.Fatal(err)
			}
			if got := lineDisruptions(response, "C01742"); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("lineDisruptions = %+v, want %+v", got, tc.want)
			}
		})
	}
}
