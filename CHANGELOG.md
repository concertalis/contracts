# Changelog

All notable changes to Contracts are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and this project adheres
to [Semantic Versioning](https://semver.org/).

## [Unreleased]

## [0.1.0] - 2026-12-02

### Added

- Stable identifiers: `QualifiedID` with `NewQualifiedID`, `ParseQualifiedID`,
  `String`, `IsZero`, `Compare` and `Validate`, and its canonical
  `namespace/name` JSON form.
- Schema versions: `SchemaVersion` with `ParseSchemaVersion`, `String`,
  `Compare`, `Accepts`, `IsZero` and `Validate`. The JSON form is a number for a
  major-only version and a quoted `major.minor.patch` string otherwise.
- Source spans and revisions: `SourceSpan` and `Revision`, the values graph
  nodes carry.
- Diagnostics: `Diagnostic`, `Location`, `Related`, `Suggestion`, `Severity`,
  `Diagnostics` and the batch `ErrorList`, in the specification §12.3 shape.
- Diagnostic codes: `CodeRegistry`, which rejects a code already registered so
  one code cannot mean two things.
- Capability manifests: `Manifest` and `Capability`, including the bundle-root
  path rule and duplicate capability detection.
- Error model: `ErrInvalid`, `ValidationError` and `errors.Is`/`errors.As`
  support.
- Runnable examples for the primary entry points in `example_test.go`, executed
  by `go test`.
- A `conformance` package whose checks encode a value, decode it and compare
  both the decoded value and its encoding, for adapters to run in their own
  tests.
- Repository skeleton: README, LICENSE (BSD-3-Clause), AGENTS.md and
  SCAFFOLDING.md.
