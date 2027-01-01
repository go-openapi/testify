// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package yaml

import (
	"flag"
	"testing"

	target "github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

// TestYAMLv4 checks documents that yaml/v3 and yaml/v4 read differently.
//
// They come from the YAML corpus of github.com/go-openapi/conformance-suites.
func TestYAMLv4(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name     string
		doc      string
		expected string // an equivalent document. Empty when the document is not valid.
	}{
		// rejected by yaml/v3
		{"empty key in a block mapping", "a: 1\n: 2", "{a: 1, null: 2}"},
		{"tag before a flow indicator", "[!!str]", `[""]`},
		{"escaped slash", `"a\/b"`, "a/b"},
		{"tab after a sequence indicator", "-\ta", "[a]"},
		{"tab at the start of a block scalar", "a: |\n \tx", `{a: "\tx"}`},
		{"flow entry starting with a colon", "[:a]", `[":a"]`},
		// other value with yaml/v3
		{"block scalar at column 0", "|\nx\n", `"x\n"`},
		{"non-specific tag", "!", `""`},
		// accepted by yaml/v3
		{"comment without a space", "[a]#c", ""},
		{"mapping as a key", "{? a : b}: c", ""},
		// unchanged
		{"repeated key", "{a: 1, a: 2}", ""},
		{"YAML 1.2 directive", "%YAML 1.2\n---\na", ""},
		{"merge key", "{<<: {a: 1}, b: 2}", "{a: 1, b: 2}"},
		{"YAML 1.1 integers", "[0777, 1_000]", "[511, 1000]"},
		{"YAML 1.1 boolean", "yes", "'yes'"},
		{"second document", "a: 1\n---\n[", "a: 1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if tc.expected != "" {
				target.YAMLEq(t, tc.expected, tc.doc)

				return
			}

			r := new(recorder)
			target.False(t, target.YAMLEq(r, "other", tc.doc))
			target.StringContainsT(t, r.message, "needs to be valid yaml")
		})
	}
}

func TestDuplicateKeys(t *testing.T) {
	t.Parallel()

	const duplicates = "{a: 1, a: 2}"

	t.Run("rejected by default", func(t *testing.T) {
		t.Parallel()

		target.False(t, target.New(new(recorder)).YAMLEq("{a: 2}", duplicates))
	})

	t.Run("accepted with the option, the last value wins", func(t *testing.T) {
		t.Parallel()

		a := target.New(t, target.WithYAMLDuplicateKeys(true))
		a.YAMLEq("{a: 2}", duplicates)
		target.False(t, target.New(new(recorder), target.WithYAMLDuplicateKeys(true)).YAMLEq("{a: 1}", duplicates))
	})

	t.Run("the option does not change other documents", func(t *testing.T) {
		t.Parallel()

		a := require.New(t, require.WithYAMLDuplicateKeys(true))
		a.YAMLEq("a: 1", "a: 1\n---\nb: 2") // the first document only
		a.YAMLEq("null", "")
		a.YAMLEq("{a: 1, b: 2}", "{<<: {a: 1}, b: 2}")
		target.False(t, target.New(new(recorder), target.WithYAMLDuplicateKeys(true)).YAMLEq("a", "["))
	})
}

func TestFlag(t *testing.T) {
	// not parallel: uses t.Setenv
	for _, tc := range []struct {
		name     string
		env      string
		args     []string
		expected bool
	}{
		{name: "default"},
		{name: "from flag", args: []string{"-testify.yaml.allowduplicates"}, expected: true},
		{name: "from environment", env: "true", expected: true},
		{name: "flag takes precedence over environment", env: "true", args: []string{"-testify.yaml.allowduplicates=false"}},
		{name: "invalid environment is ignored", env: "maybe"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv(envVarAllowDuplicates, tc.env)

			fs := flag.NewFlagSet(tc.name, flag.ContinueOnError)
			register(fs)
			register(fs) // no panic if the flag already exists
			require.NoError(t, fs.Parse(tc.args))
			target.EqualT(t, tc.expected, allowDuplicates(fs))
		})
	}
}
