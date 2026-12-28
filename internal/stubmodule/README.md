# stubmodule

```go
import "github.com/evcorehq/ocpicontract/internal/stubmodule"
```

Only this module can import this package.

Package stubmodule is a module that passes every check of the conformance kit,
and that a test can tell to break one.

The tests of the kit use it to prove that each check passes for a good module
and fails for a [Fault] of its own. Only the check of the registration has no
Fault: its test changes the target instead. The module also shows the least that
a module has to answer.

## Reference

| Name | What it is |
| --- | --- |
| [`Handler`](https://pkg.go.dev/github.com/evcorehq/ocpicontract/internal/stubmodule#Handler) | Handler returns the stub. |
| [`Fault`](https://pkg.go.dev/github.com/evcorehq/ocpicontract/internal/stubmodule#Fault) | Fault is the name of the check that the stub breaks. |
| [`FaultReachable`](https://pkg.go.dev/github.com/evcorehq/ocpicontract/internal/stubmodule#FaultReachable) | The checks that a module can break by its answers. |
| [`FaultEnvelope`](https://pkg.go.dev/github.com/evcorehq/ocpicontract/internal/stubmodule#FaultEnvelope) | The checks that a module can break by its answers. |
| [`FaultMessageIDs`](https://pkg.go.dev/github.com/evcorehq/ocpicontract/internal/stubmodule#FaultMessageIDs) | The checks that a module can break by its answers. |
| [`FaultPartyHeaders`](https://pkg.go.dev/github.com/evcorehq/ocpicontract/internal/stubmodule#FaultPartyHeaders) | The checks that a module can break by its answers. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpicontract/internal/stubmodule).
This package is part of [`ocpicontract`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Fault]: https://pkg.go.dev/github.com/evcorehq/ocpicontract/internal/stubmodule#Fault
