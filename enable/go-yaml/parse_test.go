// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package yaml

import (
	"fmt"
	"runtime"
	"strings"
	"testing"

	yamlerrors "github.com/go-openapi/go-yaml/errors"

	target "github.com/go-openapi/testify/v2/assert"
	yamlstub "github.com/go-openapi/testify/v2/enable/stubs/yaml"
	"github.com/go-openapi/testify/v2/require"
)

const yaml11 = "%YAML 1.1\n---\n"

// TestSemanticEquality checks pairs of documents with YAMLEq and YAMLEqOrdered.
func TestSemanticEquality(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name        string
		left, right string
		equal       bool
		sameOrder   bool
	}{
		// YAML versions
		{"1.1 yes and 1.2 true", yaml11 + "b: y", "%YAML 1.2\n---\nb: true", true, true},
		{"1.2 yes and 1.2 true", "b: yes", "b: true", false, false},
		{"1.1 octal", yaml11 + "a: 010", "a: 8", true, true},
		{"1.1 base 60", yaml11 + "a: 1:30", "a: 90", true, true},
		{"1.1 base 60 float", yaml11 + "a: 1:30.5", "a: 90.5", true, true},
		{"1.1 underscores", yaml11 + "a: 1_000.50", "a: 1000.5", true, true},
		{"1.1 timestamp and 1.2 string", yaml11 + "a: 2001-12-14", "a: 2001-12-14", false, false},
		{"1.1 timestamp and tagged timestamp", yaml11 + "a: 2001-12-14", "a: !!timestamp 2001-12-14T00:00:00Z", true, true},

		// order
		{"keys in a different order", "{a: 1, b: 2}", "b: 2\na: 1", true, false},
		{"items in a different order", "[1, 2]", "[2, 1]", false, false},

		// representation
		{"flow and block style", "a: [1, {b: c}]", "a:\n  - 1\n  - b: 'c' # comment\n", true, true},
		{"block scalar", "a: |\n  x\n  y\n", `a: "x\ny\n"`, true, true},
		{"explicit key", "? a\n: 1", "a: 1", true, true},
		{"empty and null", "", "~", true, true},
		{"comment and null", "# nothing", "null", true, true},
		{"missing value and null", "a:", "a: null", true, true},

		// scalars
		{"integer bases", "[16, 0o20]", "[0x10, 16]", true, true},
		{"integer and float", "1", "1.0", false, false},
		{"integer and string", "1", "'1'", false, false},
		{"float spellings", "[1.0, 1e3, +.5]", "[1.00, 1000.0, 0.5]", true, true},
		{"float tag", "!!float 1", "1.0", true, true},
		{"float tag on an hexadecimal", "!!float 0x10", "16.0", true, true},
		{"string tag", "!!str 1", "'1'", true, true},
		{"non-specific tag", "! 1", "'1'", true, true},
		{"nan", ".nan", ".NaN", true, true},
		{"infinity", "[.inf, -.inf]", "[+.INF, -.Inf]", true, true},
		{"opposite infinities", ".inf", "-.inf", false, false},
		{"floats past float64 precision", "0.1234567890123456789", "0.1234567890123456788", false, false},
		{"integers past uint64", "100000000000000000000000001", "100000000000000000000000002", false, false},
		{"binary", "!!binary aGk=", "!!binary |\n  aG\n  k=\n", true, true},

		// tags
		{"core collection tags", "!!map {a: !!seq [1]}", "a: [1]", true, true},
		{"same application tag", "!foo {a: !bar x}", "!foo {a: !bar 'x'}", true, true},
		{"different application tags", "!foo x", "!bar x", false, false},
		{"non-specific tag on an empty value", "[! , '']", "['', '']", true, true},
		{"non-specific tag and null", "- !", "- ~", false, false},
		{"application tag on an empty value", "- !foo", "- !foo ''", true, true},
		{"application tag and none", "!foo x", "x", false, false},
		{"application tag on a mapping", "!foo {a: 1}", "{a: 1}", false, false},
		{"tag handle", "%TAG !e! tag:example.com,2000:\n---\n!e!x 1", "!<tag:example.com,2000:x> 1", true, true},
		{"set and mapping", "!!set {a, b}", "{a: , b: }", false, false},

		// keys
		{"integer and string keys", "1: x", "'1': x", false, false},
		{"integer keys", "1: x", "0x1: x", true, true},
		{"integer and string keys together", "{1: x, '1': y}", "{1: x, '1': y}", true, true},
		{"sequence keys", "? [a, b]\n: x", "? [a, 'b']\n: x", true, true},
		{"different sequence keys", "? [a, b]\n: x", "? [b, a]\n: x", false, false},
		{"mapping keys in a different order", "? {a: 1, b: 2}\n: x", "? {b: 2, a: 1}\n: x", true, false},

		// aliases and merge keys
		{"alias", "a: &x [1]\nb: *x", "a: [1]\nb: [1]", true, true},
		{"alias as a key", "a: &x k\n*x : 1", "a: k\nk: 1", true, true},
		{"1.1 merge", yaml11 + "{<<: {x: 1, z: 0}, z: 2}", "{z: 2, x: 1}", true, true},
		{"1.1 merge of an alias", yaml11 + "a: &x {p: 1}\nb: {<<: *x, q: 2}", "a: {p: 1}\nb: {p: 1, q: 2}", true, false},
		{"tagged merge", "{!!merge <<: {p: 1}}", "{p: 1}", true, true},
		{"1.2 bare merge", "{<<: {p: 1}}", "{p: 1}", false, false},

		// streams
		{"second document differs", "a: 1\n---\nb: 1", "a: 1\n---\nb: 2", true, false},
		{"second document missing", "a: 1\n---\nb: 1", "a: 1", true, false},
		{"directive is not a document", "%YAML 1.2\n---\na: 1\n...\n%YAML 1.1\n---\nb: y", "a: 1\n---\nb: true", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			for _, pair := range [][2]string{{tc.left, tc.right}, {tc.right, tc.left}} {
				target.EqualT(t, tc.equal, target.YAMLEq(new(testing.T), pair[0], pair[1]), "YAMLEq %q", pair)
				target.EqualT(t, tc.sameOrder, target.YAMLEqOrdered(new(testing.T), pair[0], pair[1]), "YAMLEqOrdered %q", pair)
			}

			target.YAMLEqOrderedT(t, tc.left, []byte(tc.left+"\n"))
		})
	}
}

