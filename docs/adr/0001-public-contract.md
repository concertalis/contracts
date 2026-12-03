# ADR 0001: The contracts public contract

- **Status:** Accepted
- **Date:** 2026-12-02
- **Deciders:** Phillarmonic Software
- **Scope:** the v0.1.0 public API of `github.com/concertalis/contracts`
- **Sources:** ecosystem specification §2, §12.1 and §12.3

## Context

The specification gives `contracts` one job: "narrow shared contract/schema
vocabulary". It also gives it one prohibition: "Do not create a shared
dumping-ground `contracts` package: keep interfaces near consumers and only share
genuinely stable cross-component schemas." The same section says no component may
import the distribution and that cycles are avoided with consumer-owned
interfaces.

Twenty-one components import this module, so anything published here is published
to the whole ecosystem and cannot be changed cheaply. Two failure modes matter:

- **The dumping ground.** Every convenient shared helper lands here, the module
  grows a dependency on something else, and the foundation layer stops being a
  leaf.
- **The premature type.** A struct is published before two components actually
  need the same shape, and the first consumer that needs to change it is blocked
  by the other twenty.

Section 12.1 fixes the vocabulary the intelligence graph needs: nodes carry a
stable qualified ID, a kind, a schema version, a source span, a module version and
a revision; edges carry evidence and a confidence category. Section 12.3 fixes
the diagnostic shape: schema version, code, severity, symbol, location, related
entries, suggestions and revision. Both are shared by definition — a diagnostic
one component emits is read by `intelligence`, an editor and a CLI; an
identifier one component mints is compared by another.

This ADR decides what v0.1.0 publishes, and the rule a future addition has to
pass.

## Decision

### 1. One package, four vocabularies

The module publishes a single root package, `contracts`, containing four
independent groups: identifiers, schema versions, diagnostics and capability
manifests. The groups share nothing but `contracts.SchemaVersion`, and each one
is small enough to read in one sitting.

The package name is `contracts`, which is not a standard-library package name.
Checked against the installed toolchain:

```console
$ go version
go version go1.27.4 darwin/arm64
$ go list std | grep -Ex 'contracts|id|schema|diagnostic|capability'
$ echo $?
1
```

The grep matches nothing, so importing the package never shadows a standard
library name at a call site.

### 2. The admission test

A type or function enters this package only when all four hold:

1. At least two components need the same shape, not merely a similar one.
2. The shape is stable enough that a breaking change would be a version bump,
   not an edit in the same week.
3. It carries no behaviour beyond validation and formatting. Parsing, yes.
   Database access, HTTP, templating, logging: no.
4. It adds no import outside the standard library.

An interface fails test 1 almost always: an interface belongs beside its
consumer, which is where the implementation is injected. `contracts` publishes
concrete value types, not contracts in the interface sense. The name refers to
the vocabulary, not to Go `interface` declarations.

### 3. API sketch for v0.1.0

Every exported type, constructor and query method of v0.1.0 appears below. The
`MarshalJSON` and `UnmarshalJSON` methods implement the wire form in §4 and are
not repeated here. The sketch is the specification for the vocabulary wave; the
older compile probe in `internal/probe` is a historical snapshot that predates
this sketch and is retained only as milestone evidence (see the amendment).

