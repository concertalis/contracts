package contracts

import (
	"encoding/json/v2"
	"errors"
	"reflect"
	"testing"
)

func validManifest(t *testing.T) Manifest {
	t.Helper()

	serve, err := NewQualifiedID("app", "serve_http")
	if err != nil {
		t.Fatalf("NewQualifiedID: %v", err)
	}
	persist, err := NewQualifiedID("app", "persist")
	if err != nil {
		t.Fatalf("NewQualifiedID: %v", err)
	}
	return Manifest{
		Component:     "kernel",
		SchemaVersion: SchemaVersion{Major: 1},
		Capabilities: []Capability{
			{ID: serve, Description: "serve HTTP routes", Path: "internal/http"},
			{ID: persist, Description: "persist records"},
		},
	}
}

func TestManifestValidate(t *testing.T) {
	t.Parallel()

	manifest := validManifest(t)
	if err := manifest.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if !manifest.Has(manifest.Capabilities[0].ID) {
		t.Error("Has on a declared capability: got false, want true")
	}
	other, err := NewQualifiedID("app", "serve_grpc")
	if err != nil {
		t.Fatalf("NewQualifiedID: %v", err)
	}
	if manifest.Has(other) {
		t.Error("Has on an undeclared capability: got true, want false")
	}

	//nolint:govet // fieldalignment: the table reads the case name first
	for _, tc := range []struct {
		name   string
		mutate func(*Manifest)
	}{
		{"missing component", func(m *Manifest) { m.Component = "" }},
		{"uppercase component", func(m *Manifest) { m.Component = "Kernel" }},
		{"missing schema version", func(m *Manifest) { m.SchemaVersion = SchemaVersion{} }},
		{"invalid capability id", func(m *Manifest) { m.Capabilities[0].ID = QualifiedID{} }},
		{"missing description", func(m *Manifest) { m.Capabilities[0].Description = "" }},
		{"duplicate capability", func(m *Manifest) {
			m.Capabilities = append(m.Capabilities, m.Capabilities[0])
		}},
	} {
		m := manifest
		m.Capabilities = append([]Capability(nil), manifest.Capabilities...)
		tc.mutate(&m)
		err := m.Validate()
		if err == nil {
			t.Errorf("%s: got nil, want an error", tc.name)
			continue
		}
		if !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: error does not wrap ErrInvalid: %v", tc.name, err)
		}
	}
}

func TestManifestPathEscape(t *testing.T) {
	t.Parallel()

	manifest := validManifest(t)

	for _, tc := range []struct {
		path    string
		wantErr bool
	}{
		{"", false},
		{"internal/http", false},
		{"./internal/http", false},
		{"internal/../http", false},
		{"a/..", false},
		{"../secret", true},
		{"a/../../b", true},
		{"..", true},
		{"/etc/passwd", true},
		{"//server/share", true},
		{`..\windows\system32`, true},
		{"C:/Windows", true},
		{"internal/\x00http", true},
	} {
		m := manifest
		m.Capabilities = append([]Capability(nil), manifest.Capabilities...)
		m.Capabilities[0].Path = tc.path

		err := m.Validate()
		if gotErr := err != nil; gotErr != tc.wantErr {
			t.Errorf("path %q: Validate error = %v, wantErr %t", tc.path, err, tc.wantErr)
			continue
		}
		if err != nil && !errors.Is(err, ErrInvalid) {
			t.Errorf("path %q: error does not wrap ErrInvalid: %v", tc.path, err)
		}
	}
}

func TestCapabilityValidate(t *testing.T) {
	t.Parallel()

	id, err := NewQualifiedID("app", "serve_http")
	if err != nil {
		t.Fatalf("NewQualifiedID: %v", err)
	}
	capability := Capability{ID: id, Description: "serve HTTP routes", Path: "internal/http"}
	if err := capability.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}

	bad := capability
	bad.Path = "../outside"
	if err := bad.Validate(); err == nil {
		t.Error("Validate with an escaping path: got nil, want an error")
	}
}

func TestManifestJSONRoundTrip(t *testing.T) {
	t.Parallel()

	manifest := validManifest(t)
	encoded, err := json.Marshal(manifest)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	var decoded Manifest
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if !reflect.DeepEqual(decoded, manifest) {
		t.Errorf("round trip: got %#v, want %#v", decoded, manifest)
	}
}
