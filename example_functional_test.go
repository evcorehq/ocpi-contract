//go:build !unit && !integration

package ocpicontract_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"

	ocpicontract "github.com/evcorehq/ocpi-contract"
)

// Example follows one request through the engine. The gateway forwards it with
// the party that calls in the headers, and the module reads that party.
func Example() {
	module := http.HandlerFunc(
		func(writer http.ResponseWriter, request *http.Request) {
			party, err := ocpicontract.ParsePartyHeaders(request.Header)
			if err != nil {
				http.Error(writer, err.Error(), http.StatusBadRequest)

				return
			}

			fmt.Println("the module serves", party.CountryCode, party.PartyId)
		},
	)

	gateway := http.HandlerFunc(
		func(writer http.ResponseWriter, request *http.Request) {
			// Nobody outside can choose the party: drop these headers first.
			ocpicontract.RemoveEngineHeaders(request.Header)

			// The core gives the party of the credentials token.
			ocpicontract.PartyHeaders{
				CountryCode: "NL",
				PartyId:     "TNM",
				Roles:       []string{"EMSP"},
				OcpiVersion: "2.3.0",
			}.Write(request.Header)

			module.ServeHTTP(writer, request)
		},
	)

	request := httptest.NewRequestWithContext(
		context.Background(), http.MethodGet, "/locations", http.NoBody,
	)
	request.Header.Set("Evcore-Party-Id", "XXX")

	answer := httptest.NewRecorder()
	gateway.ServeHTTP(answer, request)
	fmt.Println(answer.Code)

	// Without the gateway there is no party, so the module refuses.
	answer = httptest.NewRecorder()
	module.ServeHTTP(answer, httptest.NewRequestWithContext(
		context.Background(), http.MethodGet, "/locations", http.NoBody,
	))
	fmt.Println(answer.Code)
	// Output:
	// the module serves NL TNM
	// 200
	// 400
}
