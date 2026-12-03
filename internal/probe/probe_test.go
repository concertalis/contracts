package probe

import (
	"errors"
	"strings"
	"testing"
)

func TestNewID(t *testing.T) {
	t.Parallel()

	id, err := NewID("app", "user.service")
	if err != nil {
		t.Fatalf("NewID: %v", err)
	}
	if got, want := id.String(), "app/user.service"; got != want {
		t.Errorf("String: got %q, want %q", got, want)
	}
	if id.IsZero() {
		t.Error("IsZero on a populated id: got true, want false")
	}

	for _, tc := range []struct {
		name      string
		namespace string
		part      string
	}{
		{"empty namespace", "", "user"},
		{"empty name", "app", ""},
		{"uppercase", "App", "user"},
		{"leading separator", ".app", "user"},
		{"trailing separator", "app", "user."},
		{"space", "app", "user service"},
		{"too long", "app", strings.Repeat("a", 129)},
	} {
		_, err := NewID(tc.namespace, tc.part)
		if err == nil {
			t.Errorf("%s: NewID returned no error", tc.name)
			continue
		}
		if !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: error does not wrap ErrInvalid: %v", tc.name, err)
		}
	}
}

func TestIDValidate(t *testing.T) {
	t.Parallel()

	if err := (ID{Namespace: "app", Name: "user"}).Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if err := (ID{}).Validate(); err == nil {
		t.Fatal("Validate on the zero value: got nil, want an error")
	}
	var zero ID
	if !zero.IsZero() {
		t.Error("IsZero on the zero value: got false, want true")
	}
}

func TestParseID(t *testing.T) {
	t.Parallel()

	id, err := ParseID("app/user")
	if err != nil {
		t.Fatalf("ParseID: %v", err)
	}
	if got, want := id, (ID{Namespace: "app", Name: "user"}); got != want {
		t.Errorf("ParseID: got %v, want %v", got, want)
	}
	if _, err := ParseID("appuser"); err == nil {
		t.Error("ParseID without a separator: got nil, want an error")
	}
	if _, err := ParseID("app/user/extra"); err == nil {
		t.Error("ParseID with two separators: got nil, want an error")
	}
}

func TestParseSchemaVersion(t *testing.T) {
	t.Parallel()

	v, err := ParseSchemaVersion("2.3.4")
	if err != nil {
		t.Fatalf("ParseSchemaVersion: %v", err)
	}
	if got, want := v, (SchemaVersion{Major: 2, Minor: 3, Patch: 4}); got != want {
		t.Errorf("ParseSchemaVersion: got %v, want %v", got, want)
	}
	if got, want := v.String(), "2.3.4"; got != want {
		t.Errorf("String: got %q, want %q", got, want)
	}

	for _, input := range []string{"", "1", "1.2", "1.2.3.4", "1.2.x", "1..3", "1.2."} {
		if _, err := ParseSchemaVersion(input); err == nil {
			t.Errorf("ParseSchemaVersion(%q): got nil, want an error", input)
		}
	}
}

func TestSchemaVersionCompare(t *testing.T) {
	t.Parallel()

	base := SchemaVersion{Major: 1, Minor: 2, Patch: 3}
	for _, tc := range []struct {
		name  string
		other SchemaVersion
		want  int
	}{
		{"equal", base, 0},
		{"newer patch", SchemaVersion{Major: 1, Minor: 2, Patch: 4}, -1},
		{"older minor", SchemaVersion{Major: 1, Minor: 1, Patch: 9}, 1},
		{"newer major", SchemaVersion{Major: 2, Minor: 0, Patch: 0}, -1},
	} {
		if got := base.Compare(tc.other); got != tc.want {
			t.Errorf("%s: Compare: got %d, want %d", tc.name, got, tc.want)
		}
	}
}

