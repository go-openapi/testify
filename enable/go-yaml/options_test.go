// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package yaml

import (
	"flag"
	"testing"
	"time"

	yamlerrors "github.com/go-openapi/go-yaml/errors"

	target "github.com/go-openapi/testify/v2/assert"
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
			args:     []string{"-testify.yaml.v11", "-testify.yaml.allowduplicates"},
			expected: cliFlags{yaml11: true, allowDuplicates: true},
		},
		{
			name:     "from environment",
			env:      map[string]string{envVarYAML11: "true", envVarAllowDuplicates: "1"},
			expected: cliFlags{yaml11: true, allowDuplicates: true},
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
	require.NoError(t, f.unmarshal([]byte(doc), &v))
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
		require.NoError(t, f.unmarshal([]byte("%YAML 1.2\n---\na: yes"), &v))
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
		target.ErrorIs(t, f.unmarshal([]byte(doc), &v), yamlerrors.ErrDuplicateKey)
	})

	t.Run("allowed with allowduplicates, the last value wins", func(t *testing.T) {
		t.Parallel()

		var v any
		f := cliFlags{allowDuplicates: true}
		require.NoError(t, f.unmarshal([]byte(doc), &v))
		target.Equal(t, map[string]any{"a": uint64(2)}, v)
	})
}
