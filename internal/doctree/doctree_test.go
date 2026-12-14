// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package doctree

import (
	"slices"
	"strings"
	"testing"
)

func TestDiffJSON(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name             string
		expected, actual string
		ordered          []string // differences with KeepOrder
		unordered        []string // differences with IgnoreOrder
	}{
		{
			name:     "white space and escapes are ignored",
			expected: `{"a": [1, "é"], "b": null}`,
			actual:   "{\n\"a\":[1,\"\\u00e9\"],\n\"b\":null}",
		},
		{
			name:     "keys in a different order",
			expected: "{\"a\": 1,\n\"b\": 2, \"c\": 3}",
			actual:   "{\"a\": 1,\n\"c\": 3,\n\"b\": 2}",
			ordered:  []string{`$: keys in a different order: expected key "b" (line 2), got key "c" (line 2)`},
		},
		{
			name:     "nested keys in a different order",
			expected: `{"a": [0, {"x": 1, "y": 2}]}`,
			actual:   `{"a": [0, {"y": 2, "x": 1}]}`,
			ordered:  []string{`$.a[1]: keys in a different order: expected key "x" (line 1), got key "y" (line 1)`},
		},
		{
			name:     "a missing or unexpected key does not change the order of the others",
			expected: `{"a": 1, "b": 2, "c": 3}`,
			actual:   `{"z": 0, "a": 1, "c": 3}`,
			ordered: []string{
				`$: missing key "b" (line 1)`,
				`$: unexpected key "z" (line 1)`,
			},
			unordered: []string{
				`$: missing key "b" (line 1)`,
				`$: unexpected key "z" (line 1)`,
			},
		},
		{
			name:      "values are compared by key when the order differs",
			expected:  `{"a": 1, "b": 2}`,
			actual:    `{"b": 2, "a": 3}`,
			ordered:   []string{`$: keys in a different order: expected key "a" (line 1), got key "b" (line 1)`, `$.a: expected 1 (line 1), got 3 (line 1)`},
			unordered: []string{`$.a: expected 1 (line 1), got 3 (line 1)`},
		},
		{
			name:      "types differ",
			expected:  `["1", null, {}, true]`,
			actual:    `[1, "null", [], "true"]`,
			ordered:   typeDifferences(),
			unordered: typeDifferences(),
		},
		{
			name:      "lengths differ",
			expected:  `[1, 2, 3]`,
			actual:    `[1, 5]`,
			ordered:   []string{`$: expected a sequence of length 3 (line 1), got length 2 (line 1)`, `$[1]: expected 2 (line 1), got 5 (line 1)`},
			unordered: []string{`$: expected a sequence of length 3 (line 1), got length 2 (line 1)`, `$[1]: expected 2 (line 1), got 5 (line 1)`},
		},
		{
			name:     "repeated keys with the same values",
			expected: `{"a": 1, "b": 0, "a": 2}`,
			actual:   `{"a": 1, "b": 0, "a": 2}`,
		},
		{
			name:      "repeated keys with swapped values",
			expected:  `{"a": 1, "a": 2}`,
			actual:    `{"a": 2, "a": 1}`,
			ordered:   []string{`$.a: expected 1 (line 1), got 2 (line 1)`, `$.a: expected 2 (line 1), got 1 (line 1)`},
			unordered: []string{`$.a: expected 1 (line 1), got 2 (line 1)`, `$.a: expected 2 (line 1), got 1 (line 1)`},
		},
		{
			name:      "key repeated on one side",
			expected:  `{"a": 1}`,
			actual:    `{"a": 1, "a": 1}`,
			ordered:   []string{`$: unexpected key "a" (line 1)`},
			unordered: []string{`$: unexpected key "a" (line 1)`},
		},
		{
			name:      "keys quoted in paths",
			expected:  `{"/pets/{id}": {"x-go.name": 1, "": 2}}`,
			actual:    `{"/pets/{id}": {"x-go.name": 2, "": 3}}`,
			ordered:   []string{`$["/pets/{id}"]["x-go.name"]: expected 1 (line 1), got 2 (line 1)`, `$["/pets/{id}"][""]: expected 2 (line 1), got 3 (line 1)`},
			unordered: []string{`$["/pets/{id}"]["x-go.name"]: expected 1 (line 1), got 2 (line 1)`, `$["/pets/{id}"][""]: expected 2 (line 1), got 3 (line 1)`},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			expected, actual := mustJSON(t, tc.expected), mustJSON(t, tc.actual)
			checkDiff(t, Diff(expected, actual, KeepOrder, 0), tc.ordered)
			checkDiff(t, Diff(expected, actual, IgnoreOrder, 0), tc.unordered)
		})
	}
}

