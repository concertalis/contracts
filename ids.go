package contracts

import (
	"encoding/json/v2"
	"errors"
	"strconv"
	"strings"
)

// ErrInvalid is wrapped by every value that fails validation.
var ErrInvalid = errors.New("contracts: invalid value")

// --- Identifiers ---------------------------------------------------------

// QualifiedID is a stable, qualified identifier: a namespace and a name.
//
// Its canonical form is namespace + "/" + name. Both parts match
// [a-z0-9]([a-z0-9._-]*[a-z0-9])? and are at most 128 bytes, so the value is a
// lowercase, copyable key that two components can compare without a registry.
type QualifiedID struct {
	Namespace string
	Name      string
}

// NewQualifiedID builds an identifier and validates both parts.
func NewQualifiedID(namespace, name string) (QualifiedID, error) {
	id := QualifiedID{Namespace: namespace, Name: name}
	if err := id.Validate(); err != nil {
		return QualifiedID{}, err
	}
	return id, nil
}

// ParseQualifiedID reads the canonical namespace/name form.
func ParseQualifiedID(s string) (QualifiedID, error) {
	namespace, name, ok := strings.Cut(s, "/")
	if !ok {
		return QualifiedID{}, invalid("id", "missing namespace separator")
	}
	return NewQualifiedID(namespace, name)
}

// String renders the canonical namespace/name form.
func (id QualifiedID) String() string {
	return id.Namespace + "/" + id.Name
}

// IsZero reports the zero value, which names nothing.
func (id QualifiedID) IsZero() bool {
	return id.Namespace == "" && id.Name == ""
}

// Compare total-orders identifiers by namespace, then name. It returns -1, 0
// or 1.
func (id QualifiedID) Compare(other QualifiedID) int {
	if c := strings.Compare(id.Namespace, other.Namespace); c != 0 {
		return c
	}
	return strings.Compare(id.Name, other.Name)
}

// Validate applies the identifier rule to the receiver.
func (id QualifiedID) Validate() error {
	if !validPart(id.Namespace) {
		return invalid("id.namespace", "want [a-z0-9]([a-z0-9._-]*[a-z0-9])?, at most 128 bytes")
	}
	if !validPart(id.Name) {
		return invalid("id.name", "want [a-z0-9]([a-z0-9._-]*[a-z0-9])?, at most 128 bytes")
	}
	return nil
}

// MarshalJSON writes the canonical string form. The zero identifier is written
// as the empty string so it round trips.
func (id QualifiedID) MarshalJSON() ([]byte, error) {
	if id.IsZero() {
		return json.Marshal("")
	}
	if err := id.Validate(); err != nil {
		return nil, err
	}
	return json.Marshal(id.String())
}

// UnmarshalJSON reads the canonical string form. The empty string is the zero
// identifier.
func (id *QualifiedID) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	if s == "" {
		*id = QualifiedID{}
		return nil
	}
	parsed, err := ParseQualifiedID(s)
	if err != nil {
		return err
	}
	*id = parsed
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

// --- Source spans --------------------------------------------------------

// SourceSpan names a region of a source file. A zero span means the region is
// unknown, which partial analysis is allowed to report.
//
// Lines and columns are one-based. A zero column or a zero end line means that
// side of the region is unknown; a start line is required once a file is named.
type SourceSpan struct {
	File        string `json:"file"`
	StartLine   uint32 `json:"start_line"`
	StartColumn uint32 `json:"start_column"`
	EndLine     uint32 `json:"end_line"`
	EndColumn   uint32 `json:"end_column"`
}

// IsZero reports a wholly empty span.
func (s SourceSpan) IsZero() bool {
	return s.File == "" && s.StartLine == 0 && s.StartColumn == 0 &&
		s.EndLine == 0 && s.EndColumn == 0
}

// Validate accepts the zero span or a named file with a coherent region.
func (s SourceSpan) Validate() error {
	if s.File == "" {
		if s.IsZero() {
			return nil
		}
		return invalid("source_span", "positions need a file")
	}
	if s.StartLine == 0 {
		return invalid("source_span.start_line", "want a line of at least 1 when a file is named")
	}
	if s.EndLine == 0 {
		if s.EndColumn != 0 {
			return invalid("source_span.end_column", "needs an end line")
		}
		return nil
	}
	if s.EndLine < s.StartLine {
		return invalid("source_span.end_line", "want an end line at or after the start line")
	}
	if s.EndLine == s.StartLine && s.StartColumn != 0 && s.EndColumn != 0 &&
		s.EndColumn < s.StartColumn {
		return invalid("source_span.end_column", "want an end column at or after the start column")
	}
	return nil
}

// --- Revisions -----------------------------------------------------------

// Revision is an opaque content revision. It is usually a content hash; the
// package never interprets it, and the empty revision means unknown.
type Revision string

// IsZero reports the empty revision.
func (r Revision) IsZero() bool { return r == "" }

// String renders the raw revision.
func (r Revision) String() string { return string(r) }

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
		return SchemaVersion{}, invalid("schema_version", "want major.minor.patch")
	}
	var numbers [3]uint32
	for i, part := range parts {
		if part == "" {
			return SchemaVersion{}, invalid("schema_version", "empty component in major.minor.patch")
		}
		n, err := strconv.ParseUint(part, 10, 32)
		if err != nil {
			return SchemaVersion{}, invalid("schema_version", "not a decimal number: "+part)
		}
		numbers[i] = uint32(n)
	}
	return SchemaVersion{Major: numbers[0], Minor: numbers[1], Patch: numbers[2]}, nil
}

// MarshalJSON writes the wire form: a JSON number when the version names only a
// major (minor and patch are zero), otherwise a quoted major.minor.patch
// string. The reader accepts both forms.
//
// The number form exists because specification section 12.3 writes
// "schema_version": 1. The full form is a string so all three fields survive a
// round trip.
func (v SchemaVersion) MarshalJSON() ([]byte, error) {
	if v.Minor == 0 && v.Patch == 0 {
		return []byte(strconv.FormatUint(uint64(v.Major), 10)), nil
	}
	return json.Marshal(v.String())
}

// UnmarshalJSON reads either wire form.
func (v *SchemaVersion) UnmarshalJSON(data []byte) error {
	s := strings.TrimSpace(string(data))
	if s == "null" {
		*v = SchemaVersion{}
		return nil
	}
	if strings.HasPrefix(s, `"`) {
		var text string
		if err := json.Unmarshal(data, &text); err != nil {
			return err
		}
		parsed, err := ParseSchemaVersion(text)
		if err != nil {
			return err
		}
		*v = parsed
		return nil
	}
	major, err := strconv.ParseUint(s, 10, 32)
	if err != nil {
		return invalid("schema_version", "want a major number or a major.minor.patch string")
	}
	*v = SchemaVersion{Major: uint32(major)}
	return nil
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

// Validate rejects the zero version. Every non-zero major.minor.patch value is
// well formed.
func (v SchemaVersion) Validate() error {
	if v.IsZero() {
		return invalid("schema_version", "want a non-zero version")
	}
	return nil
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

func invalid(field, problem string) *ValidationError {
	return &ValidationError{Field: field, Problem: problem}
}
