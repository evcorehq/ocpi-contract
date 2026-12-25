//go:build !functional && !integration

package ocpicontract

import (
	"bufio"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
	"testing/iotest"
)

// configExample is the example of the contract, part 3.
const configExample = `# identifier  role      base URL
locations     SENDER    http://locations:8080/sender
locations     RECEIVER  http://locations:8080/receiver
`

func TestParseConfig(t *testing.T) {
	t.Parallel()

	example := []ModuleInterface{
		{"locations", "SENDER", "http://locations:8080/sender"},
		{"locations", "RECEIVER", "http://locations:8080/receiver"},
	}

	tests := map[string]struct {
		source string
		want   []ModuleInterface
	}{
		"example of the contract": {configExample, example},
		"Windows line endings": {
			strings.ReplaceAll(configExample, "\n", "\r\n"), example,
		},
		"only comments": {"# one\n\n  # two\n", nil},
		"custom module, tabs, no last newline": {
			"nltnm-tokens\tSENDER\thttps://tokens",
			[]ModuleInterface{{"nltnm-tokens", "SENDER", "https://tokens"}},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			checkConfigAccepted(t, test.source, test.want)
		})
	}
}

func TestParseConfig_Refuses(t *testing.T) {
	t.Parallel()

	tests := map[string]string{
		"two fields":            "locations SENDER",
		"four fields":           "locations SENDER http://host extra",
		"identifier upper case": "Locations SENDER http://host",
		"credentials":           "credentials SENDER http://host",
		"versions":              "versions SENDER http://host",
		"role in lower case":    "locations sender http://host",
		"relative URL":          "locations SENDER /relative",
		"other scheme":          "locations SENDER ftp://host",
		"no host":               "locations SENDER http://:8080/x",
		"not a URL":             "locations SENDER http://host:port",
		"user":                  "locations SENDER http://user@host",
		"query":                 "locations SENDER http://host?x=1",
		"empty query":           "locations SENDER http://host?",
		"fragment":              "locations SENDER http://host#x",
		"empty fragment":        "locations SENDER http://host#",
		"duplicate": "locations SENDER http://a\n" +
			"locations SENDER http://b",
		"line too long": "# " + strings.Repeat("x", bufio.MaxScanTokenSize),
	}

	for name, source := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := ParseConfig(strings.NewReader(source))
			checkConfigRefused(t, got, err)
		})
	}
}

// The line numbers are the feature, so this test reads the error text.
func TestParseConfig_ReportsEveryLine(t *testing.T) {
	t.Parallel()

	source := "# modules\nbad\n\nlocations SENDER http://host\nworse\n"

	got, err := ParseConfig(strings.NewReader(source))
	checkConfigRefused(t, got, err)

	for _, line := range []string{"line 2", "line 5"} {
		if err != nil && !strings.Contains(err.Error(), line) {
			t.Errorf("error %q does not name %s", err, line)
		}
	}
}

// A password in a URL is a secret, so the error does not repeat the URL.
func TestParseConfig_HidesTheURL(t *testing.T) {
	t.Parallel()

	urls := []string{"http://u:secret@host", "http://u:secret@host:port"}
	for _, url := range urls {
		_, err := ParseConfig(strings.NewReader("locations SENDER " + url))
		if err == nil || strings.Contains(err.Error(), "secret") {
			t.Errorf("error = %v, want one without the password", err)
		}
	}
}

func TestParseConfig_ReadFails(t *testing.T) {
	t.Parallel()

	got, err := ParseConfig(iotest.ErrReader(io.ErrUnexpectedEOF))
	checkConfigRefused(t, got, err)

	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("error = %v, want the error of the reader", err)
	}
}

func FuzzParseConfig(f *testing.F) {
	f.Add(configExample)
	f.Add("locations SENDER http://host\r\n")
	f.Add("credentials SENDER http://user@host?x=1#y")
	f.Add("locations sender")

	f.Fuzz(func(t *testing.T, source string) {
		first, err := ParseConfig(strings.NewReader(source))
		if err != nil {
			checkConfigRefused(t, first, err)

			return
		}

		var lines strings.Builder
		for _, module := range first {
			lines.WriteString(module.String() + "\n")
		}

		checkConfigAccepted(t, lines.String(), first)
	})
}

// checkConfigAccepted parses source and expects want.
func checkConfigAccepted(
	t *testing.T, source string, want []ModuleInterface,
) {
	t.Helper()

	got, err := ParseConfig(strings.NewReader(source))
	if err != nil {
		t.Fatalf("ParseConfig() error = %v", err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("ParseConfig() = %v, want %v", got, want)
	}
}

// checkConfigRefused expects an ErrConfig and no module.
func checkConfigRefused(t *testing.T, got []ModuleInterface, err error) {
	t.Helper()

	if !errors.Is(err, ErrConfig) {
		t.Errorf("error = %v, want ErrConfig", err)
	}

	if got != nil {
		t.Errorf("value = %v, want nil", got)
	}
}
