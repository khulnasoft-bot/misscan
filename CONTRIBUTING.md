# Contributing

Welcome, and thank you for considering contributing to misscan!

The following guide gives an overview of the project and some directions on how to make common types of contribution. If something is missing, or you get stuck, please [start a discussion](https://github.com/khulnasoft-lab/tunnel/discussions/new) and we'll do our best to help.

## Project Overview

misscan is a collection of shared Go libraries that are imported by [Tunnel](https://github.com/khulnasoft/tunnel) and its companion repos (`tunnel-iac`, `tunnel-aws`). It provides the provider schemas, type metadata, Terraform parsing, and Rego evaluation that power misconfiguration scanning.

- _tunnel-audit_ hosts the actual misconfiguration checks (policies) — see its [CONTRIBUTING guide](https://github.com/khulnasoft-lab/tunnel-audit/blob/main/CONTRIBUTING.md#writing-rules).
- _tunnel-iac_ contains the IaC scanning adapters that turn Terraform/CloudFormation sources into misscan provider state.
- _tunnel-aws_ contains the live-AWS adapters.

You can read more about how the pieces fit together on the [architecture](./ARCHITECTURE.md) page.

## Development setup

```sh
make bootstrap        # install pinned tooling into ./.tmp
make static-analysis  # go mod tidy check + lint + license check
make unit             # tests with coverage threshold
make test             # full test suite with -race
make format           # gofmt + goimports + go mod tidy
```

## Guides

### Writing New Policies

Policies are Rego checks maintained in [tunnel-audit](https://github.com/khulnasoft-lab/tunnel-audit/blob/main/CONTRIBUTING.md#writing-rules), not in this repo. If a new policy needs schema support that doesn't exist yet, that's a provider-schema change — see below.

### Adding a Provider or Service Schema

Provider schemas are plain Go structs under `pkg/providers/<provider>/<service>/`. Every attribute uses the `pkg/types` wrappers (`StringValue`, `BoolValue`, `IntValue`, `MapValue`, ...) rather than raw Go types, because those wrappers carry metadata (source file, line range, and whether the value was defaulted, explicit, or unresolvable) that policies rely on.

To add a new service named `bar` to a provider named `foo`:

1. Create `pkg/providers/foo/bar/bar.go`:

```go
type Bar struct {
    Baz []Baz
}

type Baz struct {
    types.Metadata
    Name     types.StringValue
    Encrypted types.BoolValue
}
```

2. Reference it from the provider struct in `pkg/providers/foo/foo.go`:

```go
type Foo struct {
    Bar bar.Bar
}
```

3. Add the provider to the aggregate `State` struct in `pkg/state/state.go` if it isn't there already.

4. Adapters that populate these structs live in the consumer repos (`tunnel-iac`, `tunnel-aws`) — update them there if the new fields need to be sourced from Terraform/CloudFormation/API data.

5. Run `make schema` to regenerate the JSON schemas under `pkg/rego/schemas`, and `make schema verify`-equivalent checks run in CI (`verify-schema` workflow).

### Adding Terraform Parsing Support

`pkg/terraform` handles HCL parsing, block/attribute modeling, module expansion, and `count`/`for_each` expansion. If you need to support new HCL constructs or Terraform functions, look at `value_functions.go`, `expand.go`, and the existing tests in that package first — the conventions there are well established.

### Registering Rules

Rules are registered through `internal/rules` (see `register.go`). Most rules come from tunnel-audit via the blank imports in `pkg/rules/rules.go` — adding a new check package there is only needed when a new tunnel-audit package should be pulled in.