func TestSchemaVersionAccepts(t *testing.T) {
	t.Parallel()

	reader := SchemaVersion{Major: 1, Minor: 4, Patch: 0}
	for _, tc := range []struct {
		name     string
		producer SchemaVersion
		want     bool
	}{
		{"older minor", SchemaVersion{Major: 1, Minor: 3, Patch: 7}, true},
		{"same version", reader, true},
		{"newer minor", SchemaVersion{Major: 1, Minor: 5, Patch: 0}, false},
		{"different major", SchemaVersion{Major: 2, Minor: 0, Patch: 0}, false},
	} {
		if got := reader.Accepts(tc.producer); got != tc.want {
			t.Errorf("%s: Accepts: got %t, want %t", tc.name, got, tc.want)
		}
	}
	if !(SchemaVersion{}).IsZero() {
		t.Error("IsZero on 0.0.0: got false, want true")
	}
	if reader.IsZero() {
		t.Error("IsZero on 1.4.0: got true, want false")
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
	}
	if _, err := ParseSeverity("fatal"); err == nil {
		t.Error("ParseSeverity(fatal): got nil, want an error")
	}
	if _, err := ParseSeverity("Error"); err == nil {
		t.Error("ParseSeverity(Error): got nil, want an error")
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

func validDiagnostic() Diagnostic {
	return Diagnostic{
		SchemaVersion: SchemaVersion{Major: 1},
		Code:          "DI_UNRESOLVED_DEPENDENCY",
		Severity:      SeverityError,
		Symbol:        "app.UserService",
		Location:      Location{File: "internal/user/service.go", Line: 18, Column: 5},
		Related:       []Related{{Symbol: "app.Repository", Message: "declared here"}},
		Suggestions:   []Suggestion{{Action: "register_service", Target: "NewPostgresUserRepository"}},
		Revision:      "content-hash",
	}
}

func TestDiagnosticValidate(t *testing.T) {
	t.Parallel()

	if err := validDiagnostic().Validate(); err != nil {
		t.Fatalf("Validate on a complete diagnostic: %v", err)
	}

	type mutation struct {
		mutate func(*Diagnostic)
		name   string
	}

	for _, tc := range []mutation{
		{func(d *Diagnostic) { d.SchemaVersion = SchemaVersion{} }, "missing schema version"},
		{func(d *Diagnostic) { d.Code = "di_unresolved" }, "lowercase code"},
		{func(d *Diagnostic) { d.Code = "" }, "empty code"},
		{func(d *Diagnostic) { d.Severity = 9 }, "unknown severity"},
		{func(d *Diagnostic) { d.Symbol = "" }, "missing symbol"},
		{func(d *Diagnostic) { d.Location = Location{Line: 2} }, "bad location"},
		{func(d *Diagnostic) { d.Related = []Related{{Symbol: "x"}} }, "related without a message"},
		{func(d *Diagnostic) { d.Suggestions = []Suggestion{{Action: "fix"}} }, "suggestion without a target"},
	} {
		d := validDiagnostic()
		tc.mutate(&d)
		if err := d.Validate(); err == nil {
			t.Errorf("%s: got nil, want an error", tc.name)
		}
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

func TestCapabilityManifest(t *testing.T) {
	t.Parallel()

	capability, err := NewID("app", "serve_http")
	if err != nil {
		t.Fatalf("NewID: %v", err)
	}
	manifest := CapabilityManifest{
		Component:     "kernel",
		SchemaVersion: SchemaVersion{Major: 1},
		Capabilities:  []Capability{{ID: capability, Description: "serve HTTP routes"}},
	}
	if validateErr := manifest.Validate(); validateErr != nil {
		t.Fatalf("Validate: %v", validateErr)
	}
	if !manifest.Has(capability) {
		t.Error("Has on a declared capability: got false, want true")
	}
	other, err := NewID("app", "serve_grpc")
	if err != nil {
		t.Fatalf("NewID: %v", err)
	}
	if manifest.Has(other) {
		t.Error("Has on an undeclared capability: got true, want false")
	}

	type mutation struct {
		mutate func(*CapabilityManifest)
		name   string
	}

	for _, tc := range []mutation{
		{func(m *CapabilityManifest) { m.Component = "" }, "missing component"},
		{func(m *CapabilityManifest) { m.SchemaVersion = SchemaVersion{} }, "missing schema version"},
		{func(m *CapabilityManifest) { m.Capabilities[0].ID = ID{} }, "invalid capability id"},
		{func(m *CapabilityManifest) { m.Capabilities[0].Description = "" }, "missing description"},
		{func(m *CapabilityManifest) {
			m.Capabilities = append(m.Capabilities, m.Capabilities[0])
		}, "duplicate capability"},
	} {
		m := manifest
		m.Capabilities = append([]Capability(nil), manifest.Capabilities...)
		tc.mutate(&m)
		if err := m.Validate(); err == nil {
			t.Errorf("%s: got nil, want an error", tc.name)
		}
	}
}

func TestValidationError(t *testing.T) {
	t.Parallel()

	err := (&ValidationError{Field: "id.name", Problem: "want a name"}).Error()
	if err == "" {
		t.Fatal("Error: got an empty string")
	}
	_, parseErr := ParseID("app")
	if !errors.Is(parseErr, ErrInvalid) {
		t.Errorf("ParseID error does not wrap ErrInvalid: %v", parseErr)
	}
	var validation *ValidationError
	if !errors.As(parseErr, &validation) {
		t.Fatalf("ParseID error: got %T, want *ValidationError", parseErr)
	}
	if validation.Field != "id" {
		t.Errorf("Field: got %q, want %q", validation.Field, "id")
	}
}
