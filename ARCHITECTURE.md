# Architecture

This document answers the question *where is the code that does X?*

For contribution guidance see [CONTRIBUTING.md](CONTRIBUTING.md).

## What this repo is

misscan is a **Go library** of shared building blocks for misconfiguration
scanning, consumed by [Tunnel](https://github.com/khulnasoft/tunnel) and its
companion repos (`tunnel-iac`, `tunnel-aws`). It contains:

- **Provider schemas** — Go structs describing cloud resources per provider
  (`pkg/providers/...`), where every attribute is a `pkg/types` value carrying
  source metadata (file, line, resolution state).
- **Terraform/HCL parsing** — `pkg/terraform` turns HCL into blocks,
  attributes, and modules, including `count`/`for_each` expansion.
- **A Rego engine wrapper** — `pkg/rego` evaluates OPA policies against the
  provider state, with conversion helpers and JSON schemas for policy input.
- **A rule registry** — `pkg/rules` + `internal/rules` hold registered rules.
  The actual checks live in
  [tunnel-audit](https://github.com/khulnasoft-lab/tunnel-audit) and are pulled
  in via blank imports in `pkg/rules/rules.go`.
- **Dev tooling** — `cmd/schema` (JSON schema generation), `cmd/coverage`
  (rule/spec coverage reporting), `cmd/allowed_actions` (Terraform provider
  allowed-action list generation).

There is no standalone scanner CLI here; scanning orchestration lives in the
consumer repos.

## Data flow

```mermaid
graph TD;
    tf[Terraform / HCL files]
    cf[CloudFormation templates]
    api[Live cloud APIs]
    iac[tunnel-iac adapters]
    aws[tunnel-aws adapters]
    tfparse[pkg/terraform parser]
    providers[pkg/providers schemas]
    types[pkg/types metadata values]
    state[pkg/state State]
    rego[pkg/rego OPA engine]
    audit[tunnel-audit policies]
    rules[pkg/rules registry]
    results[pkg/scan results]

    tf --> tfparse
    tfparse --> providers
    cf --> iac --> providers
    api --> aws --> providers
    providers --> types --> state
    state --> rego
    audit --> rego
    rego --> rules --> results
```

Adapters that turn source formats (Terraform plans, CloudFormation, live API
responses) into `pkg/providers` structs live in the consumer repos, not here.

## Project layout

- `cmd/` - Developer tools: `schema` (regenerate JSON schemas), `coverage`
  (rule coverage report), `allowed_actions` (provider action allow-list).
- `internal/rules` - Rule registry implementation (register/deregister/query).
- `pkg/providers` - Provider/service/resource schema structs. One subpackage
  per provider (`aws`, `azure`, `google`, `kubernetes`, `github`, `oracle`,
  `openstack`, `nifcloud`, `cloudstack`, `digitalocean`, `dockerfile`, ...)
  with one subpackage per service.
- `pkg/types` - Typed values (`StringValue`, `BoolValue`, `IntValue`, `Map`,
  ...) that wrap primitives with `Metadata` (source range, default/explicit/
  unresolvable flags).
- `pkg/terraform` - HCL parsing: `Block`, `Attribute`, `Module`, expansion of
  `count`/`for_each`, ignore handling.
- `pkg/rego` - OPA integration: policy loading/embedding, custom functions,
  result/metadata mapping. `pkg/rego/convert` maps Go values to Rego;
  `pkg/rego/schemas` builds JSON schemas for policy input.
- `pkg/rules` - Public facade over `internal/rules`; `rules.go` blank-imports
  every tunnel-audit check package to register them.
- `pkg/scan` - `Rule` interface, `Result`/`Annotation` types consumed by
  formatters in consumer repos.
- `pkg/state` - `State` struct aggregating all provider states, with merge
  support.
- `pkg/framework`, `pkg/severity`, `pkg/scanners/options`, `pkg/debug` -
  supporting types: framework selection (cis/aws presets), severity model,
  scanner/parser functional options, debug logging.
- `test/testutil` - Shared test helpers.

## Development

See the Makefile (`make help`) — `make bootstrap` installs pinned tooling into
`./.tmp`, `make static-analysis` runs tidy/lint/license checks, `make unit`
runs tests with a coverage gate, and `make test` runs the race-enabled suite.
