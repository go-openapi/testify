// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package yaml is an indirection to the internal implementation that handles YAML deserialization.
//
// This package allows the builder to override the indirection with an alternative implementation
// of YAML deserialization.
package yaml

import (
	yamlstub "github.com/go-openapi/testify/v2/internal/assertions/enable/yaml"
	"github.com/go-openapi/testify/v2/internal/doctree"
)

type (
	// Library is a YAML library to register with [EnableYAMLWithLibrary].
	Library = yamlstub.Library

	// Settings holds the YAML options passed to [github.com/go-openapi/testify/v2/assert.New].
	Settings = yamlstub.Settings

	// Node is a value in a YAML document, as returned by the Parse function of a [Library].
	Node = doctree.Node

	// Entry is a key and its value in a mapping [Node].
	Entry = doctree.Entry

	// Kind is the kind of a [Node]: [Scalar], [Sequence] or [Mapping].
	Kind = doctree.Kind
)

const (
	// Scalar is the kind of a [Node] with a value and no children.
	Scalar = doctree.Scalar
	// Sequence is the kind of a [Node] with items.
	Sequence = doctree.Sequence
	// Mapping is the kind of a [Node] with entries.
	Mapping = doctree.Mapping

	// TagString is the Tag of a string [Node].
	TagString = doctree.TagString
)

// CanonicalNumber returns the same text for all the spellings of a decimal number, such as "1", "1.0" and "10e-1".
//
// Use it to set the Value of a [Node]. The text must be a valid JSON number.
func CanonicalNumber(text string) string {
	return doctree.CanonicalNumber(text)
}

// EnableYAMLWithLibrary registers a YAML library that can parse documents into [Node] values.
//
// With a Parse function, the YAMLEq assertions compare nodes instead of Go values, and the YAMLEqOrdered assertions
// are available.
//
// The YAML options require such a library. Set CheckSettings to reject the options it does not support.
//
// It replaces the functions registered by [EnableYAMLWithUnmarshal] and [EnableYAMLWithMarshal].
//
// This is not intended for concurrent use.
func EnableYAMLWithLibrary(library Library) {
	yamlstub.EnableYAMLWithLibrary(library)
}

// EnableYAMLWithUnmarshal registers a YAML-capable unmarshaler.
//
// The YAMLEq assertions compare the Go values it returns.
// To compare nodes, register a [Library] with [EnableYAMLWithLibrary].
//
// This is not intended for concurrent use.
//
// Most users would register using a init() function or enabling the
// registered library provided when importing "github.com/go-openapi/testify/enable/yaml/v2" like so.
//
// The default registration uses [go.yaml.in/yaml/v4] to deserialize YAML.
//
//	import(
//		_ "github.com/go-openapi/testify/enable/yaml/v2"
//	)
//
// Import "github.com/go-openapi/testify/enable/go-yaml/v2" instead to use [github.com/go-openapi/go-yaml].
func EnableYAMLWithUnmarshal(unmarshaller func([]byte, any) error) {
	yamlstub.EnableYAMLWithUnmarshal(unmarshaller)
}

// EnableYAMLWithMarshal registers a YAML-capable marshaler.
//
// See [EnableYAMLWithUnmarshal].
func EnableYAMLWithMarshal(marshaller func(any) ([]byte, error)) {
	yamlstub.EnableYAMLWithMarshal(marshaller)
}
