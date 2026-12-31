// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package spew_test

import (
	"iter"
	"maps"
	"strings"
	"testing"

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
