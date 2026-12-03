package contracts

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"
)

func TestNewQualifiedID(t *testing.T) {
	t.Parallel()

	id, err := NewQualifiedID("app", "user.service")
	if err != nil {
		t.Fatalf("NewQualifiedID: %v", err)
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
		{"slash in name", "app", "user/extra"},
		{"too long", "app", strings.Repeat("a", 129)},
	} {
		_, err := NewQualifiedID(tc.namespace, tc.part)
		if err == nil {
			t.Errorf("%s: NewQualifiedID returned no error", tc.name)
			continue
		}
		if !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: error does not wrap ErrInvalid: %v", tc.name, err)
		}
	}
}

func TestQualifiedIDValidate(t *testing.T) {
	t.Parallel()

	if err := (QualifiedID{Namespace: "app", Name: "user"}).Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if err := (QualifiedID{}).Validate(); err == nil {
		t.Fatal("Validate on the zero value: got nil, want an error")
	}
	var zero QualifiedID
	if !zero.IsZero() {
		t.Error("IsZero on the zero value: got false, want true")
	}
}

func TestParseQualifiedID(t *testing.T) {
	t.Parallel()

	id, err := ParseQualifiedID("app/user")
	if err != nil {
		t.Fatalf("ParseQualifiedID: %v", err)
	}
	if got, want := id, (QualifiedID{Namespace: "app", Name: "user"}); got != want {
		t.Errorf("ParseQualifiedID: got %v, want %v", got, want)
	}
	for _, input := range []string{"", "appuser", "app/user/extra", "/user", "app/"} {
		if _, err := ParseQualifiedID(input); err == nil {
			t.Errorf("ParseQualifiedID(%q): got nil, want an error", input)
		}
	}
}

func TestQualifiedIDOrdering(t *testing.T) {
	t.Parallel()

	input := []QualifiedID{
		{Namespace: "kernel", Name: "http"},
		{Namespace: "app", Name: "user.service"},
		{Namespace: "app", Name: "user"},
		{Namespace: "app", Name: "user.repository"},
		{Namespace: "assets", Name: "manifest"},
	}
	want := []string{
		"app/user",
		"app/user.repository",
		"app/user.service",
		"assets/manifest",
		"kernel/http",
	}

	sort.Slice(input, func(i, j int) bool { return input[i].Compare(input[j]) < 0 })
	got := make([]string, len(input))
	for i, id := range input {
		got[i] = id.String()
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("sorted ids: got %v, want %v", got, want)
	}

	// The order does not depend on the input order.
	reversed := []QualifiedID{input[4], input[3], input[2], input[1], input[0]}
	sort.Slice(reversed, func(i, j int) bool { return reversed[i].Compare(reversed[j]) < 0 })
	if !reflect.DeepEqual(reversed, input) {
		t.Errorf("sorted from reversed input: got %v, want %v", reversed, input)
	}
}

func TestQualifiedIDEquality(t *testing.T) {
	t.Parallel()

	a := QualifiedID{Namespace: "app", Name: "user"}
	b := QualifiedID{Namespace: "app", Name: "user"}
	c := QualifiedID{Namespace: "app", Name: "users"}
	d := QualifiedID{Namespace: "app2", Name: "user"}

	if a != b {
		t.Error("equal ids compare unequal")
	}
	if a == c || a == d {
		t.Error("different ids compare equal")
	}
	if a.Compare(b) != 0 {
		t.Errorf("Compare on equal ids: got %d, want 0", a.Compare(b))
	}
	if a.Compare(c) != -1 || c.Compare(a) != 1 {
		t.Errorf("Compare ordering: got %d and %d, want -1 and 1", a.Compare(c), c.Compare(a))
	}
	if a.Compare(d) != -1 || d.Compare(a) != 1 {
		t.Errorf("Compare namespaces: got %d and %d, want -1 and 1", a.Compare(d), d.Compare(a))
	}
}

