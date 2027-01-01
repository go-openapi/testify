// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Code generated with github.com/go-openapi/testify/codegen/v2; DO NOT EDIT.

package require

import (
	"net/http"
	"net/url"

	"github.com/go-openapi/testify/v2/internal/assertions"
)

// CallerInfo returns an array of strings containing the file and line number
// of each stack frame leading from the current test to the assert call that
// failed.
func CallerInfo() []string {
	return assertions.CallerInfo()
}

// HTTPBody is a helper that returns the HTTP body of the response.
//
// The values are added to the query of the URL.
// It returns the empty string if building a new request fails.
func HTTPBody(handler http.HandlerFunc, method string, url string, values url.Values) string {
	return assertions.HTTPBody(handler, method, url, values)
}

// ObjectsAreEqual determines if two objects are considered equal.
//
// This function does no assertion of any kind.
func ObjectsAreEqual(expected any, actual any) bool {
	return assertions.ObjectsAreEqual(expected, actual)
}

// ObjectsAreEqualValues gets whether two objects are equal, or if their
// values are equal.
func ObjectsAreEqualValues(expected any, actual any) bool {
	return assertions.ObjectsAreEqualValues(expected, actual)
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
	return assertions.WithHunkSize(n)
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
	return assertions.WithYAML11(enabled)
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
	return assertions.WithYAMLDuplicateKeys(allowed)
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
	return assertions.WithYAMLMergeKeys(enabled)
}
