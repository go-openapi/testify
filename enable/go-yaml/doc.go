// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package yaml enables the [YAMLEq] capability in testify, using [github.com/go-openapi/go-yaml].
//
// Import it instead of github.com/go-openapi/testify/enable/yaml/v2, which uses go.yaml.in/yaml/v3.
// Do not import both: the two packages set the same global, and the last one initialized wins.
//
// The [YAMLEq] assertions compare documents as YAML values, without decoding them to Go values.
// This package is also required by the [YAMLEqOrdered] assertions, which check the order of mapping keys.
//
// # Usage
//
// To enable YAML assertion features, use a blank import like so:
//
//	import (
//		_ "github.com/go-openapi/testify/enable/go-yaml/v2"
//	)
//
// # Options
//
// Options change how documents are read. Pass them to assert.New or require.New:
//
//	a := assert.New(t, assert.WithYAMLMergeKeys(true))
//	a.YAMLEq(expected, actual)
//
// The options are WithYAML11, WithYAMLDuplicateKeys and WithYAMLMergeKeys.
// They take precedence over the command line arguments, which apply to all the tests of a package.
// A %YAML directive in a document takes precedence over both.
//
// # Command line arguments
//
//   - testify.yaml.v11={true|false}  (read documents as YAML 1.1, unless they have a %YAML directive)
//   - testify.yaml.allowduplicates={true|false}  (accept duplicate mapping keys, the last value wins)
//   - testify.yaml.mergekeys={true|false}  (merge the mapping under a "<<" key in YAML 1.2 documents)
//
// They default to false: documents are read as YAML 1.2, and a duplicate mapping key is an error, as with yaml/v3.
//
// A test binary rejects these flags if it does not import this package.
// Use the environment variables to run "go test ./..." when only some packages import it.
//
// # Environment variables
//
//   - TESTIFY_YAML_V11=true
//   - TESTIFY_YAML_ALLOWDUPLICATES=true
//   - TESTIFY_YAML_MERGEKEYS=true
//
// Command line arguments take precedence over environment.
//
// # Differences with yaml/v3
//
// yaml/v3 reads YAML 1.2 with some YAML 1.1 features. go-yaml applies one version or the other.
// Some assertions that pass with yaml/v3 may fail here, and conversely:
//
//   - a merge key ("<<") is an ordinary key, unless testify.yaml.mergekeys is set
//   - a date such as 2020-01-02 is a string, not a [time.Time]
//   - 017 is the integer 17, not an octal number, and 1_000 is a string
//   - a non-negative integer decoded into an any is a uint64, not an int
//   - a syntax error in any document of a stream is an error, even though only the first document is compared
//   - an application tag is compared: "!a x" is different from "!b x" and from "x"
//   - numbers are compared with all their digits
//
// With testify.yaml.v11, merge keys, dates, 017 and 1_000 decode as they do with yaml/v3.
// However, yes, no, on and off become booleans when decoded into an any, where yaml/v3 returns strings,
// and 0o17 is a string.
//
// [YAMLEqOrdered]: https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#YAMLEqOrdered
// [YAMLEq]: https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#YAMLEq
package yaml
