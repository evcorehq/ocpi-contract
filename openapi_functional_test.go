//go:build !unit && !integration

package ocpicontract

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

type apiParameter struct {
	Name string `json:"name"`
	In   string `json:"in"`
}

type apiOperation struct {
	Security  []map[string][]string      `json:"security"`
	Responses map[string]json.RawMessage `json:"responses"`
}

type apiComponents struct {
	Parameters map[string]apiParameter `json:"parameters"`
}

type apiDocument struct {
	OpenAPI    string                             `json:"openapi"`
	Paths      map[string]map[string]apiOperation `json:"paths"`
	Components apiComponents                      `json:"components"`
}

func readDocument(t *testing.T) apiDocument {
	t.Helper()

	var document apiDocument

	err := json.Unmarshal(OpenAPI(), &document)
	if err != nil {
		t.Fatalf("openapi.json is not valid JSON: %v", err)
	}

	return document
}

func TestOpenAPI_Version(t *testing.T) {
	t.Parallel()

	if got := readDocument(t).OpenAPI; got != "3.1.0" {
		t.Errorf("OpenAPI version = %q, want 3.1.0", got)
	}
}

func TestOpenAPI_ReturnsACopy(t *testing.T) {
	t.Parallel()

	clear(OpenAPI())
	readDocument(t)
}

func TestOpenAPI_NamesTheHeaders(t *testing.T) {
	t.Parallel()

	var got []string

	for _, parameter := range readDocument(t).Components.Parameters {
		if parameter.In == "header" {
			got = append(got, parameter.Name)
		}
	}

	want := []string{
		HeaderPartyCountryCode, HeaderPartyId, HeaderPartyRole,
		HeaderOcpiVersion, HeaderTargetCountryCode, HeaderTargetPartyId,
	}

	slices.Sort(got)
	slices.Sort(want)

	if !slices.Equal(got, want) {
		t.Errorf("header parameters = %q, want %q", got, want)
	}
}

func TestOpenAPI_Operations(t *testing.T) {
	t.Parallel()

	var got []string

	for path, methods := range readDocument(t).Paths {
		for method, operation := range methods {
			name := strings.ToUpper(method) + " " + path
			got = append(got, name)
			checkProtected(t, name, operation)
		}
	}

	want := []string{
		"GET /v0/parties/{country_code}/{party_id}",
		"GET /v0/parties/{country_code}/{party_id}/endpoints/" +
			"{identifier}/{role}",
		"POST /v0/token-checks",
	}

	slices.Sort(got)

	if !slices.Equal(got, want) {
		t.Errorf("operations = %q, want %q", got, want)
	}
}

// checkProtected expects a bearer token, and the answers to a caller that has
// none or the wrong one.
func checkProtected(t *testing.T, name string, operation apiOperation) {
	t.Helper()

	bearer := func(scheme map[string][]string) bool {
		_, found := scheme["bearer"]

		return found
	}

	if !slices.ContainsFunc(operation.Security, bearer) {
		t.Errorf("%s has no bearer security scheme", name)
	}

	for _, status := range []string{"401", "403"} {
		if _, found := operation.Responses[status]; !found {
			t.Errorf("%s has no %s answer", name, status)
		}
	}
}
