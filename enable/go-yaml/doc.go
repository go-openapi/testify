// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package yaml enables the [YAMLEq] capability in testify, using [github.com/go-openapi/go-yaml].
//
// It registers the same YAML assertions as github.com/go-openapi/testify/enable/yaml/v2,
// which uses go.yaml.in/yaml/v3. Import one or the other, not both: the two packages set the same global,
// and the last one initialized wins.
//
// # Usage
//
// To enable YAML assertion features, use a blank import like so:
//
//	import (
//		_ "github.com/go-openapi/testify/enable/go-yaml/v2"
//	)
//
// # Command line arguments
//
//   - testify.yaml.v11={true|false}  (read documents as YAML 1.1, unless they have a %YAML directive)
//   - testify.yaml.allowduplicates={true|false}  (accept duplicate mapping keys, the last value wins)
//
// Both default to false: documents are read as YAML 1.2, and a duplicate mapping key is an error, as with yaml/v3.
//
// A test binary rejects these flags if it does not import this package.
// Use the environment variables to run "go test ./..." when only some packages import it.
//
// # Environment variables
//
//   - TESTIFY_YAML_V11=true
//   - TESTIFY_YAML_ALLOWDUPLICATES=true
//
// Command line arguments take precedence over environment.
//
// # Differences with yaml/v3
//
// yaml/v3 reads YAML 1.2 with some YAML 1.1 features. go-yaml applies one version or the other.
// Some assertions that pass with yaml/v3 may fail here, and conversely:
//
//   - a merge key ("<<") is an ordinary key: the mapping it refers to is not merged
//   - a date such as 2020-01-02 is a string, not a [time.Time]
//   - 017 is the integer 17, not an octal number, and 1_000 is a string
//   - a non-negative integer decoded into an any is a uint64, not an int
//   - a syntax error in any document of a stream is an error, even though only the first document is compared
//
// With testify.yaml.v11, merge keys, dates, 017 and 1_000 decode as they do with yaml/v3.
// However, yes, no, on and off become booleans when decoded into an any, where yaml/v3 returns strings,
// and 0o17 is a string.
//
// [YAMLEq]: https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#YAMLEq
package yaml