func typeDifferences() []string {
	return []string{
		`$[0]: expected string "1" (line 1), got number 1 (line 1)`,
		`$[1]: expected null (line 1), got string "null" (line 1)`,
		`$[2]: expected a mapping (line 1), got a sequence (line 1)`,
		`$[3]: expected bool true (line 1), got string "true" (line 1)`,
	}
}

func TestDiffLimit(t *testing.T) {
	t.Parallel()

	expected, actual := mustJSON(t, `[1, 1, 1, [1], {"a": 1}]`), mustJSON(t, `[2, 2, 2, [2], {"a": 2}]`)

	for limit, want := range []int{5, 1, 2, 3, 4, 5, 5} {
		if got := len(Diff(expected, actual, KeepOrder, limit)); got != want {
			t.Errorf("limit %d: expected %d differences, got %d", limit, want, got)
		}
	}
}

// TestDiffCollectionKeys covers keys that JSON does not support.
func TestDiffCollectionKeys(t *testing.T) {
	t.Parallel()

	text := func(s string) Node { return Node{Tag: TagString, Value: s} }
	entry := func(k, v string) Entry { return Entry{Key: text(k), Value: text(v)} }
	document := func(key Node, value string) Node {
		return Node{Kind: Mapping, Entries: []Entry{{Key: key, Value: text(value)}}}
	}

	ab := Node{Kind: Mapping, Entries: []Entry{entry("a", "1"), entry("b", "2")}}
	ba := Node{Kind: Mapping, Entries: []Entry{entry("b", "2"), entry("a", "1")}}
	list := Node{Kind: Sequence, Items: []Node{text("a"), text("b")}}
	joined := Node{Kind: Sequence, Items: []Node{text(`a","b`)}}

	checkDiff(t, Diff(document(ab, "x"), document(ba, "x"), IgnoreOrder, 0), nil)
	checkDiff(t, Diff(document(ab, "x"), document(ba, "x"), KeepOrder, 0), []string{
		`$[{"a": "1", "b": "2"}]: keys in a different order: expected key "a", got key "b"`,
	})
	checkDiff(t, Diff(document(list, "x"), document(list, "y"), KeepOrder, 0), []string{
		`$[["a", "b"]]: expected "x", got "y"`,
	})
	checkDiff(t, Diff(document(list, "x"), document(joined, "x"), KeepOrder, 0), []string{
		`$: missing key ["a", "b"]`,
		`$: unexpected key ["a\",\"b"]`,
	})
}

func TestDiffTags(t *testing.T) {
	t.Parallel()

	checkDiff(t,
		Diff(Node{Kind: Sequence, Tag: "!foo"}, Node{Kind: Sequence, Tag: "!bar"}, IgnoreOrder, 0),
		[]string{`$: expected a !foo sequence, got a !bar sequence`},
	)
	checkDiff(t,
		Diff(Node{Tag: "int", Value: "1"}, Node{Tag: "float", Value: "1e0", Text: "1.0"}, IgnoreOrder, 0),
		[]string{`$: expected int 1, got float 1.0`},
	)
	checkDiff(t,
		Diff(Node{Value: "1"}, Node{Kind: Sequence}, IgnoreOrder, 0),
		[]string{`$: expected 1, got a sequence`},
	)
}

func TestDiffTruncatesLongValues(t *testing.T) {
	t.Parallel()

	long := Node{Tag: TagString, Value: strings.Repeat("é", maxTextSize)}
	found := Diff(long, Node{Tag: TagString, Value: "x"}, KeepOrder, 0)
	if len(found) != 1 || len(found[0].Message) > 2*maxTextSize || !strings.Contains(found[0].Message, "<... truncated>") {
		t.Errorf("expected a single truncated difference, got %v", found)
	}
}

