# M1 plan: module contract v0

- Status: Proposal
- Date: 2026-12-24

**Goal:** publish version 0 of the contract between the engine and its
modules, and a conformance kit that checks any module by its URL.

**Exit gate:** the OpenAPI document validates, and the kit runs against a stub
module and reports pass or fail for each check.

**Approach:** the contract is one OpenAPI document. The Go code holds the same
names as constants, and a test keeps the two equal. The kit is a Go package
with a small command around it. It sends real HTTP requests and knows nothing
about how a module is built.

**Sources:** the engine plan (milestone M1), the decisions in
[ocpi-core](https://github.com/evcorehq/ocpi-core/tree/main/docs/adr) and
[OCPI 2.3.0 Edition 2](https://github.com/ocpi/ocpi/tree/v2.3.0-ed2).

## Decisions to confirm

M1 freezes the names below. A change after M1 breaks every module, so confirm
them before task 1 is merged.

| # | Question | Proposal | Reason |
| --- | --- | --- | --- |
| P1 | The prefix of the party headers | `Evcore-` | One prefix, so the gateway can drop every incoming header that starts with it. No `X-`, which RFC 6648 advises against |
| P2 | A party with more than one role | `Evcore-Party-Role` holds every role of the calling party, sorted, separated by commas | OCPI does not say in which role a party sends a request |
| P3 | The format of the module configuration | One text line per module interface | It needs no parser from outside the standard library |
| P4 | How a module names the target of an outgoing call | Two target headers, and the module and interface in the path | The module never needs the URL or the token of the other party |
| P5 | Errors of the Core API | `application/problem+json` (RFC 9457) | The Core API is not an OCPI interface, so it does not use the OCPI response format |
| P6 | How the core knows its caller | Confirmed 2026-12-25: one bearer token, the same for the gateway and every module | One value to set and to rotate. The core cannot tell a module from the gateway (see part 2) |

## Global constraints

- Go 1.26. The standard library only: no new entry in `go.mod`.
- The OpenAPI version is 3.1.0, in JSON, so a test can read it with
  `encoding/json`.
- The contract version is `v0`. It is in the path of the Core API.
- Test levels, lint and the coverage floors (90%, `cmd/*` 50%) follow
  [testing.md](../testing.md).
- A credentials token never appears in a URL, a log line or an error text.
- The kit accepts JSON fields that the spec does not name (OCPI 2.3.0,
  "Non-specified JSON fields").

## The contract

### Part 1: headers

The gateway removes every incoming header with the prefix `Evcore-`, then
adds these to each request it forwards to a module:

| Header | Value | Example |
| --- | --- | --- |
| `Evcore-Party-Country-Code` | ISO 3166 alpha-2, upper case | `NL` |
| `Evcore-Party-Id` | 3 characters, upper case | `TNM` |
| `Evcore-Party-Role` | Roles of OCPI 2.3.0: `CPO`, `EMSP`, `NAP`, `NSP`, `OTHER`, `SCSP`; sorted, separated by a comma | `CPO,EMSP` |
| `Evcore-Ocpi-Version` | The OCPI version of the connection | `2.3.0` |

The gateway removes the `Authorization` header. It forwards `X-Request-ID`,
`X-Correlation-ID` and the `OCPI-to-*` and `OCPI-from-*` headers unchanged. A
module answers a request that lacks a party header with HTTP 400.

For an outgoing call, a module sends the request to
`{gateway}/{module identifier}/{sender|receiver}/{rest of the path}` with:

| Header | Value |
| --- | --- |
| `Evcore-Target-Country-Code` | The country code of the target party |
| `Evcore-Target-Party-Id` | The party ID of the target party |

### Part 2: Core API

| Operation | Meant for | Answer |
| --- | --- | --- |
| `POST /v0/token-checks` with `{"token": "..."}` | Gateway | 200 with `registered`, `ocpi_version` and `parties`; 404 for an unknown token |
| `GET /v0/parties/{country_code}/{party_id}` | Gateway, modules | 200 with the party; 404 |
| `GET /v0/parties/{country_code}/{party_id}/endpoints/{identifier}/{role}` | Gateway | 200 with `url`, `token` and `ocpi_version`; 404 when the party has no such endpoint |

- The token check is a POST, so the token is not in a URL.
- `registered` is false for `CREDENTIALS_TOKEN_A`. The gateway then allows only
  Versions and Credentials, and answers 401 for any other module (OCPI 2.3.0,
  "Authorization header").
- A party is `country_code`, `party_id`, `roles` and `ocpi_version`.
- Every operation needs `Authorization: Bearer {token}`, with the one token of
  the Core API. Without it, or with another value, the answer is 401.
- The core does not know which caller sends the request, so "meant for" is a
  rule for the authors of modules, not a check. A module that holds the token
  can read the credentials token of any party.

### Part 3: module configuration

One line per module interface. The gateway and the core read the same file.

```text
# identifier  role      base URL
locations     SENDER    http://locations:8080/sender
locations     RECEIVER  http://locations:8080/receiver
```

- Fields are separated by spaces or tabs. An empty line, or one that starts
  with `#`, is skipped.
- The identifier is a ModuleID: lower case letters, digits and hyphens, so a
  custom module such as `nltnm-tokens` works. `versions` and `credentials` are
  refused, because the core serves them.
- The role is `SENDER` or `RECEIVER`.
- The URL is absolute, `http` or `https`, with no user, query or fragment.
- The same identifier and role twice is an error.

## Inputs that need a test

These are easy to miss. Each one is in the task that owns the code.

1. A configuration file with Windows line endings is read like any other
   (task 2).
2. An error in the configuration names the line number, and reports every bad
   line at once (task 2).
3. A module that never answers makes the check fail after the timeout. The kit
   does not hang (task 4).
4. A module that answers with HTML or an empty body fails the check with a
   clear reason (task 4).
5. A header value with lower case letters is accepted and turned into upper
   case, because OCPI compares these fields without case (task 1).

## Files

| Path | What it holds |
| --- | --- |
| `openapi.json` | The contract |
| `headers.go` | Header names, `PartyHeaders`, parse and write |
| `config.go` | `ModuleInterface`, `ParseConfig` |
| `openapi.go` | The embedded document |
| `conformance/` | The checks and the report |
| `internal/stubmodule/` | A module that passes every check, and can be told to break one |
| `cmd/ocpi-conformance/` | The command |
| `e2e/` | The command against a running stub module |

## Tasks

Each task is one pull request of at most 500 changed lines. Write the test
first, watch it fail, then write the code. Each one ends with `make check`,
a line in `CHANGELOG.md` and the docs it changes.

### Task 1: party headers

**Files:** `headers.go`, `headers_test.go`, `example_headers_test.go`

**Produces:**

```go
const (
    HeaderPrefix            = "Evcore-"
    HeaderPartyCountryCode  = "Evcore-Party-Country-Code"
    HeaderPartyId           = "Evcore-Party-Id"
    HeaderPartyRole         = "Evcore-Party-Role"
    HeaderOcpiVersion       = "Evcore-Ocpi-Version"
    HeaderTargetCountryCode = "Evcore-Target-Country-Code"
    HeaderTargetPartyId     = "Evcore-Target-Party-Id"
)

var ErrPartyHeaders = errors.New("invalid party headers")

type PartyHeaders struct {
    CountryCode string
    PartyId     string
    Roles       []string
    OcpiVersion string
}

func ParsePartyHeaders(header http.Header) (PartyHeaders, error)
func (p PartyHeaders) Write(header http.Header)
func RemoveEngineHeaders(header http.Header)
```

- [ ] `TestParsePartyHeaders`, a table: the example of part 1 is accepted;
  `nl`, `tnm` gives `NL`, `TNM`; `EMSP,CPO` gives `[CPO EMSP]`. Refused with
  `ErrPartyHeaders` and the zero value: each header missing, `NLD`, `TN`, the
  role `HUB`, the version `2.3`, and a header that is present twice.
- [ ] `TestRemoveEngineHeaders`: removes `evcore-party-id` and any unknown name
  with the prefix, and keeps `OCPI-from-party-id`.
- [ ] `FuzzParsePartyHeaders`: never panics; what it accepts gives the same
  value after `Write` and a second parse.
- [ ] Write the code. Run `make test-unit test-fuzz`. Expected: pass.
- [ ] Commit: `feat(headers): add the party headers of the contract`

### Task 2: module configuration

**Files:** `config.go`, `config_test.go`, `example_config_test.go`

**Produces:**

```go
var ErrConfig = errors.New("invalid module configuration")

type ModuleInterface struct {
    Identifier string
    Role       string // SENDER or RECEIVER
    URL        string
}

func ParseConfig(source io.Reader) ([]ModuleInterface, error)
func (m ModuleInterface) String() string // the line, one space between fields
```

- [ ] `TestParseConfig`: the example of part 3 gives two interfaces, in file
  order; so does the same text with `\r\n`; a file with only comments gives
  none.
- [ ] `TestParseConfig_Refuses`, a table: two fields, four fields, `Locations`,
  `credentials`, `versions`, the role `sender`, `/relative`, `ftp://host`,
  `http://user@host`, `http://host?x=1`, `http://host#x`, and a duplicate. Each
  is `ErrConfig`.
- [ ] `TestParseConfig_ReportsEveryLine`: bad lines 2 and 5 give one error
  whose text has `line 2` and `line 5`. This is the one test that reads error
  text, because the line numbers are the feature.
- [ ] `FuzzParseConfig`: never panics; what it accepts gives the same value
  after `String` and a second parse.
- [ ] Write the code, with `bufio.Scanner` and `strings.Fields`. Run
  `make test-unit test-fuzz`. Expected: pass.
- [ ] Commit: `feat(config): add the module configuration format`

### Task 3: OpenAPI document

**Files:** `openapi.json`, `openapi.go`, `openapi_functional_test.go`,
`Makefile`, `.github/workflows/ci.yml`

**Consumes:** the header constants of task 1.

**Produces:** `func OpenAPI() []byte`, a copy of the embedded document.

- [ ] `TestOpenAPI_NamesTheHeaders`: the names under `components.parameters`
  with `"in": "header"` are exactly the six `Evcore-` constants of task 1.
- [ ] `TestOpenAPI_Operations`: the document has exactly the three operations of
  part 2, and each one has a 401 answer and the bearer security scheme.
- [ ] Write the document: the three operations under `paths`; the request that
  a module receives under `webhooks`, with the party headers as required
  parameters; the configuration line as a schema with its pattern.
- [ ] Add `make lint-openapi`:
  `npx --yes @redocly/cli@2.99.0 lint --extends=spec openapi.json`, with
  `REDOCLY_TELEMETRY=off`. Add it to `check` and to the "Docs smoke" job of
  CI. Expected: `Your API description is valid`. Change one `type` to `strin`
  and run it again. Expected: it fails.
- [ ] Commit: `feat(openapi): add the contract document`

### Task 4: conformance checks

**Files:** `conformance/conformance.go`, `conformance/checks.go`,
`conformance/conformance_functional_test.go`, `internal/stubmodule/stub.go`,
`internal/stubmodule/stub_functional_test.go`

**Consumes:** `PartyHeaders` and `ModuleInterface`.

**Produces:**

```go
package conformance

type Target struct {
    Module ocpicontract.ModuleInterface
    Party  ocpicontract.PartyHeaders
}

type Result struct {
    Check  string // the identifier of the check
    Source string // the section of the spec or of the contract
    Err    error  // nil when the module passes
}

func Run(ctx context.Context, client *http.Client, target Target) []Result
```

```go
package stubmodule

type Fault string // "" breaks nothing; one constant per check

func Handler(now func() time.Time, fault Fault) http.Handler
```

The checks, in this order. `Run` always returns one result per check:

| Check | Request | Passes when | Source |
| --- | --- | --- | --- |
| `registration` | None | The target, written as a line, is accepted by `ParseConfig` | Contract, part 3 |
| `reachable` | GET on the base URL with the party headers | HTTP status below 500 | Contract, part 1 |
| `envelope` | The same | The body is a JSON object; `status_code` is an integer from 1000 to 4999; `timestamp` is a DateTime in UTC | OCPI 2.3.0, "Response format" |
| `message-ids` | The same | `X-Request-ID` and `X-Correlation-ID` come back with the values sent | OCPI 2.3.0, "Unique message IDs" |
| `party-headers` | GET, once without each party header | HTTP 400 each time | Contract, part 1 |

- [ ] `TestRun_StubPasses`: `Run` against `httptest.NewServer` with
  `stubmodule.Handler` returns five results, and every `Err` is nil.
- [ ] `TestRun_ReportsEachFault`, a table with one row per `Fault`: only the
  check of that name has an error.
- [ ] `TestRun_ModuleThatNeverAnswers`: a handler that waits for
  `r.Context().Done()`, and a client with a timeout of 50 ms. `reachable` fails
  with `context.DeadlineExceeded`, and `Run` returns.
- [ ] `TestRun_NotJSON`, a table: an HTML body and an empty body fail
  `envelope`.
- [ ] `TestTimestamp`, a table from OCPI 2.3.0, "DateTime": the six examples of
  the spec pass; `2015-06-29T20:39:09+02:00` and `2015-06-29` fail.
- [ ] `FuzzEnvelope`: the parser of the response body never panics.
- [ ] Write the code. Run `make test-functional test-coverage`. Expected: pass,
  each package at 90% or more.
- [ ] Commit: `feat(conformance): check headers, envelope and registration`

### Task 5: the command, and the exit gate

**Files:** `cmd/ocpi-conformance/main.go`,
`cmd/ocpi-conformance/main_functional_test.go`, `e2e/kit_e2e_test.go`,
`README.md`

**Consumes:** `conformance.Run` and `stubmodule.Handler`.

**Produces:** the command
`ocpi-conformance -config modules.conf [-party NL/TNM] [-role CPO] [-timeout 5s]`.
It runs the kit against every line of the file and prints one line per check:
`PASS locations SENDER envelope`, or `FAIL`, the same fields and the reason. The
exit status is 0 when all pass, 1 when a check fails and 2 for a wrong command
line or configuration.

- [ ] `TestRun_ExitStatus`, a table: the stub gives 0; the stub with a fault
  gives 1 and one `FAIL` line; a missing file and a bad line give 2.
- [ ] `TestKit_AgainstRunningModule` in `e2e/`, with the comment
  `// Scenario: M1 exit gate "the kit runs against a stub module"`: build the
  command, serve the stub on a real port, run the command as a process. Expect
  exit status 0 and five `PASS` lines; then, with the fault `envelope`, exit
  status 1 and one `FAIL` line.
- [ ] Write the command and the "Usage" section of the README. Run
  `make test`. Expected: pass, with `e2e` in the output.
- [ ] Commit: `feat(conformance): add the ocpi-conformance command`

## Left for later

| What | Where |
| --- | --- |
| A platform with several parties that sends no `OCPI-from-*` header: which party the gateway names | M3 |
| Checks for pagination and for the objects of a module | M4, with Locations |
| The party headers for a request that a Hub forwards | M5 |
| Versions other than 2.3.0 in the kit | M6 and M7 |
