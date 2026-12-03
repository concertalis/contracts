package contracts

import (
	"errors"
	"path"
	"strconv"
	"strings"
)

// Capability is one declared ability of a component.
//
// Path is optional. When set, it names the implementation inside the bundle
// root and must be a relative, portable path that cannot escape that root.
type Capability struct {
	ID          QualifiedID `json:"id"`
	Description string      `json:"description"`
	Path        string      `json:"path,omitempty"`
}

// Validate applies the capability rule to the receiver.
func (c Capability) Validate() error {
	if err := c.ID.Validate(); err != nil {
		return invalid("capability.id", "invalid capability id")
	}
	if c.Description == "" {
		return invalid("capability.description", "want a description")
	}
	if err := validateBundlePath(c.Path); err != nil {
		return err
	}
	return nil
}

// Manifest declares what a component can do: the component name, the version of
// this vocabulary it speaks and the capabilities it declares.
//
//nolint:govet // fieldalignment: the wire order is the contract
type Manifest struct {
	Component     string        `json:"component"`
	SchemaVersion SchemaVersion `json:"schema_version"`
	Capabilities  []Capability  `json:"capabilities"`
}

// Validate applies the manifest rule to the receiver.
func (m Manifest) Validate() error {
	if !validPart(m.Component) {
		return invalid("manifest.component", "want [a-z0-9]([a-z0-9._-]*[a-z0-9])?, at most 128 bytes")
	}
	if err := m.SchemaVersion.Validate(); err != nil {
		return invalid("manifest.schema_version", "want a non-zero version")
	}
	seen := make(map[QualifiedID]struct{}, len(m.Capabilities))
	for i, capability := range m.Capabilities {
		field := "manifest.capabilities[" + strconv.Itoa(i) + "]"
		if err := capability.ID.Validate(); err != nil {
			return invalid(field+".id", "invalid capability id")
		}
		if capability.Description == "" {
			return invalid(field+".description", "want a description")
		}
		if err := validateBundlePath(capability.Path); err != nil {
			return invalid(field+".path", validationProblem(err))
		}
		if _, ok := seen[capability.ID]; ok {
			return invalid(field, "duplicate capability id "+capability.ID.String())
		}
		seen[capability.ID] = struct{}{}
	}
	return nil
}

// Has reports whether the manifest declares the capability.
func (m Manifest) Has(id QualifiedID) bool {
	for _, capability := range m.Capabilities {
		if capability.ID == id {
			return true
		}
	}
	return false
}

// validateBundlePath accepts an optional relative path that stays inside the
// bundle root. It rejects absolute paths, Windows volume names, backslashes and
// any path that climbs out after cleaning.
func validateBundlePath(p string) error {
	if p == "" {
		return nil
	}
	if strings.ContainsRune(p, 0) {
		return invalid("path", "contains a NUL byte")
	}
	if strings.Contains(p, `\`) {
		return invalid("path", "want forward slashes")
	}
	if path.IsAbs(p) || strings.HasPrefix(p, "/") {
		return invalid("path", "want a relative path inside the bundle root")
	}
	if len(p) >= 2 && p[1] == ':' {
		return invalid("path", "want a relative path inside the bundle root")
	}
	cleaned := path.Clean(p)
	if cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return invalid("path", "escapes the bundle root: "+p)
	}
	return nil
}

// validationProblem returns the Problem of a ValidationError, or the whole
// message when the error is not one.
func validationProblem(err error) string {
	if validation, ok := errors.AsType[*ValidationError](err); ok {
		return validation.Problem
	}
	return err.Error()
}
