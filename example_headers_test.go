//go:build !functional && !integration

package ocpicontract_test

import (
	"errors"
	"fmt"
	"net/http"

	ocpicontract "github.com/evcorehq/ocpi-contract"
)

// A module reads the party that calls from the request.
func ExampleParsePartyHeaders() {
	header := http.Header{}
	header.Set("Evcore-Party-Country-Code", "NL")
	header.Set("Evcore-Party-Id", "TNM")
	header.Set("Evcore-Party-Role", "CPO,EMSP")
	header.Set("Evcore-Ocpi-Version", "2.3.0")

	party, err := ocpicontract.ParsePartyHeaders(header)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(party.CountryCode, party.PartyId, party.Roles)
	// Output: NL TNM [CPO EMSP]
}

// A module answers HTTP 400 when a party header is missing.
func ExampleParsePartyHeaders_missing() {
	_, err := ocpicontract.ParsePartyHeaders(http.Header{})
	if errors.Is(err, ocpicontract.ErrPartyHeaders) {
		fmt.Println(http.StatusBadRequest)
	}
	// Output: 400
}

// The gateway drops the engine headers that the caller sent, then writes its
// own.
func ExamplePartyHeaders_Write() {
	header := http.Header{}
	header.Set("Evcore-Party-Id", "XXX")

	ocpicontract.RemoveEngineHeaders(header)
	ocpicontract.PartyHeaders{
		CountryCode: "NL",
		PartyId:     "TNM",
		Roles:       []string{"CPO", "EMSP"},
		OcpiVersion: "2.3.0",
	}.Write(header)

	fmt.Println(header.Get(ocpicontract.HeaderPartyId))
	fmt.Println(header.Get(ocpicontract.HeaderPartyRole))
	// Output:
	// TNM
	// CPO,EMSP
}
