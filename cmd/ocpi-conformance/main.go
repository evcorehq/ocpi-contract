// The command ocpi-conformance checks every module of a module configuration
// against the contract of the EVCore OCPI engine.
//
// It prints one line per check. The exit status is 0 when every check passes,
// 1 when a check fails, and 2 when the command line or the configuration is
// wrong.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"

	ocpicontract "github.com/evcorehq/ocpi-contract"
	"github.com/evcorehq/ocpi-contract/conformance"
)

// The exit statuses.
const (
	exitPass = iota
	exitFail
	exitUsage
)

// ocpiVersion is the only OCPI version of the kit so far.
const ocpiVersion = "2.3.0"

const defaultTimeout = 5 * time.Second

var (
	errArguments = errors.New("unexpected argument")
	errNoConfig  = errors.New("the option -config is missing")
	errNoModule  = errors.New("the configuration has no module interface")
	errTimeout   = errors.New("the timeout is not more than zero")
)

// options is the command line, after it is checked.
type options struct {
	modules []ocpicontract.ModuleInterface
	party   ocpicontract.PartyHeaders
	timeout time.Duration
}

func main() {
	const firstArgument = 1

	os.Exit(run(
		context.Background(), os.Args[firstArgument:], os.Stdout, os.Stderr,
	))
}

// run is the command, without its process. It returns the exit status.
func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	chosen, err := parseOptions(args, stderr)
	if errors.Is(err, flag.ErrHelp) {
		return exitPass
	}

	if err != nil {
		_, _ = fmt.Fprintln(stderr, "ocpi-conformance:", err)

		return exitUsage
	}

	client := new(http.Client)
	client.Timeout = chosen.timeout
	status := exitPass

	for _, module := range chosen.modules {
		target := conformance.Target{Module: module, Party: chosen.party}
		results := conformance.Run(ctx, client, target)

		for _, result := range results {
			_, _ = fmt.Fprintln(stdout, resultLine(module, result))
		}

		if slices.ContainsFunc(results, failed) {
			status = exitFail
		}
	}

	return status
}

func failed(result conformance.Result) bool {
	return result.Err != nil
}

// resultLine returns the line of one check. An error of several lines becomes
// one line.
func resultLine(
	module ocpicontract.ModuleInterface, result conformance.Result,
) string {
	line := fmt.Sprintf(
		"%s %s %s", module.Identifier, module.Role, result.Check,
	)
	if !failed(result) {
		return "PASS " + line
	}

	reason := strings.ReplaceAll(result.Err.Error(), "\n", "; ")

	return "FAIL " + line + ": " + reason + " (" + result.Source + ")"
}

func parseOptions(args []string, stderr io.Writer) (*options, error) {
	flags := flag.NewFlagSet("ocpi-conformance", flag.ContinueOnError)
	flags.SetOutput(stderr)

	config := flags.String("config", "", "the module configuration `file`")
	party := flags.String(
		"party", "NL/TNM", "the calling party, as `country/party ID`",
	)
	role := flags.String(
		"role", "CPO", "the `roles` of the calling party, separated by commas",
	)
	timeout := flags.Duration(
		"timeout", defaultTimeout, "the longest wait for one answer",
	)

	err := flags.Parse(args)
	if err != nil {
		return nil, fmt.Errorf("command line: %w", err)
	}

	if extra := strings.Join(flags.Args(), " "); extra != "" {
		return nil, fmt.Errorf("%w: %s", errArguments, extra)
	}

	const noTime time.Duration = 0

	if *timeout <= noTime {
		return nil, errTimeout
	}

	headers, err := parseParty(*party, *role)
	if err != nil {
		return nil, err
	}

	modules, err := readConfig(*config)
	if err != nil {
		return nil, err
	}

	return &options{
		modules: modules, party: headers, timeout: *timeout,
	}, nil
}

// parseParty checks the party with the rules of the party headers.
func parseParty(party, role string) (ocpicontract.PartyHeaders, error) {
	country, partyId, _ := strings.Cut(party, "/")

	header := http.Header{}
	header.Set(ocpicontract.HeaderPartyCountryCode, country)
	header.Set(ocpicontract.HeaderPartyId, partyId)
	header.Set(ocpicontract.HeaderPartyRole, role)
	header.Set(ocpicontract.HeaderOcpiVersion, ocpiVersion)

	parsed, err := ocpicontract.ParsePartyHeaders(header)
	if err != nil {
		return parsed, fmt.Errorf("-party or -role: %w", err)
	}

	return parsed, nil
}

func readConfig(path string) ([]ocpicontract.ModuleInterface, error) {
	if path == "" {
		return nil, errNoConfig
	}

	file, err := os.Open(path) //nolint:gosec // The user names the file.
	if err != nil {
		return nil, fmt.Errorf("configuration: %w", err)
	}

	modules, err := ocpicontract.ParseConfig(file)

	err = errors.Join(err, file.Close())
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	if modules == nil {
		return nil, fmt.Errorf("%s: %w", path, errNoModule)
	}

	return modules, nil
}
