# AGENTS.md

This file is for people and coding agents who change `ocpicontract`. It
lists the tools you need, the commands to run and the rules of the project.
[CONTRIBUTING.md](CONTRIBUTING.md) explains the pull request process.

## What this repository is

`ocpicontract` holds the contract between the EVCore OCPI engine and its
modules: the OpenAPI document, the header names, the configuration format and
the conformance kit.

What belongs here:

- Define the headers, the Core API and the module configuration.
- Test any module, by its URL, against the contract.
- Work without any other piece of the engine.

What belongs to another piece. Do not add it here:

- Implement the Core API: [ocpi](https://github.com/evcorehq/ocpi).
- Route requests or hold tokens:
  [ocpigateway](https://github.com/evcorehq/ocpigateway).
- Help to write a module in Go:
  [ocpisdk](https://github.com/evcorehq/ocpisdk).

## Terminology

The code uses the words of the OCPI spec. Reading the code should feel like
reading the spec.

| Term | Meaning |
| --- | --- |
| Party | A CPO, eMSP or other role, named by `country_code` and `party_id` |
| Platform | A system that hosts one or more parties behind one OCPI connection |
| Credentials token | The token in the `Authorization` header. It names the platform that calls. It is not a Token of the Tokens module |
| Module | A part of OCPI such as Locations or CDRs, and the program of the engine that serves it |
| Sender, Receiver | The interface of the owner of the data, and the interface of the party that gets it |
| Functional module, configuration module | Locations, CDRs and the like, whose messages can be routed; Versions, Credentials and Hub Client Info, whose messages cannot |

## Prerequisites

- Go 1.26 or later (the minimum in `go.mod`).
- `make` and `git`.
- For `make lint`: [golangci-lint](https://golangci-lint.run/) v2.15.0, the
  version CI pins. It runs staticcheck, so staticcheck needs no install of
  its own.
- For `make lint-md` and `make lint-openapi`: [Node.js](https://nodejs.org/),
  for `npx`. The targets run markdownlint-cli and the Redocly CLI at the
  versions that CI pins.
- For `make format`: [gci](https://github.com/daixiang0/gci),
  [gofumpt](https://github.com/mvdan/gofumpt),
  [golines](https://github.com/segmentio/golines) and
  [ripgrep](https://github.com/BurntSushi/ripgrep) (`rg`).
- For `make test-integration` and `make test-coverage`: Docker. The
  integration tests start PostgreSQL 19 with Testcontainers
  (docs/testing.md section 5).

`make api-diff`, `make release-check`, `make test-coverage` and
`make lint-levels` download their tools with `go run`.

## Commands

The `Makefile` is the same in every Go repository of the OCPI engine.

| Command | What it does |
| --- | --- |
| `make build` | Compile every package, and every command under `./cmd` into `bin/` |
| `make test` | The coverage run, then the fuzzers and the end-to-end tests |
| `make check` | Lint, unit, functional, integration and script tests, and build: what CI checks |
| `make test-unit` | Unit tests only (`*_test.go`, `-tags=unit`) |
| `make test-functional` | Functional tests only (`*_functional_test.go`, `-tags=functional`) |
| `make test-integration` | Integration tests only (`*_integration_test.go`, `-tags=integration`), on PostgreSQL 19 in Docker |
| `make test-e2e` | End-to-end tests only (`*_e2e_test.go`, `-tags=e2e`), two engines in Docker |
| `make test-race` | Unit, functional and integration tests with the race detector |
| `make test-coverage` | Unit, functional and integration tests under `-race`, each package held to its floor (90%, `cmd/*` 50%) |
| `make test-coverage-html` | The coverage report, in `reports/coverage.html` |
| `make test-example` | The `Example` functions |
| `make test-fuzz` | Each fuzz target for `FUZZ_TIME` (default `100000x`, inputs) |
| `make test-bench` | Benchmarks, saved to `reports/bench.txt` |
| `make test-scripts` | The bats tests of the shell scripts (`scripts/*.bats`). Needs bats 1.13.0 |
| `make lint` | golangci-lint, go vet (also with `GOARCH=386`) and the test-levels check. It fails on any finding |
| `make lint-levels` | The test-levels check alone (docs/testing.md section 4) |
| `make lint-md` | markdownlint on every Markdown file. It fails on any finding |
| `make lint-openapi` | The Redocly CLI on `openapi.json`. It fails on any error |
| `make readmes` | Write the README of each package inside the module from its Go comments and examples |
| `make lint-readmes` | Check that those READMEs are up to date |
| `make format` | Format the code |
| `make api-diff` | Exported API changes compared with `origin/main` |
| `make release-check` | Exported API changes since the latest release, and the suggested next version |

## Rules

- **Tests follow [docs/testing.md](docs/testing.md).** Each test file has
  one level, set by its name and build constraint; a change adds the tests
  its section 3 asks for.
- **Spec first.** Every OCPI rule cites its version, chapter and section. The
  spec source is [ocpi/ocpi](https://github.com/ocpi/ocpi), at the tag of the
  version: `v2.3.0-ed2` for OCPI 2.3.0 Edition 2.
- **When the spec is not clear,** use the spec text, then the spec examples,
  then the changelog. If none of them settles it, do not enforce a rule, and
  record the gap.
- **Unknown JSON fields are accepted.** OCPI 2.3.0 forbids refusing a payload
  because of a field the spec does not name.
- **Tokens are secrets.** Never log a credentials token, never put one in an
  error, and never send one to a module.
- **Standard library first.** An outside module comes in only with an ADR.
  Add it to `depguard` in `golangci.yml` and to the "Dependencies" table of
  the README, with its reason. Logging is `log/slog`. Tests use `testing`
  only, plus `testdb` for integration tests: no testify.
- **Domain code is pure.** Domain packages know no SQL and no HTTP. Stores
  and clients are ports, with adapters in their own packages.
- **Report, do not decide.** A library returns errors. It never panics, logs
  or exits. Only a `main` package under `./cmd` logs and exits.
- **Minimal API.** Export only what a caller needs. Weigh every new exported
  name.
- **Definition of done.** A change updates the tests, examples, godoc,
  `doc.go`, README and a line under `Unreleased` in `CHANGELOG.md`, in the
  same pull request.
- **Package READMEs.** `make readmes` writes the README of every package
  below the module root. Change the package comment or the example, not the
  README.
- **Open points.** When the plan leaves a point open that changes an API or
  stored data, write your reading as "Proposal" in the ADR or pull request.
  Do not settle it alone.
- **Branches** follow [Conventional Branch](https://conventionalbranch.org/):
  `feature/`, `bugfix/`, `hotfix/`, `release/` or `chore/`, then a short
  description in lower case with hyphens.
- **Commits** follow [Conventional Commits](https://www.conventionalcommits.org/).
  Mark a breaking change with `type!:` or a `BREAKING CHANGE:` footer.
- **No AI attribution** in commits, pull requests, issues, reviews or code
  comments.
- **Plain language** (ISO 24495-1) in docs, godoc and error text: lead with
  the point, short sentences, active voice.
