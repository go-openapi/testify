// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package yaml

import (
	"testing"

	target "github.com/go-openapi/testify/v2/assert"
)

// TestYAML12 checks the differences with yaml/v3 listed in the package documentation.
func TestYAML12(t *testing.T) {
	t.Parallel()

	const (
		merged = `
base: &base {p: 1}
derived:
  <<: *base
  q: 2
`
		expanded = `
base: {p: 1}
derived: {p: 1, q: 2}
`
		yaml11 = "%YAML 1.1\n---"
	)

	t.Run("merge key is an ordinary key", func(t *testing.T) {
		t.Parallel()
		target.False(t, target.YAMLEq(new(testing.T), expanded, merged))
	})

	t.Run("merge key is merged with the YAML 1.1 directive", func(t *testing.T) {
		t.Parallel()
		target.YAMLEq(t, expanded, yaml11+merged)
	})

	t.Run("scalars follow the YAML 1.2 core schema", func(t *testing.T) {
		t.Parallel()
		target.YAMLUnmarshalAsT(t,
			map[string]any{"date": "2020-01-02", "zero": uint64(17), "sep": "1_000", "neg": int64(-1)},
			"{date: 2020-01-02, zero: 017, sep: 1_000, neg: -1}",
		)
	})

	t.Run("syntax error in the second document", func(t *testing.T) {
		t.Parallel()
		target.False(t, target.YAMLEq(new(testing.T), "a: b\n---\nc: [", "a: b"))
	})
}
