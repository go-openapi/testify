// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package assertions

import (
	"slices"

	"github.com/go-openapi/testify/v2/internal/assertions/enable/yaml"
)

// Option to modify the behavior of an assertion.
//
// Options are specified when building an assertion type with [New].
//
// [WithHunkSize] modifies the context-width ("hunk") of the diff reported on the family of Equal assertions.
//
// [WithYAML11], [WithYAMLDuplicateKeys] and [WithYAMLMergeKeys] modify how YAML assertions read documents.
type Option func(o options) options

type options struct {
	hunkSize int
	yaml     yaml.Settings
}

// BuildOptions compound multiple options.
//
// The result is an opaque "any" on purpose: options remain unexported.
func BuildOptions(opts []Option) any {
	// excluded: don't re-export this function in generated packages.
	var o options

	for _, apply := range opts {
		o = apply(o)
	}

	return o
}

// WithHunkSize sets how many unchanged lines the diff shows around each change.
//
// The diff appears in the failure message of [Equal], [EqualT], [EqualValues],
// [EqualExportedValues] and [Exactly], whenever both values are a struct, map, slice, array
// or string. The default is 1. A value below 1 is clamped to 1, and a value larger than the
// rendered value prints it whole.
//
// [ElementsMatch] also shows this diff when it leaves a single element unmatched in each list.
//
// Pass it to [New], which is the only place options are read:
//
//	a := assert.New(t, assert.WithHunkSize(4))
//	a.Equal(expected, actual)
func WithHunkSize(n int) Option {
	return func(o options) options {
		o.hunkSize = n

		return o
	}
}

// WithYAML11 sets whether YAML assertions read documents as YAML 1.1 or as YAML 1.2.
//
// A %YAML directive in a document takes precedence. To compare a YAML 1.1 document with a YAML 1.2 one,
// write the directive in one of them.
//
// This option requires "github.com/go-openapi/testify/enable/go-yaml/v2".
// YAML assertions fail with it if another YAML library is enabled.
// Without it, the version comes from the testify.yaml.v11 flag, and defaults to YAML 1.2.
//
// Pass it to [New], which is the only place options are read:
//
//	a := assert.New(t, assert.WithYAML11(true))
//	a.YAMLEq("enabled: true", "enabled: yes")
func WithYAML11(enabled bool) Option {
	return func(o options) options {
		o.yaml.YAML11 = &enabled

		return o
	}
}

// WithYAMLDuplicateKeys sets whether YAML assertions accept a key repeated in a mapping.
//
// When accepted, the last value wins. Otherwise, the assertion fails because the document is not valid.
//
// This option requires "github.com/go-openapi/testify/enable/go-yaml/v2" or "github.com/go-openapi/testify/enable/yaml/v2".
// YAML assertions fail with it if another YAML library is enabled.
// Without it, the setting comes from the testify.yaml.allowduplicates flag, and defaults to false.
//
// Pass it to [New], which is the only place options are read:
//
//	a := assert.New(t, assert.WithYAMLDuplicateKeys(true))
//	a.YAMLEq("a: 2", "{a: 1, a: 2}")
func WithYAMLDuplicateKeys(allowed bool) Option {
	return func(o options) options {
		o.yaml.DuplicateKeys = &allowed

		return o
	}
}

// WithYAMLMergeKeys sets whether YAML assertions merge the mapping under a "<<" key in a YAML 1.2 document.
//
// The merge key is a YAML 1.1 feature: without this option, YAML 1.2 reads "<<" as an ordinary key.
// Other values still follow YAML 1.2: "yes" remains a string, whereas [WithYAML11] turns it into a boolean.
//
// This option requires "github.com/go-openapi/testify/enable/go-yaml/v2".
// YAML assertions fail with it if another YAML library is enabled.
// Without it, the setting comes from the testify.yaml.mergekeys flag, and defaults to false.
//
// It has no effect on a YAML 1.1 document, which always merges.
//
// Pass it to [New], which is the only place options are read:
//
//	a := assert.New(t, assert.WithYAMLMergeKeys(true))
//	a.YAMLEq("{a: 1, b: 2}", "{<<: {a: 1}, b: 2}")
func WithYAMLMergeKeys(enabled bool) Option {
	return func(o options) options {
		o.yaml.MergeKeys = &enabled

		return o
	}
}

// splitArgs extracts options from variadic arguments to assertions.
//
// Forward methods ([Assertions]) append the value built by [BuildOptions] to msgAndArgs.
// splitArgs pulls it back out, so it never reaches the failure message.
//
// A later option overrides an earlier one. The returned msgAndArgs aliases args
// when there is no option to remove.
func splitArgs(args []any) (msgAndArgs []any, opts options) {
	msgAndArgs = args

	for i := 0; i < len(msgAndArgs); i++ {
		switch opt := msgAndArgs[i].(type) { // the switch remains, even though it is now reduced to one single case.
		case options:
			opts = opt
			msgAndArgs = slices.Delete(slices.Clone(msgAndArgs), i, i+1)
			i-- // the deletion shifted the remaining arguments down

			// This case is left disabled for now: this would allow for injecting options directly on top-level functions
			// by hijacking args. This works, but we prefer for now to maintain this door closed.
			//
			// case Option:
			// opts = opt(opts)
			// msgAndArgs = slices.Delete(slices.Clone(msgAndArgs), i, i+1)
			// i--
		default:
			// noop
		}
	}

	return msgAndArgs, opts
}
