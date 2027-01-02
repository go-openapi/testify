// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package assertions

import (
	"errors"
	"fmt"
	"io"
	"iter"
	"slices"
	"strings"
	"testing"
)

func TestPanicDidPanic(t *testing.T) {
	t.Parallel()

	const panicMsg = "Panic!"

	if funcDidPanic, msg, _ := didPanic(func() {
		panic(panicMsg)
	}); !funcDidPanic || msg != panicMsg {
		t.Error("didPanic should return true, panicMsg")
	}

	{
		funcDidPanic, msg, _ := didPanic(func() {
			err := errors.New("test")
			panic(err)
		})
		if !funcDidPanic {
			t.Error("didPanic should have panicked")
		}
		if msg == nil {
			t.Errorf("didPanic should have returned something, but got nil")
		}
	}

	{
		// Go 1.21+ wraps panic(nil) as runtime.PanicNilError;
		// didPanic normalizes the message back to nil.
		funcDidPanic, msg, _ := didPanic(func() {
			panic(nil) //nolint:nilness // deliberate: testing the panic(nil) edge case
		})
		if !funcDidPanic {
			t.Error("didPanic should have panicked on panic(nil)")
		}
		if msg != nil {
			t.Errorf("didPanic should have normalized panic(nil) message to nil, got %v", msg)
		}
	}

	if funcDidPanic, _, _ := didPanic(func() {
	}); funcDidPanic {
		t.Error("didPanic should return false")
	}
}

func TestPanics(t *testing.T) {
	t.Parallel()
	mock := new(mockT)

	if !Panics(mock, func() {
		panic("Panic!")
	}) {
		t.Error("Panics should return true")
	}

	if Panics(mock, func() {
	}) {
		t.Error("Panics should return false")
	}
}

func TestPanicsWithValue(t *testing.T) {
	t.Parallel()
	mock := new(mockT)

	if !PanicsWithValue(mock, "Panic!", func() {
		panic("Panic!")
	}) {
		t.Error("PanicsWithValue should return true")
	}

	{
		err := errors.New("test")
		if !PanicsWithValue(mock, err, func() {
			panic(err) // panic no longer supports a nil argument
		}) {
			t.Error("PanicsWithValue should return true")
		}
	}

	if PanicsWithValue(mock, "Panic!", func() {
	}) {
		t.Error("PanicsWithValue should return false")
	}

	if PanicsWithValue(mock, "at the disco", func() {
		panic("Panic!")
	}) {
		t.Error("PanicsWithValue should return false")
	}
}

// TestPanicsWithValueComparison checks that values are compared with ==, or deeply when == cannot compare them.
func TestPanicsWithValueComparison(t *testing.T) {
	t.Parallel()

	type withAny struct {
		ID    int
		Value any
	}
	type withSlice struct{ Values []int }
	number := new(1)
	fn := func() {}

	for name, tc := range map[string]struct {
		expected, actual any
		isEqual          bool
	}{
		"slices":                      {[]int{1, 2}, []int{1, 2}, true},
		"different slices":            {[]int{1, 2}, []int{1, 3}, false},
		"slices of different types":   {[]int{1}, []int64{1}, false},
		"bytes":                       {[]byte("a"), []byte("a"), true},
		"maps":                        {map[string]int{"a": 1}, map[string]int{"a": 1}, true},
		"different maps":              {map[string]int{"a": 1}, map[string]int{"a": 2}, false},
		"slice fields":                {withSlice{[]int{1}}, withSlice{[]int{1}}, true},
		"different slice fields":      {withSlice{[]int{1}}, withSlice{[]int{2}}, false},
		"slices in any fields":        {withAny{1, []int{1}}, withAny{1, []int{1}}, true},
		"other slices in any fields":  {withAny{1, []int{1}}, withAny{1, []int{2}}, false},
		"slice and int in any fields": {withAny{1, []int{1}}, withAny{1, 1}, false},
		"arrays of slices":            {[1]any{[]int{1}}, [1]any{[]int{1}}, true},
		"functions":                   {fn, fn, false},
		"slice and nil":               {[]int{1}, nil, false},
		"slice and string":            {[]int{1}, "a", false},
		"comparable structs":          {withAny{1, "a"}, withAny{1, "a"}, true},
		"int and int64":               {1, int64(1), false},
		"nil":                         {nil, nil, true},
		"same pointer":                {number, number, true},
		"pointers to equal values":    {new(1), new(1), false},
		"errors with the same text":   {errors.New("a"), errors.New("a"), false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			mock := new(mockT)
			shouldPassOrFail(t, mock, PanicsWithValue(mock, tc.expected, func() { panic(tc.actual) }), tc.isEqual)

			mock = new(mockT)
			shouldPassOrFail(t, mock, PanicsWithValue(mock, tc.actual, func() { panic(tc.expected) }), tc.isEqual)
		})
	}
}

func TestPanicsWithError(t *testing.T) {
	t.Parallel()

	mock := new(mockT)
	succeeded := PanicsWithError(mock, "panic", func() {
		panic(errors.New("panic"))
	})
	shouldPassOrFail(t, mock, succeeded, true)
}

