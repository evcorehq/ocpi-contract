//go:build !unit && !integration

package stubmodule_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	ocpicontract "github.com/evcorehq/ocpi-contract"
	"github.com/evcorehq/ocpi-contract/internal/stubmodule"
)

const (
	requestID = "X-Request-ID"
	sentID    = "id-1"
	good      = `{"status_code":1000,"timestamp":"2015-06-30T21:59:59Z"}`
	bad       = `{"status_code":2001,"timestamp":"2015-06-30T21:59:59Z"}`
)

func partyHeader() http.Header {
	header := http.Header{}
	ocpicontract.PartyHeaders{
		CountryCode: "NL",
		PartyId:     "TNM",
		Roles:       []string{"CPO"},
		OcpiVersion: "2.3.0",
	}.Write(header)

	return header
}

// ask sends the stub one request with header and a request ID.
func ask(
	t *testing.T, fault stubmodule.Fault, header http.Header,
) *httptest.ResponseRecorder {
	t.Helper()

	request := httptest.NewRequestWithContext(
		t.Context(), http.MethodGet, "/", http.NoBody,
	)
	request.Header = header
	request.Header.Set(requestID, sentID)

	now, err := time.Parse(time.RFC3339, "2015-06-30T21:59:59Z")
	if err != nil {
		t.Fatal(err)
	}

	recorder := httptest.NewRecorder()
	handler := stubmodule.Handler(func() time.Time { return now }, fault)
	handler.ServeHTTP(recorder, request)

	return recorder
}

func TestHandler(t *testing.T) {
	t.Parallel()

	type outcome struct {
		status int
		body   string
		id     string
	}

	tests := map[string]struct {
		fault  stubmodule.Fault
		header http.Header
		want   outcome
	}{
		"no fault": {
			"", partyHeader(), outcome{http.StatusOK, good, sentID},
		},
		"no party headers": {
			"", http.Header{}, outcome{http.StatusBadRequest, bad, sentID},
		},
		"reachable": {
			stubmodule.FaultReachable, partyHeader(),
			outcome{http.StatusInternalServerError, good, sentID},
		},
		"envelope": {
			stubmodule.FaultEnvelope, partyHeader(),
			outcome{http.StatusOK, "{}", sentID},
		},
		"message-ids": {
			stubmodule.FaultMessageIDs, partyHeader(),
			outcome{http.StatusOK, good, ""},
		},
		"party-headers": {
			stubmodule.FaultPartyHeaders,
			http.Header{},
			outcome{http.StatusOK, good, sentID},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			answer := ask(t, test.fault, test.header)
			got := outcome{
				answer.Code, answer.Body.String(),
				answer.Header().Get(requestID),
			}

			if got != test.want {
				t.Errorf("answer = %+v, want %+v", got, test.want)
			}
		})
	}
}
