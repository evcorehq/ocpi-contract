//go:build !unit && !integration

package conformance_test

import (
	"context"
	"fmt"
	"net/http/httptest"
	"time"

	ocpicontract "github.com/evcorehq/ocpi-contract"
	"github.com/evcorehq/ocpi-contract/conformance"
	"github.com/evcorehq/ocpi-contract/internal/stubmodule"
)

// Check a module by its URL. Here the module is a stub that passes.
func ExampleRun() {
	module := httptest.NewServer(stubmodule.Handler(time.Now, ""))
	defer module.Close()

	client := module.Client()
	client.Timeout = time.Second

	results := conformance.Run(context.Background(), client, conformance.Target{
		Module: ocpicontract.ModuleInterface{
			Identifier: "locations",
			Role:       "SENDER",
			URL:        module.URL,
		},
		Party: ocpicontract.PartyHeaders{
			CountryCode: "NL",
			PartyId:     "TNM",
			Roles:       []string{"CPO"},
			OcpiVersion: "2.3.0",
		},
	})

	for _, result := range results {
		fmt.Println(result.Check, result.Err == nil)
	}
	// Output:
	// registration true
	// reachable true
	// envelope true
	// message-ids true
	// party-headers true
}
