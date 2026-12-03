// Package conformance lets a component that emits contracts values check them
// against the vocabulary, so an adapter fails on a wire change instead of a
// downstream reader.
//
// Every check validates the value, encodes it to the canonical JSON v2 form,
// decodes the result and compares both the decoded value and its encoding. A
// check returns an error naming the first step that failed; it holds no state
// and never fails the process.
//
// The functions are plain errors rather than a test framework so a caller can
// use them from a test, a startup check or a script:
//
//	if err := conformance.Diagnostic(d); err != nil {
//		t.Fatalf("diagnostic is not conformant: %v", err)
//	}
package conformance

import (
	"bytes"
	"encoding/json/v2"
	"fmt"
	"reflect"

	"github.com/concertalis/contracts"
)

// QualifiedID checks one identifier: it must validate, then survive the
// canonical namespace/name string form unchanged.
func QualifiedID(id contracts.QualifiedID) error {
	return check(id, contracts.QualifiedID.Validate)
}

// Diagnostic checks one diagnostic: it must validate, then survive the
// specification section 12.3 JSON form unchanged.
func Diagnostic(d contracts.Diagnostic) error {
	return check(d, contracts.Diagnostic.Validate)
}

// Manifest checks one capability manifest: it must validate, then survive the
// canonical JSON form unchanged.
func Manifest(m contracts.Manifest) error {
	return check(m, contracts.Manifest.Validate)
}

// check is the shared round trip. The value, its JSON encoding and its decoded
// value all have to agree, so an encoder, decoder or validation rule that drifts
// is reported here rather than by the consumer that reads the value next.
func check[T any](v T, validate func(T) error) error {
	if err := validate(v); err != nil {
		return fmt.Errorf("invalid value: %w", err)
	}
	encoded, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("encode: %w", err)
	}
	var decoded T
	if err = json.Unmarshal(encoded, &decoded); err != nil {
		return fmt.Errorf("decode %s: %w", encoded, err)
	}
	if err = validate(decoded); err != nil {
		return fmt.Errorf("decode %s produced an invalid value: %w", encoded, err)
	}
	reencoded, err := json.Marshal(decoded)
	if err != nil {
		return fmt.Errorf("re-encode: %w", err)
	}
	if !bytes.Equal(encoded, reencoded) {
		return fmt.Errorf("wire form changed: %s re-encoded as %s", encoded, reencoded)
	}
	if !reflect.DeepEqual(v, decoded) {
		return fmt.Errorf("value changed across the wire: %v decoded as %v", v, decoded)
	}
	return nil
}
