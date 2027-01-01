// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package assertions

import (
	"slices"

	"github.com/go-openapi/testify/v2/internal/assertions/enable/yaml"
	"github.com/go-openapi/testify/v2/internal/doctree"
)

// Option to modify the behavior of an assertion.
//
// Options are specified when building an assertion type with [New].
//
// [WithHunkSize] modifies the context-width ("hunk") of the diff reported on the family of Equal assertions.
//
// [WithStringer] shows the result of the String method in the failure messages of the family of Equal assertions.
//
// [WithJSONNumber] and [WithJSONDuplicateKeys] modify how JSON assertions read documents.
//
// [WithYAML11], [WithYAMLDuplicateKeys] and [WithYAMLMergeKeys] modify how YAML assertions read documents.
type Option func(o options) options

type options struct {
	hunkSize int
	stringer bool
	json     jsonSettings
	yaml     yaml.Settings
}

type jsonSettings struct {
	number        bool  // keep all the digits of numbers
	duplicateKeys *bool // nil when unset
}

// repeatedKeys returns how to read a repeated key, or unset when there is no option.
func (s jsonSettings) repeatedKeys(unset doctree.RepeatedKeys) doctree.RepeatedKeys {
	switch {
	case s.duplicateKeys == nil:
		return unset
	case *s.duplicateKeys:
		return doctree.KeepLast
	default:
		return doctree.Reject
	}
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

// WithStringer sets whether failure messages show values with their String method.
//
// It applies to the "expected" and "actual" lines of [Equal], [EqualT], [EqualValues] and [Exactly],
// when both values implement [fmt.Stringer]. The comparison and the diff do not change.
//
// The message shows the Go representation of the values, as it does by default, when both String methods return
// the same text or when one of them panics. Values nested in a struct, a slice or a map are not affected.
//
// Pass it to [New], which is the only place options are read:
//
//	a := assert.New(t, assert.WithStringer(true))
//	a.Equal(netip.MustParseAddr("10.0.0.1"), addr) // expected: 10.0.0.1
func WithStringer(enabled bool) Option {
	return func(o options) options {
		o.stringer = enabled

		return o
	}
}

// WithJSONNumber sets whether JSON assertions keep all the digits of numbers.
//
// It defaults to false: [JSONEq] converts numbers to float64, so 9007199254740992 equals 9007199254740993.
//
// When enabled:
//
//   - [JSONEq], [JSONEqBytes], [JSONEqT] and [JSONMarshalAsT] compare numbers with all their digits.
//     1, 1.0 and 1e0 are still equal. The failure message locates each difference with its path and lines;
//   - [JSONUnmarshalAsT] decodes a number into an "any" as a [json.Number], not as a float64.
//
// [JSONMarshalAsT] cannot find digits that a float64 does not hold: math.Pi is marshaled as 3.141592653589793,
// which is then different from 3.14159265358979323846.
//
// [JSONEqOrdered] always compares all the digits.
//
// Pass it to [New], which is the only place options are read:
//
//	a := assert.New(t, assert.WithJSONNumber(true))
//	a.JSONEq(`{"id": 9007199254740992}`, `{"id": 9007199254740993}`) // fails
func WithJSONNumber(enabled bool) Option {
	return func(o options) options {
		o.json.number = enabled

		return o
	}
}

// WithJSONDuplicateKeys sets whether JSON assertions accept a key repeated in an object.
//
// When accepted, the last value wins. Otherwise, the assertion fails because the document is not valid.
//
// Without this option, the last value wins, except with [JSONEqOrdered], which compares all the values of the key.
//
// Pass it to [New], which is the only place options are read:
//
//	a := assert.New(t, assert.WithJSONDuplicateKeys(false))
//	a.JSONEq(`{"a": 2}`, `{"a": 1, "a": 2}`) // fails
func WithJSONDuplicateKeys(allowed bool) Option {
	return func(o options) options {
		o.json.duplicateKeys = &allowed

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
