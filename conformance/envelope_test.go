//go:build !functional && !integration

package conformance

import (
	"encoding/json"
	"testing"
)

// The examples of OCPI 2.3.0, "DateTime type", then forms it does not allow.
func TestTimestamp(t *testing.T) {
	t.Parallel()

	tests := map[string]bool{
		"2015-06-29T20:39:09Z":        true,
		"2015-06-29T20:39:09":         true,
		"2016-12-29T17:45:09.2Z":      true,
		"2016-12-29T17:45:09.2":       true,
		"2018-01-01T01:08:01.123Z":    true,
		"2018-01-01T01:08:01.123":     true,
		"2015-06-29T20:39:09+02:00":   false,
		"2015-06-29T20:39:09+00:00":   false,
		"2015-06-29":                  false,
		"2015-06-29 20:39:09Z":        false,
		"2015-02-30T20:39:09Z":        false,
		"2018-01-01T01:08:01.123456Z": false, // Longer than string(25).
		"":                            false,
	}

	for text, want := range tests {
		if got := isDateTime(text); got != want {
			t.Errorf("isDateTime(%q) = %v, want %v", text, got, want)
		}
	}
}

func TestCheckEnvelope(t *testing.T) {
	t.Parallel()

	const timestamp = `,"timestamp":"2015-06-30T21:59:59Z"}`

	tests := map[string]bool{
		`{"status_code":1000` + timestamp:               true,
		`{"status_code":4999,"new_field":1` + timestamp: true,
		`{"status_code":999` + timestamp:                false,
		`{"status_code":5000` + timestamp:               false,
		`{"status_code":"1000"` + timestamp:             false,
		`{"status_code":1000.5` + timestamp:             false,
		`{"Status_Code":1000` + timestamp:               false,
		`{"status_message":"none"` + timestamp:          false,
		`{"status_code":1000}`:                          false,
		`{"status_code":1000,"timestamp":1435701599}`:   false,
		`[]`:   false,
		`null`: false,
	}

	for body, want := range tests {
		err := checkEnvelope([]byte(body))
		if got := err == nil; got != want {
			t.Errorf(
				"checkEnvelope(%s) = %v, want accepted: %v",
				body,
				err,
				want,
			)
		}
	}
}

func FuzzEnvelope(f *testing.F) {
	f.Add([]byte(`{"status_code":1000,"timestamp":"2015-06-30T21:59:59Z"}`))
	f.Add([]byte(`<html></html>`))
	f.Add([]byte(``))
	f.Add([]byte(`{"status_code":null,"timestamp":null}`))

	f.Fuzz(func(t *testing.T, body []byte) {
		if checkEnvelope(body) == nil && !json.Valid(body) {
			t.Error("a body that is not JSON is accepted")
		}
	})
}
