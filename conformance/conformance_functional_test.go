//go:build !unit && !integration

package conformance_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	ocpicontract "github.com/evcorehq/ocpi-contract"
	"github.com/evcorehq/ocpi-contract/conformance"
	"github.com/evcorehq/ocpi-contract/internal/stubmodule"
)

const (
	longTimeout  = 5 * time.Second
	shortTimeout = 50 * time.Millisecond
)

// allChecks holds the checks in the order of the contract.
func allChecks() []string {
	return []string{
		"registration", "reachable", "envelope", "message-ids", "party-headers",
	}
}

// run checks a module that handler serves, and returns the names of the checks
// that failed. It expects one result per check, in the order of the contract.
func run(
	t *testing.T, handler http.Handler, change func(*conformance.Target),
) ([]string, []conformance.Result) {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	target := conformance.Target{
		Module: ocpicontract.ModuleInterface{
			Identifier: "locations",
			Role:       "SENDER",
			URL:        server.URL + "/sender",
		},
		Party: ocpicontract.PartyHeaders{
			CountryCode: "NL",
			PartyId:     "TNM",
			Roles:       []string{"CPO"},
			OcpiVersion: "2.3.0",
		},
	}
	change(&target)

	client := server.Client()
	client.Timeout = longTimeout

	results := conformance.Run(t.Context(), client, target)

	checks := make([]string, len(results))

	var failed []string

	for i, result := range results {
		checks[i] = result.Check

		if result.Err != nil {
			failed = append(failed, result.Check)
		}

		if result.Source == "" {
			t.Errorf("%s has no source", result.Check)
		}
	}

	if !slices.Equal(checks, allChecks()) {
		t.Fatalf("checks = %q, want %q", checks, allChecks())
	}

	return failed, results
}

func unchanged(*conformance.Target) {}

func TestRun_StubPasses(t *testing.T) {
	t.Parallel()

	failed, results := run(t, stubmodule.Handler(time.Now, ""), unchanged)
	if failed != nil {
		t.Errorf("failed checks: %q in %v", failed, results)
	}
}

func TestRun_ReportsEachFault(t *testing.T) {
	t.Parallel()

	faults := []stubmodule.Fault{
		stubmodule.FaultReachable, stubmodule.FaultEnvelope,
		stubmodule.FaultMessageIDs, stubmodule.FaultPartyHeaders,
	}

	for _, fault := range faults {
		t.Run(string(fault), func(t *testing.T) {
			t.Parallel()

			failed, _ := run(t, stubmodule.Handler(time.Now, fault), unchanged)
			if !slices.Equal(failed, []string{string(fault)}) {
				t.Errorf("failed checks = %q, want only %q", failed, fault)
			}
		})
	}
}

// The module cannot break its registration, so the target does.
func TestRun_ReportsRegistration(t *testing.T) {
	t.Parallel()

	changes := map[string]func(*conformance.Target){
		"role": func(target *conformance.Target) {
			target.Module.Role = "sender"
		},
		"comment": func(target *conformance.Target) {
			target.Module.Identifier = "#locations"
		},
	}

	for name, change := range changes {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			failed, _ := run(t, stubmodule.Handler(time.Now, ""), change)
			if !slices.Equal(failed, []string{"registration"}) {
				t.Errorf("failed checks = %q, want only registration", failed)
			}
		})
	}
}

func TestRun_ModuleThatNeverAnswers(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(
		func(_ http.ResponseWriter, r *http.Request) {
			<-r.Context().Done()
		},
	))
	t.Cleanup(server.Close)

	client := server.Client()
	client.Timeout = shortTimeout

	var target conformance.Target

	target.Module.URL = server.URL

	results := conformance.Run(t.Context(), client, target)

	late := func(result conformance.Result) bool {
		return result.Check == "reachable" &&
			errors.Is(result.Err, context.DeadlineExceeded)
	}
	if !slices.ContainsFunc(results, late) {
		t.Errorf("results = %v, want reachable: DeadlineExceeded", results)
	}
}

func TestRun_NotJSON(t *testing.T) {
	t.Parallel()

	for name, body := range map[string]string{
		"HTML":  "<html><body>Hello</body></html>",
		"empty": "",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			handler := http.HandlerFunc(
				func(w http.ResponseWriter, _ *http.Request) {
					_, _ = io.WriteString(w, body)
				},
			)

			failed, _ := run(t, handler, unchanged)
			if !slices.Contains(failed, "envelope") {
				t.Errorf("failed checks = %q, want envelope in it", failed)
			}
		})
	}
}

func TestRun_URLThatCannotBeUsed(t *testing.T) {
	t.Parallel()

	failed, _ := run(
		t, stubmodule.Handler(time.Now, ""),
		func(target *conformance.Target) { target.Module.URL = "http://h:x" },
	)
	if !slices.Equal(failed, allChecks()) {
		t.Errorf("failed checks = %q, want all five", failed)
	}
}
