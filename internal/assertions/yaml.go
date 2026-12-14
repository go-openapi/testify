// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package assertions

import (
	"bytes"
	"fmt"
	"iter"

	"github.com/go-openapi/testify/v2/internal/assertions/enable/yaml"
	"github.com/go-openapi/testify/v2/internal/doctree"
)

// YAMLEqBytes asserts that two YAML slices of bytes are equivalent.
//
// Expected and actual must be valid YAML.
//
// # Important
//
// By default, this function is disabled and will panic.
//
// To enable it, you should add a blank import like so:
//
//	import(
//	  "github.com/go-openapi/testify/enable/yaml/v2"
//	)
//
// For dynamic redaction of the input text via a callback, use [YAMLEqT].
//
// # Comparison
//
// Only the first document of each input is compared, and the order of keys is ignored.
//
// With "github.com/go-openapi/testify/enable/yaml/v2", documents are decoded then compared as Go values.
//
// With "github.com/go-openapi/testify/enable/go-yaml/v2", documents are compared as YAML values:
//
//   - aliases and merge keys are expanded, and each document is read with its own YAML version:
//     "yes" in YAML 1.1 equals "true" in YAML 1.2;
//   - sequences and mappings are supported as keys;
//   - numbers are compared with all their digits, and an integer is different from a float;
//   - application tags are compared: "!a x" is different from "!b x", and from "x".
//
// # Usage
//
//	expected := `---
//	key: value
//	---
//	key: this is a second document, it is not evaluated
//	`
//	actual := `---
//	key: value
//	---
//	key: this is a subsequent document, it is not evaluated
//	`
//	assertions.YAMLEq(t, expected, actual)
//
// # Examples
//
//	panic: []byte("key: value"), []byte("key: value")
//	should panic without the yaml feature enabled.
func YAMLEqBytes(t T, expected, actual []byte, msgAndArgs ...any) bool {
	// Domain: yaml
	if h, ok := t.(H); ok {
		h.Helper()
	}

	settings, ok := yamlSettings(t, msgAndArgs)
	if !ok {
		return false
	}

	if yaml.CanParse() {
		return yamlEqNodes(t, expected, actual, settings, doctree.IgnoreOrder, msgAndArgs...)
	}

	var expectedYAMLAsInterface, actualYAMLAsInterface any

	if err := yaml.Unmarshal(expected, &expectedYAMLAsInterface, settings); err != nil {
		return Fail(t, fmt.Sprintf("Expected value (%q) is not valid yaml.\nYAML parsing error: %v", expected, err), msgAndArgs...)
	}

	// Shortcut if same bytes
	if bytes.Equal(actual, expected) {
		return true
	}

	if err := yaml.Unmarshal(actual, &actualYAMLAsInterface, settings); err != nil {
		return Fail(t, fmt.Sprintf("Input (%q) needs to be valid yaml.\nYAML error: %v", actual, err), msgAndArgs...)
	}

	return Equal(t, expectedYAMLAsInterface, actualYAMLAsInterface, msgAndArgs...)
}

// YAMLEq asserts that two YAML strings are equivalent.
//
// See [YAMLEqBytes].
//
// # Examples
//
//	panic: "key: value", "key: value"
//	should panic without the yaml feature enabled.
func YAMLEq(t T, expected, actual string, msgAndArgs ...any) bool {
	// Domain: yaml
	if h, ok := t.(H); ok {
		h.Helper()
	}

	return YAMLEqBytes(t, []byte(expected), []byte(actual), msgAndArgs...)
}

// YAMLEqT asserts that two YAML documents are equivalent.
//
// The expected and actual arguments may be string or []byte. They do not need to be of the same type.
//
// See [YAMLEqBytes].
//
// NOTE: passed values (expected, actual) may be wrapped as functions to redact the input text dynamically.
//
// # Examples
//
//	panic: "key: value", "key: value"
//	should panic without the yaml feature enabled.
func YAMLEqT[EDoc, ADoc RText](t T, expected EDoc, actual ADoc, msgAndArgs ...any) bool {
	// Domain: yaml
	if h, ok := t.(H); ok {
		h.Helper()
	}

	return YAMLEqBytes(t, asBytes(expected), asBytes(actual), msgAndArgs...)
}

