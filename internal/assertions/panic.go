// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package assertions

import (
	"errors"
	"fmt"
	"reflect"
	"runtime"
	"runtime/debug"
)

// PanicAssertionFunc is a common function prototype when validating a panic value.  Can be useful
// for table driven tests.
type PanicAssertionFunc func(t T, f func(), msgAndArgs ...any) bool

// Panics asserts that the code inside the specified function panics.
//
// # Usage
//
//	assertions.Panics(t, func(){ GoCrazy() })
//
// # Examples
//
//	success: func() { panic("panicking") }
//	failure: func() { }
func Panics(t T, f func(), msgAndArgs ...any) bool {
	// Domain: panic
	// Opposite: NotPanics
	if h, ok := t.(H); ok {
		h.Helper()
	}

	if funcDidPanic, panicValue, _ := didPanic(f); !funcDidPanic {
		return Fail(t, fmt.Sprintf("func should panic\n\tPanic value:\t%#v", panicValue), msgAndArgs...)
	}

	return true
}

// PanicsWithValue asserts that the code inside the specified function panics,
// and that the recovered panic value equals the expected panic value.
//
// Values are compared with ==, so two pointers or two errors are equal only if they are identical.
// Values that == cannot compare, such as slices and maps, are compared like [Equal] does.
//
// # Usage
//
//	assertions.PanicsWithValue(t, "crazy error", func(){ GoCrazy() })
//
// # Examples
//
//	success: "panicking", func() { panic("panicking") }
//	failure: "panicking", func() { }
func PanicsWithValue(t T, expected any, f func(), msgAndArgs ...any) bool {
	// Domain: panic
	if h, ok := t.(H); ok {
		h.Helper()
	}

	funcDidPanic, panicValue, panickedStack := didPanic(f)
	if !funcDidPanic {
		return Fail(t, fmt.Sprintf("func should panic\n\tPanic value:\t%#v", panicValue), msgAndArgs...)
	}
	if !panicValuesAreEqual(expected, panicValue) {
		return Fail(t, fmt.Sprintf("func should panic with value:\t%#v\n\tPanic value:\t%#v\n\tPanic stack:\t%s", expected, panicValue, panickedStack), msgAndArgs...)
	}

	return true
}

// PanicsWithError asserts that the code inside the specified function panics,
// and that the recovered panic value is an error that satisfies the [EqualError] comparison.
//
// # Usage
//
//	assertions.PanicsWithError(t, "crazy error", func(){ GoCrazy() })
//
// # Examples
//
//	success: ErrTest.Error(), func() { panic(ErrTest) }
//	failure: ErrTest.Error(), func() { }
func PanicsWithError(t T, errString string, f func(), msgAndArgs ...any) bool {
	// Domain: panic
	if h, ok := t.(H); ok {
		h.Helper()
	}

	funcDidPanic, panicValue, panickedStack := didPanic(f)
	if !funcDidPanic {
		return Fail(t, fmt.Sprintf("func should panic\n\tPanic value:\t%#v", panicValue), msgAndArgs...)
	}
	panicErr, isError := panicValue.(error)
	if !isError || panicErr.Error() != errString {
		msg := fmt.Sprintf("func should panic with error message:\t%#v\n", errString)
		if isError {
			msg += fmt.Sprintf("\tError message:\t%#v\n", panicErr.Error())
		}
		msg += fmt.Sprintf("\tPanic value:\t%#v\n", panicValue)
		msg += fmt.Sprintf("\tPanic stack:\t%s\n", panickedStack)
		return Fail(t, msg, msgAndArgs...)
	}

	return true
}

// PanicsWithErrorIs asserts that the code inside the specified function panics,
// and that the recovered panic value is an error with target in its chain.
//
// This is a wrapper for [errors.Is]. Use [PanicsWithError] to compare the text of the error.
//
// # Usage
//
//	assertions.PanicsWithErrorIs(t, io.EOF, func(){ GoCrazy() })
//
// # Examples
//
//	success: ErrTest, func() { panic(fmt.Errorf("wrap: %w", ErrTest)) }
//	failure: ErrTest, func() { panic(io.EOF) }
func PanicsWithErrorIs(t T, target error, f func(), msgAndArgs ...any) bool {
	// Domain: panic
	if h, ok := t.(H); ok {
		h.Helper()
	}

	funcDidPanic, panicValue, panickedStack := didPanic(f)
	if !funcDidPanic {
		return Fail(t, fmt.Sprintf("func should panic\n\tPanic value:\t%#v", panicValue), msgAndArgs...)
	}

	panicErr, isError := panicValue.(error)
	if isError && errors.Is(panicErr, target) {
		return true
	}

	var targetText string
	if target != nil {
		targetText = target.Error()
	}

	msg := fmt.Sprintf("func should panic with target error in chain:\t%s\n", truncatingFormat("%q", targetText))
	if isError {
		msg += fmt.Sprintf("\tError chain:\t%s\n", truncatingFormat("%s", buildErrorChainString(panicErr, false)))
	}
	msg += fmt.Sprintf("\tPanic value:\t%#v\n", panicValue)
	msg += fmt.Sprintf("\tPanic stack:\t%s\n", panickedStack)

	return Fail(t, msg, msgAndArgs...)
}

// NotPanics asserts that the code inside the specified function does NOT panic.
//
// # Usage
//
//	assertions.NotPanics(t, func(){ RemainCalm() })
//
// # Examples
//
//	success: func() { }
//	failure: func() { panic("panicking") }
func NotPanics(t T, f func(), msgAndArgs ...any) bool {
	// Domain: panic
	if h, ok := t.(H); ok {
		h.Helper()
	}

	if funcDidPanic, panicValue, panickedStack := didPanic(f); funcDidPanic {
		return Fail(t, fmt.Sprintf("func should not panic\n\tPanic value:\t%v\n\tPanic stack:\t%s", panicValue, panickedStack), msgAndArgs...)
	}

	return true
}

// panicValuesAreEqual compares values with ==, or with ObjectsAreEqual when == would panic.
func panicValuesAreEqual(expected, actual any) bool {
	// This checks the values, not only their types: a struct may hold a slice in a field of type any.
	if reflect.ValueOf(expected).Comparable() && reflect.ValueOf(actual).Comparable() {
		return expected == actual
	}

	return ObjectsAreEqual(expected, actual)
}

// didPanic returns true if the function passed to it panics. Otherwise, it returns false.
func didPanic(f func()) (didPanic bool, message any, stack string) {
	didPanic = true

	defer func() {
		message = recover()
		if didPanic {
			stack = string(debug.Stack())
		}
		// Go 1.21 introduces runtime.PanicNilError on panic(nil),
		// so maintain the same logic going forward (https://github.com/golang/go/issues/25448).
		if _, ok := message.(*runtime.PanicNilError); ok {
			message = nil
		}
	}()

	// call the target function
	f()
	didPanic = false

	return
}
