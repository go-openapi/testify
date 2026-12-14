// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package doctree

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Order tells [Diff] how to handle the order of mapping keys.
type Order uint8

const (
	// IgnoreOrder accepts the keys of a mapping in any order.
	IgnoreOrder Order = iota
	// KeepOrder requires the keys of a mapping in the same order.
	KeepOrder
)

const maxTextSize = 1024

// Difference is a place where two documents differ.
type Difference struct {
	// Path locates the node from the root "$", such as "$.paths[0].name".
	Path string
	// Message describes the difference, with line numbers when they are known.
	Message string
}

// String returns the path followed by the message.
func (d Difference) String() string {
	return d.Path + ": " + d.Message
}

// Diff returns the differences between two nodes, or nil when they are equal.
//
// It returns at most limit differences. A limit of 0 or less means no limit.
//
// A mapping may hold the same key several times.
// In this case, Diff compares the first occurrences together, then the second ones, and so on.
func Diff(expected, actual Node, order Order, limit int) []Difference {
	d := differ{order: order, limit: limit}
	d.compare("$", expected, actual)

	return d.found
}

// DiffStreams returns the differences between two streams of documents, like [Diff] does for two nodes.
//
// When a stream holds several documents, paths start with the index of the document, such as "document[1]: $.name".
func DiffStreams(expected, actual []Node, order Order, limit int) []Difference {
	d := differ{order: order, limit: limit}

	if len(expected) != len(actual) {
		d.addf("$", "expected a stream of length %d, got length %d", len(expected), len(actual))
	}

	several := max(len(expected), len(actual)) > 1
	for i := range min(len(expected), len(actual)) {
		root := "$"
		if several {
			root = "document[" + strconv.Itoa(i) + "]: $"
		}
		d.compare(root, expected[i], actual[i])
	}

	return d.found
}

type differ struct {
	order Order
	limit int
	found []Difference
}

func (d *differ) full() bool {
	return d.limit > 0 && len(d.found) >= d.limit
}

func (d *differ) addf(path, format string, args ...any) {
	if d.full() {
		return
	}

	d.found = append(d.found, Difference{Path: path, Message: fmt.Sprintf(format, args...)})
}

func (d *differ) compare(path string, expected, actual Node) {
	if d.full() {
		return
	}

	if expected.Kind != actual.Kind || expected.Tag != actual.Tag {
		d.addf(path, "expected %s%s, got %s%s",
			describeWithTag(expected), atLine(expected), describeWithTag(actual), atLine(actual))

		return
	}

	switch expected.Kind {
	case Sequence:
		d.compareSequences(path, expected, actual)
	case Mapping:
		d.compareMappings(path, expected, actual)
	case Scalar:
		fallthrough
	default:
		if expected.Value != actual.Value {
			d.addf(path, "expected %s%s, got %s%s", describe(expected), atLine(expected), describe(actual), atLine(actual))
		}
	}
}

func (d *differ) compareSequences(path string, expected, actual Node) {
	if len(expected.Items) != len(actual.Items) {
		d.addf(path, "expected a sequence of length %d%s, got length %d%s",
			len(expected.Items), atLine(expected), len(actual.Items), atLine(actual))
	}

	for i := range min(len(expected.Items), len(actual.Items)) {
		d.compare(path+"["+strconv.Itoa(i)+"]", expected.Items[i], actual.Items[i])
	}
}

// pair holds the positions of one key in the expected and the actual mapping.
type pair struct {
	expected, actual int
}

func (d *differ) compareMappings(path string, expected, actual Node) {
	positions := make(map[string][]int, len(actual.Entries))
	for i, entry := range actual.Entries {
		id := entry.Key.identity()
		positions[id] = append(positions[id], i)
	}

	matched := make([]bool, len(actual.Entries))
	pairs := make([]pair, 0, len(expected.Entries))

	for i, entry := range expected.Entries {
		id := entry.Key.identity()
		candidates := positions[id]
		if len(candidates) == 0 {
			d.addf(path, "missing key %s%s", describe(entry.Key), atLine(entry.Key))

			continue
		}

		positions[id] = candidates[1:]
		matched[candidates[0]] = true
		pairs = append(pairs, pair{expected: i, actual: candidates[0]})
	}

	for i, entry := range actual.Entries {
		if !matched[i] {
			d.addf(path, "unexpected key %s%s", describe(entry.Key), atLine(entry.Key))
		}
	}

	if d.order == KeepOrder {
		d.compareOrder(path, expected, actual, pairs, matched)
	}

	for _, p := range pairs {
		e, a := expected.Entries[p.expected], actual.Entries[p.actual]
		keyPath := path + pathOf(e.Key)

		if e.Key.Kind != Scalar {
			// The keys have the same identity, so only the order of nested keys may differ.
			d.compare(keyPath, e.Key, a.Key)
		}
		d.compare(keyPath, e.Value, a.Value)
	}
}

// compareOrder adds the first key found out of order, leaving out the missing and unexpected keys.
func (d *differ) compareOrder(path string, expected, actual Node, pairs []pair, matched []bool) {
	next := 0 // walks the matched entries of actual, in order
	for _, p := range pairs {
		for !matched[next] {
			next++
		}

		if p.actual != next {
			e, a := expected.Entries[p.expected].Key, actual.Entries[next].Key
			d.addf(path, "keys in a different order: expected key %s%s, got key %s%s",
				describe(e), atLine(e), describe(a), atLine(a))

			return
		}
		next++
	}
}

func describe(n Node) string {
	if n.Kind != Scalar {
		return truncate(flow(n))
	}

	text := n.Text
	if text == "" {
		text = n.Value
	}

	if n.Tag == TagString {
		return truncate(strconv.Quote(n.Value))
	}

	return truncate(text)
}

func describeWithTag(n Node) string {
	if n.Kind != Scalar {
		if n.Tag == "" {
			return "a " + n.Kind.String()
		}

		return "a " + n.Tag + " " + n.Kind.String()
	}

	text := describe(n)
	if n.Tag == "" || n.Tag == text { // null has no other value than its tag
		return text
	}

	return n.Tag + " " + text
}

// flow describes a sequence or a mapping used as a key, on a single line.
func flow(n Node) string {
	var parts []string

	if n.Kind == Sequence {
		for _, item := range n.Items {
			parts = append(parts, describe(item))
		}

		return "[" + strings.Join(parts, ", ") + "]"
	}

	for _, entry := range n.Entries {
		parts = append(parts, describe(entry.Key)+": "+describe(entry.Value))
	}

	return "{" + strings.Join(parts, ", ") + "}"
}

func truncate(text string) string {
	if len(text) <= maxTextSize {
		return text
	}

	return strings.ToValidUTF8(text[:maxTextSize], "") + "<... truncated>"
}

func atLine(n Node) string {
	if n.Line == 0 {
		return ""
	}

	return " (line " + strconv.Itoa(n.Line) + ")"
}

var plainName = regexp.MustCompile(`^[\pL_][\pL\pN_-]*$`)

func pathOf(key Node) string {
	if key.Kind == Scalar && key.Tag == TagString && plainName.MatchString(key.Value) {
		return "." + key.Value
	}

	return "[" + describe(key) + "]"
}
