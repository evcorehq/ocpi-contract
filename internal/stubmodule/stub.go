// Package stubmodule is a module that passes every check of the conformance
// kit, and that a test can tell to break one.
//
// The tests of the kit use it to prove that each check passes for a good module
// and fails for a [Fault] of its own. Only the check of the registration has no
// Fault: its test changes the target instead. The module also shows the least
// that a module has to answer.
package stubmodule

import (
	"fmt"
	"io"
	"net/http"
	"time"

	ocpicontract "github.com/evcorehq/ocpi-contract"
)

// The OCPI status codes of the answers.
const (
	success     = 1000
	clientError = 2001
)

// Fault is the name of the check that the stub breaks. The empty Fault breaks
// nothing.
type Fault string

// The checks that a module can break by its answers. The registration check
// is not here, because it sends no request.
const (
	FaultReachable    Fault = "reachable"
	FaultEnvelope     Fault = "envelope"
	FaultMessageIDs   Fault = "message-ids"
	FaultPartyHeaders Fault = "party-headers"
)

// Handler returns the stub. Like a real module, it answers HTTP 400 when a
// party header is missing. now gives the timestamp of each answer.
func Handler(now func() time.Time, fault Fault) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, r *http.Request) {
		if fault != FaultMessageIDs {
			copyMessageIDs(writer.Header(), r.Header)
		}

		status, code := httpStatus(r.Header, fault), success
		if status == http.StatusBadRequest {
			code = clientError
		}

		body := fmt.Sprintf(
			`{"status_code":%d,"timestamp":%q}`,
			code, now().UTC().Format(time.RFC3339),
		)

		if fault == FaultEnvelope {
			body = "{}"
		}

		writer.Header().Set("Content-Type", "application/json")
		writer.WriteHeader(status)
		_, _ = io.WriteString(writer, body)
	})
}

func copyMessageIDs(to, from http.Header) {
	for _, name := range []string{"X-Request-ID", "X-Correlation-ID"} {
		to.Set(name, from.Get(name))
	}
}

// httpStatus returns the HTTP status of the answer.
func httpStatus(header http.Header, fault Fault) int {
	_, err := ocpicontract.ParsePartyHeaders(header)

	switch {
	case err != nil && fault != FaultPartyHeaders:
		return http.StatusBadRequest
	case fault == FaultReachable:
		return http.StatusInternalServerError
	default:
		return http.StatusOK
	}
}