// recorder keeps the message of a failed assertion.
type recorder struct {
	message string
}

func (r *recorder) Errorf(format string, args ...any) {
	r.message = fmt.Sprintf(format, args...)
}

func TestFailureMessages(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name             string
		expected, actual string
		contains         []string
	}{
		{"order", "a:\n  x: 1\n  y: 2", "a:\n  y: 2\n  x: 1", []string{
			`$.a: keys in a different order: expected key "x" (line 2), got key "y" (line 2)`,
		}},
		{"types", "a: yes\nb: 1\nc: !foo x\nd: ~", yaml11 + "a: yes\nb: 1.0\nc: x\nd: []", []string{
			`$.a: expected string "yes" (line 1), got bool yes (line 3)`,
			`$.b: expected int 1 (line 2), got float 1.0 (line 4)`,
			`$.c: expected !foo "x" (line 3), got string "x" (line 5)`,
			`$.d: expected null (line 4), got a sequence (line 6)`,
		}},
		{"several documents", "a: 1\n---\na: 1", "a: 1\n---\na: 2\n---\n", []string{
			`$: expected a stream of length 2, got length 3`,
			`document[1]: $.a: expected 1 (line 3), got 2 (line 3)`,
		}},
		{"alias", "a: &x {p: 1}\nb: *x", "a: {p: 1}\nb: {p: 2}", []string{
			`$.b.p: expected 1 (line 1), got 2 (line 2)`,
		}},
		{"error after a difference", "a: 1\n---\nb", "a: 2\n---\n[", []string{"needs to be valid yaml"}},
		{"invalid expected", "a: [", "a: 1", []string{"Expected value", "is not valid yaml"}},
		{"invalid actual", "a: 1", "a: 1\na: 2", []string{"needs to be valid yaml", `"a"`, ">  2 | a: 2"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			r := new(recorder)
			target.False(t, target.YAMLEqOrdered(r, tc.expected, tc.actual))
			for _, text := range tc.contains {
				target.StringContainsT(t, r.message, text)
			}
		})
	}
}

