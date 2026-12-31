// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package assertions

import (
	"strings"
	"testing"
)

// These tests guard the reflection-based assertion helpers against cyclic
// inputs. Such inputs are legal Go values but would, without an explicit guard,
// drive the helpers into unbounded recursion and overflow the goroutine stack.
//
// A goroutine stack overflow is a fatal runtime error that cannot be recovered,
// so the regression signal is simply that these tests run to completion: before
// the fix, each case crashes the test binary.

type cyclicNode struct {
	Name string
	Next *cyclicNode
}

// TestCopyExportedFieldsCycle covers copyExportedFields (reached via
// EqualExportedValues) with self-referential and mutually-referential pointers.
func TestCopyExportedFieldsCycle(t *testing.T) {
	t.Parallel()

	t.Run("self-referential struct does not overflow the stack", func(t *testing.T) {
		t.Parallel()

		a := &cyclicNode{Name: "node"}
		a.Next = a
		b := &cyclicNode{Name: "node"}
		b.Next = b

		mock := new(mockT)
		// Two structurally identical self-cycles compare as equal.
		if !EqualExportedValues(mock, a, b) {
			t.Errorf("expected structurally identical self-cycles to be equal")
		}
	})

	t.Run("mutually-referential structs do not overflow the stack", func(t *testing.T) {
		t.Parallel()

		a1 := &cyclicNode{Name: "a"}
		a2 := &cyclicNode{Name: "b"}
		a1.Next = a2
		a2.Next = a1

		b1 := &cyclicNode{Name: "a"}
		b2 := &cyclicNode{Name: "b"}
		b1.Next = b2
		b2.Next = b1

		mock := new(mockT)
		if !EqualExportedValues(mock, a1, b1) {
			t.Errorf("expected structurally identical mutual cycles to be equal")
		}
	})

	t.Run("copyExportedFields returns on a direct cycle", func(t *testing.T) {
		t.Parallel()

		a := &cyclicNode{Name: "node"}
		a.Next = a

		// Direct call: the only property under test is that it returns.
		_, err := copyExportedFields(a)
		if err != nil {
			t.Errorf("should not error")
		}
	})
}

// exportedNode reaches other nodes through a pointer, a slice and a map.
type exportedNode struct {
	Name     string
	Next     *exportedNode
	Children []*exportedNode
	Index    map[string]*exportedNode
	internal int
}

// ring returns the first of several nodes linked in a cycle, with one node per name.
func ring(internal int, names ...string) *exportedNode {
	first := &exportedNode{Name: names[0], internal: internal}
	last := first
	for _, name := range names[1:] {
		last.Next = &exportedNode{Name: name, internal: internal}
		last = last.Next
	}
	last.Next = first

	return first
}

// TestEqualExportedValuesCycle checks that the unexported fields of a cyclic value are ignored.
func TestEqualExportedValuesCycle(t *testing.T) {
	t.Parallel()

	throughSlice := func(internal int, name string) *exportedNode {
		root := &exportedNode{Name: "root", internal: internal}
		root.Children = []*exportedNode{{Name: name, Next: root, internal: internal}, root}

		return root
	}
	throughMap := func(internal int, name string) *exportedNode {
		root := &exportedNode{Name: "root", internal: internal}
		root.Index = map[string]*exportedNode{"child": {Name: name, Next: root, internal: internal}, "root": root}

		return root
	}
	shared := func(internal int, name string) []*exportedNode {
		node := &exportedNode{Name: name, internal: internal}

		return []*exportedNode{node, node}
	}

	for name, tc := range map[string]struct {
		expected, actual any
		isEqual          bool
	}{
		"one node":                 {ring(1, "a"), ring(2, "a"), true},
		"one node, other name":     {ring(1, "a"), ring(1, "b"), false},
		"two nodes":                {ring(1, "a", "b"), ring(2, "a", "b"), true},
		"two nodes, other name":    {ring(1, "a", "b"), ring(1, "a", "c"), false},
		"through a slice":          {throughSlice(1, "a"), throughSlice(2, "a"), true},
		"through a slice, other":   {throughSlice(1, "a"), throughSlice(1, "b"), false},
		"through a map":            {throughMap(1, "a"), throughMap(2, "a"), true},
		"through a map, other":     {throughMap(1, "a"), throughMap(1, "b"), false},
		"shared pointer":           {shared(1, "a"), shared(2, "a"), true},
		"shared and equal targets": {shared(1, "a"), []*exportedNode{{Name: "a"}, {Name: "a"}}, true},
		"shared pointer, other":    {shared(1, "a"), []*exportedNode{{Name: "a"}, {Name: "b"}}, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			mock := new(mockT)
			shouldPassOrFail(t, mock, EqualExportedValues(mock, tc.expected, tc.actual), tc.isEqual)
		})
	}
}

