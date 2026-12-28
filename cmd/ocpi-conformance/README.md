# ocpi-conformance

```sh
go install github.com/evcorehq/ocpi-contract/cmd/ocpi-conformance@latest
```

The command ocpi-conformance checks every module of a module configuration
against the contract of the EVCore OCPI engine.

It prints one line per check. The exit status is 0 when every check passes, 1
when a check fails, and 2 when the command line or the configuration is wrong.

This package is part of [`ocpi-contract`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
