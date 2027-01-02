// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package assertions

import (
	"math/big"
	"strings"
	"testing"
)

type (
	stringerLevel  int
	stringerOther  int
	stringerError  struct{ code int }
	stringerSecret struct{ value string }
)

func (l stringerLevel) String() string  { return "level-" + strings.Repeat("i", int(l)) }
func (l stringerOther) String() string  { return "other-" + strings.Repeat("i", int(l)) }
func (e *stringerError) String() string { return "string " + strings.Repeat("i", e.code) }
func (e *stringerError) Error() string  { return "error" }
func (s stringerSecret) String() string { return "***" }

func TestWithStringer(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		name             string
		expected, actual any
		want             []string
		wantDefault      []string
	}{
		{
			"scalars", stringerLevel(1), stringerLevel(2),
			[]string{"expected: level-i\n", "actual  : level-ii"},
			[]string{"expected: 1\n", "actual  : 2"},
		},
		{
			"different types", stringerLevel(1), stringerOther(1),
			[]string{"assertions.stringerLevel(level-i)", "assertions.stringerOther(other-i)"},
			[]string{"assertions.stringerLevel(1)", "assertions.stringerOther(1)"},
		},
		{
			"String is preferred to Error", &stringerError{1}, &stringerError{2},
			[]string{"expected: string i\n", "actual  : string ii", "Diff:"},
			[]string{"stringerError{code:1}"},
		},
		{
			"String is preferred to Format", big.NewFloat(1.5), big.NewFloat(2.5),
			[]string{"expected: 1.5\n", "actual  : 2.5"},
			[]string{"expected: 1.5\n"},
		},
		{
			"same text",
			stringerSecret{"a"},
			stringerSecret{"b"},
			[]string{`stringerSecret{value:"a"}`, `stringerSecret{value:"b"}`},
			[]string{`stringerSecret{value:"a"}`},
		},
		{
			"String panics on a nil pointer", (*stringerError)(nil), &stringerError{1},
			[]string{"(*assertions.stringerError)(nil)"},
			[]string{"(*assertions.stringerError)(nil)"},
		},
		{
			"one value without String", stringerLevel(1), 1,
			[]string{"assertions.stringerLevel(1)", "int(1)"},
			[]string{"int(1)"},
		},
	} {
		for option, want := range map[bool][]string{true: c.want, false: c.wantDefault} {
			mock := new(mockT)
			if Equal(mock, c.expected, c.actual, buildOptions(WithStringer(option))) {
				t.Errorf("%s: expected Equal to fail", c.name)
			}
			for _, text := range want {
				if !strings.Contains(mock.errorString(), text) {
					t.Errorf("%s, WithStringer(%t): expected %q in: %s", c.name, option, text, mock.errorString())
				}
			}
		}
	}

	for name, assertion := range map[string]func(T) bool{
		"EqualT": func(t T) bool {
			return EqualT(t, stringerLevel(1), stringerLevel(2), buildOptions(WithStringer(true)))
		},
		"EqualValues": func(t T) bool {
			return EqualValues(t, stringerLevel(1), stringerLevel(2), buildOptions(WithStringer(true)))
		},
		"Exactly": func(t T) bool {
			return Exactly(t, stringerLevel(1), stringerLevel(2), buildOptions(WithStringer(true)))
		},
	} {
		mock := new(mockT)
		if assertion(mock) || !strings.Contains(mock.errorString(), "actual  : level-ii") {
			t.Errorf("%s: unexpected message: %s", name, mock.errorString())
		}
	}
}
