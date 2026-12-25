//go:build !unit && !integration

package ocpicontract

import (
	"encoding/json"
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"
)

type apiParameter struct {
	Ref      string `json:"$ref"`
	Name     string `json:"name"`
	In       string `json:"in"`
	Required bool   `json:"required"`
}

type apiOperation struct {
	Security   []map[string][]string      `json:"security"`
	Parameters []apiParameter             `json:"parameters"`
	Responses  map[string]json.RawMessage `json:"responses"`
}

type apiSchema struct {
	Pattern string     `json:"pattern"`
	Not     *apiSchema `json:"not"`
}

type apiComponents struct {
	Parameters map[string]apiParameter `json:"parameters"`
	Schemas    map[string]apiSchema    `json:"schemas"`
}

type apiDocument struct {
	OpenAPI    string                             `json:"openapi"`
	Paths      map[string]map[string]apiOperation `json:"paths"`
	Webhooks   map[string]map[string]apiOperation `json:"webhooks"`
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

func TestOpenAPI_ModuleRequest(t *testing.T) {
	t.Parallel()

	document := readDocument(t)

	operation, found := document.Webhooks["moduleRequest"]["get"]
	if !found {
		t.Fatal("no webhook moduleRequest")
	}

	want := map[string]bool{
		HeaderPartyCountryCode: true, HeaderPartyId: true,
		HeaderPartyRole: true, HeaderOcpiVersion: true,
	}
	got := map[string]bool{}

	for _, parameter := range operation.Parameters {
		key := strings.TrimPrefix(parameter.Ref, "#/components/parameters/")
		header := document.Components.Parameters[key]
		got[header.Name] = header.Required
	}

	if !maps.Equal(got, want) {
		t.Errorf("required headers = %v, want %v", got, want)
	}
}

// The schema of a configuration line accepts what ParseConfig accepts.
func TestOpenAPI_ConfigurationLine(t *testing.T) {
	t.Parallel()

	schema := readDocument(t).Components.Schemas["ModuleConfigurationLine"]
	pattern := regexp.MustCompile(schema.Pattern)
	refused := regexp.MustCompile(schema.Not.Pattern)

	lines := map[string]bool{
		"locations     SENDER    http://locations:8080/sender": true,
		"nltnm-tokens\tRECEIVER\thttps://tokens/a@b":           true,
		"versions-2 SENDER http://host":                        true,
		"versions SENDER http://host":                          false,
		"credentials SENDER http://host":                       false,
		"Locations SENDER http://host":                         false,
		"locations sender http://host":                         false,
		"locations SENDER":                                     false,
		"locations SENDER ftp://host":                          false,
		"locations SENDER http://user@host":                    false,
		"locations SENDER http://host?x=1":                     false,
		"locations SENDER http://host#x":                       false,
	}

	for line, want := range lines {
		_, err := ParseConfig(strings.NewReader(line))
		if got := err == nil; got != want {
			t.Errorf("ParseConfig accepts %q: %v, want %v", line, got, want)
		}

		got := pattern.MatchString(line) && !refused.MatchString(line)
		if got != want {
			t.Errorf("the schema accepts %q: %v, want %v", line, got, want)
		}
	}
}