// YAMLEqOrderedBytes asserts that two YAML slices of bytes are equivalent, with mapping keys in the same order.
//
// Expected and actual must be valid YAML.
//
// # Important
//
// By default, this function is disabled and will panic.
//
// To enable it, you should add a blank import like so:
//
//	import(
//	  _ "github.com/go-openapi/testify/enable/go-yaml/v2"
//	)
//
// It panics if "github.com/go-openapi/testify/enable/yaml/v2" is enabled instead.
//
// # Comparison
//
// Values are compared like [YAMLEqBytes] does with the go-yaml library, with two differences:
//
//   - keys must be in the same order, at every level;
//   - all the documents of a stream are compared, not only the first one.
//
// When a merge key is expanded, the keys of the mapping itself come first, followed by the merged ones.
//
// Comments, quotes, indentation and flow or block style are ignored.
// The failure message locates each difference with its path and lines.
//
// For dynamic redaction of the input text via a callback, use [YAMLEqOrderedT].
//
// # Usage
//
//	assertions.YAMLEqOrderedBytes(t, []byte("{a: 1, b: 2}"), []byte("a: 1\nb: 2"))
//
// # Examples
//
//	panic: []byte("key: value"), []byte("key: value")
//	should panic without the yaml feature enabled.
func YAMLEqOrderedBytes(t T, expected, actual []byte, msgAndArgs ...any) bool {
	// Domain: yaml
	if h, ok := t.(H); ok {
		h.Helper()
	}

	_, o := splitArgs(msgAndArgs)

	return yamlEqNodes(t, expected, actual, o.yaml, doctree.KeepOrder, msgAndArgs...)
}

// YAMLEqOrdered asserts that two YAML strings are equivalent, with mapping keys in the same order.
//
// See [YAMLEqOrderedBytes].
//
// # Usage
//
//	assertions.YAMLEqOrdered(t, "{a: 1, b: 2}", "a: 1\nb: 2")
//
// # Examples
//
//	panic: "key: value", "key: value"
//	should panic without the yaml feature enabled.
func YAMLEqOrdered(t T, expected, actual string, msgAndArgs ...any) bool {
	// Domain: yaml
	if h, ok := t.(H); ok {
		h.Helper()
	}

	return YAMLEqOrderedBytes(t, []byte(expected), []byte(actual), msgAndArgs...)
}

// YAMLEqOrderedT asserts that two YAML documents are equivalent, with mapping keys in the same order.
//
// The expected and actual arguments may be string or []byte. They do not need to be of the same type.
//
// See [YAMLEqOrderedBytes].
//
// NOTE: passed values (expected, actual) may be wrapped as functions to redact the input text dynamically.
//
// # Usage
//
//	assertions.YAMLEqOrderedT(t, "{a: 1, b: 2}", []byte("a: 1\nb: 2"))
//
// # Examples
//
//	panic: "key: value", "key: value"
//	should panic without the yaml feature enabled.
func YAMLEqOrderedT[EDoc, ADoc RText](t T, expected EDoc, actual ADoc, msgAndArgs ...any) bool {
	// Domain: yaml
	if h, ok := t.(H); ok {
		h.Helper()
	}

	return YAMLEqOrderedBytes(t, asBytes(expected), asBytes(actual), msgAndArgs...)
}

// YAMLUnmarshalAsT wraps [Equal] after [yaml.Unmarshal].
//
// The input YAML may be a string or []byte.
//
// It fails if the unmarshaling returns an error or if the resulting object is not equal to the expected one.
//
// Be careful not to wrap the expected object into an "any" interface if this is not what you expected:
// the unmarshaling would take this type to unmarshal as a map[string]any.
//
// NOTE: passed yamlDoc value may be wrapped as a function to redact the input text dynamically.
//
// # Usage
//
//	expected := struct {
//		A int `yaml:"a"`
//	}{
//		A: 10,
//	}
//
//	assertions.YAMLUnmarshalAsT(t,expected, `{"a": 10}`)
//
// # Examples
//
//	panic: "key: value", "key: value"
//	should panic without the yaml feature enabled.
func YAMLUnmarshalAsT[Object any, ADoc RText](t T, expected Object, yamlDoc ADoc, msgAndArgs ...any) bool {
	// Domain: yaml
	if h, ok := t.(H); ok {
		h.Helper()
	}

	settings, ok := yamlSettings(t, msgAndArgs)
	if !ok {
		return false
	}

	var actual Object
	if err := yaml.Unmarshal(asBytes(yamlDoc), &actual, settings); err != nil {
		return Fail(t, fmt.Sprintf("YAML unmarshal failed: %v", err), msgAndArgs...)
	}

	return Equal(t, expected, actual, msgAndArgs...)
}

