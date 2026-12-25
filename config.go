package ocpicontract

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"strings"
)

// ErrConfig means that a module configuration cannot be read, or that one or
// more of its lines are wrong.
var ErrConfig = errors.New("invalid module configuration")

// identifierPattern is the form of an OCPI ModuleID. A custom module has one
// too, such as nltnm-tokens.
var identifierPattern = regexp.MustCompile(`^[a-z0-9-]+$`)

// The causes of a wrong line. None of them repeats the line, because a URL
// can hold a password.
var (
	errFields     = errors.New("want 3 fields: identifier, role and base URL")
	errIdentifier = errors.New(
		"the identifier has other characters than a-z, 0-9 and hyphen",
	)
	errCoreModule = errors.New("the core serves versions and credentials")
	errRole       = errors.New("the role is not SENDER or RECEIVER")
	errURL        = errors.New("the base URL is not an absolute http(s) URL")
	errURLExtra   = errors.New("the base URL has a user, query or fragment")
	errDuplicate  = errors.New("the identifier and role are there twice")
)

// ModuleInterface is one line of the module configuration: where the engine
// finds one interface of one module.
type ModuleInterface struct {
	// Identifier is the OCPI ModuleID, such as locations.
	Identifier string
	// Role is the interface of the module: SENDER or RECEIVER.
	Role string
	// URL is the base URL of the interface.
	URL string
}

// String returns the line of the configuration, with one space between
// fields.
func (m ModuleInterface) String() string {
	return m.Identifier + " " + m.Role + " " + m.URL
}

// ParseConfig reads a module configuration: one module interface per line,
// in the order of the file. It skips an empty line and one that starts
// with #.
//
// Any error is an [ErrConfig]. It names the number of every wrong line, and
// comes without modules. It does not repeat a URL.
func ParseConfig(source io.Reader) ([]ModuleInterface, error) {
	var (
		modules  []ModuleInterface
		problems []error
		number   int
	)

	seen := map[interfaceKey]bool{}
	scanner := bufio.NewScanner(source)

	for scanner.Scan() {
		number++

		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		module, err := parseLine(line, seen)
		modules = append(modules, module)
		problems = append(problems, atLine(number, err))
	}

	// A read error is on the line after the last one that was read.
	number++
	problems = append(problems, atLine(number, scanner.Err()))

	err := errors.Join(problems...)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrConfig, err)
	}

	return modules, nil
}

// interfaceKey is what a configuration can hold only once.
type interfaceKey struct {
	identifier string
	role       string
}

// atLine adds the line number to err. It returns nil when err is nil.
func atLine(number int, err error) error {
	if err == nil {
		return nil
	}

	return fmt.Errorf("line %d: %w", number, err)
}

// parseLine reads the three fields of a line. It refuses an identifier and
// role that seen holds, and adds the ones of this line to seen.
func parseLine(
	line string, seen map[interfaceKey]bool,
) (ModuleInterface, error) {
	const (
		identifier = iota
		role
		baseURL
		fieldCount
	)

	fields := strings.Fields(line)
	if len(fields) != fieldCount {
		return ModuleInterface{}, errFields
	}

	module := ModuleInterface{
		Identifier: fields[identifier],
		Role:       fields[role],
		URL:        fields[baseURL],
	}

	key := interfaceKey{module.Identifier, module.Role}
	if seen[key] {
		return ModuleInterface{}, errDuplicate
	}

	seen[key] = true

	return module, checkInterface(module)
}

func checkInterface(module ModuleInterface) error {
	switch {
	case module.Identifier == "versions", module.Identifier == "credentials":
		return errCoreModule
	case !identifierPattern.MatchString(module.Identifier):
		return errIdentifier
	case module.Role != "SENDER" && module.Role != "RECEIVER":
		return errRole
	default:
		return checkURL(module.URL)
	}
}

func checkURL(text string) error {
	base, err := url.Parse(text)

	switch {
	case err != nil, base.Scheme != "http" && base.Scheme != "https",
		base.Hostname() == "":
		return errURL
	case base.User != nil, strings.ContainsAny(text, "?#"):
		return errURLExtra
	default:
		return nil
	}
}
