// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package doctree

import (
	"slices"
	"strconv"
	"strings"
)

// identities gives the same number to equal nodes, whatever the order of the keys of mappings.
//
// The number of a sequence or a mapping comes from the numbers of its children, not from their text.
// With a text, a key nested in n keys would be copied n times.
type identities struct {
	numbers map[shape]int
	visited map[collection]int
}

// shape describes a node completely: two nodes are equal when they have the same shape.
type shape struct {
	kind Kind
	tag  string
	// value is the value of a scalar, or the numbers of the children of a collection.
	value string
}

// collection designates a sequence or a mapping by the address of its first child, so that it is numbered once.
//
// The other fields tell apart two nodes that share their children.
type collection struct {
	tag    string
	length int
	item   *Node
	entry  *Entry
}

func newIdentities() *identities {
	return &identities{
		numbers: make(map[shape]int),
		visited: make(map[collection]int),
	}
}

func (s *identities) of(n Node) int {
	var at collection

	switch {
	case n.Kind == Sequence && len(n.Items) > 0:
		at = collection{tag: n.Tag, length: len(n.Items), item: &n.Items[0]}
	case n.Kind == Mapping && len(n.Entries) > 0:
		at = collection{tag: n.Tag, length: len(n.Entries), entry: &n.Entries[0]}
	case n.Kind == Scalar:
		return s.number(shape{tag: n.Tag, value: n.Value})
	default:
		return s.number(shape{kind: n.Kind, tag: n.Tag})
	}

	if number, ok := s.visited[at]; ok {
		return number
	}

	children := make([]string, 0, at.length)
	for _, item := range n.Items {
		children = append(children, strconv.Itoa(s.of(item)))
	}
	for _, entry := range n.Entries {
		children = append(children, strconv.Itoa(s.of(entry.Key))+":"+strconv.Itoa(s.of(entry.Value)))
	}
	if n.Kind == Mapping {
		slices.Sort(children)
	}

	number := s.number(shape{kind: n.Kind, tag: n.Tag, value: strings.Join(children, ",")})
	s.visited[at] = number

	return number
}

func (s *identities) number(key shape) int {
	number, ok := s.numbers[key]
	if !ok {
		number = len(s.numbers)
		s.numbers[key] = number
	}

	return number
}
