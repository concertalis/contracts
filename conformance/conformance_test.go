package conformance_test

import (
	"strings"
	"testing"

	"github.com/concertalis/contracts"
	"github.com/concertalis/contracts/conformance"
)

func TestQualifiedID(t *testing.T) {
	t.Parallel()

	id, err := contracts.NewQualifiedID("app", "user.service")
	if err != nil {
		t.Fatalf("NewQualifiedID: %v", err)
	}
	if problem := conformance.QualifiedID(id); problem != nil {
		t.Errorf("conformance.QualifiedID(%s): %v", id, problem)
	}
	if problem := conformance.QualifiedID(contracts.QualifiedID{}); problem == nil {
		t.Error("conformance.QualifiedID(zero): got nil, want an error: the zero identifier names nothing")
	}

	problem := conformance.QualifiedID(contracts.QualifiedID{Namespace: "App", Name: "user"})
	if problem == nil {
		t.Fatal("conformance.QualifiedID(uppercase namespace): got nil, want an error")
	}
	if !strings.Contains(problem.Error(), "id.namespace") {
		t.Errorf("error %q does not name the offending field", problem)
	}
}

func TestDiagnostic(t *testing.T) {
	t.Parallel()

	valid := contracts.Diagnostic{
		SchemaVersion: contracts.SchemaVersion{Major: 1},
		Code:          "DI_UNRESOLVED_DEPENDENCY",
		Severity:      contracts.SeverityError,
		Symbol:        "app.UserService",
		Location:      contracts.Location{File: "internal/user/service.go", Line: 18, Column: 5},
		Related:       []contracts.Related{{Symbol: "app.UserRepository", Message: "declared here"}},
		Suggestions:   []contracts.Suggestion{{Action: "register_service", Symbol: "NewPostgresUserRepository"}},
		Revision:      "content-hash",
	}
	if err := conformance.Diagnostic(valid); err != nil {
		t.Errorf("conformance.Diagnostic(valid): %v", err)
	}

	invalid := valid
	invalid.Code = "di_lowercase"
	err := conformance.Diagnostic(invalid)
	if err == nil {
		t.Fatal("conformance.Diagnostic(invalid code): got nil, want an error")
	}
	if !strings.Contains(err.Error(), "diagnostic.code") {
		t.Errorf("error %q does not name the offending field", err)
	}
}

func TestManifest(t *testing.T) {
	t.Parallel()

	serve, err := contracts.NewQualifiedID("app", "serve_http")
	if err != nil {
		t.Fatalf("NewQualifiedID: %v", err)
	}
	valid := contracts.Manifest{
		Component:     "kernel",
		SchemaVersion: contracts.SchemaVersion{Major: 1},
		Capabilities: []contracts.Capability{
			{ID: serve, Description: "serve HTTP routes", Path: "internal/http"},
		},
	}
	if problem := conformance.Manifest(valid); problem != nil {
		t.Errorf("conformance.Manifest(valid): %v", problem)
	}

	escaping := valid
	escaping.Capabilities = []contracts.Capability{
		{ID: serve, Description: "serve HTTP routes", Path: "../outside"},
	}
	err = conformance.Manifest(escaping)
	if err == nil {
		t.Fatal("conformance.Manifest(escaping path): got nil, want an error")
	}
	if !strings.Contains(err.Error(), "manifest.capabilities[0].path") {
		t.Errorf("error %q does not name the offending field", err)
	}

	duplicate := valid
	duplicate.Capabilities = []contracts.Capability{
		{ID: serve, Description: "first"},
		{ID: serve, Description: "second"},
	}
	err = conformance.Manifest(duplicate)
	if err == nil {
		t.Fatal("conformance.Manifest(duplicate id): got nil, want an error")
	}
	if !strings.Contains(err.Error(), "duplicate capability id") {
		t.Errorf("error %q does not name the duplicate", err)
	}
}
