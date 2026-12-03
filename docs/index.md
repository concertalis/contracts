# Shared contract and schema vocabulary for Go

A small Go library of the values Concertalis components have to agree on: stable
identifiers, schema versions, diagnostics and capability manifests. It is for the
component that mints one of those values and the component, editor or CLI that
reads it, so neither has to import the other.

> **Status: v0.1.0.** The surface is fixed by the
> [public contract ADR](adr/0001-public-contract.md). A later minor version may
> add identifiers and fields; a removal or a signature change is a major
> version.

## What belongs here

`contracts` holds only the vocabulary that more than one component has to agree on:

- **Identifiers.** Stable, comparable IDs that survive a rename elsewhere in the
  ecosystem.
- **Schema versions.** A value type for describing and comparing schema versions.
- **Diagnostics.** The shared shape of a problem report, so every component
  reports one.
- **Capability manifests.** A declaration of what a component can do, which
  `intelligence` and the composition root read instead of guessing.

```mermaid
flowchart LR
    Manifest["Manifest"] -->|"SchemaVersion"| SchemaVersion["SchemaVersion"]
    Manifest -->|"Capabilities"| Capability["Capability"]
    Capability -->|"ID"| QualifiedID["QualifiedID"]
    Diagnostics["Diagnostics"] -->|"[]Diagnostic"| Diagnostic["Diagnostic"]
    Diagnostic -->|"SchemaVersion"| SchemaVersion
    Diagnostic -->|"Severity"| Severity["Severity"]
    Diagnostic -->|"Location"| Location["Location"]
    Diagnostic -->|"Code"| CodeRegistry["CodeRegistry"]
```

The four groups are independent except at two shared values: `SchemaVersion`
stamps both a manifest and every diagnostic, and `QualifiedID` is the only way a
capability is named.

Anything that only one component consumes stays in that component. Interfaces
live near their consumers; only the vocabulary they share comes here.

## Module

```text
github.com/concertalis/contracts
```

`contracts` imports nothing from the ecosystem. The dependency runs the other
way: `container`, `config`, `kernel`, `console` and the rest import this module.

## Install

```bash
go get github.com/concertalis/contracts
```

## Usage

```go
id, err := contracts.NewQualifiedID("app", "user.service")
if err != nil {
	return err
}
fmt.Println(id) // app/user.service

diagnostics := contracts.Diagnostics{{
	SchemaVersion: contracts.SchemaVersion{Major: 1},
	Code:          "DI_UNRESOLVED_DEPENDENCY",
	Severity:      contracts.SeverityError,
	Symbol:        "app.UserService",
}}
if err := diagnostics.Err(); err != nil {
	return err
}
```

Runnable versions live in `example_test.go`, and `go test ./...` executes them. A
component that emits these values can check them against the vocabulary with the
`conformance` package.

## Development

Drun is the project entrypoint:

```bash
xdrun --list
xdrun ci
```

`xdrun ci` runs formatting, static analysis, linting, tests, security checks and
the strict documentation build. The library has no CLI, so there is no binary to
build or package.

## License

BSD-3-Clause. See [LICENSE](https://github.com/concertalis/contracts/blob/master/LICENSE).

---

Part of the Concertalis ecosystem. A Phillarmonic Software project.
