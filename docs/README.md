# ocpi-contract documentation

This folder holds the documents that do not fit in godoc.

| Path | What it holds |
| --- | --- |
| [adr/](adr/README.md) | Architecture decision records: one file per decision |
| [plans/](plans/m1-module-contract.md) | The plan of each milestone that this repository leads |
| [testing.md](testing.md) | The testing policy: the test levels, what a change owes, and the tests of this repository |

## Engine decisions

The decisions of the engine as a whole live in
[ocpi-core](https://github.com/evcorehq/ocpi-core/tree/main/docs/adr).
These shape this repository:

| ADR | Title |
| --- | --- |
| [0002](https://github.com/evcorehq/ocpi-core/blob/main/docs/adr/0002-latest-version-first.md) | OCPI 2.3.0, 2.2.1 and 2.1.1, latest version first |
| [0004](https://github.com/evcorehq/ocpi-core/blob/main/docs/adr/0004-gateway-carries-both-directions.md) | The gateway carries the traffic of both directions |
| [0007](https://github.com/evcorehq/ocpi-core/blob/main/docs/adr/0007-repositories-and-header-prefix.md) | Repository names and one header prefix |
| [0008](https://github.com/evcorehq/ocpi-core/blob/main/docs/adr/0008-map-211-parties-at-the-edge.md) | OCPI 2.1.1 parties are mapped at the edge |

A decision that concerns only this repository goes in [adr/](adr/README.md).
