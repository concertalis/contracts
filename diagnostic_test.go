package contracts

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"os"
	"reflect"
	"testing"
)

// diagnosticGolden is the specification §12.3 example, byte for byte.
const diagnosticGolden = `{
  "schema_version": 1,
  "code": "DI_UNRESOLVED_DEPENDENCY",
  "severity": "error",
  "symbol": "app.UserService",
  "location": {"file": "internal/user/service.go", "line": 18, "column": 5},
  "related": [],
  "suggestions": [{"action": "register_service", "symbol": "NewPostgresUserRepository"}],
  "revision": "content-hash"
}`

// diagnosticCompact is the canonical encoder output for the same value.
const diagnosticCompact = `{"schema_version":1,"code":"DI_UNRESOLVED_DEPENDENCY","severity":"error","symbol":"app.UserService","location":{"file":"internal/user/service.go","line":18,"column":5},"related":[],"suggestions":[{"action":"register_service","symbol":"NewPostgresUserRepository"}],"revision":"content-hash"}`

func TestDiagnosticGolden(t *testing.T) {
	t.Parallel()

	golden, err := os.ReadFile("testdata/diagnostics/di_unresolved_dependency.json")
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if string(golden) != diagnosticGolden {
		t.Fatalf("golden file does not match the specification example")
	}

	var diagnostic Diagnostic
	if decodeErr := json.Unmarshal(golden, &diagnostic); decodeErr != nil {
		t.Fatalf("Unmarshal: %v", decodeErr)
	}
	if validateErr := diagnostic.Validate(); validateErr != nil {
		t.Fatalf("Validate: %v", validateErr)
	}

	if got, want := diagnostic.SchemaVersion, (SchemaVersion{Major: 1}); got != want {
		t.Errorf("SchemaVersion: got %v, want %v", got, want)
	}
	if got, want := diagnostic.Code, "DI_UNRESOLVED_DEPENDENCY"; got != want {
		t.Errorf("Code: got %q, want %q", got, want)
	}
	if got, want := diagnostic.Severity, SeverityError; got != want {
		t.Errorf("Severity: got %v, want %v", got, want)
	}
	if got, want := diagnostic.Symbol, "app.UserService"; got != want {
		t.Errorf("Symbol: got %q, want %q", got, want)
	}
	if got, want := diagnostic.Location, (Location{File: "internal/user/service.go", Line: 18, Column: 5}); got != want {
		t.Errorf("Location: got %v, want %v", got, want)
	}
	if len(diagnostic.Related) != 0 {
		t.Errorf("Related: got %v, want an empty slice", diagnostic.Related)
	}
	wantSuggestion := Suggestion{Action: "register_service", Symbol: "NewPostgresUserRepository"}
	if got := diagnostic.Suggestions; len(got) != 1 || got[0] != wantSuggestion {
		t.Errorf("Suggestions: got %v, want %v", got, wantSuggestion)
	}
	if got, want := diagnostic.Revision, Revision("content-hash"); got != want {
		t.Errorf("Revision: got %q, want %q", got, want)
	}

	encoded, err := json.Marshal(diagnostic)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if !bytes.Equal(encoded, []byte(diagnosticCompact)) {
		t.Fatalf("re-encoded diagnostic: got %s, want %s", encoded, diagnosticCompact)
	}

	// The specification value and the canonical encoder output are the same
	// JSON document, field for field.
	var fromGolden, fromEncoded any
	if err := json.Unmarshal(golden, &fromGolden); err != nil {
		t.Fatalf("Unmarshal golden as any: %v", err)
	}
	if err := json.Unmarshal(encoded, &fromEncoded); err != nil {
		t.Fatalf("Unmarshal encoded as any: %v", err)
	}
	if !reflect.DeepEqual(fromGolden, fromEncoded) {
		t.Errorf("re-encoded JSON differs from the specification example")
	}
}

func TestDiagnosticValidate(t *testing.T) {
	t.Parallel()

	valid := func() Diagnostic {
		return Diagnostic{
			SchemaVersion: SchemaVersion{Major: 1},
			Code:          "DI_UNRESOLVED_DEPENDENCY",
			Severity:      SeverityError,
			Symbol:        "app.UserService",
			Location:      Location{File: "internal/user/service.go", Line: 18, Column: 5},
			Related:       []Related{{Symbol: "app.Repository", Message: "declared here"}},
			Suggestions:   []Suggestion{{Action: "register_service", Symbol: "NewPostgresUserRepository"}},
			Revision:      Revision("content-hash"),
		}
	}
	if err := valid().Validate(); err != nil {
		t.Fatalf("Validate on a complete diagnostic: %v", err)
	}

	//nolint:govet // fieldalignment: the table reads the case name first
	type mutation struct {
		name   string
		mutate func(*Diagnostic)
	}
	for _, tc := range []mutation{
		{"missing schema version", func(d *Diagnostic) { d.SchemaVersion = SchemaVersion{} }},
		{"lowercase code", func(d *Diagnostic) { d.Code = "di_unresolved" }},
		{"empty code", func(d *Diagnostic) { d.Code = "" }},
		{"code starting with a digit", func(d *Diagnostic) { d.Code = "1_DI" }},
		{"unknown severity", func(d *Diagnostic) { d.Severity = 9 }},
		{"missing symbol", func(d *Diagnostic) { d.Symbol = "" }},
		{"bad location", func(d *Diagnostic) { d.Location = Location{Line: 2} }},
		{"related without a message", func(d *Diagnostic) { d.Related = []Related{{Symbol: "x"}} }},
		{"suggestion without a symbol", func(d *Diagnostic) { d.Suggestions = []Suggestion{{Action: "fix"}} }},
	} {
		d := valid()
		tc.mutate(&d)
		err := d.Validate()
		if err == nil {
			t.Errorf("%s: got nil, want an error", tc.name)
			continue
		}
		if !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: error does not wrap ErrInvalid: %v", tc.name, err)
		}
	}
}

