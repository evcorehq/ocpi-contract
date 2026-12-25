# ocpi-contract

[![CI](https://github.com/evcorehq/ocpi-contract/actions/workflows/ci.yml/badge.svg)](https://github.com/evcorehq/ocpi-contract/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/evcorehq/ocpi-contract.svg)](https://pkg.go.dev/github.com/evcorehq/ocpi-contract)
[![Go version](https://img.shields.io/github/go-mod/go-version/evcorehq/ocpi-contract?logo=go)](#requirements)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

`ocpi-contract` holds the contract between the EVCore OCPI engine and its
modules: the OpenAPI document, the header names, the configuration format and
the conformance kit.

> **Status:** in development, before v1.0.0. The API can change in any
> commit. [CHANGELOG.md](CHANGELOG.md) lists each change.

## Overview

The gateway, the core and every module of the EVCore OCPI engine talk to each
other over HTTP. This repository says how, so a module can be written in any
language and by anyone.

The contract has three parts: the headers that the gateway adds to a request
before it reaches a module, the Core API that a module may call, and the
configuration line that registers a module.

The document is [openapi.json](openapi.json); `OpenAPI` returns it in Go. The
package `conformance` checks a module, and so does its command, below.

| It does | It never does, and where that lives |
| --- | --- |
| Define the headers, the Core API and the module configuration | Implement the Core API: [ocpi-core](https://github.com/evcorehq/ocpi-core) |
| Test any module, by its URL, against the contract | Route requests or hold tokens: [ocpi-gateway](https://github.com/evcorehq/ocpi-gateway) |
| Work without any other piece of the engine | Help to write a module in Go: [ocpi-sdk-go](https://github.com/evcorehq/ocpi-sdk-go) |

`ocpi-contract` is one piece of the EVCore OCPI engine. Every piece can be
used alone, by any project.

## Party headers

The gateway names the calling party in four headers. It removes every header
with the prefix `Evcore-` that comes from outside, so a module can trust them:

| Header | Example |
| --- | --- |
| `Evcore-Party-Country-Code` | `NL` |
| `Evcore-Party-Id` | `TNM` |
| `Evcore-Party-Role` | `CPO,EMSP` |
| `Evcore-Ocpi-Version` | `2.3.0` |

A module in Go reads them with `ParsePartyHeaders`, and answers HTTP 400 when
that returns an error.

## Module configuration

The gateway and the core read the same file, with one line per module
interface: the identifier, the role and the base URL. `ParseConfig` reads it.

```text
# identifier  role      base URL
locations     SENDER    http://locations:8080/sender
locations     RECEIVER  http://locations:8080/receiver
```

## Usage

`ocpi-conformance` checks every module of a configuration file by its URL:

```sh
go run github.com/evcorehq/ocpi-contract/cmd/ocpi-conformance@main \
  -config modules.conf -party NL/TNM -role CPO -timeout 5s
```

Only `-config` is required. The command prints one line per check, with the
reason of each failure:

```text
PASS locations SENDER reachable
FAIL locations SENDER envelope: timestamp is not an OCPI DateTime in UTC (OCPI 2.3.0, "Response format")
```

| Exit status | Meaning |
| --- | --- |
| 0 | Every check passes |
| 1 | A check fails |
| 2 | The command line or the configuration is wrong |

## Requirements

- Go 1.26 or later.
- Docker, only to run the integration and end-to-end tests.

## Dependencies

The standard library comes first. This module uses only these outside
modules:

| Module | Why |
| --- | --- |
| None | `ocpi-contract` uses the standard library only. |

## Documentation

- [docs/](docs/README.md): design notes and architecture decision records.
- [docs/testing.md](docs/testing.md): the testing policy: the test
  levels, what a change owes, and how to run each level.
- [AGENTS.md](AGENTS.md): the commands and rules for people and coding
  agents who change this repository.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). By opening a pull request you accept
the [Contributor License Agreement](CLA.md).

## License

[MIT](LICENSE), copyright Alexis Sánchez.
