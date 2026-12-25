//go:build e2e

// Package e2e runs the conformance command, as a process, against a module
// that serves on a real port.
package e2e

import (
	"errors"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/evcorehq/ocpi-contract/internal/stubmodule"
)

// Scenario: M1 exit gate "the kit runs against a stub module".
func TestKit_AgainstRunningModule(t *testing.T) {
	t.Parallel()

	command := filepath.Join(t.TempDir(), "ocpi-conformance")

	build := exec.CommandContext(
		t.Context(), "go", "build", "-o", command, "../cmd/ocpi-conformance",
	)

	output, err := build.CombinedOutput()
	if err != nil {
		t.Fatalf("build: %v\n%s", err, output)
	}

	tests := map[stubmodule.Fault]struct {
		status int
		words  string
	}{
		"":                       {0, "PASS,PASS,PASS,PASS,PASS"},
		stubmodule.FaultEnvelope: {1, "PASS,PASS,FAIL,PASS,PASS"},
	}

	for fault, want := range tests {
		t.Run("fault "+string(fault), func(t *testing.T) {
			t.Parallel()

			status, output := check(t, command, fault)
			if status != want.status {
				t.Errorf("exit status = %d, want %d", status, want.status)
			}

			if outcomes(output) != want.words {
				t.Errorf("output = %s\nwant %s", output, want.words)
			}
		})
	}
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

// check serves a stub, runs the command on it, and returns the exit status and
// the standard output.
func check(
	t *testing.T, command string, fault stubmodule.Fault,
) (int, string) {
	t.Helper()

	const ownerOnly = 0o600

	module := httptest.NewServer(stubmodule.Handler(time.Now, fault))
	t.Cleanup(module.Close)

	config := filepath.Join(t.TempDir(), "modules.conf")
	line := []byte("locations SENDER " + module.URL + "\n")

	err := os.WriteFile(config, line, ownerOnly)
	if err != nil {
		t.Fatal(err)
	}

	process := exec.CommandContext(t.Context(), command, "-config", config)

	output, err := process.Output()

	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		t.Fatalf("run: %v", err)
	}

	return process.ProcessState.ExitCode(), string(output)
}