func TestParseErrors(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string
		doc  string
		is   error
	}{
		{"duplicate key", "a: 1\na: 2", yamlerrors.ErrDuplicateKey},
		{"duplicate key with another spelling", "{1: a, 0x1: b}", yamlerrors.ErrDuplicateKey},
		{"nested duplicate key", "a: [{b: 1, b: 1}]", yamlerrors.ErrDuplicateKey},
		{"duplicate key in the second document", "a: 1\n---\n{a: 1, a: 2}", yamlerrors.ErrDuplicateKey},
		{"duplicate key in an ordered map", "!!omap [a: 1, a: 2]", yamlerrors.ErrDuplicateKey},
		{"tag on the wrong value", "!!int abc", yamlerrors.ErrSyntax},
		{"tag on the wrong kind", "a: !!seq 5", yamlerrors.ErrSyntax},
		{"unknown alias", "a: *x", nil},
		{"alias cycle", "&x [*x]", nil},
		{"merge of a scalar", "!!merge <<: 1", nil},
		{"merge of a list with a scalar", "!!merge <<: [{a: 1}, 2]", nil},
		{"duplicate key too long for the parser", "? " + longKey() + "\n: 1\n? " + longKey() + "\n: 2", yamlerrors.ErrDuplicateKey},
		{"many merges of a large mapping", "m: &m {a: " + longKey() + "}\nn: [" +
			strings.Repeat("{!!merge <<: *m}, ", 5000) + "]", nil},
		{"alias bomb", aliasBomb(), nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := parseAll(tc.doc, cliFlags{})
			require.Error(t, err)
			if tc.is != nil {
				target.ErrorIs(t, err, tc.is)
			}
		})
	}
}

// longKey returns a sequence that go-yaml does not compare with other keys.
func longKey() string {
	return "[" + strings.Repeat("1, ", 10000) + "]"
}

// TestParseKeys checks the keys of the mapping "m", for documents where keys come from aliases and merges.
func TestParseKeys(t *testing.T) {
	t.Parallel()

	duplicates, merge := cliFlags{allowDuplicates: true}, cliFlags{mergeKeys: true}

	for _, tc := range []struct {
		name  string
		doc   string
		flags cliFlags
		want  string
	}{
		{"last value wins", "m: {a: 1, b: 2, a: 3}", duplicates, "a=3 b=2"},
		{"key repeated with an alias", "k: &k a\nm: {a: 1, b: 2, *k : 3}", duplicates, "a=3 b=2"},
		{"merge before a repeated key", "m: {<<: {a: 1}, a: 2, a: 3}", cliFlags{allowDuplicates: true, mergeKeys: true}, "a=3"},
		{"integer and string", "m: {<<: {1: 1}, '1': 2}", merge, "1=2 1=1"},
		{"integer in two bases", "m: {<<: {1: 1}, 0x1: 2}", merge, "1=2"},
		{"application tag and string", "m: {<<: {!x a: 1}, a: 2}", merge, "a=2"},
		{"sequence", "m: {<<: {[a]: 1, [b]: 2}, ['a']: 3}", merge, "=3 =2"},
		{"first source wins", "m: {<<: [{a: 1}, {a: 2, b: 3}], c: 4}", merge, "c=4 a=1 b=3"},
		{"nested merges", "m: {<<: {<<: {a: 1}, b: 2}, c: 3}", merge, "c=3 b=2 a=1"},
		{"explicit merge key", "m:\n  ? <<\n  : {a: 1}", merge, "a=1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			documents, err := parseAll(tc.doc, tc.flags)
			require.NoError(t, err)

			mapping := documents[0].Entries[len(documents[0].Entries)-1].Value
			got := make([]string, 0, len(mapping.Entries))
			for _, entry := range mapping.Entries {
				got = append(got, entry.Key.Value+"="+entry.Value.Value)
			}
			target.EqualT(t, tc.want, strings.Join(got, " "))
		})
	}
}

