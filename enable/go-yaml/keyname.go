// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package yaml

import (
	"strconv"
	"strings"

	"github.com/go-openapi/go-yaml/token"

	yamlstub "github.com/go-openapi/testify/v2/enable/stubs/yaml"
)

// keyName identifies a key in a mapping: two keys are equal when they have the same name.
type keyName struct {
	tag string
	// value is the value of a scalar, or the number of a collection.
	value string
}

// keyNames names the keys of a document.
//
// It numbers sequences and mappings from the numbers of their children, not from their text.
// With a text, a key nested in n keys would be copied n times.
type keyNames struct {
	numbers map[shape]int
	visited map[collection]int
}

// shape describes a node completely: two nodes are equal when they have the same shape.
type shape struct {
	kind yamlstub.Kind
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
	item   *yamlstub.Node
	entry  *yamlstub.Entry
}

func newKeyNames() keyNames {
	return keyNames{
		numbers: make(map[shape]int),
		visited: make(map[collection]int),
	}
}

func (k keyNames) reset() {
	clear(k.numbers)
	clear(k.visited)
}

// of returns the name of a key. Two keys of different types, such as 1 and "1", have different names.
func (k keyNames) of(key yamlstub.Node) keyName {
	if key.Kind != yamlstub.Scalar {
		return keyName{tag: "collection", value: strconv.Itoa(k.number(key))}
	}

	for kind := token.KeyString; kind <= token.KeyBinary; kind++ {
		if key.Tag == kind.String() {
			return keyName{tag: key.Tag, value: key.Value}
		}
	}

	// An application tag. The decoder of go-yaml reads "!foo a" as the key "a" too.
	return keyName{tag: yamlstub.TagString, value: key.Value}
}

func (k keyNames) number(n yamlstub.Node) int {
	at := collection{tag: n.Tag}

	switch {
	case len(n.Items) > 0:
		at.length, at.item = len(n.Items), &n.Items[0]
	case len(n.Entries) > 0:
		at.length, at.entry = len(n.Entries), &n.Entries[0]
	default:
		return k.numberOf(shape{kind: n.Kind, tag: n.Tag, value: n.Value})
	}

	if number, known := k.visited[at]; known {
		return number
	}

	var children strings.Builder
	for _, item := range n.Items {
		children.WriteString(strconv.Itoa(k.number(item)) + ",")
	}
	for _, entry := range n.Entries {
		children.WriteString(strconv.Itoa(k.number(entry.Key)) + ":" + strconv.Itoa(k.number(entry.Value)) + ",")
	}

	number := k.numberOf(shape{kind: n.Kind, tag: n.Tag, value: children.String()})
	k.visited[at] = number

	return number
}

func (k keyNames) numberOf(s shape) int {
	number, known := k.numbers[s]
	if !known {
		number = len(k.numbers)
		k.numbers[s] = number
	}

	return number
}
