// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package yaml is an indirection to handle YAML serialization/deserialization.
//
// This package allows the builder to override the indirection with an alternative implementation
// of YAML serialization.
package yaml

import (
	"errors"

	"github.com/go-openapi/testify/v2/internal/doctree"
)

// ErrSettings is returned by [Unmarshal] when the enabled library does not support [Settings].
var ErrSettings = errors.New("the enabled YAML library does not support options")

// Settings alter how a [Library] reads documents.
//
// A nil field is unset: the library applies its default.
type Settings struct {
	// YAML11 reads documents as YAML 1.1 when true, and as YAML 1.2 when false.
	// A %YAML directive in the document takes precedence.
	YAML11 *bool

	// DuplicateKeys accepts a key repeated in a mapping. The last value wins.
	DuplicateKeys *bool

	// MergeKeys merges a bare "<<" key, whatever the YAML version.
	MergeKeys *bool
}

// IsZero returns true when no field is set.
func (s Settings) IsZero() bool {
	return s == Settings{}
}

// Library is a YAML library with support for [Settings], and for the comparison of documents as trees.
type Library struct {
	// Unmarshal decodes the first document into a Go value.
	Unmarshal func(data []byte, value any, settings Settings) error

	// Marshal encodes a Go value.
	Marshal func(value any) ([]byte, error)

	// Parse returns one node for each document, with aliases and merge keys expanded.
	// It returns at least one node: an empty input is a null document.
	Parse func(data []byte, settings Settings) ([]doctree.Node, error)
}

//nolint:gochecknoglobals // in this particular case, we need a global to enable the feature from another module
var (
	enableYAMLUnmarshal func([]byte, any, Settings) error
	enableYAMLMarshal   func(any) ([]byte, error)
	enableYAMLParse     func([]byte, Settings) ([]doctree.Node, error)
)

// EnableYAMLWithLibrary registers all the functions of a YAML library. It replaces any function registered before.
//
// This is not intended for concurrent use.
func EnableYAMLWithLibrary(library Library) {
	enableYAMLUnmarshal = library.Unmarshal
	enableYAMLMarshal = library.Marshal
	enableYAMLParse = library.Parse
}

// EnableYAMLWithUnmarshal registers a YAML-capable unmarshaler.
//
// Documents are then compared after decoding them with this unmarshaler,
// so it disables the Parse function registered with [EnableYAMLWithLibrary].
//
// This is not intended for concurrent use.
func EnableYAMLWithUnmarshal(unmarshaler func([]byte, any) error) {
	enableYAMLUnmarshal = func(data []byte, value any, settings Settings) error {
		if !settings.IsZero() {
			return ErrSettings
		}

		return unmarshaler(data, value)
	}
	enableYAMLParse = nil
}

// EnableYAMLWithMarshal registers a YAML-capable marshaler.
func EnableYAMLWithMarshal(marshaler func(any) ([]byte, error)) {
	enableYAMLMarshal = marshaler
}

// Enabled returns true when a library is enabled.
func Enabled() bool {
	return enableYAMLUnmarshal != nil
}

// CanParse returns true when the enabled library can parse documents as trees.
func CanParse() bool {
	return enableYAMLParse != nil
}

// Parse is a wrapper to some external library to parse YAML documents as trees.
func Parse(in []byte, settings Settings) ([]doctree.Node, error) {
	if enableYAMLParse == nil {
		if enableYAMLUnmarshal == nil {
			panic(notEnabled)
		}

		panic(`
The enabled YAML library does not support this assertion!

You should enable go-openapi/go-yaml before running this test,
e.g. by adding the following to your imports:

import (
			_ "github.com/go-openapi/testify/enable/go-yaml/v2"
)

Remove the import of "github.com/go-openapi/testify/enable/yaml/v2" if you have it.
`,
		)
	}

	return enableYAMLParse(in, settings)
}

// Unmarshal is a wrapper to some external library to unmarshal YAML documents.
func Unmarshal(in []byte, out any, settings Settings) error {
	if enableYAMLUnmarshal == nil {
		panic(notEnabled)
	}

	return enableYAMLUnmarshal(in, out, settings)
}

// Marshal is a wrapper to some external library to marshal YAML documents.
func Marshal(in any) ([]byte, error) {
	if enableYAMLMarshal == nil {
		panic(notEnabled)
	}

	return enableYAMLMarshal(in)
}

// notEnabled is the message to fail early and loud.
const notEnabled = `
YAML is not enabled yet!

You should enable a YAML library before running this test,
e.g. by adding the following to your imports:

import (
			_ "github.com/go-openapi/testify/enable/yaml/v2"
)
`
