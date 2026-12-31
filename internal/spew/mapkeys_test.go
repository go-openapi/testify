// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package spew_test

import (
	"iter"
	"maps"
	"strings"
	"testing"
	"time"

	"github.com/go-openapi/testify/v2/internal/spew"
)

// diffConfig is the configuration used to compare values in assertions.
func diffConfig() *spew.ConfigState {
	return &spew.ConfigState{
		Indent:                  " ",
		DisablePointerAddresses: true,
		DisableCapacities:       true,
		SortKeys:                true,
		SpewKeys:                true,
		DisableMethods:          true,
		EnableTimeStringer:      true,
	}
}

// TestMapKeysFromUnexportedField dumps maps held by an unexported field.
//
// Their keys are read-only: calling Interface() on them panics.
func TestMapKeysFromUnexportedField(t *testing.T) {
	t.Parallel()

	for name, value := range unexportedMaps() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if !strings.Contains(diffConfig().Sdump(value), "(len=5)") {
				t.Errorf("expected a dump of the map, got: %s", diffConfig().Sdump(value))
			}
		})
	}
}

func unexportedMaps() iter.Seq2[string, any] {
	type key struct {
		A int
		b string
	}
	ptrTo := func(i int) *int { return &i }

	return maps.All(map[string]any{
		"struct": struct{ m map[key]int }{map[key]int{{1, "a"}: 1, {1, "b"}: 2, {2, "a"}: 3, {3, "a"}: 4, {4, "a"}: 5}},
		"any":    struct{ m map[any]int }{map[any]int{1: 1, "a": 2, nil: 3, 2.5: 4, key{1, "a"}: 5}},
		"pointer": struct{ m map[*int]int }{map[*int]int{
			ptrTo(1): 1, ptrTo(2): 2, ptrTo(3): 3, ptrTo(4): 4, nil: 5,
		}},
	})
}

// TestMapKeysOrder checks that dumping a map several times always yields the same output.
func TestMapKeysOrder(t *testing.T) {
	t.Parallel()

	const attempts = 50

	for name, value := range sortableMaps() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			want := diffConfig().Sdump(value)
			for range attempts {
				if got := diffConfig().Sdump(value); got != want {
					t.Fatalf("expected a stable output, got:\n%s\nthen:\n%s", want, got)
				}
			}
		})
	}
}

func sortableMaps() iter.Seq2[string, any] {
	type key struct {
		A int
		b string
	}
	// UTC times: the content of the local time.Location changes when it is first used.
	t0 := time.Date(2006, time.January, 2, 15, 4, 5, 0, time.UTC)
	t1, t2 := t0.Add(time.Hour), t0.Add(2*time.Hour)

	arrays := map[[2]int]int{{1, 1}: 1, {1, 2}: 2, {2, 1}: 3, {0, 9}: 4, {0, 1}: 5}
	nested := map[[2][1]string]int{{{"a"}, {"b"}}: 1, {{"a"}, {"c"}}: 2, {{"b"}, {"a"}}: 3, {{"a"}, {"a"}}: 4}
	structs := map[[1]key]int{{{1, "a"}}: 1, {{1, "b"}}: 2, {{2, "a"}}: 3, {{3, "a"}}: 4}
	interfaces := map[[1]any]int{{1}: 1, {"a"}: 2, {nil}: 3, {2.5}: 4}
	times := map[time.Time]int{t0: 1, t1: 2, t2: 3}
	timeArrays := map[[2]time.Time]int{{t0, t1}: 1, {t0, t2}: 2, {t1, t0}: 3, {t0, t0}: 4}
	timePtrArrays := map[[2]*time.Time]int{{nil, nil}: 1, {nil, &t0}: 2, {nil, &t1}: 3, {&t0, nil}: 4}

	return maps.All(map[string]any{
		"array":                        arrays,
		"array/unexported":             struct{ m map[[2]int]int }{arrays},
		"nested array":                 nested,
		"nested array/unexported":      struct{ m map[[2][1]string]int }{nested},
		"array of struct":              structs,
		"array of struct/unexported":   struct{ m map[[1]key]int }{structs},
		"array of any":                 interfaces,
		"array of any/unexported":      struct{ m map[[1]any]int }{interfaces},
		"time":                         times,
		"time/unexported":              struct{ m map[time.Time]int }{times},
		"array of time":                timeArrays,
		"array of time/unexported":     struct{ m map[[2]time.Time]int }{timeArrays},
		"array of time pointers":       timePtrArrays,
		"array of time ptr/unexported": struct{ m map[[2]*time.Time]int }{timePtrArrays},
	})
}

// TestMapKeysArrayOrder checks that arrays are compared element by element.
func TestMapKeysArrayOrder(t *testing.T) {
	t.Parallel()

	type unexported struct{ m map[[2]int]string }
	got := diffConfig().Sdump(unexported{map[[2]int]string{{10, 1}: "fourth", {2, 1}: "second", {2, 3}: "third", {1, 9}: "first"}})

	last := -1
	for _, value := range []string{"first", "second", "third", "fourth"} {
		pos := strings.Index(got, value)
		if pos <= last {
			t.Fatalf("expected %q in ascending order, got:\n%s", value, got)
		}
		last = pos
	}
}
