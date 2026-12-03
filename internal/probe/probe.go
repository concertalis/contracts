// Package probe holds a compiling translation of the v0.1.0 API sketch in
// docs/adr/0001-public-contract.md. It exists so the proposed signatures are
// checked by the toolchain before the real package is written; it is not the
// library and it is deleted when the library lands.
package probe

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// ErrInvalid is wrapped by every value that fails validation.
var ErrInvalid = errors.New("contracts: invalid value")

// --- Identifiers ---------------------------------------------------------

// ID is a stable, qualified identifier: a namespace and a name.
type ID struct {
	Namespace string
	Name      string
}

// NewID builds an identifier and validates both parts.
func NewID(namespace, name string) (ID, error) {
	id := ID{Namespace: namespace, Name: name}
	if err := id.Validate(); err != nil {
		return ID{}, err
	}
	return id, nil
}

// ParseID reads the canonical namespace/name form.
func ParseID(s string) (ID, error) {
	namespace, name, ok := strings.Cut(s, "/")
	if !ok {
		return ID{}, &ValidationError{Field: "id", Problem: "missing namespace separator"}
	}
	return NewID(namespace, name)
}

// String renders the canonical namespace/name form.
func (id ID) String() string {
	return id.Namespace + "/" + id.Name
}

// IsZero reports the zero value, which names nothing.
func (id ID) IsZero() bool {
	return id.Namespace == "" && id.Name == ""
}

// Validate applies the identifier rule to the receiver.
func (id ID) Validate() error {
	if !validPart(id.Namespace) {
		return &ValidationError{Field: "id.namespace", Problem: "want [a-z0-9]([a-z0-9._-]*[a-z0-9])?, at most 128 bytes"}
	}
	if !validPart(id.Name) {
		return &ValidationError{Field: "id.name", Problem: "want [a-z0-9]([a-z0-9._-]*[a-z0-9])?, at most 128 bytes"}
	}
	return nil
}

// validPart reports whether s matches [a-z0-9]([a-z0-9._-]*[a-z0-9])? and is at
// most 128 bytes long.
func validPart(s string) bool {
	if s == "" || len(s) > 128 {
		return false
	}
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c >= 'a' && c <= 'z', c >= '0' && c <= '9':
		case c == '.' || c == '-' || c == '_':
			if i == 0 || i == len(s)-1 {
				return false
			}
		default:
			return false
		}
	}
	return true
}

// --- Schema versions -----------------------------------------------------

// SchemaVersion is a major.minor.patch version of a shared schema.
type SchemaVersion struct {
	Major uint32
	Minor uint32
	Patch uint32
}

// ParseSchemaVersion reads the major.minor.patch form.
func ParseSchemaVersion(s string) (SchemaVersion, error) {
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return SchemaVersion{}, &ValidationError{Field: "schema_version", Problem: "want major.minor.patch"}
	}
	var numbers [3]uint32
	for i, part := range parts {
		if part == "" {
			return SchemaVersion{}, &ValidationError{Field: "schema_version", Problem: "empty component in major.minor.patch"}
		}
		n, err := strconv.ParseUint(part, 10, 32)
		if err != nil {
			return SchemaVersion{}, &ValidationError{Field: "schema_version", Problem: "not a decimal number: " + part}
		}
		numbers[i] = uint32(n)
	}
	return SchemaVersion{Major: numbers[0], Minor: numbers[1], Patch: numbers[2]}, nil
}

// String renders major.minor.patch in decimal.
func (v SchemaVersion) String() string {
	return strconv.FormatUint(uint64(v.Major), 10) + "." +
		strconv.FormatUint(uint64(v.Minor), 10) + "." +
		strconv.FormatUint(uint64(v.Patch), 10)
}

// Compare returns -1, 0 or 1 by major, then minor, then patch.
func (v SchemaVersion) Compare(other SchemaVersion) int {
	switch {
	case v.Major != other.Major:
		return compareUint32(v.Major, other.Major)
	case v.Minor != other.Minor:
		return compareUint32(v.Minor, other.Minor)
	default:
		return compareUint32(v.Patch, other.Patch)
	}
}

