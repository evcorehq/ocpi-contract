//go:build !unit && !integration

package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/evcorehq/ocpi-contract/internal/stubmodule"
)

const option = "-config"

// serve starts a stub module, and returns a configuration file with one line
// for it.
func serve(t *testing.T, fault stubmodule.Fault) string {
	t.Helper()

	server := httptest.NewServer(stubmodule.Handler(time.Now, fault))
	t.Cleanup(server.Close)

	return writeConfig(t, "locations SENDER "+server.URL+"\n")
}

func writeConfig(t *testing.T, text string) string {
	t.Helper()

	const ownerOnly = 0o600

	path := filepath.Join(t.TempDir(), "modules.conf")

	err := os.WriteFile(path, []byte(text), ownerOnly)
	if err != nil {
		t.Fatal(err)
	}

	return path
}

// printed is the standard output and the error output of the command.
type printed struct{ output, reason string }

// checkStatus runs the command and expects the exit status want.
func checkStatus(t *testing.T, args []string, want int) printed {
	t.Helper()

	var stdout, stderr strings.Builder

	status := run(t.Context(), args, &stdout, &stderr)
	if status != want {
		t.Errorf("exit status = %d, want %d", status, want)
	}

	return printed{stdout.String(), stderr.String()}
}

// outcomes returns the first word of each line: PASS or FAIL.
func outcomes(output string) string {
	var words []string

	for line := range strings.Lines(output) {
		word, _, _ := strings.Cut(line, " locations SENDER ")
		words = append(words, word)
	}

	return strings.Join(words, ",")
}

func TestRun_ExitStatus(t *testing.T) {
	t.Parallel()

	const allPass = "PASS,PASS,PASS,PASS,PASS"

	tests := map[string]struct {
		fault      stubmodule.Fault
		options    []string
		wantStatus int
		want       string
	}{
		"stub": {"", nil, exitPass, allPass},
		"every option": {
			"",
			[]string{"-party", "de/abc", "-role", "EMSP,CPO", "-timeout", "9s"},
			exitPass, allPass,
		},
		"stub with a fault": {
			stubmodule.FaultEnvelope, nil,
			exitFail, "PASS,PASS,FAIL,PASS,PASS",
		},
		"fault with a reason of many lines": {
			stubmodule.FaultPartyHeaders, nil,
			exitFail, "PASS,PASS,PASS,PASS,FAIL",
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			args := append(
				[]string{option, serve(t, test.fault)}, test.options...,
			)

			output := checkStatus(t, args, test.wantStatus).output
			if outcomes(output) != test.want {
				t.Errorf("output = %s\nwant %s", output, test.want)
			}
		})
	}
}

func TestRun_WrongUse(t *testing.T) {
	t.Parallel()

	good := serve(t, "")

	tests := map[string][]string{
		"no configuration": nil,
		"missing file":     {option, filepath.Join(t.TempDir(), "none")},
		"bad line":         {option, writeConfig(t, "locations\n")},
		"no module":        {option, writeConfig(t, "# none\n")},
		"unknown option":   {option, good, "-x"},
		"extra argument":   {option, good, "x"},
		"party without /":  {option, good, "-party", "NL"},
		"role of a hub":    {option, good, "-role", "HUB"},
		"timeout of zero":  {option, good, "-timeout", "0"},
	}

	for name, args := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := checkStatus(t, args, exitUsage)
			if got.output != "" || got.reason == "" {
				t.Errorf("printed = %+v, want only a reason", got)
			}
		})
	}
}

func TestRun_Help(t *testing.T) {
	t.Parallel()

	help := checkStatus(t, []string{"-h"}, exitPass).reason
	if !strings.Contains(help, option) {
		t.Errorf("help = %q, want the options", help)
	}
}
