// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package doctree

import (
	"fmt"
	"iter"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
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
	d := newDiffer(order, limit)
	d.compare(&path{root: "$"}, expected, actual)

	return d.found
}

// DiffStreams returns the differences between two streams of documents, like [Diff] does for two nodes.
//
// It reads both streams to their end, and holds one document of each at a time.
// When a stream holds several documents, paths start with the index of the document, such as "document[1]: $.name".
func DiffStreams(expected, actual iter.Seq[Node], order Order, limit int) []Difference {
	next, stop := iter.Pull(actual)
	defer stop()

	var found, first []Difference
	var expectedCount, actualCount int

	for expectedDocument := range expected {
		index := expectedCount
		expectedCount++

		actualDocument, ok := next()
		if !ok {
			continue
		}
		actualCount++

		if limit > 0 && len(first)+len(found) >= limit {
			continue
		}

		differences := Diff(expectedDocument, actualDocument, order, limit)
		if index == 0 {
			first = differences // the next document tells whether paths need an index

			continue
		}
		found = append(found, inDocument(index, differences)...)
	}
	for _, ok := next(); ok; _, ok = next() {
		actualCount++
	}

	if max(expectedCount, actualCount) > 1 {
		first = inDocument(0, first)
	}
	found = append(first, found...)
	if expectedCount != actualCount {
		found = slices.Insert(found, 0, Difference{
			Path:    "$",
			Message: fmt.Sprintf("expected a stream of length %d, got length %d", expectedCount, actualCount),
		})
	}
	if limit > 0 && len(found) > limit {
		found = found[:limit]
	}

	return found
}

// inDocument adds the index of a document to the paths of its differences.
func inDocument(index int, differences []Difference) []Difference {
	for i := range differences {
		differences[i].Path = "document[" + strconv.Itoa(index) + "]: " + differences[i].Path
	}

	return differences
}

type differ struct {
	order Order
	limit int
	found []Difference
	ids   *identities
}

func newDiffer(order Order, limit int) *differ {
	return &differ{order: order, limit: limit, ids: newIdentities()}
}

func (d *differ) full() bool {
	return d.limit > 0 && len(d.found) >= d.limit
}

func (d *differ) addf(at *path, format string, args ...any) {
	if d.full() {
		return
	}

	d.found = append(d.found, Difference{Path: at.String(), Message: fmt.Sprintf(format, args...)})
}

func (d *differ) compare(at *path, expected, actual Node) {
	if d.full() {
		return
	}

	if expected.Kind != actual.Kind || expected.Tag != actual.Tag {
		d.addf(at, "expected %s%s, got %s%s",
			describeWithTag(expected), atLine(expected), describeWithTag(actual), atLine(actual))

		return
	}

	switch expected.Kind {
	case Sequence:
		d.compareSequences(at, expected, actual)
	case Mapping:
		d.compareMappings(at, expected, actual)
	case Scalar:
		fallthrough
	default:
		if expected.Value != actual.Value {
			d.addf(at, "expected %s%s, got %s%s", describe(expected), atLine(expected), describe(actual), atLine(actual))
		}
	}
}

func (d *differ) compareSequences(at *path, expected, actual Node) {
	if len(expected.Items) != len(actual.Items) {
		d.addf(at, "expected a sequence of length %d%s, got length %d%s",
			len(expected.Items), atLine(expected), len(actual.Items), atLine(actual))
	}

	for i := range min(len(expected.Items), len(actual.Items)) {
		d.compare(&path{parent: at, index: i}, expected.Items[i], actual.Items[i])
	}
}

// pair holds the positions of one key in the expected and the actual mapping.
type pair struct {
	expected, actual int
}

func (d *differ) compareMappings(at *path, expected, actual Node) {
	positions := make(map[int][]int, len(actual.Entries))
	for i, entry := range actual.Entries {
		id := d.ids.of(entry.Key)
		positions[id] = append(positions[id], i)
	}

	matched := make([]bool, len(actual.Entries))
	pairs := make([]pair, 0, len(expected.Entries))

	for i, entry := range expected.Entries {
		id := d.ids.of(entry.Key)
		candidates := positions[id]
		if len(candidates) == 0 {
			d.addf(at, "missing key %s%s", describe(entry.Key), atLine(entry.Key))

			continue
		}

		positions[id] = candidates[1:]
		matched[candidates[0]] = true
		pairs = append(pairs, pair{expected: i, actual: candidates[0]})
	}

	for i, entry := range actual.Entries {
		if !matched[i] {
			d.addf(at, "unexpected key %s%s", describe(entry.Key), atLine(entry.Key))
		}
	}

	if d.order == KeepOrder {
		d.compareOrder(at, expected, actual, pairs, matched)
	}

	for _, p := range pairs {
		e, a := expected.Entries[p.expected], actual.Entries[p.actual]
		keyPath := &path{parent: at, key: &expected.Entries[p.expected].Key}

		if e.Key.Kind != Scalar && d.order == KeepOrder {
			// The keys have the same identity, so only the order of nested keys may differ.
			d.compare(keyPath, e.Key, a.Key)
		}
		d.compare(keyPath, e.Value, a.Value)
	}
}

// compareOrder adds the first key found out of order, leaving out the missing and unexpected keys.
func (d *differ) compareOrder(at *path, expected, actual Node, pairs []pair, matched []bool) {
	next := 0 // walks the matched entries of actual, in order
	for _, p := range pairs {
		for !matched[next] {
			next++
		}

		if p.actual != next {
			e, a := expected.Entries[p.expected].Key, actual.Entries[next].Key
			d.addf(at, "keys in a different order: expected key %s%s, got key %s%s",
				describe(e), atLine(e), describe(a), atLine(a))

			return
		}
		next++
	}
}

// describe returns the text of a node on a single line, up to maxTextSize.
func describe(n Node) string {
	var b strings.Builder
	writeNode(&b, n)

	return truncate(b.String())
}

// writeNode writes the text of a node, and stops soon after maxTextSize.
func writeNode(b *strings.Builder, n Node) {
	if b.Len() > maxTextSize {
		return
	}

	switch n.Kind {
	case Sequence:
		b.WriteByte('[')
		for i, item := range n.Items {
			if b.Len() > maxTextSize {
				return
			}
			if i > 0 {
				b.WriteString(", ")
			}
			writeNode(b, item)
		}
		b.WriteByte(']')
	case Mapping:
		b.WriteByte('{')
		for i, entry := range n.Entries {
			if b.Len() > maxTextSize {
				return
			}
			if i > 0 {
				b.WriteString(", ")
			}
			writeNode(b, entry.Key)
			b.WriteString(": ")
			writeNode(b, entry.Value)
		}
		b.WriteByte('}')
	case Scalar:
		fallthrough
	default:
		b.WriteString(scalarText(n))
	}
}

func scalarText(n Node) string {
	if n.Tag == TagString {
		return strconv.Quote(n.Value[:min(len(n.Value), maxTextSize+utf8.UTFMax)]) // enough to be truncated
	}

	if n.Text != "" {
		return n.Text
	}

	return n.Value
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
