// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package assertions

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"

	"github.com/go-openapi/testify/v2/internal/doctree"
)

// JSONEqBytes asserts that two JSON slices of bytes are semantically equivalent.
//
// Expected and actual must be valid JSON.
//
// By default, documents are compared after [json.Unmarshal]:
//
//   - numbers are converted to float64, so 9007199254740992 equals 9007199254740993.
//     Use [WithJSONNumber] to compare all their digits;
//   - when a key is repeated in an object, the last value wins.
//     Use [WithJSONDuplicateKeys] to reject such a document.
//
// # Usage
//
//	assertions.JSONEqBytes(t, []byte(`{"hello": "world", "foo": "bar"}`), []byte(`{"foo": "bar", "hello": "world"}`))
//
// # Examples
//
//	success: []byte(`{"hello": "world", "foo": "bar"}`), []byte(`{"foo": "bar", "hello": "world"}`)
//	failure: []byte(`{"hello": "world", "foo": "bar"}`), []byte(`[{"foo": "bar"}, {"hello": "world"}]`)
func JSONEqBytes(t T, expected, actual []byte, msgAndArgs ...any) bool {
	// Domain: json
	// Maintainers: Proposal for enhancement.
	// We could use and indirection for users to inject their favorite JSON
	// library like we do for YAML.
	if h, ok := t.(H); ok {
		h.Helper()
	}

	if _, o := splitArgs(msgAndArgs); o.json != (jsonSettings{}) {
		return jsonEqWithSettings(t, expected, actual, o.json, msgAndArgs...)
	}

	var expectedJSONAsInterface, actualJSONAsInterface any

	if err := json.Unmarshal(expected, &expectedJSONAsInterface); err != nil {
		return Fail(t, fmt.Sprintf("Expected value (%q) is not valid json.\nJSON parsing error: %v", expected, err), msgAndArgs...)
	}

	// Shortcut if same bytes
	if bytes.Equal(actual, expected) {
		return true
	}

	if err := json.Unmarshal(actual, &actualJSONAsInterface); err != nil {
		return Fail(t, fmt.Sprintf("Input (%q) needs to be valid json.\nJSON parsing error: %v", actual, err), msgAndArgs...)
	}

	return Equal(t, expectedJSONAsInterface, actualJSONAsInterface, msgAndArgs...)
}

// JSONEq asserts that two JSON strings are semantically equivalent.
//
// Expected and actual must be valid JSON.
//
// See [JSONEqBytes] for the comparison of numbers and repeated keys.
//
// For dynamic redaction of the input text via a callback, use [JSONEqT].
//
// # Usage
//
//	assertions.JSONEq(t, `{"hello": "world", "foo": "bar"}`, `{"foo": "bar", "hello": "world"}`)
//
// # Examples
//
//	success: `{"hello": "world", "foo": "bar"}`, `{"foo": "bar", "hello": "world"}`
//	failure: `{"hello": "world", "foo": "bar"}`, `[{"foo": "bar"}, {"hello": "world"}]`
func JSONEq(t T, expected, actual string, msgAndArgs ...any) bool {
	// Domain: json
	if h, ok := t.(H); ok {
		h.Helper()
	}

	return JSONEqBytes(t, []byte(expected), []byte(actual), msgAndArgs...)
}

// JSONEqT asserts that two JSON documents are semantically equivalent.
//
// The expected and actual arguments may be string or []byte. They do not need to be of the same type.
//
// Expected and actual must be valid JSON.
//
// See [JSONEqBytes] for the comparison of numbers and repeated keys.
//
// NOTE: passed values (expected, actual) may be wrapped as functions to redact the input text dynamically.
//
// # Usage
//
//	assertions.JSONEqT(t, `{"hello": "world", "foo": "bar"}`, []byte(`{"foo": "bar", "hello": "world"}`))
//
// # Examples
//
//	success: `{"hello": "world", "foo": "bar"}`, []byte(`{"foo": "bar", "hello": "world"}`)
//	failure: `{"hello": "world", "foo": "bar"}`, `[{"foo": "bar"}, {"hello": "world"}]`
func JSONEqT[EDoc, ADoc RText](t T, expected EDoc, actual ADoc, msgAndArgs ...any) bool {
	// Domain: json
	if h, ok := t.(H); ok {
		h.Helper()
	}

	return JSONEqBytes(t, asBytes(expected), asBytes(actual), msgAndArgs...)
}

