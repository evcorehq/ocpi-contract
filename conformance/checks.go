package conformance

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	ocpicontract "github.com/evcorehq/ocpi-contract"
)

var (
	errRegistration = errors.New("the target is not one configuration line")
	errAnswer       = errors.New("wrong answer")
)

func checkRegistration(module ocpicontract.ModuleInterface) error {
	parsed, err := ocpicontract.ParseConfig(strings.NewReader(module.String()))
	if err != nil {
		return fmt.Errorf("the target is refused: %w", err)
	}

	if !slices.Equal(parsed, []ocpicontract.ModuleInterface{module}) {
		return errRegistration
	}

	return nil
}

func checkReachable(got *answer) error {
	if got.status >= http.StatusInternalServerError {
		return fmt.Errorf("%w: HTTP status %d", errAnswer, got.status)
	}

	return nil
}

func checkMessageIDs(got *answer) error {
	var problems []error

	for _, name := range []string{headerRequestID, headerCorrelationID} {
		if got.header.Get(name) != got.sent.Get(name) {
			problems = append(problems, fmt.Errorf(
				"%w: %s is not the value that was sent", errAnswer, name,
			))
		}
	}

	return errors.Join(problems...)
}

// checkPartyHeaders sends one request without each party header. The module
// must refuse all of them.
func checkPartyHeaders(
	ctx context.Context, client *http.Client, target Target,
) error {
	var problems []error

	for _, name := range []string{
		ocpicontract.HeaderPartyCountryCode, ocpicontract.HeaderPartyId,
		ocpicontract.HeaderPartyRole, ocpicontract.HeaderOcpiVersion,
	} {
		got, err := get(ctx, client, target, name)
		if err == nil && got.status != http.StatusBadRequest {
			err = fmt.Errorf(
				"%w: HTTP status %d, want 400", errAnswer, got.status,
			)
		}

		if err != nil {
			problems = append(problems, fmt.Errorf("without %s: %w", name, err))
		}
	}

	return errors.Join(problems...)
}
