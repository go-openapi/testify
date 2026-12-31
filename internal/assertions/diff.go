// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package assertions

import (
	"reflect"

	"github.com/go-openapi/testify/v2/internal/assertions/enable/colors"
	"github.com/go-openapi/testify/v2/internal/difflib"
)

// diff returns a diff of both values as long as both are of the same type and
// are a struct, map, slice, array, string, or a pointer to one of these or to a scalar.
//
// A value and a pointer to the same type are also compared.
// Otherwise, or when there is no difference to show, it returns an empty string.
func diff(expected any, actual any, o options) string {
	if expected == nil || actual == nil {
		return ""
	}

	et, ek := typeAndKind(expected)
	at, _ := typeAndKind(actual)

	if et != at {
		return ""
	}

	switch ek {
	case reflect.Struct, reflect.Map, reflect.Slice, reflect.Array, reflect.String:
	case reflect.Bool, reflect.Float32, reflect.Float64, reflect.Complex64, reflect.Complex128,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		// The rest of the message already shows scalars, but only shows the address of a pointer.
		if !isPointer(expected) && !isPointer(actual) {
			return ""
		}
	default:
		return ""
	}

	var e, a string

	expectedStr, isExpectedStr := expected.(string)
	actualStr, isActualStr := actual.(string)
	if isExpectedStr && isActualStr {
		// short-circuit for plain strings
		e, a = expectedStr, actualStr
	} else {
		e = diffDumper(expected)
		a = diffDumper(actual)
	}

	unified := difflib.UnifiedDiff{
		A:        difflib.SplitLines(e),
		B:        difflib.SplitLines(a),
		FromFile: "Expected",
		FromDate: "",
		ToFile:   "Actual",
		ToDate:   "",
		Context:  max(o.hunkSize, 1),
	}

	if colors.Enabled() {
		unified.Options = colors.Options()
	}

	diff, _ := difflib.GetUnifiedDiffString(unified)
	if diff == "" {
		return ""
	}

	return "\n\nDiff:\n" + diff
}

func isPointer(v any) bool {
	return reflect.TypeOf(v).Kind() == reflect.Pointer
}

func typeAndKind(v any) (reflect.Type, reflect.Kind) {
	t := reflect.TypeOf(v)
	if t == nil {
		return nil, reflect.Invalid
	}

	k := t.Kind()

	if k == reflect.Pointer {
		t = t.Elem()
		k = t.Kind()
	}

	return t, k
}