// JSONEqOrderedBytes asserts that two JSON slices of bytes are semantically equivalent, with object keys in the same order.
//
// Expected and actual must be valid JSON.
//
// It is stricter than [JSONEqBytes]:
//
//   - keys must be in the same order, at every level;
//   - numbers are compared with all their digits: 9007199254740992 and 9007199254740993 are different,
//     whereas 1, 1.0 and 1e0 are equal;
//   - a key repeated in an object must be repeated in the other one, with the same values,
//     unless [WithJSONDuplicateKeys] is set.
//
// White space is ignored. The failure message locates each difference with its path and lines.
//
// # Usage
//
//	assertions.JSONEqOrderedBytes(t, []byte(`{"hello": "world", "foo": "bar"}`), []byte(`{"hello":"world","foo":"bar"}`))
//
// # Examples
//
//	success: []byte(`{"hello": "world", "foo": "bar"}`), []byte(`{"hello":"world","foo":"bar"}`)
//	failure: []byte(`{"hello": "world", "foo": "bar"}`), []byte(`{"foo": "bar", "hello": "world"}`)
func JSONEqOrderedBytes(t T, expected, actual []byte, msgAndArgs ...any) bool {
	// Domain: json
	if h, ok := t.(H); ok {
		h.Helper()
	}

	_, o := splitArgs(msgAndArgs)

	return jsonEqNodes(t, expected, actual, o.json.repeatedKeys(doctree.KeepAll), doctree.KeepOrder, msgAndArgs...)
}

// jsonEqWithSettings is [JSONEqBytes] with options.
func jsonEqWithSettings(t T, expected, actual []byte, settings jsonSettings, msgAndArgs ...any) bool {
	if h, ok := t.(H); ok {
		h.Helper()
	}

	repeated := settings.repeatedKeys(doctree.KeepLast)
	if settings.number {
		return jsonEqNodes(t, expected, actual, repeated, doctree.IgnoreOrder, msgAndArgs...)
	}

	var expectedValue, actualValue any
	if err := unmarshalJSON(expected, &expectedValue, settings); err != nil {
		return Fail(t, fmt.Sprintf("Expected value (%q) is not valid json.\nJSON parsing error: %v", expected, err), msgAndArgs...)
	}
	if err := unmarshalJSON(actual, &actualValue, settings); err != nil {
		return Fail(t, fmt.Sprintf("Input (%q) needs to be valid json.\nJSON parsing error: %v", actual, err), msgAndArgs...)
	}

	return Equal(t, expectedValue, actualValue, msgAndArgs...)
}

// unmarshalJSON is [json.Unmarshal] with options.
func unmarshalJSON(data []byte, value any, settings jsonSettings) error {
	if settings.repeatedKeys(doctree.KeepLast) == doctree.Reject {
		if _, err := doctree.FromJSON(data, doctree.Reject); err != nil {
			return err
		}
	}

	if !settings.number {
		return json.Unmarshal(data, value)
	}

	// Check the whole document first, since json.Decoder accepts trailing data.
	var raw json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()

	return decoder.Decode(value)
}

// jsonEqNodes compares documents as trees.
func jsonEqNodes(t T, expected, actual []byte, repeated doctree.RepeatedKeys, order doctree.Order, msgAndArgs ...any) bool {
	if h, ok := t.(H); ok {
		h.Helper()
	}

	expectedNode, err := doctree.FromJSON(expected, repeated)
	if err != nil {
		return Fail(t, fmt.Sprintf("Expected value (%q) is not valid json.\nJSON parsing error: %v", expected, err), msgAndArgs...)
	}

	// Shortcut if same bytes
	if bytes.Equal(actual, expected) {
		return true
	}

	actualNode, err := doctree.FromJSON(actual, repeated)
	if err != nil {
		return Fail(t, fmt.Sprintf("Input (%q) needs to be valid json.\nJSON parsing error: %v", actual, err), msgAndArgs...)
	}

	differences := doctree.Diff(expectedNode, actualNode, order, maxDocumentDifferences+1)

	return noDifferences(t, differences, msgAndArgs...)
}

// JSONEqOrdered asserts that two JSON strings are semantically equivalent, with object keys in the same order.
//
// Expected and actual must be valid JSON.
//
// See [JSONEqOrderedBytes] for the differences with [JSONEq].
//
// For dynamic redaction of the input text via a callback, use [JSONEqOrderedT].
//
// # Usage
//
//	assertions.JSONEqOrdered(t, `{"hello": "world", "foo": "bar"}`, `{"hello":"world","foo":"bar"}`)
//
// # Examples
//
//	success: `{"hello": "world", "foo": "bar"}`, `{"hello":"world","foo":"bar"}`
//	failure: `{"hello": "world", "foo": "bar"}`, `{"foo": "bar", "hello": "world"}`
func JSONEqOrdered(t T, expected, actual string, msgAndArgs ...any) bool {
	// Domain: json
	if h, ok := t.(H); ok {
		h.Helper()
	}

	return JSONEqOrderedBytes(t, []byte(expected), []byte(actual), msgAndArgs...)
}

