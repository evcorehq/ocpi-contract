//go:build !functional && !integration

package ocpicontract

import (
	"errors"
	"net/http"
	"reflect"
	"testing"
)

// The values of the example of the contract, part 1.
const (
	country = "NL"
	partyId = "TNM"
	roleCpo = "CPO"
	emsp    = "EMSP"
	roles   = "CPO,EMSP"
	version = "2.3.0"

	countryLower = "nl"
	partyIdLower = "tnm"
)

// partyHeader returns the example of the contract, part 1.
func partyHeader() http.Header {
	header := http.Header{}
	header.Set(HeaderPartyCountryCode, country)
	header.Set(HeaderPartyId, partyId)
	header.Set(HeaderPartyRole, roles)
	header.Set(HeaderOcpiVersion, version)

	return header
}

// checkAccepted parses header and expects want.
func checkAccepted(t *testing.T, header http.Header, want PartyHeaders) {
	t.Helper()

	got, err := ParsePartyHeaders(header)
	if err != nil {
		t.Fatalf("ParsePartyHeaders() error = %v", err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("ParsePartyHeaders() = %+v, want %+v", got, want)
	}
}

// checkRefused expects an ErrPartyHeaders and the zero value.
func checkRefused(t *testing.T, got PartyHeaders, err error) {
	t.Helper()

	if !errors.Is(err, ErrPartyHeaders) {
		t.Errorf("error = %v, want ErrPartyHeaders", err)
	}

	if !reflect.ValueOf(got).IsZero() {
		t.Errorf("value = %+v, want the zero value", got)
	}
}

func TestParsePartyHeaders(t *testing.T) {
	t.Parallel()

	example := PartyHeaders{
		CountryCode: country,
		PartyId:     partyId,
		Roles:       []string{roleCpo, emsp},
		OcpiVersion: version,
	}

	tests := map[string]map[string]string{
		"example of the contract": {},
		"lower case": {
			HeaderPartyCountryCode: countryLower,
			HeaderPartyId:          partyIdLower,
		},
		"roles not sorted": {HeaderPartyRole: "EMSP,CPO"},
	}

	for name, changes := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			header := partyHeader()
			for key, value := range changes {
				header.Set(key, value)
			}

			checkAccepted(t, header, example)
		})
	}
}

func TestParsePartyHeaders_Refuses(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		header string
		values []string
	}{
		"no country code": {HeaderPartyCountryCode, nil},
		"no party ID":     {HeaderPartyId, nil},
		"no role":         {HeaderPartyRole, nil},
		"no version":      {HeaderOcpiVersion, nil},
		"country code twice": {
			HeaderPartyCountryCode,
			[]string{country, country},
		},
		"party ID twice":    {HeaderPartyId, []string{partyId, partyId}},
		"role header twice": {HeaderPartyRole, []string{roleCpo, emsp}},
		"version twice": {
			HeaderOcpiVersion,
			[]string{version, version},
		},
		"country code too long":  {HeaderPartyCountryCode, []string{"NLD"}},
		"country code not ASCII": {HeaderPartyCountryCode, []string{"\u017fe"}},
		"party ID too short":     {HeaderPartyId, []string{"TN"}},
		"party ID with a comma":  {HeaderPartyId, []string{"T,M"}},
		"role of a hub":          {HeaderPartyRole, []string{"HUB"}},
		"role in lower case":     {HeaderPartyRole, []string{"cpo"}},
		"same role twice":        {HeaderPartyRole, []string{"CPO,CPO"}},
		"empty role":             {HeaderPartyRole, []string{"CPO,"}},
		"version of two numbers": {HeaderOcpiVersion, []string{"2.3"}},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			header := partyHeader()
			header[test.header] = test.values

			got, err := ParsePartyHeaders(header)
			checkRefused(t, got, err)
		})
	}
}

func TestPartyHeaders_Write(t *testing.T) {
	t.Parallel()

	callerRoles := []string{emsp, roleCpo}
	party := PartyHeaders{
		CountryCode: countryLower,
		PartyId:     partyIdLower,
		Roles:       callerRoles,
		OcpiVersion: version,
	}

	got := http.Header{HeaderPartyId: {"OLD", "OLD"}}
	party.Write(got)

	if want := partyHeader(); !reflect.DeepEqual(got, want) {
		t.Errorf("Write() gives %v, want %v", got, want)
	}

	if !reflect.DeepEqual(callerRoles, []string{emsp, roleCpo}) {
		t.Errorf("Write() changed the roles of the caller to %v", callerRoles)
	}
}

func TestRemoveEngineHeaders(t *testing.T) {
	t.Parallel()

	// The keys are set without Set, so they keep their case.
	header := http.Header{
		"evcore-party-id":       {partyId},
		HeaderPartyCountryCode:  {country},
		HeaderTargetCountryCode: {"DE"},
		"EVCORE-UNKNOWN":        {"1"},
		"OCPI-from-party-id":    {partyId},
		"Evcor":                 {"x"},
	}
	want := http.Header{
		"OCPI-from-party-id": {partyId},
		"Evcor":              {"x"},
	}

	RemoveEngineHeaders(header)

	if !reflect.DeepEqual(header, want) {
		t.Errorf("RemoveEngineHeaders() leaves %v, want %v", header, want)
	}
}

func FuzzParsePartyHeaders(f *testing.F) {
	f.Add(country, partyId, roles, version)
	f.Add(countryLower, partyIdLower, "EMSP,CPO", "2.1.1")
	f.Add("NLD", "TN", "HUB", "2.3")
	f.Add("\u017fe", "T,M", ",", "")

	f.Fuzz(func(t *testing.T, code, party, role, ocpi string) {
		header := http.Header{
			HeaderPartyCountryCode: {code},
			HeaderPartyId:          {party},
			HeaderPartyRole:        {role},
			HeaderOcpiVersion:      {ocpi},
		}

		first, err := ParsePartyHeaders(header)
		if err != nil {
			checkRefused(t, first, err)

			return
		}

		written := http.Header{}
		first.Write(written)
		checkAccepted(t, written, first)
	})
}