// Accepts reports whether a reader at v can read data written by producer: the
// majors match and the producer's minor is not newer.
func (v SchemaVersion) Accepts(producer SchemaVersion) bool {
	return v.Major == producer.Major && producer.Minor <= v.Minor
}

// IsZero reports 0.0.0, which is not a published version.
func (v SchemaVersion) IsZero() bool {
	return v.Major == 0 && v.Minor == 0 && v.Patch == 0
}

func compareUint32(a, b uint32) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	default:
		return 0
	}
}

// --- Severity ------------------------------------------------------------

// Severity orders a diagnostic from least to most serious.
type Severity uint8

// The three severity levels, ordered.
const (
	SeverityInfo Severity = iota + 1
	SeverityWarning
	SeverityError
)

// ParseSeverity reads the lower-case name String renders.
func ParseSeverity(s string) (Severity, error) {
	switch s {
	case "info":
		return SeverityInfo, nil
	case "warning":
		return SeverityWarning, nil
	case "error":
		return SeverityError, nil
	default:
		return 0, &ValidationError{Field: "severity", Problem: "want info, warning or error"}
	}
}

// String renders the lower-case name.
func (s Severity) String() string {
	switch s {
	case SeverityInfo:
		return "info"
	case SeverityWarning:
		return "warning"
	case SeverityError:
		return "error"
	default:
		return "invalid"
	}
}

// --- Diagnostics ---------------------------------------------------------

// Location is a source span. A zero Location means the span is unknown.
type Location struct {
	File   string
	Line   uint32
	Column uint32
}

// IsZero reports a wholly empty location.
func (l Location) IsZero() bool {
	return l.File == "" && l.Line == 0 && l.Column == 0
}

// Validate accepts an empty location or a file with a line of at least one.
func (l Location) Validate() error {
	if l.File == "" {
		if l.Line != 0 || l.Column != 0 {
			return &ValidationError{Field: "location", Problem: "line and column need a file"}
		}
		return nil
	}
	if l.Line == 0 {
		return &ValidationError{Field: "location.line", Problem: "want a line of at least 1 when a file is named"}
	}
	return nil
}

// Related is a secondary symbol a diagnostic points at.
type Related struct {
	Symbol  string
	Message string
}

// Suggestion is a candidate action. It is never applied automatically.
type Suggestion struct {
	Action string
	Target string
}

// Diagnostic is the shared problem report of specification section 12.3.
//
// The field order mirrors the example so a reader can compare the two; the
// type is not serialised, so layout is not a goal.
//
//nolint:govet // fieldalignment
type Diagnostic struct {
	SchemaVersion SchemaVersion
	Code          string
	Severity      Severity
	Symbol        string
	Location      Location
	Related       []Related
	Suggestions   []Suggestion
	Revision      string
}

// Validate applies the diagnostic rule to the receiver.
func (d Diagnostic) Validate() error {
	if d.SchemaVersion.IsZero() {
		return &ValidationError{Field: "diagnostic.schema_version", Problem: "want a non-zero version"}
	}
	if !validCode(d.Code) {
		return &ValidationError{Field: "diagnostic.code", Problem: "want [A-Z][A-Z0-9_]*"}
	}
	if d.Severity < SeverityInfo || d.Severity > SeverityError {
		return &ValidationError{Field: "diagnostic.severity", Problem: "unknown severity"}
	}
	if d.Symbol == "" {
		return &ValidationError{Field: "diagnostic.symbol", Problem: "want a symbol name"}
	}
	if err := d.Location.Validate(); err != nil {
		return err
	}
	for i, related := range d.Related {
		if related.Symbol == "" || related.Message == "" {
			return &ValidationError{Field: "diagnostic.related[" + strconv.Itoa(i) + "]", Problem: "want a symbol and a message"}
		}
	}
	for i, suggestion := range d.Suggestions {
		if suggestion.Action == "" || suggestion.Target == "" {
			return &ValidationError{Field: "diagnostic.suggestions[" + strconv.Itoa(i) + "]", Problem: "want an action and a target"}
		}
	}
	return nil
}

