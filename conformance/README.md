# conformance

```go
import "github.com/evcorehq/ocpi-contract/conformance"
```

Package conformance checks a module against the contract of the EVCore OCPI
engine. It sends real HTTP requests to the base URL of the module, and knows
nothing about how the module is built.

[Run] does every check and returns one [Result] for each, in a fixed order:

```text
registration    the configuration line of the module is correct
reachable       the module answers a request
envelope        the answer has the OCPI response format
message-ids     the answer repeats the message IDs of the request
party-headers   a request without a party header gets HTTP 400
```

The Source of a Result names the section of the contract or of the OCPI spec
that asks for it.

The package reference also explains:

- [In a test and in CI](https://pkg.go.dev/github.com/evcorehq/ocpi-contract/conformance#hdr-In_a_test_and_in_CI)

## Example

Check a module by its URL. Here the module is a stub that passes.

```go
module := httptest.NewServer(stubmodule.Handler(time.Now, ""))
defer module.Close()

client := module.Client()
client.Timeout = time.Second

results := conformance.Run(context.Background(), client, conformance.Target{
    Module: ocpicontract.ModuleInterface{
        Identifier: "locations",
        Role:       "SENDER",
        URL:        module.URL,
    },
    Party: ocpicontract.PartyHeaders{
        CountryCode: "NL",
        PartyId:     "TNM",
        Roles:       []string{"CPO"},
        OcpiVersion: "2.3.0",
    },
})

for _, result := range results {
    fmt.Println(result.Check, result.Err == nil)
}
```

Output:

```text
registration true
reachable true
envelope true
message-ids true
party-headers true
```

## Reference

| Name | What it is |
| --- | --- |
| [`Result`](https://pkg.go.dev/github.com/evcorehq/ocpi-contract/conformance#Result) | Result is the outcome of one check. |
| [`Run`](https://pkg.go.dev/github.com/evcorehq/ocpi-contract/conformance#Run) | Run does every check, in a fixed order, and returns one result for each. |
| [`Target`](https://pkg.go.dev/github.com/evcorehq/ocpi-contract/conformance#Target) | Target is the module interface to check, and the party that the requests come from. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpi-contract/conformance).
This package is part of [`ocpi-contract`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Result]: https://pkg.go.dev/github.com/evcorehq/ocpi-contract/conformance#Result
[Run]: https://pkg.go.dev/github.com/evcorehq/ocpi-contract/conformance#Run
