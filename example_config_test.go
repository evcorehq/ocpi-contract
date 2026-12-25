//go:build !functional && !integration

package ocpicontract_test

import (
	"fmt"
	"strings"

	ocpicontract "github.com/evcorehq/ocpi-contract"
)

// The gateway and the core read the same file, one module interface a line.
func ExampleParseConfig() {
	file := strings.NewReader(`# identifier  role  base URL
locations     SENDER    http://locations:8080/sender
locations     RECEIVER  http://locations:8080/receiver
`)

	modules, err := ocpicontract.ParseConfig(file)
	if err != nil {
		fmt.Println(err)

		return
	}

	for _, module := range modules {
		fmt.Println(module)
	}
	// Output:
	// locations SENDER http://locations:8080/sender
	// locations RECEIVER http://locations:8080/receiver
}