// TestEqualExportedValuesSameAddress compares structs with a pointer to their own first field.
//
// Both have the same address, but this is not a cycle.
func TestEqualExportedValuesSameAddress(t *testing.T) {
	t.Parallel()

	type inner struct {
		A        int
		internal int
	}
	type outer struct {
		First inner
		Ptr   *inner
	}
	build := func(a, internal int) *outer {
		o := &outer{First: inner{a, internal}}
		o.Ptr = &o.First

		return o
	}

	mock := new(mockT)
	shouldPassOrFail(t, mock, EqualExportedValues(mock, build(1, 1), build(1, 2)), true)

	mock = new(mockT)
	shouldPassOrFail(t, mock, EqualExportedValues(mock, build(1, 1), build(2, 1)), false)
}

// TestEqualExportedValuesSelfContained checks that slices and maps that contain themselves are rejected.
//
// Copying such a value is possible, but fmt overflows the stack when it prints one.
func TestEqualExportedValuesSelfContained(t *testing.T) {
	t.Parallel()

	slice := []any{nil}
	slice[0] = slice
	object := make(map[string]any)
	object["self"] = object

	for name, value := range map[string]any{"slice": slice, "map": object} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			mock := new(mockT)
			shouldPassOrFail(t, mock, EqualExportedValues(mock, value, value), false)
			if want := "stopped recursing value"; !strings.Contains(mock.errorString(), want) {
				t.Errorf("expected the failure to contain %q, got:%s", want, mock.errorString())
			}
		})
	}
}

// selfPtr is a pointer type that can point to a value of its own type, allowing
// the construction of a pointer chain that cycles back on itself.
type selfPtr *selfPtr

// TestIsEmptyValueCycle covers isEmptyValue (reached via Empty/NotEmpty/Zero)
// with a cyclic pointer chain.
func TestIsEmptyValueCycle(t *testing.T) {
	t.Parallel()

	var p selfPtr
	p = &p // p points to itself

	mock := new(mockT)

	// A non-nil, cyclic pointer chain is not empty; the assertions must agree
	// and, above all, must not recurse forever.
	empty := Empty(mock, p)
	notEmpty := NotEmpty(new(mockT), p)

	if empty {
		t.Errorf("expected a non-nil cyclic pointer to be reported as not empty")
	}
	if empty == notEmpty {
		t.Errorf("Empty and NotEmpty must be complementary, got Empty=%t NotEmpty=%t", empty, notEmpty)
	}

	// The same cycle, going through an interface: a holds a pointer to itself.
	var a any
	a = &a

	if Empty(new(mockT), &a) {
		t.Errorf("expected a non-nil cyclic pointer through an interface to be reported as not empty")
	}
	if !NotEmpty(new(mockT), &a) {
		t.Errorf("expected NotEmpty to pass on a non-nil cyclic pointer through an interface")
	}
}

// cyclicError is an error whose Unwrap chain can be made to cycle.
type cyclicError struct {
	msg  string
	next error
}

func (e *cyclicError) Error() string { return e.msg }
func (e *cyclicError) Unwrap() error { return e.next }

// multiCyclicError exercises the Unwrap() []error branch of the chain walker.
type multiCyclicError struct {
	msg  string
	errs []error
}

func (e *multiCyclicError) Error() string   { return e.msg }
func (e *multiCyclicError) Unwrap() []error { return e.errs }

// TestUnwrapAllCycle covers unwrapAll (reached when formatting error chains in
// ErrorIs/NotErrorIs failure messages) with cyclic Unwrap chains.
//
// Note: we deliberately test unwrapAll directly rather than through the public
// ErrorIs/NotErrorIs assertions. Those call the standard library's errors.Is
// first, which itself walks the Unwrap chain without cycle detection and so
// hangs on a cyclic chain before our formatter is ever reached. Guarding that
// would mean reimplementing errors.Is and diverging from standard-library
// semantics, which is out of scope here. unwrapAll is hardened on its own so
// that our code never contributes an unbounded recursion of its own.
func TestUnwrapAllCycle(t *testing.T) {
	t.Parallel()

	t.Run("single Unwrap cycle does not overflow the stack", func(t *testing.T) {
		t.Parallel()

		e := &cyclicError{msg: "boom"}
		e.next = e // self-cycle

		errs := unwrapAll(e)
		if len(errs) == 0 {
			t.Fatalf("expected at least the head error")
		}
	})

	t.Run("multi Unwrap cycle does not overflow the stack", func(t *testing.T) {
		t.Parallel()

		leaf := &cyclicError{msg: "leaf"}
		root := &multiCyclicError{msg: "root"}
		root.errs = []error{leaf, root} // root references itself

		errs := unwrapAll(root)
		if len(errs) == 0 {
			t.Fatalf("expected at least the head error")
		}
	})
}
