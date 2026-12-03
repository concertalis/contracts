# Contracts

**Documentation:** <https://concertalis.github.io/contracts/> — guides, the public contract ADR and the API reference.

Narrow shared contract and schema vocabulary: stable IDs, schema versions, diagnostics and capability manifests.

> **Status: v0.1.0.** The surface is fixed by
> [ADR 0001](docs/adr/0001-public-contract.md). A later minor version may add
> identifiers and fields; a removal or a signature change is a major version.

## Module

```text
github.com/concertalis/contracts
```

Requires Go 1.27 or later. The module imports nothing outside the standard
library, so it is a leaf in the ecosystem's dependency graph.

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

Runnable versions live in `example_test.go`, and `go test ./...` executes them.
The module has no CLI and no global state: every value is passed in by the
caller.

A component that emits these values can check them against the vocabulary with
the [`conformance`](conformance/conformance.go) package:

```go
if err := conformance.Diagnostic(d); err != nil {
	return err
}
```

## Place in the ecosystem

| | |
|---|---|
| Layer | foundation |
| Umbrella milestone | M1 |
| Ecosystem dependencies | none |
| Optional adapters | none |
| Used by | `container`, `config`, `kernel`, `console`, `observability`, `validator`, `http`, `openapi`, `security`, `translation`, `assets`, `persistence`, `staffetta`, `events`, `workflow`, `scheduler`, `cache`, `storage`, `mailer`, `intelligence`, `concertalis` |

Admit only genuinely stable cross-component schemas; interfaces stay near consumers.

Every Concertalis component works without the framework distribution, an LLM,
MCP, a network connection or telemetry.

## License

BSD-3-Clause. See [LICENSE](LICENSE).

---

Part of the Concertalis ecosystem. A Phillarmonic Software project.
