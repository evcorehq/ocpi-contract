# Testing policy

How every repository of the EVCore OCPI engine tests its code. Each
repository carries this file as `docs/testing.md`. The text is the same
everywhere; only the "This repository" section at the end changes.

## 1. The four levels

A test's level is set by what it depends on, never by its runner or its size.

| Level | May depend on | Proves | Examples in the engine |
| --- | --- | --- | --- |
| Unit | Nothing: no mocks, no I/O, no clock, no env, no disk | A function's logic | Party and credentials rules, token rotation rules, config line parsing, pagination header building |
| Functional | Hand-written fakes, `httptest`, temp files, `testdata` files | A feature through its interface, collaborators replaced | Command and query handlers against fake ports; gateway routing against `httptest` modules; the outgoing client against an `httptest` party |
| Integration | Real PostgreSQL 19 in Testcontainers, started by `testdb` | Our code with the real database | Repository adapters; Core API routes on a real database through `httptest` |
| End-to-end | The whole running system | A roaming journey between two parties | A CPO engine and an eMSP engine (gateway, core, modules, database) that run the exit gate scenario of a milestone |

Tie-breakers:

- Anything replaced by a fake is functional, never unit.
- Anything that starts a container is integration, even if it also uses a fake.
- Two running engines that talk to each other are end-to-end. So is the
  conformance kit run against a running module.

These definitions are fixed. A test that does not fit a level moves to the
level that allows it, or it is not written.

## 2. Principles

- Prove behaviour at the lowest level that can. Domain rule: unit. Handler
  flow: functional. SQL rule: integration. Roaming journey: end-to-end.
- Real dependencies where they decide the outcome. Never fake SQL. A rule the
  database enforces is proven against PostgreSQL.
- Fakes are hand-written and narrow. No mocking or assertion library: tests
  use `testing` only, plus `testdb` for integration. A fake answers what the
  real dependency would.
- Tests never share state. Each integration test gets its own database.
- Wait on signals, not on time. Use a channel, a `sync.WaitGroup`, a lock
  waiter or a polled condition, never `time.Sleep`, to order events. A
  timeout that only bounds a wait is fine.
- Inject time. Domain functions take `now`; services take a
  `func() time.Time` in their constructor. This covers token expiry,
  `last_updated` and date filters.
- Errors carry a kind. Code returns sentinel or typed errors wrapped with
  `%w`; tests use `errors.Is` and `errors.As`, never message text.
- Test by risk, not by count. Coverage is the floor (section 8). Above it, a
  test is owed by what the code does and what a bug would cost (section 3).
- End-to-end tests cite what they prove: a milestone exit gate, for example
  `// Scenario: M4 exit gate "two engines sync Locations"`, or the OCPI spec
  section.

## 3. What a change owes

A change that adds or changes code of these kinds adds the test in the same
pull request. Everything else is held only to the coverage floor.

| Code | Owes | Examples in the engine |
| --- | --- | --- |
| A domain rule | Unit tests of the rule, rejections included, table-driven when cases share a shape | Party registration, token rotation, module config validation |
| A command or query handler | Functional test of the success path and of each refusal that guards access or data | Register party, update credentials, push a Location |
| Data owned per party | A test where another party's existing row is invisible or refused, and nothing is written | Locations, Sessions, CDRs, Tokens, Tariffs |
| Authentication, authorization, secrets | A test of each refusal: missing, wrong, revoked or rotated token; unregistered party; module not allowed for the role | Gateway token check, Credentials endpoints, Core API |
| A port that serializes an invariant | A concurrent-writer integration test | One active token per party; one winner on concurrent registration; unique CDR id per party |
| A listing whose result grows with party data | A query-count test (no N+1) | Paginated GET of Locations, Sessions, CDRs, Tariffs, Tokens |
| A parser of untrusted input | A fuzz target | Request bodies, the `Authorization` header, pagination and routing headers, the module config file |
| State shared across requests or goroutines | A race test that runs the contending calls at once | Gateway route table reload, core registry cache, outgoing client pool; start, drain and shutdown |
| A named hot path (section 7.3) | A benchmark, added by the first change that touches it | Token check, request routing, Locations page, CDR intake |
| A shell script with logic | A bats test beside it (`release.sh` -> `release.bats`) | Release and setup scripts |
| Terraform validations or computed names | `*.tftest.hcl` against a mocked provider | Deployment examples, if they use Terraform |
| A journey a release cannot ship without | An end-to-end test | Credentials handshake, Locations sync, full charge flow, mixed versions |

