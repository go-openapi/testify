// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package yaml enables the [YAMLEq] capability in testify, using [go.yaml.in/yaml/v4].
//
// Import github.com/go-openapi/testify/enable/go-yaml/v2 instead to compare documents as YAML 1.2 values,
// or to use the [YAMLEqOrdered] assertions. Do not import both.
//
// # Usage
//
// To enable YAML assertion features, use a blank import like so:
//
//	import (
//			_ "github.com/go-openapi/testify/enable/yaml/v2"
//	)
//
// # Options
//
// A duplicate mapping key is an error. To accept it, with the last value winning, use one of:
//
//   - the option WithYAMLDuplicateKeys, passed to assert.New or require.New
//   - the command line argument testify.yaml.allowduplicates={true|false}
//   - the environment variable TESTIFY_YAML_ALLOWDUPLICATES=true
//
// The option takes precedence over the command line, and the command line over the environment.
//
// The options WithYAML11 and WithYAMLMergeKeys are not supported: an assertion fails with them.
//
// [YAMLEqOrdered]: https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#YAMLEqOrdered
// [YAMLEq]: https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#YAMLEq
package yaml