func TestFromJSONInvalid(t *testing.T) {
	t.Parallel()

	for _, text := range []string{
		``, ` `, `{`, `{"a":1`, `[1`, `[1,]`, `{"a":}`, `{"a":1} {"b":2}`, `1 x`, `nope`, `01`,
		strings.Repeat("[", 1_000_000),
	} {
		if n, err := FromJSON([]byte(text)); err == nil {
			t.Errorf("expected an error for %.20q, got %v", text, n)
		}
	}
}

func TestCanonicalNumber(t *testing.T) {
	t.Parallel()

	for _, same := range [][]string{
		{"0", "-0", "0.0", "0e5", "-0.00E-3"},
		{"1", "1.0", "1e0", "1E+0", "10e-1", "0.1e1", "0.01e+2"},
		{"-12.5", "-125e-1", "-1.250e1"},
		{"100", "1e2", "1.00E2"},
		{"9007199254740992"},
		{"9007199254740993"},
		{"0.1"},
		{"0.10000000000000000001"},
		{"1e1000000000", "10e999999999"},
		{"1e99999999999999999999999999", "0.1e100000000000000000000000000"},
		{"1e-99999999999999999999999999"},
	} {
		want := canonicalNumber(same[0])
		for _, text := range same {
			if got := canonicalNumber(text); got != want {
				t.Errorf("expected %s and %s to be the same number, got %s and %s", same[0], text, want, got)
			}
		}
	}

	distinct := []string{"0", "1", "-1", "10", "0.1", "9007199254740992", "9007199254740993", "1e1000000000", "1e1000000001"}
	seen := make(map[string]string, len(distinct))
	for _, text := range distinct {
		canonical := canonicalNumber(text)
		if other, ok := seen[canonical]; ok {
			t.Errorf("expected %s and %s to be different numbers", text, other)
		}
		seen[canonical] = text
	}
}

func FuzzDiffJSON(f *testing.F) {
	for _, text := range []string{`{"a":1,"b":[{"c":null,"d":1.50}]}`, `{"a":1,"a":2}`, `[]`, `"x"`, "{\n\"\":-0e1}"} {
		f.Add(text)
	}

	f.Fuzz(func(t *testing.T, text string) {
		n, err := FromJSON([]byte(text))
		if err != nil {
			t.Skip()
		}

		if found := Diff(n, n, KeepOrder, 0); len(found) > 0 {
			t.Fatalf("expected %q to equal itself, got %v", text, found)
		}

		swapped, ok := swapFirstKeys(n)
		if !ok {
			return
		}
		if found := Diff(n, swapped, KeepOrder, 0); len(found) != 1 {
			t.Fatalf("expected one difference after swapping two keys of %q, got %v", text, found)
		}
		if found := Diff(n, swapped, IgnoreOrder, 0); len(found) > 0 {
			t.Fatalf("expected no difference when ignoring the order in %q, got %v", text, found)
		}
	})
}

// swapFirstKeys swaps the first two entries of the root, when their keys differ.
func swapFirstKeys(n Node) (Node, bool) {
	if len(n.Entries) < 2 || n.Entries[0].Key.identity() == n.Entries[1].Key.identity() {
		return n, false
	}

	n.Entries = slices.Clone(n.Entries)
	for _, e := range n.Entries[2:] {
		// Moving one occurrence of a repeated key past another would pair different values.
		if id := e.Key.identity(); id == n.Entries[0].Key.identity() || id == n.Entries[1].Key.identity() {
			return n, false
		}
	}
	n.Entries[0], n.Entries[1] = n.Entries[1], n.Entries[0]

	return n, true
}

func mustJSON(t *testing.T, text string) Node {
	t.Helper()

	n, err := FromJSON([]byte(text))
	if err != nil {
		t.Fatalf("invalid test document %q: %v", text, err)
	}

	return n
}

func checkDiff(t *testing.T, found []Difference, want []string) {
	t.Helper()

	got := make([]string, 0, len(found))
	for _, d := range found {
		got = append(got, d.String())
	}

	if !slices.Equal(got, want) {
		t.Errorf("expected differences:\n  %s\ngot:\n  %s", strings.Join(want, "\n  "), strings.Join(got, "\n  "))
	}
}