// validCode reports whether s matches [A-Z][A-Z0-9_]*.
func validCode(s string) bool {
	if s == "" || s[0] < 'A' || s[0] > 'Z' {
		return false
	}
	for i := 1; i < len(s); i++ {
		switch c := s[i]; {
		case c >= 'A' && c <= 'Z', c >= '0' && c <= '9', c == '_':
		default:
			return false
		}
	}
	return true
}

// Diagnostics is a batch of diagnostics.
type Diagnostics []Diagnostic

// HasErrors reports whether any entry is a severity error.
func (ds Diagnostics) HasErrors() bool {
	for _, d := range ds {
		if d.Severity == SeverityError {
			return true
		}
	}
	return false
}

// Err returns nil when no entry is an error, otherwise an ErrorList.
func (ds Diagnostics) Err() error {
	if !ds.HasErrors() {
		return nil
	}
	return &ErrorList{Diagnostics: ds}
}

// --- Capability manifests ------------------------------------------------

// Capability is one declared ability of a component.
type Capability struct {
	ID          ID
	Description string
}

// CapabilityManifest declares what a component can do.
//
// Component, version, capabilities reads in the order a manifest is written;
// this is a declaration, not a hot path.
//
//nolint:govet // fieldalignment
type CapabilityManifest struct {
	Component     string
	SchemaVersion SchemaVersion
	Capabilities  []Capability
}

// Validate applies the manifest rule to the receiver.
func (m CapabilityManifest) Validate() error {
	if !validPart(m.Component) {
		return &ValidationError{Field: "manifest.component", Problem: "want a component name"}
	}
	if m.SchemaVersion.IsZero() {
		return &ValidationError{Field: "manifest.schema_version", Problem: "want a non-zero version"}
	}
	seen := make(map[ID]struct{}, len(m.Capabilities))
	for i, capability := range m.Capabilities {
		if err := capability.ID.Validate(); err != nil {
			return &ValidationError{Field: "manifest.capabilities[" + strconv.Itoa(i) + "].id", Problem: "invalid capability id"}
		}
		if capability.Description == "" {
			return &ValidationError{Field: "manifest.capabilities[" + strconv.Itoa(i) + "].description", Problem: "want a description"}
		}
		if _, ok := seen[capability.ID]; ok {
			return &ValidationError{Field: "manifest.capabilities[" + strconv.Itoa(i) + "]", Problem: "duplicate capability id"}
		}
		seen[capability.ID] = struct{}{}
	}
	return nil
}

// Has reports whether the manifest declares the capability.
func (m CapabilityManifest) Has(id ID) bool {
	for _, capability := range m.Capabilities {
		if capability.ID == id {
			return true
		}
	}
	return false
}

// --- Errors --------------------------------------------------------------

// ValidationError names the field that broke a rule and the rule it broke.
type ValidationError struct {
	Field   string
	Problem string
}

// Error renders one line.
func (e *ValidationError) Error() string {
	return "contracts: " + e.Field + ": " + e.Problem
}

// Unwrap exposes ErrInvalid to errors.Is.
func (e *ValidationError) Unwrap() error {
	return ErrInvalid
}

// ErrorList carries a batch of diagnostics, at least one of them an error.
type ErrorList struct {
	Diagnostics Diagnostics
}

// Error renders the count and the first failing code on one line.
func (e *ErrorList) Error() string {
	count := 0
	first := ""
	for _, d := range e.Diagnostics {
		if d.Severity != SeverityError {
			continue
		}
		count++
		if first == "" {
			first = d.Code
			if !d.Location.IsZero() {
				first += " at " + d.Location.File
			}
		}
	}
	return fmt.Sprintf("%d diagnostic errors: %s", count, first)
}