```go
package contracts

import "errors"

// ErrInvalid is wrapped by every value that fails validation.
var ErrInvalid = errors.New("contracts: invalid value")

// --- Identifiers ---------------------------------------------------------

type QualifiedID struct {
	Namespace string
	Name      string
}

func NewQualifiedID(namespace, name string) (QualifiedID, error)
func ParseQualifiedID(s string) (QualifiedID, error)

func (id QualifiedID) String() string
func (id QualifiedID) IsZero() bool
func (id QualifiedID) Compare(other QualifiedID) int
func (id QualifiedID) Validate() error

// --- Source spans --------------------------------------------------------

type SourceSpan struct {
	File        string
	StartLine   uint32
	StartColumn uint32
	EndLine     uint32
	EndColumn   uint32
}

func (s SourceSpan) IsZero() bool
func (s SourceSpan) Validate() error

// --- Revisions -----------------------------------------------------------

type Revision string

func (r Revision) IsZero() bool
func (r Revision) String() string

// --- Schema versions -----------------------------------------------------

type SchemaVersion struct {
	Major uint32
	Minor uint32
	Patch uint32
}

func ParseSchemaVersion(s string) (SchemaVersion, error)

func (v SchemaVersion) String() string
func (v SchemaVersion) Compare(other SchemaVersion) int
func (v SchemaVersion) Accepts(producer SchemaVersion) bool
func (v SchemaVersion) IsZero() bool
func (v SchemaVersion) Validate() error

// --- Severity ------------------------------------------------------------

type Severity uint8

const (
	SeverityInfo Severity = iota + 1
	SeverityWarning
	SeverityError
)

func ParseSeverity(s string) (Severity, error)
func (s Severity) String() string

// --- Diagnostics ---------------------------------------------------------

type Location struct {
	File   string
	Line   uint32
	Column uint32
}

func (l Location) IsZero() bool
func (l Location) Validate() error

type Related struct {
	Symbol  string
	Message string
}

type Suggestion struct {
	Action string
	Symbol string
}

type Diagnostic struct {
	SchemaVersion SchemaVersion
	Code          string
	Severity      Severity
	Symbol        string
	Location      Location
	Related       []Related
	Suggestions   []Suggestion
	Revision      Revision
}

func (d Diagnostic) Validate() error

type Diagnostics []Diagnostic

func (ds Diagnostics) HasErrors() bool
func (ds Diagnostics) Err() error

// --- Capability manifests ------------------------------------------------

type Capability struct {
	ID          QualifiedID
	Description string
	Path        string
}

func (c Capability) Validate() error

type Manifest struct {
	Component     string
	SchemaVersion SchemaVersion
	Capabilities  []Capability
}

func (m Manifest) Validate() error
func (m Manifest) Has(id QualifiedID) bool

// --- Diagnostic codes ----------------------------------------------------

type CodeRegistry struct {
	// contains filtered or unexported fields
}

func NewCodeRegistry(codes ...string) (*CodeRegistry, error)
func (r *CodeRegistry) Register(code string) error
func (r *CodeRegistry) Has(code string) bool

// --- Errors --------------------------------------------------------------

type ValidationError struct {
	Field   string
	Problem string
}

func (e *ValidationError) Error() string
func (e *ValidationError) Unwrap() error

type ErrorList struct {
	Diagnostics Diagnostics
}

func (e *ErrorList) Error() string
```

### 4. Semantics the sketch does not carry

**Identifiers.** `QualifiedID.String` is `namespace + "/" + name`.
`ParseQualifiedID` is its inverse and rejects a string with no separator, an
empty namespace or an empty name. A namespace and a name each match
`[a-z0-9]([a-z0-9._-]*[a-z0-9])?` and are at most 128 bytes, so an ID is a
stable, lowercase, copyable key. `Validate` applies the same rule to a hand-built
value; `IsZero` reports the zero value. `Compare` total-orders by namespace, then
name, so two components sorting the same values get the same order regardless of
input order. The name is `QualifiedID`, not `ID`, because the qualification is the
part the contract exists to fix.

**Source spans.** §12.1 says every graph node carries a source span, so
`SourceSpan` names a file and a one-based start and end region. A zero span is
legal: partial analysis reports what it knows. A named file needs a start line. A
zero end line or a zero column means that side is unknown, and an end before its
start is rejected. `SourceSpan` is not `Location`: a location is the point a
diagnostic points at, and a span is the region a node came from. They stay
separate types because one is not a substitute for the other.

**Revisions.** A `Revision` is an opaque string, usually a content hash. The
package stores and compares it; it never parses it. The empty revision means
unknown.

**Schema versions.** `String` renders `major.minor.patch` in decimal.
`Compare` returns -1, 0 or 1 and total-orders versions by major, then minor,
then patch. `Accepts(producer)` answers one question: can a reader speaking this
version read data written by `producer`? It is true when the major versions match
and the producer's minor is not newer. A newer minor adds fields a reader may
ignore; a newer major may not. The reader is the receiver, so the direction is
never ambiguous. `IsZero` reports `0.0.0`, which is not a valid published
version, and `Validate` rejects it.

**Severity.** Three levels, ordered: info, warning, error. `ParseSeverity` accepts
exactly the lower-case names `String` renders. There is no fatal level: a fatal
condition is an error that stopped the operation, and the caller already knows
that.

**Diagnostics.** `Diagnostic` mirrors the §12.3 JSON. `Validate` requires a
non-zero `SchemaVersion`, a non-empty `Code` matching `[A-Z][A-Z0-9_]*`, a known
`Severity`, and non-empty `Symbol`, plus non-empty `Symbol`/`Message` and
`Action`/`Symbol` fields on each related entry and suggestion. A zero `Location`
is legal: partial analysis reports what it knows. `Revision` is opaque and may be
empty. `Diagnostics.HasErrors` is true when any entry is `SeverityError`.
`Diagnostics.Err` returns nil when there is none, otherwise an `*ErrorList`.