func TestParseSeverity(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		input string
		want  Severity
	}{
		{"info", SeverityInfo},
		{"warning", SeverityWarning},
		{"error", SeverityError},
	} {
		got, err := ParseSeverity(tc.input)
		if err != nil {
			t.Fatalf("ParseSeverity(%q): %v", tc.input, err)
		}
		if got != tc.want {
			t.Errorf("ParseSeverity(%q): got %v, want %v", tc.input, got, tc.want)
		}
		if name := got.String(); name != tc.input {
			t.Errorf("String: got %q, want %q", name, tc.input)
		}
		encoded, err := json.Marshal(got)
		if err != nil {
			t.Fatalf("Marshal(%q): %v", tc.input, err)
		}
		if got, want := string(encoded), `"`+tc.input+`"`; got != want {
			t.Errorf("Marshal(%q): got %s, want %s", tc.input, got, want)
		}
	}
	if _, err := ParseSeverity("fatal"); err == nil {
		t.Error("ParseSeverity(fatal): got nil, want an error")
	}
	if _, err := ParseSeverity("Error"); err == nil {
		t.Error("ParseSeverity(Error): got nil, want an error")
	}
	if _, err := json.Marshal(Severity(9)); err == nil {
		t.Error("Marshal on an unknown severity: got nil, want an error")
	}
	var unknown Severity
	if err := json.Unmarshal([]byte(`"fatal"`), &unknown); err == nil {
		t.Error("Unmarshal(fatal): got nil, want an error")
	}
}

func TestLocation(t *testing.T) {
	t.Parallel()

	if !(Location{}).IsZero() {
		t.Error("IsZero on the zero location: got false, want true")
	}
	if err := (Location{}).Validate(); err != nil {
		t.Errorf("Validate on the zero location: %v", err)
	}
	if err := (Location{File: "a.go", Line: 3, Column: 7}).Validate(); err != nil {
		t.Errorf("Validate on a full location: %v", err)
	}
	if err := (Location{File: "a.go"}).Validate(); err == nil {
		t.Error("Validate with a file and no line: got nil, want an error")
	}
	if err := (Location{Line: 3}).Validate(); err == nil {
		t.Error("Validate with a line and no file: got nil, want an error")
	}
}

func TestDiagnostics(t *testing.T) {
	t.Parallel()

	clean := Diagnostics{{Code: "DI_OK", Severity: SeverityWarning}}
	if clean.HasErrors() {
		t.Error("HasErrors with a warning: got true, want false")
	}
	if err := clean.Err(); err != nil {
		t.Errorf("Err with no error entry: got %v, want nil", err)
	}

	bad := Diagnostics{
		{Code: "DI_OK", Severity: SeverityInfo},
		{Code: "DI_UNRESOLVED", Severity: SeverityError, Location: Location{File: "a.go", Line: 1}},
		{Code: "DI_DUPLICATE", Severity: SeverityError},
	}
	if !bad.HasErrors() {
		t.Error("HasErrors with two errors: got false, want true")
	}
	err := bad.Err()
	if err == nil {
		t.Fatal("Err with two errors: got nil, want an ErrorList")
	}
	list, ok := errors.AsType[*ErrorList](err)
	if !ok {
		t.Fatalf("Err: got %T, want *ErrorList", err)
	}
	if list == nil {
		t.Fatal("Err: got a nil *ErrorList")
	}
	if got, want := err.Error(), "2 diagnostic errors: DI_UNRESOLVED at a.go"; got != want {
		t.Errorf("Error: got %q, want %q", got, want)
	}
}

func TestCodeRegistry(t *testing.T) {
	t.Parallel()

	registry, err := NewCodeRegistry("DI_UNRESOLVED_DEPENDENCY", "DI_CYCLE")
	if err != nil {
		t.Fatalf("NewCodeRegistry: %v", err)
	}
	if !registry.Has("DI_UNRESOLVED_DEPENDENCY") {
		t.Error("Has on a registered code: got false, want true")
	}
	if registry.Has("DI_UNKNOWN") {
		t.Error("Has on an unregistered code: got true, want false")
	}

	err = registry.Register("DI_UNRESOLVED_DEPENDENCY")
	if err == nil {
		t.Fatal("Register on a duplicate code: got nil, want an error")
	}
	if !errors.Is(err, ErrInvalid) {
		t.Errorf("duplicate error does not wrap ErrInvalid: %v", err)
	}

	if _, err := NewCodeRegistry("DI_A", "DI_A"); err == nil {
		t.Error("NewCodeRegistry with a duplicate: got nil, want an error")
	}
	if err := registry.Register("di_lowercase"); err == nil {
		t.Error("Register with a malformed code: got nil, want an error")
	}

	var zero CodeRegistry
	if err := zero.Register("DI_FROM_ZERO"); err != nil {
		t.Errorf("Register on the zero registry: %v", err)
	}
	if !zero.Has("DI_FROM_ZERO") {
		t.Error("Has after Register on the zero registry: got false, want true")
	}

	var nilRegistry *CodeRegistry
	if err := nilRegistry.Register("DI_NIL"); err == nil {
		t.Error("Register on a nil registry: got nil, want an error")
	}
	if nilRegistry.Has("DI_NIL") {
		t.Error("Has on a nil registry: got true, want false")
	}
}
