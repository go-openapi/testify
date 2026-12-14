// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package doctree

// Kind tells scalars, sequences and mappings apart.
type Kind uint8

const (
	// Scalar is a node with a value and no children.
	Scalar Kind = iota
	// Sequence is a node with items.
	Sequence
	// Mapping is a node with entries.
	Mapping
)

// String returns the name of the kind, as used in a [Difference].
func (k Kind) String() string {
	switch k {
	case Sequence:
		return "sequence"
	case Mapping:
		return "mapping"
	case Scalar:
		fallthrough
	default:
		return "scalar"
	}
}

// TagString is the tag of a string scalar. [Diff] quotes the value of such a node.
const TagString = "string"

// Node is a value in a document.
type Node struct {
	Kind Kind

	// Tag is the type of the node, such as "bool" or "number". Nodes with different tags are different.
	Tag string

	// Value is the canonical form of a scalar. Two scalars are equal when they have the same Tag and Value.
	Value string

	// Text is the scalar as written in the document. It only serves to describe the node, and defaults to Value.
	Text string

	// Line is the line of the node in the document, starting from 1. It is 0 when unknown.
	Line int

	// Items holds the children of a sequence.
	Items []Node

	// Entries holds the children of a mapping, in the order of the document.
	Entries []Entry
}

// Entry is a key and its value in a mapping.
//
// Any node may be a key, including a sequence or a mapping.
type Entry struct {
	Key   Node
	Value Node
}
