package ocpicontract

import (
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"
)

// HeaderPrefix starts the name of every header that the engine adds. The
// gateway removes each incoming header that starts with it.
const HeaderPrefix = "Evcore-"

// The headers that the gateway adds to a request before a module gets it.
// They name the party that calls and the OCPI version of the connection.
const (
	HeaderPartyCountryCode = "Evcore-Party-Country-Code"
	HeaderPartyId          = "Evcore-Party-Id"
	HeaderPartyRole        = "Evcore-Party-Role"
	HeaderOcpiVersion      = "Evcore-Ocpi-Version"
)

// The headers that a module adds to an outgoing call. They name the party
// that must get the request.
const (
	HeaderTargetCountryCode = "Evcore-Target-Country-Code"
	HeaderTargetPartyId     = "Evcore-Target-Party-Id"
)

// ErrPartyHeaders means that a party header is missing, is present more than
// once or has a wrong value. A module answers such a request with HTTP 400.
var ErrPartyHeaders = errors.New("invalid party headers")

// The patterns are ASCII only. A Unicode letter such as U+017F would turn
// into an ASCII one in upper case.
var (
	countryCodePattern = regexp.MustCompile(`^[A-Za-z]{2}$`)
	partyIdPattern     = regexp.MustCompile(`^[A-Za-z0-9]{3}$`)
	ocpiVersionPattern = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)
)

// PartyHeaders is the party that calls, as the gateway names it.
type PartyHeaders struct {
	// CountryCode is the ISO 3166 alpha-2 code of the party, in upper case.
	CountryCode string
	// PartyId is the ID of the party: 3 letters or digits (ISO 15118), in
	// upper case.
	PartyId string
	// Roles holds every role of the party, sorted: CPO, EMSP, NAP, NSP,
	// OTHER or SCSP. OCPI does not say in which role a party calls.
	Roles []string
	// OcpiVersion is the OCPI version of the connection, such as 2.3.0.
	OcpiVersion string
}

// ParsePartyHeaders reads the party headers of a request. It returns the
// country code and the party ID in upper case, because OCPI compares them
// without case, and the roles sorted.
//
// Any error is an [ErrPartyHeaders], and comes with the zero value.
func ParsePartyHeaders(header http.Header) (PartyHeaders, error) {
	var none PartyHeaders

	countryCode, err := matchHeader(
		header, HeaderPartyCountryCode, countryCodePattern,
	)
	if err != nil {
		return none, err
	}

	partyId, err := matchHeader(header, HeaderPartyId, partyIdPattern)
	if err != nil {
		return none, err
	}

	roles, err := parseRoles(header)
	if err != nil {
		return none, err
	}

	version, err := matchHeader(header, HeaderOcpiVersion, ocpiVersionPattern)
	if err != nil {
		return none, err
	}

	return PartyHeaders{
		CountryCode: strings.ToUpper(countryCode),
		PartyId:     strings.ToUpper(partyId),
		Roles:       roles,
		OcpiVersion: version,
	}, nil
}

// Write sets the party headers, and replaces the ones that header holds. It
// writes the country code and the party ID in upper case and the roles
// sorted. It does not check the values.
func (p PartyHeaders) Write(header http.Header) {
	roles := slices.Sorted(slices.Values(p.Roles))

	header.Set(HeaderPartyCountryCode, strings.ToUpper(p.CountryCode))
	header.Set(HeaderPartyId, strings.ToUpper(p.PartyId))
	header.Set(HeaderPartyRole, strings.Join(roles, ","))
	header.Set(HeaderOcpiVersion, p.OcpiVersion)
}

// RemoveEngineHeaders removes every header whose name starts with
// [HeaderPrefix], in any case. The gateway calls it on each incoming request,
// so a caller cannot pass itself off as another party.
func RemoveEngineHeaders(header http.Header) {
	for name := range header {
		if len(name) >= len(HeaderPrefix) &&
			strings.EqualFold(name[:len(HeaderPrefix)], HeaderPrefix) {
			delete(header, name)
		}
	}
}

// parseRoles returns the roles of the party, sorted.
func parseRoles(header http.Header) ([]string, error) {
	value, err := singleHeader(header, HeaderPartyRole)
	if err != nil {
		return nil, err
	}

	roles := strings.Split(value, ",")
	for _, role := range roles {
		if !isPartyRole(role) {
			return nil, fmt.Errorf(
				"%w: %s has an unknown role", ErrPartyHeaders, HeaderPartyRole,
			)
		}
	}

	slices.Sort(roles)

	if len(slices.Compact(slices.Clone(roles))) != len(roles) {
		return nil, fmt.Errorf(
			"%w: %s has the same role twice", ErrPartyHeaders, HeaderPartyRole,
		)
	}

	return roles, nil
}

// isPartyRole reports whether role is a role that a party can have in OCPI
// 2.3.0. HUB is not one of them.
func isPartyRole(role string) bool {
	switch role {
	case "CPO", "EMSP", "NAP", "NSP", "OTHER", "SCSP":
		return true
	default:
		return false
	}
}

// matchHeader returns the value of a header that must match pattern.
func matchHeader(
	header http.Header, name string, pattern *regexp.Regexp,
) (string, error) {
	value, err := singleHeader(header, name)
	if err != nil {
		return "", err
	}

	if !pattern.MatchString(value) {
		return "", fmt.Errorf("%w: %s has a wrong value", ErrPartyHeaders, name)
	}

	return value, nil
}

// singleHeader returns the value of a header that must be present once.
func singleHeader(header http.Header, name string) (string, error) {
	const once = 1

	if count := len(header.Values(name)); count != once {
		return "", fmt.Errorf(
			"%w: %s is present %d times, want once",
			ErrPartyHeaders, name, count,
		)
	}

	return header.Get(name), nil
}