**Diagnostic codes.** A `CodeRegistry` is a value a caller builds once and passes
to the code that emits diagnostics. `Register` validates the code shape and
rejects a code already present, and `NewCodeRegistry` fails on the first
duplicate, so a second meaning for a code is a startup error rather than a
diagnostic whose meaning depends on who emitted it. The registry is not a global:
the package still has no `init` and no package-level mutable state.

**Capability manifests.** A manifest names a component, the version of this
vocabulary it speaks, and the capabilities it declares. `Component` follows the
identifier-name rule. `Validate` rejects a duplicate capability ID, an empty
description, a zero schema version and a path that can leave the bundle root.
`Has` reports membership by ID. A capability's optional `Path` is relative to the
bundle root: absolute paths, Windows volume names, backslashes and a cleaned path
that starts with `..` are rejected. The check is lexical by design; it stops a
manifest from naming a file outside its bundle, and it does not claim to resolve
symlinks.

**Wire form.** The value types have one canonical `encoding/json/v2` form,
pinned by golden files so a later change to a field name or order is visible as a
test failure.

| Type | JSON |
|---|---|
| `QualifiedID` | the canonical `namespace/name` string; the empty string is the zero value |
| `SourceSpan` | an object with `file`, `start_line`, `start_column`, `end_line`, `end_column` |
| `Revision` | a string |
| `SchemaVersion` | a JSON number when minor and patch are zero, otherwise a quoted `major.minor.patch` string; the decoder accepts both |
| `Severity` | the lower-case name |
| `Diagnostic` | the §12.3 object, in §12.3 field order |
| `Manifest` | an object with `component`, `schema_version`, `capabilities` |

The number form for a major-only `SchemaVersion` is not a compromise: §12.3
writes `"schema_version": 1`, and a decoder that only accepted a string could not
read the specification's own example. The string form keeps all three fields
when a schema publishes a minor or patch, so both forms round trip without loss.


### 5. Error model

No function panics on input. Every parser returns `(value, error)`. A value that
fails validation returns a `*ValidationError` whose `Field` names the offending
part (`"id.namespace"`, `"schema_version"`, `"diagnostics[2].code"`) and whose
`Problem` states the rule. `Unwrap` returns `ErrInvalid`, so a caller can test
`errors.Is(err, contracts.ErrInvalid)` without matching strings.

`ErrorList` is the batch form: one error carrying many diagnostics, returned by
`Diagnostics.Err` and usable with `errors.As`. Its `Error` string names the count
and the first failing code, not the whole list, so a log line stays one line.

Validation errors describe a malformed value. A value that is well formed but
wrong for the caller (an id the registry does not hold, a capability the component
lacks) is the caller's error to define; this package does not invent an error
taxonomy for other people's domains.

### 6. Allowed ecosystem dependencies

None, matching the specification §2 row for `contracts`:

| Component | Allowed direct ecosystem dependencies |
|---|---|
| `contracts` | none |

The package imports only the standard library: `encoding/json/v2`, `errors`,
`fmt`, `path`, `strconv` and `strings`. It has no optional adapter, publishes no
nested module, and nothing in the ecosystem may import the distribution on its
behalf. A change that adds a non-standard import fails review and is a breaking
change to the foundation layer.

### 7. Descriptor node kinds exported to the intelligence graph

None. `contracts` ships no analyzer and registers no custom node or edge kind, so
it contributes nothing to §12.1's graph contract beyond ordinary Go symbols that
the Go extractor already reports as `type`, `func` and `method` nodes. The value
types in this package are consumed by other components' analyzers as plain
symbols; there is no descriptor vocabulary for `intelligence` to learn here.

### 8. Milestone and compatibility

v0.1.0 lands in M1, together with the foundation packages that import it. The
vocabulary wave implements the sketch in three local commits: identifiers and
versions, diagnostics and codes, then capability manifests. The first tagged
release publishes exactly the identifiers above. A subsequent minor version may
add identifiers and fields; a removal or a signature change is a major version.

## Non-goals

- **Interfaces as dependency inversion.** Consumer-owned interfaces stay in the
  consumer. Publishing an interface here would put the contract in the wrong
  layer and make twenty-one implementations depend on one abstraction before any
  of them exist.
- **An error taxonomy for other domains.** `ErrInvalid` covers malformed values
  in this package. Domain errors belong to the component that owns the domain.
- **Serialization beyond the vocabulary.** The value types have one canonical
  JSON v2 form because diagnostics and graph snapshots cross a process boundary,
  and golden files pin it. There is no schema generator, no YAML form, no
  reflection codec and no additional encoder; a consumer that needs a different
  presentation maps the value itself.