func TestPanicsWithErrorIs(t *testing.T) {
	t.Parallel()

	for c := range panicsWithErrorIsCases() {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			mock := new(mockT)
			shouldPassOrFail(t, mock, PanicsWithErrorIs(mock, c.target, c.f), c.result)
		})
	}
}

func TestPanicNotPanics(t *testing.T) {
	t.Parallel()
	mock := new(mockT)

	if !NotPanics(mock, func() {
	}) {
		t.Error("NotPanics should return true")
	}

	if NotPanics(mock, func() {
		panic("Panic!")
	}) {
		t.Error("NotPanics should return false")
	}
}

func TestPanicCallerInfoWithAutogeneratedFunctions(t *testing.T) {
	t.Parallel()

	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("testAutogeneratedFunction should not panic: %v", r)
			}
		}()
		testAutogeneratedFunction()
	}()
}

func TestPanicsWithErrorMessages(t *testing.T) {
	t.Parallel()

	runFailCases(t, panicsWithErrorFailCases())
	runFailCases(t, panicsWithErrorIsFailCases())

	t.Run("string-panic-has-no-error-message-label", func(t *testing.T) {
		t.Parallel()

		mock := new(mockT)
		PanicsWithError(mock, "expected panic msg", func() {
			panic("actual panic msg")
		})
		if strings.Contains(mock.errorString(), "Error message:") {
			t.Error("PanicsWithError should not report error message if not due an error")
		}
	})
}

// =======================================
// TestPanicsWithErrorMessages
// =======================================

func panicsWithErrorFailCases() iter.Seq[failCase] {
	return slices.Values([]failCase{
		{
			name:         "PanicsWithError/no-panic",
			assertion:    func(t T) bool { return PanicsWithError(t, "Panic!", func() {}) },
			wantContains: []string{"Panic value:"},
		},
		{
			name: "PanicsWithError/wrong-error",
			assertion: func(t T) bool {
				return PanicsWithError(t, "expected panic err msg", func() {
					panic(errors.New("actual panic err msg"))
				})
			},
			wantContains: []string{"Error message:", "actual panic err msg"},
		},
		{
			name: "PanicsWithError/wrapped-error",
			assertion: func(t T) bool {
				return PanicsWithError(t, "expected panic err msg", func() {
					panic(&PanicsWrapperError{"wrapped", errors.New("actual panic err msg")})
				})
			},
			wantContains: []string{"Error message:", "wrapped: actual panic err msg"},
		},
		{
			name: "PanicsWithError/string-panic",
			assertion: func(t T) bool {
				return PanicsWithError(t, "expected panic msg", func() {
					panic("actual panic msg")
				})
			},
			wantContains: []string{"Panic value:", "actual panic msg"},
		},
	})
}

type panicsWithErrorIsCase struct {
	name   string
	target error
	f      func()
	result bool
}

func panicsWithErrorIsCases() iter.Seq[panicsWithErrorIsCase] {
	return slices.Values([]panicsWithErrorIsCase{
		{"same error", io.EOF, func() { panic(io.EOF) }, true},
		{"wrapped error", io.EOF, func() { panic(fmt.Errorf("wrap: %w", io.EOF)) }, true},
		{"joined error", io.EOF, func() { panic(errors.Join(ErrTest, io.EOF)) }, true},
		{"other error with the same text", io.EOF, func() { panic(errors.New(io.EOF.Error())) }, false},
		{"not an error", io.EOF, func() { panic(io.EOF.Error()) }, false},
		{"panic with nil", io.EOF, func() { panic(nil) }, false},
		{"no panic", io.EOF, func() {}, false},
		{"nil target", nil, func() { panic(io.EOF) }, false},
		{"nil target, no panic", nil, func() {}, false},
	})
}

func panicsWithErrorIsFailCases() iter.Seq[failCase] {
	return slices.Values([]failCase{
		{
			name:         "PanicsWithErrorIs/no-panic",
			assertion:    func(t T) bool { return PanicsWithErrorIs(t, io.EOF, func() {}) },
			wantContains: []string{"func should panic", "Panic value:"},
		},
		{
			name: "PanicsWithErrorIs/other-error",
			assertion: func(t T) bool {
				return PanicsWithErrorIs(t, io.EOF, func() { panic(fmt.Errorf("wrap: %w", ErrTest)) })
			},
			wantContains: []string{
				`func should panic with target error in chain:	"EOF"`, "Error chain:", `"wrap: ` + ErrTest.Error() + `"`, "Panic stack:",
			},
		},
		{
			name:         "PanicsWithErrorIs/not-an-error",
			assertion:    func(t T) bool { return PanicsWithErrorIs(t, io.EOF, func() { panic("EOF") }) },
			wantContains: []string{`Panic value:	"EOF"`},
		},
	})
}

type PanicsWrapperError struct {
	Prefix string
	Err    error
}

func (e PanicsWrapperError) Error() string {
	return e.Prefix + ": " + e.Err.Error()
}

func testAutogeneratedFunction() {
	defer func() {
		if err := recover(); err == nil {
			panic("did not panic")
		}
		CallerInfo()
	}()
	t := struct {
		io.Closer
	}{}
	c := t
	c.Close()
}