// YAMLMarshalAsT wraps [YAMLEq] after [yaml.Marshal].
//
// The input YAML may be a string or []byte.
//
// It fails if the marshaling returns an error or if the expected YAML bytes differ semantically
// from the expected ones.
//
// NOTE: passed expected value may be wrapped as a function to redact the input text dynamically.
//
// # Usage
//
//	expected := struct {
//		A int `yaml:"a"`
//	}{
//		A: 10,
//	}
//
//	assertions.YAMLUnmarshalAsT(t,expected, `{"a": 10}`)
//
// # Examples
//
//	panic: "key: value", "key: value"
//	should panic without the yaml feature enabled.
func YAMLMarshalAsT[EDoc RText](t T, expected EDoc, object any, msgAndArgs ...any) bool {
	// Domain: yaml
	if h, ok := t.(H); ok {
		h.Helper()
	}

	actual, err := yaml.Marshal(object)
	if err != nil {
		return Fail(t, fmt.Sprintf("YAML marshal failed: %v", err), msgAndArgs...)
	}

	return YAMLEqBytes(t, asBytes(expected), actual, msgAndArgs...)
}

// yamlSettings returns the YAML options injected in msgAndArgs.
//
// It fails the test when options are set and the enabled library ignores them.
func yamlSettings(t T, msgAndArgs []any) (yaml.Settings, bool) {
	if h, ok := t.(H); ok {
		h.Helper()
	}

	_, o := splitArgs(msgAndArgs)
	if o.yaml.IsZero() || !yaml.Enabled() || yaml.CanParse() {
		return o.yaml, true
	}

	return o.yaml, Fail(t,
		"WithYAML11, WithYAMLDuplicateKeys and WithYAMLMergeKeys are not supported by the enabled YAML library.\n"+
			"Import github.com/go-openapi/testify/enable/go-yaml/v2 to use these options.",
		msgAndArgs...,
	)
}

// yamlEqNodes compares documents as trees. With [doctree.IgnoreOrder], it compares the first documents only.
func yamlEqNodes(t T, expected, actual []byte, settings yaml.Settings, order doctree.Order, msgAndArgs ...any) bool {
	if h, ok := t.(H); ok {
		h.Helper()
	}

	var expectedErr, actualErr error
	expectedDocuments := documents(yaml.Parse(expected, settings), order, &expectedErr)
	actualDocuments := documents(yaml.Parse(actual, settings), order, &actualErr)

	var differences []doctree.Difference
	if bytes.Equal(actual, expected) {
		for range expectedDocuments { // read the documents to find errors
		}
	} else {
		differences = doctree.DiffStreams(expectedDocuments, actualDocuments, order, maxDocumentDifferences+1)
	}

	switch {
	case expectedErr != nil:
		return Fail(t, fmt.Sprintf("Expected value (%q) is not valid yaml.\nYAML parsing error: %v", expected, expectedErr), msgAndArgs...)
	case actualErr != nil:
		return Fail(t, fmt.Sprintf("Input (%q) needs to be valid yaml.\nYAML error: %v", actual, actualErr), msgAndArgs...)
	default:
		return noDifferences(t, differences, msgAndArgs...)
	}
}

// documents yields the documents to compare, and sets failure when one is invalid.
//
// With [doctree.IgnoreOrder], it yields the first document only, but still reads the next ones to find errors.
func documents(parsed iter.Seq2[doctree.Node, error], order doctree.Order, failure *error) iter.Seq[doctree.Node] {
	return func(yield func(doctree.Node) bool) {
		first := true
		for document, err := range parsed {
			if err != nil {
				*failure = err

				return
			}
			if (first || order == doctree.KeepOrder) && !yield(document) {
				return
			}
			first = false
		}
	}
}