func TestParseOrderedMapMerge(t *testing.T) {
	t.Parallel()

	// The second "a" drops the value that holds the anchor.
	documents, err := parseAll("a: &o !!omap [{<<: {x: 1}}]\nb: *o\na: 2", cliFlags{allowDuplicates: true, mergeKeys: true})
	require.NoError(t, err)
	require.Len(t, documents[0].Entries, 2)

	item := documents[0].Entries[1].Value.Items[0]
	require.Len(t, item.Entries, 1)
	target.EqualT(t, "x", item.Entries[0].Key.Value)
}

func TestParseLines(t *testing.T) {
	t.Parallel()

	documents, err := parseAll("k: &k a\nm:\n  <<: {x: 1}\n  y: 2\nn:\n  *k : 1\n  z: 2", cliFlags{mergeKeys: true})
	require.NoError(t, err)

	target.EqualT(t, 3, documents[0].Entries[1].Value.Line)
	target.EqualT(t, 6, documents[0].Entries[2].Value.Line)
}

// TestParseNestedKeys checks that memory does not grow with the square of the number of nested keys.
func TestParseNestedKeys(t *testing.T) {
	const (
		depth = 2000
		limit = 200 << 20
	)
	doc := []byte(strings.Repeat("{? ", depth) + "a" + strings.Repeat(" : 1}", depth))

	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	for _, err := range parse(doc, cliFlags{}) {
		require.NoError(t, err)
	}
	runtime.ReadMemStats(&after)

	target.Less(t, after.TotalAlloc-before.TotalAlloc, uint64(limit))
}

func TestParseStops(t *testing.T) {
	t.Parallel()

	count := 0
	for _, err := range parse([]byte("a\n---\nb\n---\n["), cliFlags{}) {
		require.NoError(t, err)
		count++

		break
	}
	target.EqualT(t, 1, count)
}

// parseAll returns the documents of a stream.
func parseAll(doc string, f cliFlags) ([]yamlstub.Node, error) {
	var documents []yamlstub.Node
	for document, err := range parse([]byte(doc), f) {
		if err != nil {
			return nil, err
		}
		documents = append(documents, document)
	}

	return documents, nil
}

// aliasBomb returns a document of 10 lines that expands to 10^9 nodes.
func aliasBomb() string {
	var b strings.Builder
	b.WriteString("a0: &a0 [0, 1, 2, 3, 4, 5, 6, 7, 8, 9]\n")
	for i := 1; i < 9; i++ {
		fmt.Fprintf(&b, "a%d: &a%d [%s]\n", i, i, strings.TrimSuffix(strings.Repeat(fmt.Sprintf("*a%d, ", i-1), 10), ", "))
	}

	return b.String()
}

func FuzzParse(f *testing.F) {
	for _, doc := range []string{
		"a: 1\nb: [x, {y: ~}]", yaml11 + "{<<: {a: 1_0.5}, b: y}", "? [a]\n: !foo x", "a: &x {b: 1}\nc: *x",
		"!!omap [a: 1]", "a: 1\n---\nb: .nan", "!!float 0x10", "{a: 1, a: 2}",
	} {
		f.Add(doc, false, false, false)
		f.Add(doc, true, true, true)
	}

	f.Fuzz(func(t *testing.T, doc string, v11, duplicates, merge bool) {
		settings := cliFlags{yaml11: v11, allowDuplicates: duplicates, mergeKeys: merge}
		var value any
		decodeErr := unmarshal([]byte(doc), &value, settings)

		documents, err := parseAll(doc, settings)
		if err != nil {
			// The decoder only reads the values of the first document.
			if decodeErr == nil && !strings.Contains(doc, "---") && !strings.Contains(doc, "...") {
				t.Fatalf("expected parse to accept %q like the decoder does: %v", doc, err)
			}

			return
		}

		require.NotEmpty(t, documents)
		a := target.New(t, target.WithYAML11(v11), target.WithYAMLDuplicateKeys(duplicates), target.WithYAMLMergeKeys(merge))
		a.YAMLEqOrdered(doc, "# comment\n"+doc)
	})
}
