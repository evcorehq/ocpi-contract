package ocpicontract

import (
	"bytes"
	_ "embed" // For the contract document.
)

//go:embed openapi.json
var openAPI []byte

// OpenAPI returns a copy of the contract document, openapi.json: OpenAPI
// 3.1.0 in JSON.
func OpenAPI() []byte {
	return bytes.Clone(openAPI)
}
