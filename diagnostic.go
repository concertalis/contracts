package contracts

import (
	"encoding/json/v2"
	"fmt"
	"strconv"
)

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
		return 0, invalid("severity", "want info, warning or error")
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

// MarshalJSON writes the lower-case name.
func (s Severity) MarshalJSON() ([]byte, error) {
	switch s {
	case SeverityInfo, SeverityWarning, SeverityError:
		return json.Marshal(s.String())
	default:
		return nil, invalid("severity", "unknown severity")
	}
}

// UnmarshalJSON reads the lower-case name.
func (s *Severity) UnmarshalJSON(data []byte) error {
	var text string
	if err := json.Unmarshal(data, &text); err != nil {
		return err
	}
	parsed, err := ParseSeverity(text)
	if err != nil {
		return err
	}
	*s = parsed
	return nil
}

// --- Diagnostics ---------------------------------------------------------

// Location is the position of a diagnostic. A zero Location means the position
// is unknown, which partial analysis is allowed to report.
type Location struct {
	File   string `json:"file"`
	Line   uint32 `json:"line"`
	Column uint32 `json:"column"`
}

// IsZero reports a wholly empty location.
func (l Location) IsZero() bool {
	return l.File == "" && l.Line == 0 && l.Column == 0
}

// Validate accepts an empty location or a file with a line of at least one.
func (l Location) Validate() error {
	if l.File == "" {
		if l.Line != 0 || l.Column != 0 {
			return invalid("location", "line and column need a file")
		}
		return nil
	}
	if l.Line == 0 {
		return invalid("location.line", "want a line of at least 1 when a file is named")
	}
	return nil
}

// Related is a secondary symbol a diagnostic points at.
type Related struct {
	Symbol  string `json:"symbol"`
	Message string `json:"message"`
}

// Suggestion is a candidate action. It is never applied automatically.
type Suggestion struct {
	Action string `json:"action"`
	Symbol string `json:"symbol"`
}

// Diagnostic is the shared problem report of specification section 12.3.
//
// The field order mirrors the example so the encoded value reads the same way.
//
//nolint:govet // fieldalignment: the wire order is the contract
type Diagnostic struct {
	SchemaVersion SchemaVersion `json:"schema_version"`
	Code          string        `json:"code"`
	Severity      Severity      `json:"severity"`
	Symbol        string        `json:"symbol"`
	Location      Location      `json:"location"`
	Related       []Related     `json:"related"`
	Suggestions   []Suggestion  `json:"suggestions"`
	Revision      Revision      `json:"revision"`
}

// Validate applies the diagnostic rule to the receiver.
func (d Diagnostic) Validate() error {
	if err := d.SchemaVersion.Validate(); err != nil {
		return invalid("diagnostic.schema_version", "want a non-zero version")
	}
	if !validCode(d.Code) {
		return invalid("diagnostic.code", "want [A-Z][A-Z0-9_]*")
	}
	if d.Severity < SeverityInfo || d.Severity > SeverityError {
		return invalid("diagnostic.severity", "unknown severity")
	}
	if d.Symbol == "" {
		return invalid("diagnostic.symbol", "want a symbol name")
	}
	if err := d.Location.Validate(); err != nil {
		return err
	}
	for i, related := range d.Related {
		if related.Symbol == "" || related.Message == "" {
			return invalid("diagnostic.related["+strconv.Itoa(i)+"]", "want a symbol and a message")
		}
	}
	for i, suggestion := range d.Suggestions {
		if suggestion.Action == "" || suggestion.Symbol == "" {
			return invalid("diagnostic.suggestions["+strconv.Itoa(i)+"]", "want an action and a symbol")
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

// --- Code registry -------------------------------------------------------

// CodeRegistry holds the diagnostic codes one component may emit. It refuses a
// duplicate at registration, so a second meaning for a code is a startup error
// rather than a diagnostic whose meaning depends on who emitted it.
//
// A CodeRegistry is a value a caller builds and passes in; the package holds no
// global registry.
type CodeRegistry struct {
	codes map[string]struct{}
}

// NewCodeRegistry builds a registry from the given codes. A duplicate or a
// malformed code is an error and leaves no registry behind.
func NewCodeRegistry(codes ...string) (*CodeRegistry, error) {
	registry := &CodeRegistry{}
	for _, code := range codes {
		if err := registry.Register(code); err != nil {
			return nil, err
		}
	}
	return registry, nil
}

// Register adds one code. A malformed code or one already registered is an
// error and leaves the registry unchanged.
func (r *CodeRegistry) Register(code string) error {
	if r == nil {
		return invalid("diagnostic.code", "cannot register on a nil registry")
	}
	if !validCode(code) {
		return invalid("diagnostic.code", "want [A-Z][A-Z0-9_]*")
	}
	if r.codes == nil {
		r.codes = make(map[string]struct{})
	}
	if _, ok := r.codes[code]; ok {
		return invalid("diagnostic.code", "code "+code+" is already registered")
	}
	r.codes[code] = struct{}{}
	return nil
}

// Has reports whether the code is registered.
func (r *CodeRegistry) Has(code string) bool {
	if r == nil {
		return false
	}
	_, ok := r.codes[code]
	return ok
}
