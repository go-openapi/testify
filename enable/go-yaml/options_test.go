// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package yaml

import (
	"flag"
	"testing"
	"time"

	yamlerrors "github.com/go-openapi/go-yaml/errors"

	target "github.com/go-openapi/testify/v2/assert"
	yamlstub "github.com/go-openapi/testify/v2/enable/stubs/yaml"
	"github.com/go-openapi/testify/v2/require"
)

func TestFlags(t *testing.T) {
	// not parallel: uses t.Setenv
	for _, tc := range []struct {
		name     string
		env      map[string]string
		args     []string
		expected cliFlags
	}{
		{name: "defaults"},
		{
			name:     "from flags",
			args:     []string{"-testify.yaml.v11", "-testify.yaml.allowduplicates", "-testify.yaml.mergekeys"},
			expected: cliFlags{yaml11: true, allowDuplicates: true, mergeKeys: true},
		},
		{
			name:     "from environment",
			env:      map[string]string{envVarYAML11: "true", envVarAllowDuplicates: "1", envVarMergeKeys: "true"},
			expected: cliFlags{yaml11: true, allowDuplicates: true, mergeKeys: true},
		},
		{
			name:     "flags take precedence over environment",
			env:      map[string]string{envVarYAML11: "true", envVarAllowDuplicates: "true"},
			args:     []string{"-testify.yaml.v11=false"},
			expected: cliFlags{allowDuplicates: true},
		},
		{
			name: "invalid environment is ignored",
			env:  map[string]string{envVarYAML11: "maybe"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv(envVarYAML11, "")
			t.Setenv(envVarAllowDuplicates, "")
			t.Setenv(envVarMergeKeys, "")
			for k, v := range tc.env {
				t.Setenv(k, v)
			}

			var f cliFlags
			fs := flag.NewFlagSet(tc.name, flag.ContinueOnError)
			f.register(fs)
			require.NoError(t, fs.Parse(tc.args))
			target.Equal(t, tc.expected, f)
		})
	}
}

func TestInitRegistersFlags(t *testing.T) {
	t.Parallel()

	target.NotNil(t, flag.Lookup("testify.yaml.v11"))
	target.NotNil(t, flag.Lookup("testify.yaml.allowduplicates"))
	target.NotNil(t, flag.Lookup("testify.yaml.mergekeys"))
}

func TestUnmarshalYAML11(t *testing.T) {
	t.Parallel()

	const doc = `
base: &base {p: 1}
derived:
  <<: *base
  q: 2
date: 2020-01-02
octal: 017
sep: 1_000
bool: yes
`
	var v any
	f := cliFlags{yaml11: true}
	require.NoError(t, unmarshal([]byte(doc), &v, f))
	target.Equal(t, map[string]any{
		"base":    map[string]any{"p": uint64(1)},
		"derived": map[string]any{"p": uint64(1), "q": uint64(2)},
		"date":    time.Date(2020, time.January, 2, 0, 0, 0, 0, time.UTC),
		"octal":   uint64(15),
		"sep":     uint64(1000),
		"bool":    true,
	}, v)

	t.Run("a %YAML directive takes precedence", func(t *testing.T) {
		t.Parallel()

		var v any
		require.NoError(t, unmarshal([]byte("%YAML 1.2\n---\na: yes"), &v, f))
		target.Equal(t, map[string]any{"a": "yes"}, v)
	})
}

func TestUnmarshalDuplicates(t *testing.T) {
	t.Parallel()

	const doc = "a: 1\na: 2"

	t.Run("rejected by default", func(t *testing.T) {
		t.Parallel()

		var v any
		f := cliFlags{}
		target.ErrorIs(t, unmarshal([]byte(doc), &v, f), yamlerrors.ErrDuplicateKey)
	})

	t.Run("allowed with allowduplicates, the last value wins", func(t *testing.T) {
		t.Parallel()

		var v any
		f := cliFlags{allowDuplicates: true}
		require.NoError(t, unmarshal([]byte(doc), &v, f))
		target.Equal(t, map[string]any{"a": uint64(2)}, v)
	})
}

func TestSettingsOverrideFlags(t *testing.T) {
	t.Parallel()

	yes, no := true, false
	f := cliFlags{yaml11: true, mergeKeys: true}

	target.Equal(t, f, f.with(yamlstub.Settings{}))
	target.Equal(t,
		cliFlags{allowDuplicates: true, mergeKeys: true},
		f.with(yamlstub.Settings{YAML11: &no, DuplicateKeys: &yes}),
	)
	target.Equal(t, cliFlags{yaml11: true, mergeKeys: true}, f, "the flags must not change")
}

// TestOptions checks the options passed to New, with assertions that fail without them.
func TestOptions(t *testing.T) {
	t.Parallel()

	const (
		merge      = "{<<: {a: 1}, b: yes}"
		duplicates = "{a: 1, a: 2}"
	)

	t.Run("without options", func(t *testing.T) {
		t.Parallel()

		a := target.New(new(testing.T))
		target.False(t, a.YAMLEq("{b: yes, a: 1}", merge))
		target.False(t, a.YAMLEq("{a: 2}", duplicates))
		target.False(t, a.YAMLEq("a: true", "a: yes"))
	})

	t.Run("WithYAMLMergeKeys", func(t *testing.T) {
		t.Parallel()

		a := target.New(t, target.WithYAMLMergeKeys(true))
		a.YAMLEq("{a: 1, b: 'yes'}", merge)
		a.YAMLEqOrdered("{b: 'yes', a: 1}", merge)
	})

	t.Run("WithYAMLDuplicateKeys", func(t *testing.T) {
		t.Parallel()

		a := target.New(t, target.WithYAMLDuplicateKeys(true))
		a.YAMLEq("{a: 2}", duplicates)
		a.YAMLEqOrdered("{a: 2, b: 0}", "{a: 1, b: 0, a: 2}")
	})

	t.Run("WithYAML11", func(t *testing.T) {
		t.Parallel()

		r := require.New(t, require.WithYAML11(true))
		r.YAMLEq("{a: 1, b: true}", merge)
		r.YAMLEqf("a: 8", "a: 010", "message %d", 1)
		r.YAMLEq("%YAML 1.2\n---\na: 'yes'", "%YAML 1.2\n---\na: yes")
	})

	t.Run("options are combined", func(t *testing.T) {
		t.Parallel()

		a := target.New(t, target.WithYAMLMergeKeys(true), target.WithYAMLDuplicateKeys(true))
		a.YAMLEq("{a: 3, b: 2}", "{<<: {a: 1, b: 2}, a: 2, a: 3}")
	})
}