func TestSourceSpanValidate(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		span    SourceSpan
		wantErr bool
	}{
		{"zero", SourceSpan{}, false},
		{"full", SourceSpan{File: "a.go", StartLine: 3, StartColumn: 2, EndLine: 9, EndColumn: 4}, false},
		{"start only", SourceSpan{File: "a.go", StartLine: 3}, false},
		{"unknown end column", SourceSpan{File: "a.go", StartLine: 3, EndLine: 4}, false},
		{"positions without a file", SourceSpan{StartLine: 3}, true},
		{"file without a start line", SourceSpan{File: "a.go"}, true},
		{"end before start", SourceSpan{File: "a.go", StartLine: 9, EndLine: 3}, true},
		{"end column before start column", SourceSpan{File: "a.go", StartLine: 3, StartColumn: 7, EndLine: 3, EndColumn: 2}, true},
		{"end column without an end line", SourceSpan{File: "a.go", StartLine: 3, EndColumn: 2}, true},
	} {
		err := tc.span.Validate()
		if gotErr := err != nil; gotErr != tc.wantErr {
			t.Errorf("%s: Validate error = %v, wantErr %t", tc.name, err, tc.wantErr)
			continue
		}
		if err != nil && !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: error does not wrap ErrInvalid: %v", tc.name, err)
		}
	}
}

func TestRevision(t *testing.T) {
	t.Parallel()

	if !Revision("").IsZero() {
		t.Error("IsZero on the empty revision: got false, want true")
	}
	if Revision("content-hash").IsZero() {
		t.Error("IsZero on a populated revision: got true, want false")
	}
	if got, want := Revision("content-hash").String(), "content-hash"; got != want {
		t.Errorf("String: got %q, want %q", got, want)
	}
}

func TestSchemaVersion(t *testing.T) {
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
	if err := (SchemaVersion{}).Validate(); err == nil {
		t.Error("Validate on 0.0.0: got nil, want an error")
	}
	if err := reader.Validate(); err != nil {
		t.Errorf("Validate on 1.4.0: %v", err)
	}
}

func TestWireGoldens(t *testing.T) {
	t.Parallel()

	//nolint:govet // fieldalignment: the table reads the case name first
	cases := []struct {
		name  string
		file  string
		value any
	}{
		{"qualified id", "qualified_id.json", QualifiedID{Namespace: "app", Name: "user.service"}},
		{"zero qualified id", "qualified_id_zero.json", QualifiedID{}},
		{"source span", "source_span.json", SourceSpan{
			File: "internal/user/service.go", StartLine: 18, StartColumn: 5, EndLine: 33, EndColumn: 1,
		}},
		{"revision", "revision.json", Revision("content-hash")},
		{"schema version", "schema_version.json", SchemaVersion{Major: 2, Minor: 3, Patch: 4}},
		{"major schema version", "schema_version_major.json", SchemaVersion{Major: 1}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			encoded, err := json.Marshal(tc.value)
			if err != nil {
				t.Fatalf("Marshal: %v", err)
			}
			golden, err := os.ReadFile("testdata/ids/" + tc.file)
			if err != nil {
				t.Fatalf("ReadFile: %v", err)
			}
			if !bytes.Equal(encoded, golden) {
				t.Fatalf("wire form: got %s, want %s", encoded, golden)
			}

			decoded := reflect.New(reflect.TypeOf(tc.value))
			if err := json.Unmarshal(golden, decoded.Interface()); err != nil {
				t.Fatalf("Unmarshal: %v", err)
			}
			if got := decoded.Elem().Interface(); !reflect.DeepEqual(got, tc.value) {
				t.Errorf("round trip: got %#v, want %#v", got, tc.value)
			}
		})
	}
}

func TestSchemaVersionJSONAcceptsBothForms(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		input string
		want  SchemaVersion
	}{
		{`1`, SchemaVersion{Major: 1}},
		{`"1.2.3"`, SchemaVersion{Major: 1, Minor: 2, Patch: 3}},
		{`"0.0.0"`, SchemaVersion{}},
	} {
		var got SchemaVersion
		if err := json.Unmarshal([]byte(tc.input), &got); err != nil {
			t.Fatalf("Unmarshal(%s): %v", tc.input, err)
		}
		if got != tc.want {
			t.Errorf("Unmarshal(%s): got %v, want %v", tc.input, got, tc.want)
		}
	}
}
