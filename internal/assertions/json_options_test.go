// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package assertions

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
)

func TestJSONEqOptions(t *testing.T) {
	t.Parallel()

	const (
		pass    = "pass"
		differ  = "Not equal"
		invalid = "valid json"
	)
	number, reject, accept := WithJSONNumber(true), WithJSONDuplicateKeys(false), WithJSONDuplicateKeys(true)

	for _, c := range []struct {
		name             string
		expected, actual string
		opts             []Option
		jsonEq           string // result of JSONEq
		ordered          string // result of JSONEqOrdered
	}{
		{"large integers", `9007199254740992`, `9007199254740993`, nil, pass, differ},
		{"large integers", `9007199254740992`, `9007199254740993`, []Option{number}, differ, differ},
		{"large integers", `9007199254740992`, `9007199254740993`, []Option{WithJSONNumber(false)}, pass, differ},
		{"large integers", `9007199254740992`, `9007199254740993`, []Option{reject}, pass, differ},
		{"underflow", `1e-400`, `0`, []Option{number}, differ, differ},
		{"overflow", `[1e400]`, `[10e399]`, nil, invalid, pass},
		{"overflow", `[1e400]`, `[10e399]`, []Option{number}, pass, pass},
		{"spellings of a number", `[1, 1.0, 1e0]`, `[1.0, 1e0, 1]`, []Option{number}, pass, pass},
		{"order of keys", `{"a": 1, "b": 2}`, `{"b": 2, "a": 1}`, []Option{number}, pass, differ},

		{"repeated key", `{"a": 2}`, `{"a": 1, "a": 2}`, nil, pass, differ},
		{"repeated key", `{"a": 2}`, `{"a": 1, "a": 2}`, []Option{number}, pass, differ},
		{"repeated key", `{"a": 2}`, `{"a": 1, "a": 2}`, []Option{accept}, pass, pass},
		{"repeated key", `{"a": 2}`, `{"a": 1, "a": 2}`, []Option{number, accept}, pass, pass},
		{"repeated key", `{"a": 2}`, `{"a": 1, "a": 2}`, []Option{reject}, invalid, invalid},
		{"repeated key", `{"a": 2}`, `{"a": 1, "a": 2}`, []Option{number, reject}, invalid, invalid},
		{"repeated key in expected", `{"a": 1, "a": 2}`, `{"a": 2}`, []Option{reject}, invalid, invalid},
		{"repeated key in both", `{"a": 1, "a": 2}`, `{"a": 1, "a": 2}`, []Option{reject}, invalid, invalid},
		{"first value", `{"a": 1}`, `{"a": 1, "a": 2}`, []Option{accept}, differ, differ},

		{"trailing data", `1`, `1 2`, []Option{number}, invalid, invalid},
		{"trailing data", `1`, `1 2`, []Option{reject}, invalid, invalid},
		{"empty", `1`, ``, []Option{number}, invalid, invalid},
	} {
		o := buildOptions(c.opts...)
		for name, check := range map[string]struct {
			want   string
			assert func(T) bool
		}{
			"JSONEq":        {c.jsonEq, func(t T) bool { return JSONEq(t, c.expected, c.actual, o) }},
			"JSONEqBytes":   {c.jsonEq, func(t T) bool { return JSONEqBytes(t, []byte(c.expected), []byte(c.actual), o) }},
			"JSONEqT":       {c.jsonEq, func(t T) bool { return JSONEqT(t, c.expected, []byte(c.actual), o) }},
			"JSONEqOrdered": {c.ordered, func(t T) bool { return JSONEqOrdered(t, c.expected, c.actual, o) }},
		} {
			t.Run(c.name+"/"+name, func(t *testing.T) {
				t.Parallel()

				mock := new(mockT)
				ok := check.assert(mock)
				if want := check.want == pass; ok != want || mock.Failed() == want {
					t.Errorf("expected: %s, got %t: %s", check.want, ok, mock.errorString())
				}
				if !ok && !strings.Contains(mock.errorString(), check.want) {
					t.Errorf("expected a message with %q, got: %s", check.want, mock.errorString())
				}
			})
		}
	}
}

func TestJSONMarshalOptions(t *testing.T) {
	t.Parallel()

	number, reject := buildOptions(WithJSONNumber(true)), buildOptions(WithJSONDuplicateKeys(false))

	for _, c := range []struct {
		name   string
		assert func(T) bool
		want   bool
	}{
		{"marshal float64", func(t T) bool { return JSONMarshalAsT(t, `3.14159265358979323846`, math.Pi) }, true},
		{"marshal float64, all digits", func(t T) bool {
			return JSONMarshalAsT(t, `3.14159265358979323846`, math.Pi, number)
		}, false},
		{"marshal int64, all digits", func(t T) bool {
			return JSONMarshalAsT(t, `9007199254740993`, int64(9007199254740993), number)
		}, true},
		{"marshal repeated key", func(t T) bool {
			return JSONMarshalAsT(t, `{"a": 2}`, json.RawMessage(`{"a": 1, "a": 2}`), reject)
		}, false},
		{"unmarshal to any", func(t T) bool {
			return JSONUnmarshalAsT(t, map[string]any{"a": 1.0}, `{"a": 1}`)
		}, true},
		{"unmarshal to any, all digits", func(t T) bool {
			return JSONUnmarshalAsT(t, map[string]any{"a": json.Number("9007199254740993")}, `{"a": 9007199254740993}`, number)
		}, true},
		{"unmarshal to float64, all digits", func(t T) bool { return JSONUnmarshalAsT(t, 1.5, `1.5`, number) }, true},
		{"unmarshal trailing data", func(t T) bool { return JSONUnmarshalAsT(t, 1.5, `1.5 2`, number) }, false},
		{"unmarshal repeated key", func(t T) bool {
			return JSONUnmarshalAsT(t, map[string]any{"a": 2.0}, `{"a": 1, "a": 2}`)
		}, true},
		{"unmarshal repeated key, rejected", func(t T) bool {
			return JSONUnmarshalAsT(t, map[string]any{"a": 2.0}, `{"a": 1, "a": 2}`, reject)
		}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			mock := new(mockT)
			if got := c.assert(mock); got != c.want {
				t.Errorf("expected %t, got %t: %s", c.want, got, mock.errorString())
			}
		})
	}
}

// TestJSONEqDefaultMessage checks that JSONEq without options still shows the diff of the decoded values.
func TestJSONEqDefaultMessage(t *testing.T) {
	t.Parallel()

	mock := new(mockT)
	JSONEq(mock, `{"a": 1}`, `{"a": 2}`, buildOptions(WithHunkSize(2)))
	if !strings.Contains(mock.errorString(), "Diff:") {
		t.Errorf("expected a diff, got: %s", mock.errorString())
	}
}