- **Runtime discovery.** No global registry, no package-level mutable state and no
  `init`. A capability manifest and a `CodeRegistry` are values a caller builds
  and passes in.
- **The graph contract.** Node kinds, edges and confidence categories stay in
  `intelligence`; this package only provides the identifier and version values
  they are built from.

## Consequences

The module stays a leaf: `go list -m all` reports only the module itself. Adding
a dependency to it becomes a visible architectural event rather than a quiet
import.

Because the API is small, a consumer that needs a shape not listed here has to
argue for it under the admission test. That is slower than adding a field, and it
is the point: the alternative is twenty-one consumers coupled to an
accretion.

The compile probe in `internal/probe` is retained, not deleted. Two milestone
records run `go -C ../contracts test ./internal/probe/...` as gate evidence, and
deleting it would invalidate published evidence that this repository cannot
rewrite. It now compiles the original sketch rather than the amended one; the
retained package is a historical snapshot, and the real package in the module
root is the contract. The duplication is recorded here so a reader does not
mistake the probe for the shipped surface.

## Amendment (2026-12-02): the implemented vocabulary

The accepted sketch above did not survive contact with its consumers and with
§12.3, so the vocabulary wave amended it. The differences are deliberate:

- **`ID` became `QualifiedID`.** Two consumers asked for
  `contracts.QualifiedID` by name, and the qualification is the part of the type
  the contract exists to fix. The constructors follow the type:
  `NewQualifiedID` and `ParseQualifiedID`.
- **`SourceSpan` and `Revision` were added.** §12.1 says every node carries a
  source span and a revision; the sketch had neither for the graph. `Location`
  stays for §12.3 diagnostics. A span is a region; a location is a point.
- **`Suggestion.Target` became `Suggestion.Symbol`.** §12.3 spells the field
  `"symbol"`, and a diagnostic that could not read the specification's own JSON
  would be a contradiction. `Diagnostic.Revision` is the named `Revision` type,
  not a bare string.
- **`CapabilityManifest` became `Manifest`, and `Capability` gained `Path`.**
  The shorter name matches the consumer-facing noun. `Path` is what the bundle
  root rule validates, so the rule has a field to apply to.
- **`SchemaVersion` gained `Validate`, and its wire form is a number for a
  major-only version.** §12.3 writes `"schema_version": 1`; a string-only decoder
  would reject the example. A quoted `major.minor.patch` string carries a version
  that publishes a minor or patch, so both forms round trip without loss.
- **A `CodeRegistry` was added.** A shared diagnostic code that means two things
  is the failure the registry exists to make loud, and registration is the only
  point where a duplicate can be rejected cheaply.
- **JSON v2 encoding was added.** The earlier non-goal deferred serialization;
  the diagnostics and graph payloads cross a process boundary now, and a golden
  file is the cheapest way to make a wire change visible. The non-goal now scopes
  the codec to the vocabulary's one JSON form.

## Amendment (2026-12-02): the conformance package

v0.1.0 also publishes a second package, `conformance`, which is not part of the
root vocabulary. It holds three checks — `QualifiedID`, `Diagnostic` and
`Manifest` — that validate a value, encode it to the canonical JSON v2 form,
decode it and compare both the decoded value and its encoding. A component that
emits these values calls the checks from its own tests, so a wire change fails
in the component that made it instead of in the component that reads the value
next.

The admission test in §2 governs the root package. `conformance` is a testing
aid beside it: it declares no vocabulary of its own, holds no state, imports
only the standard library and this module, and removing it would break only the
tests that import it. The claim in §3 that the sketch is the whole v0.1.0
surface therefore applies to the root package only; the package is recorded here
so the published surface has no unrecorded entry.

## Specification examples

The specification gives this component no Go sample: the only code in §2, §12.1
and §12.3 is a table, a Mermaid diagram and the JSON diagnostic in §12.3. That
JSON is pinned as `testdata/diagnostics/di_unresolved_dependency.json`; the
diagnostic test decodes it, validates it, re-encodes it and compares the result
to the specification's value. If a later revision of the specification adds a Go
sample, it is compiled in `internal/probe` or amended here in the same change.

## Validation

```console
$ test -s docs/adr/0001-public-contract.md
$ go vet ./...
$ go test -race ./...
$ xdrun ci
```

The first command is the plan's check that this record is not empty. The second
and third pass for the module root and for the retained probe. `xdrun ci` runs the
whole gate, including the strict documentation build that this page is part of.
