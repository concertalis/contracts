package contracts_test

import (
	"errors"
	"fmt"

	"github.com/concertalis/contracts"
)

// The examples below are the executable form of the public contract: each one
// imports the module from outside the package, so `go test` fails if the
// vocabulary stops working without the Concertalis framework.

func ExampleNewQualifiedID() {
	id, err := contracts.NewQualifiedID("app", "user.service")
	if err != nil {
		fmt.Println("unexpected error:", err)
		return
	}
	fmt.Println(id.String())

	_, err = contracts.NewQualifiedID("App", "user")
	fmt.Println(errors.Is(err, contracts.ErrInvalid))

	// Output:
	// app/user.service
	// true
}

func ExampleParseQualifiedID() {
	id, err := contracts.ParseQualifiedID("kernel/http.route")
	if err != nil {
		fmt.Println("unexpected error:", err)
		return
	}
	fmt.Println(id.Namespace)
	fmt.Println(id.Name)

	_, err = contracts.ParseQualifiedID("kernel")
	fmt.Println(err)

	// Output:
	// kernel
	// http.route
	// contracts: id: missing namespace separator
}

func ExampleDiagnostic() {
	d := contracts.Diagnostic{
		SchemaVersion: contracts.SchemaVersion{Major: 1},
		Code:          "DI_UNRESOLVED_DEPENDENCY",
		Severity:      contracts.SeverityError,
		Symbol:        "app.UserService",
		Location:      contracts.Location{File: "internal/user/service.go", Line: 18, Column: 5},
		Revision:      "content-hash",
	}
	fmt.Println(d.Validate())

	diagnostics := contracts.Diagnostics{d}
	fmt.Println(diagnostics.HasErrors())
	fmt.Println(diagnostics.Err())

	// Output:
	// <nil>
	// true
	// 1 diagnostic errors: DI_UNRESOLVED_DEPENDENCY at internal/user/service.go
}

func ExampleCodeRegistry() {
	registry, err := contracts.NewCodeRegistry("DI_UNRESOLVED_DEPENDENCY", "DI_CYCLE")
	if err != nil {
		fmt.Println("unexpected error:", err)
		return
	}
	fmt.Println(registry.Has("DI_CYCLE"))
	fmt.Println(registry.Has("DI_UNKNOWN"))
	fmt.Println(errors.Is(registry.Register("DI_CYCLE"), contracts.ErrInvalid))

	_, err = contracts.NewCodeRegistry("DI_CYCLE", "DI_CYCLE")
	fmt.Println(err)

	// Output:
	// true
	// false
	// true
	// contracts: diagnostic.code: code DI_CYCLE is already registered
}

func ExampleManifest_Validate() {
	serve, err := contracts.NewQualifiedID("app", "serve_http")
	if err != nil {
		fmt.Println("unexpected error:", err)
		return
	}
	manifest := contracts.Manifest{
		Component:     "kernel",
		SchemaVersion: contracts.SchemaVersion{Major: 1},
		Capabilities: []contracts.Capability{
			{ID: serve, Description: "serve HTTP routes", Path: "internal/http"},
		},
	}
	fmt.Println(manifest.Validate())
	fmt.Println(manifest.Has(serve))

	// Output:
	// <nil>
	// true
}
