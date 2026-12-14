// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package yaml

import (
	"fmt"
	"testing"

	target "github.com/go-openapi/testify/v2/assert"
)

// recorder keeps the message of a failed assertion.
type recorder struct {
	message string
}

func (r *recorder) Errorf(format string, args ...any) {
	r.message = fmt.Sprintf(format, args...)
}

// TestUnsupportedOptions checks that options are not silently ignored with yaml/v3.
func TestUnsupportedOptions(t *testing.T) {
	t.Parallel()

	for name, option := range map[string]target.Option{
		"WithYAML11":            target.WithYAML11(false),
		"WithYAMLDuplicateKeys": target.WithYAMLDuplicateKeys(true),
		"WithYAMLMergeKeys":     target.WithYAMLMergeKeys(true),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			r := new(recorder)
			target.False(t, target.New(r, option).YAMLEq("a: 1", "a: 1"))
			target.StringContainsT(t, r.message, "not supported by the enabled YAML library")
		})
	}

	t.Run("other options are accepted", func(t *testing.T) {
		t.Parallel()

		target.New(t, target.WithHunkSize(2)).YAMLEq("a: 1", "a: 1")
	})
}

func TestUnsupportedOrdered(t *testing.T) {
	t.Parallel()

	target.PanicsWithValue(t, orderedPanic(), func() {
		target.YAMLEqOrdered(new(recorder), "a: 1", "a: 1")
	})
}

func orderedPanic() string {
	return `
The enabled YAML library does not support this assertion!

You should enable go-openapi/go-yaml before running this test,
e.g. by adding the following to your imports:

import (
			_ "github.com/go-openapi/testify/enable/go-yaml/v2"
)

Remove the import of "github.com/go-openapi/testify/enable/yaml/v2" if you have it.
`
}
