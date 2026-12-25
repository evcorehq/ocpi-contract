package conformance

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// The range of the OCPI status codes: four digits, from 1xxx to 4xxx.
const (
	minStatusCode = 1000
	maxStatusCode = 4999
)

var (
	errNotObject  = errors.New("the body is not a JSON object")
	errStatusCode = errors.New(
		"status_code is not an integer from 1000 to 4999",
	)
	errTimestamp = errors.New("timestamp is not an OCPI DateTime in UTC")
)

// dateTimePattern is the form of an OCPI DateTime. It has no time zone other
// than Z.
var dateTimePattern = regexp.MustCompile(
	`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d+)?Z?$`,
)

// checkEnvelope checks the response format. It reads the fields from a map,
// because encoding/json ignores the case of the names in a struct. It accepts
// fields that the spec does not name.
func checkEnvelope(body []byte) error {
	var fields map[string]json.RawMessage

	err := json.Unmarshal(body, &fields)
	if err != nil {
		return fmt.Errorf("%w: %w", errNotObject, err)
	}

	var code int

	err = json.Unmarshal(fields["status_code"], &code)
	if err != nil || code < minStatusCode || code > maxStatusCode {
		return errStatusCode
	}

	var timestamp string

	err = json.Unmarshal(fields["timestamp"], &timestamp)
	if err != nil || !isDateTime(timestamp) {
		return errTimestamp
	}

	return nil
}

// isDateTime reports whether text is a DateTime of OCPI 2.3.0: a string(25)
// in UTC, with or without the Z.
func isDateTime(text string) bool {
	const maxLength = 25

	if len(text) > maxLength || !dateTimePattern.MatchString(text) {
		return false
	}

	_, err := time.Parse(time.RFC3339, strings.TrimSuffix(text, "Z")+"Z")

	return err == nil
}
