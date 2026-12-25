package conformance

import (
	"context"
	"net/http"

	ocpicontract "github.com/evcorehq/ocpi-contract"
)

// Target is the module interface to check, and the party that the requests
// come from.
type Target struct {
	Module ocpicontract.ModuleInterface
	Party  ocpicontract.PartyHeaders
}

// Result is the outcome of one check.
type Result struct {
	// Check is the identifier of the check, such as envelope.
	Check string
	// Source is the section of the contract or of the OCPI spec that asks for
	// it.
	Source string
	// Err is nil when the module passes. Otherwise it says why it does not.
	Err error
}

// Run does every check, in a fixed order, and returns one result for each.
// When the module does not answer the first request, the checks that need an
// answer fail with the same error, and Run sends no other request.
//
// Give client a timeout, or ctx a deadline. Without one, a module that never
// answers blocks Run.
func Run(ctx context.Context, client *http.Client, target Target) []Result {
	first, err := get(ctx, client, target, "")
	answered := func(check func(*answer) error) error {
		if err != nil {
			return err
		}

		return check(first)
	}

	return []Result{
		{
			Check:  "registration",
			Source: "Contract, part 3",
			Err:    checkRegistration(target.Module),
		},
		{
			Check:  "reachable",
			Source: "Contract, part 1",
			Err:    answered(checkReachable),
		},
		{
			Check:  "envelope",
			Source: `OCPI 2.3.0, "Response format"`,
			Err: answered(func(got *answer) error {
				return checkEnvelope(got.body)
			}),
		},
		{
			Check:  "message-ids",
			Source: `OCPI 2.3.0, "Unique message IDs"`,
			Err:    answered(checkMessageIDs),
		},
		{
			Check:  "party-headers",
			Source: "Contract, part 1",
			Err: answered(func(*answer) error {
				return checkPartyHeaders(ctx, client, target)
			}),
		},
	}
}