Owes no test of its own: input refusals already covered by the tests of the
OCPI types libraries, guards that no request can reach, validators of short
strings, and style (that is the linter's job).

A test whose other party has no rows does not prove party isolation: the
other party's row must exist.

## 4. File naming, build tags and enforcement

| File | First line | Level |
| --- | --- | --- |
| `*_test.go` | `//go:build !functional && !integration` | Unit |
| `*_functional_test.go` | `//go:build !unit && !integration` | Functional |
| `*_integration_test.go` | `//go:build !unit && !functional` | Integration |
| `*_e2e_test.go` | `//go:build e2e` | End-to-end |
| `testmain_test.go` | no tag | Shared |

`go test -tags=<level> ./...` runs one level, for `unit`, `functional` and
`integration`. Plain `go test ./...` runs these three. End-to-end tests live in
packages of their own. Run them with `make test-e2e`: `go test -tags=e2e ./...`
also runs the other levels.

One file holds tests of one level. A helper needed at two levels is declared
in each file. A runnable example has the lowest level that allows what it
uses. So `example_*_test.go` is a unit test, `example_*_functional_test.go` a
functional test, and `example_*_integration_test.go` an integration test.

The `testlevels` linter (from `evcorehq/testkit`, run in CI lint) fails a
file that:

- has a build constraint that does not match its name;
- is unit or functional but imports `testdb`;
- is unit but imports `net`, `net/http/httptest`, `os`, `os/exec`, `io/fs`,
  `path/filepath`, `embed` or a database driver, calls `t.Setenv`,
  `t.TempDir` or `t.Chdir`, or declares a method (a fake implementing a port).

It cannot see a fake written as a plain function; review catches those.

## 5. Integration tests: `testdb`

- `testdb.Pool(t)` from `github.com/evcorehq/testkit/testdb` returns a
  `*sql.DB` on a fresh database cloned from a migrated template, dropped in
  `t.Cleanup`. Tests never see each other's rows.
- `testdb` starts PostgreSQL 19 with `testcontainers-go`: one container per
  package. The image version comes from one place: the `Image` constant in
  `testkit/testdb`.
- Migrations live in one embedded directory, so the program and `testdb`
  apply the same set.
- Every package that uses `testdb` has an untagged `testmain_test.go`:

  ```go
  func TestMain(m *testing.M) { os.Exit(testdb.Run(m, migrations.Up)) }
  ```

- Without Docker the tests skip. `TESTDB_REQUIRE_DOCKER=1` (set by
  `make test-integration`, `make test-coverage` and CI) makes them fail
  instead.
- `testdb.Traced(t)` counts statements for query-count tests.
- Adapter tests sit beside the adapter: every port method, a
  concurrent-writer test per serialized invariant, and a SQL-against-domain
  test for every rule written in SQL.
- API tests drive the Core API routes on a real database, with the real
  repositories and middleware, through `httptest`.

## 6. End-to-end tests

- The engine has no frontend. End-to-end means two full engine stacks in
  containers, a CPO and an eMSP, driven by a Go test suite over real HTTPS.
  Nothing is faked.
- Kept few: the exit gate scenarios of the milestones, and the journeys a
  release cannot ship without.

## 7. Beside the levels: lint, race, fuzz, benchmark

These are execution modes written inside a level's files.

| Mode | Proves | How | Owed when |
| --- | --- | --- | --- |
| Lint | Shape, boundaries, conventions | golangci-lint, `go vet`, `testlevels`, markdownlint; SQL ownership from the first module that owns tables | Always |
| Race | No data race | Every level under `-race` | Shared state, start, drain and shutdown, every serialized invariant |
| Fuzz | Input boundaries hold for any input | `FuzzX`, seeded with valid and invalid cases | Parsers of untrusted input |
| Benchmark | Speed and allocations, before and after | `BenchmarkX` with `b.Loop()`, `-benchmem` | Named hot paths only |

SQL ownership: each module writes only its own tables and reads the data of
other modules only through their published views.

### 7.1 Fuzz

`FuzzX` lives in a unit or functional file beside the parser it tests, one
target per parser. Seed valid and invalid inputs with `f.Add`. Assert, for
any input:

1. it never panics;
2. a rejection has the right kind (`errors.Is`) and returns the zero value;
3. what it accepts round-trips (parse, format, parse gives the same value).

Plain `go test ./...` runs every target once over its seeds and over any
crasher saved in `testdata/fuzz/`. Commit each crasher file: it becomes a
permanent regression test.

### 7.2 Race

Race is a mode, not a file or a tag: every level runs under `-race`. Shared
state needs a test that starts N goroutines on the same object at once, then
checks the result. A serialized invariant needs an integration test racing N
writers on PostgreSQL: exactly one wins, the rest fail with the right error
kind, and the database holds exactly the expected rows.

### 7.3 Benchmarks

`BenchmarkX` with `b.Loop()` in a unit or functional file, only for named hot
paths. Each repository lists its own in "This repository" below. A path joins
the list by editing it in the pull request that benchmarks it. Every change
to a hot path runs it before and after and puts `ns/op`, `B/op` and
`allocs/op` in the pull request (`benchstat old.txt new.txt`).

## 8. Coverage and recorded obligations

Statement coverage per package, all levels combined, enforced in CI. A
package's number counts only its own tests: test code beside the code.

| Package category | Floor |
| --- | --- |
| Shared platform code (core, gateway, SDK, conformance kit) | 90% |
| Modules (business contexts) | 70% |
| Binaries (`cmd/*`) | 50% |

A repository with a database has an obligations registry: a table of every
listing that grows with party data, with its query-count test, and of every
serialized invariant, with its concurrent-writer test. Its own test fails
when a recorded test no longer exists. A new listing or invariant adds its
row in the same change.

## 9. Running

| Command | Runs | Docker |
| --- | --- | --- |
| `make test` | Every level but bench: coverage run, then fuzz, then end-to-end | Required |
| `make check` | Lint, unit, functional, integration, script tests and build | Required |
| `make test-unit` | `go test -tags=unit ./...` | No |
| `make test-functional` | `go test -tags=functional ./...` | No |
| `make test-integration` | `TESTDB_REQUIRE_DOCKER=1 go test -tags=integration ./...` | Required |
| `make test-e2e` | The packages that hold `*_e2e_test.go` files, with `-tags=e2e` | Required |
| `make test-race` | `go test -race -count=1 ./...` | Optional |
| `make test-coverage` | Unit, functional and integration once under `-race`, held to section 8 | Required |
| `make test-fuzz` | Each fuzz target for `FUZZ_TIME` (default `100000x`, inputs) | No |
| `make test-bench` | Benchmarks for `BENCH_TIME` (default 1s) | No |
| `make test-scripts` | The bats tests of `scripts/*.bats` | No |

A target runs nothing in a repository that has no test of its kind. CI runs
the same commands. Run `make check` before pushing.

## This repository

- Category: shared platform code. Coverage floor: 90%; `cmd/*` 50%.
- Levels: unit, functional and end-to-end tests. The functional tests hold
  `openapi.json` equal to the Go code, and run the conformance kit against a
  stub module. The end-to-end test runs the command against that module on a
  real port, without Docker.
- Fuzz targets: `FuzzParsePartyHeaders`, `FuzzParseConfig` and
  `FuzzEnvelope`.
- Named hot paths: none. The kit runs in tests, not in the request path.
- Database: none, so no `testdb` and no obligations registry.