// JSONEqOrderedT asserts that two JSON documents are semantically equivalent, with object keys in the same order.
//
// The expected and actual arguments may be string or []byte. They do not need to be of the same type.
//
// Expected and actual must be valid JSON.
//
// See [JSONEqOrderedBytes] for the differences with [JSONEqT].
//
// NOTE: passed values (expected, actual) may be wrapped as functions to redact the input text dynamically.
//
// # Usage
//
//	assertions.JSONEqOrderedT(t, `{"hello": "world", "foo": "bar"}`, []byte(`{"hello":"world","foo":"bar"}`))
//
// # Examples
//
//	success: `{"hello": "world", "foo": "bar"}`, []byte(`{"hello":"world","foo":"bar"}`)
//	failure: `{"hello": "world", "foo": "bar"}`, `{"foo": "bar", "hello": "world"}`
func JSONEqOrderedT[EDoc, ADoc RText](t T, expected EDoc, actual ADoc, msgAndArgs ...any) bool {
	// Domain: json
	if h, ok := t.(H); ok {
		h.Helper()
	}

	return JSONEqOrderedBytes(t, asBytes(expected), asBytes(actual), msgAndArgs...)
}

// JSONUnmarshalAsT wraps [Equal] after [json.Unmarshal].
//
// The input JSON may be a string or []byte.
//
// It fails if the unmarshaling returns an error or if the resulting object is not equal to the expected one.
//
// Be careful not to wrap the expected object into an "any" interface if this is not what you expected:
// the unmarshaling would take this type to unmarshal as a map[string]any.
//
// By default, a number decoded into an "any" is a float64. Use [WithJSONNumber] to get a [json.Number].
//
// NOTE: passed jazon value may be wrapped as a function to redact the input JSON dynamically.
//
// # Usage
//
//	expected := struct {
//		A int `json:"a"`
//	}{
//		A: 10,
//	}
//
//	assertions.JSONUnmarshalAsT(t,expected, `{"a": 10}`)
//
// # Examples
//
//	success: dummyStruct{A: "a"} , []byte(`{"A": "a"}`)
//	failure: 1, `[{"foo": "bar"}, {"hello": "world"}]`
func JSONUnmarshalAsT[Object any, ADoc RText](t T, expected Object, jazon ADoc, msgAndArgs ...any) bool {
	// Domain: json
	if h, ok := t.(H); ok {
		h.Helper()
	}

	_, o := splitArgs(msgAndArgs)

	var actual Object
	if err := unmarshalJSON(asBytes(jazon), &actual, o.json); err != nil {
		return Fail(t, fmt.Sprintf("JSON unmarshal failed: %v", err), msgAndArgs...)
	}

	return Equal(t, expected, actual, msgAndArgs...)
}

// JSONMarshalAsT wraps [JSONEqT] after [json.Marshal].
//
// The input JSON may be a string or []byte.
//
// It fails if the marshaling returns an error or if the expected JSON bytes differ semantically
// from the expected ones.
//
// See [JSONEqBytes] for the comparison of numbers and repeated keys.
//
// NOTE: passed expected value may be wrapped as a function to redact the input text dynamically.
//
// # Usage
//
//	actual := struct {
//		A int `json:"a"`
//	}{
//		A: 10,
//	}
//
//	assertions.JSONUnmarshalAsT(t,expected, `{"a": 10}`)
//
// # Examples
//
//	success: []byte(`{"A": "a"}`), dummyStruct{A: "a"}
//	failure: `[{"foo": "bar"}, {"hello": "world"}]`, 1
func JSONMarshalAsT[EDoc RText](t T, expected EDoc, object any, msgAndArgs ...any) bool {
	// Domain: json
	if h, ok := t.(H); ok {
		h.Helper()
	}

	actual, err := json.Marshal(object)
	if err != nil {
		return Fail(t, fmt.Sprintf("JSON marshal failed: %v", err), msgAndArgs...)
	}

	return JSONEqBytes(t, asBytes(expected), actual, msgAndArgs...)
}

func asBytes[EDoc RText](e EDoc) []byte {
	ie := any(e)

	switch typed := ie.(type) {
	case func() string:
		if typed == nil {
			panic("passed Redactor cannot be nil")
		}
		return []byte(typed())
	case func() []byte:
		if typed == nil {
			panic("passed Redactor cannot be nil")
		}
		return typed()
	case string:
		return []byte(typed)
	case []byte:
		return typed
	default:
		// this edge case (redefined type) requires the input to be converted: the type constraint warrants it to work
		return convertReflectValue[[]byte](e, reflect.ValueOf(e))
	}
}
