// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package yaml

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/go-openapi/go-yaml/ast"
	yamlerrors "github.com/go-openapi/go-yaml/errors"
	"github.com/go-openapi/go-yaml/parser"
	"github.com/go-openapi/go-yaml/token"

	yamlstub "github.com/go-openapi/testify/v2/enable/stubs/yaml"
)

// parse returns the documents of a stream, with aliases and merge keys expanded.
//
// An empty stream is a null document, as [YAMLEq] compares it.
func parse(data []byte, f cliFlags) ([]yamlstub.Node, error) {
	documents, err := parseDocuments(data, f)
	if err != nil {
		// Show the lines around the error.
		return nil, yamlerrors.WithSource(err, yamlerrors.Source{Text: string(data), FirstLine: 1})
	}

	return documents, nil
}

func parseDocuments(data []byte, f cliFlags) ([]yamlstub.Node, error) {
	file, err := parser.ParseBytes(data, f.parserOptions()...)
	if err != nil {
		return nil, err
	}

	var documents []yamlstub.Node
	for _, document := range file.Docs {
		if !document.HoldsValue() { // directives or comments alone
			continue
		}

		converted, err := convertDocument(document, f.allowDuplicates)
		if err != nil {
			return nil, err
		}
		documents = append(documents, converted)
	}

	if len(documents) == 0 {
		documents = append(documents, nullNode())
	}

	return documents, nil
}

func convertDocument(document *ast.DocumentNode, allowDuplicates bool) (yamlstub.Node, error) {
	if document.Body == nil {
		return nullNode(), nil
	}

	// Resolve duplicate keys before merging: where a merge applies, ast.FoldMerges keeps the first value, not the last.
	duplicates := &duplicateKeys{allow: allowDuplicates}
	ast.Walk(duplicates, document)
	if duplicates.err != nil {
		return yamlstub.Node{}, duplicates.err
	}

	if err := ast.FoldMerges(document); err != nil {
		return yamlstub.Node{}, fmt.Errorf("expanding merge keys: %w", err)
	}

	if err := ast.ExpandAliases(document); err != nil {
		return yamlstub.Node{}, fmt.Errorf("expanding aliases: %w", err)
	}

	return converter{schema: document.Schema}.node(document.Body)
}

// duplicateKeys visits mappings. It keeps the last value of a repeated key, or records an error.
type duplicateKeys struct {
	allow bool
	err   error
}

func (d *duplicateKeys) Visit(node ast.Node) ast.Visitor { //nolint:ireturn // implements ast.Visitor
	if d.err != nil {
		return nil
	}

	var repeats []ast.DuplicateKey
	mapping, isMapping := node.(*ast.MappingNode)
	if isMapping {
		repeats = mapping.Duplicates
	} else if sequence, ok := node.(*ast.SequenceNode); ok {
		repeats = sequence.Duplicates // for !!omap
	}

	// Keys are compared by value, so 1 and "1" are two keys.
	repeat, found := ast.FirstRefused(repeats, false)
	switch {
	case !found:
	case !d.allow:
		d.err = yamlerrors.NewDuplicateKeyOf(repeat, repeatedToken(node, repeat))
	case isMapping:
		keepLast(mapping)
	}

	return d
}

// repeatedToken returns the token of the repeated key, so that the error points to it.
func repeatedToken(node ast.Node, repeat ast.DuplicateKey) *token.Token {
	switch typed := node.(type) {
	case *ast.MappingNode:
		for _, entry := range typed.Values {
			if tk := entry.Key.GetToken(); tk != nil && tk.Position == repeat.At {
				return tk
			}
		}
	case *ast.SequenceNode:
		if repeat.Index < len(typed.Values) {
			return typed.Values[repeat.Index].GetToken()
		}
	}

	return node.GetToken()
}

// keepLast removes repeated keys. A key stays at its first position, with its last value.
func keepLast(mapping *ast.MappingNode) {
	first := make(map[string]*ast.MappingValueNode, len(mapping.Values))
	kept := mapping.Values[:0]

	for _, entry := range mapping.Values {
		id := ast.KeyIdentity(entry.Key)
		if previous, ok := first[id]; ok && !entry.Key.IsMergeKey() {
			previous.Value = entry.Value

			continue
		}
		first[id] = entry
		kept = append(kept, entry)
	}

	mapping.Values = kept
	mapping.Duplicates = nil
}

// converter turns nodes without aliases and merge keys into [yamlstub.Node] values.
type converter struct {
	schema token.Schema
}

func (c converter) node(n ast.Node) (yamlstub.Node, error) {
	switch typed := n.(type) {
	case nil:
		return nullNode(), nil
	case *ast.AnchorNode:
		return c.node(typed.Value)
	case *ast.MappingKeyNode:
		return c.node(typed.Value)
	case *ast.TagNode:
		return c.tagged(typed)
	case *ast.SequenceNode:
		return c.sequence(typed)
	case ast.MapNode:
		return c.mapping(typed, lineOf(n))
	default:
		return c.scalar(n), nil
	}
}

func (c converter) tagged(n *ast.TagNode) (yamlstub.Node, error) {
	resolution := n.Resolve()

	switch resolution.Verdict {
	case ast.TagKindMismatch:
		return yamlstub.Node{}, yamlerrors.NewSyntax(
			fmt.Sprintf("%s does not support this kind of node", resolution.Tag), n.GetToken())
	case ast.TagValueMismatch:
		return yamlstub.Node{}, yamlerrors.NewSyntax(
			fmt.Sprintf("cannot read %q as %s", resolution.Text, resolution.Tag), n.GetToken())
	case ast.TagUnresolved:
		const nonSpecific = "!" // reads a scalar as a string, and has no effect on a collection

		return c.withTag(n, n.URI, n.URI != nonSpecific)
	case ast.TagResolved:
		fallthrough
	default:
		switch resolution.Tag {
		case token.MappingTag, token.SequenceTag:
			return c.node(n.Value)
		case token.SetTag, token.OrderedMapTag:
			return c.withTag(n, string(resolution.Tag), true)
		default:
			return c.scalar(n), nil
		}
	}
}

// withTag converts the node under a tag, and keeps the tag when it is significant.
func (c converter) withTag(n *ast.TagNode, tag string, significant bool) (yamlstub.Node, error) {
	node, err := c.node(n.Value)
	if err != nil || !significant {
		return node, err
	}

	if node.Kind == yamlstub.Scalar && node.Tag == yamlstub.TagString {
		node.Text = strconv.Quote(node.Value)
	}
	node.Tag = tag

	return node, nil
}

func (c converter) sequence(n *ast.SequenceNode) (yamlstub.Node, error) {
	node := yamlstub.Node{Kind: yamlstub.Sequence, Line: lineOf(n)}

	for _, value := range n.Values {
		item, err := c.node(value)
		if err != nil {
			return yamlstub.Node{}, err
		}
		node.Items = append(node.Items, item)
	}

	return node, nil
}

func (c converter) mapping(n ast.MapNode, line int) (yamlstub.Node, error) {
	node := yamlstub.Node{Kind: yamlstub.Mapping, Line: line}

	for k, v := range n.MapRange() {
		key, err := c.node(k)
		if err != nil {
			return yamlstub.Node{}, err
		}

		value, err := c.node(v)
		if err != nil {
			return yamlstub.Node{}, err
		}
		node.Entries = append(node.Entries, yamlstub.Entry{Key: key, Value: value})
	}

	return node, nil
}

// scalar converts a scalar, with or without a tag.
func (c converter) scalar(n ast.Node) yamlstub.Node {
	name, kind, _ := ast.ComparedKeyName(n, nil)
	node := yamlstub.Node{Tag: kind.String(), Value: name, Line: lineOf(n)}

	if kind == token.KeyString || kind == token.KeyNull {
		return node
	}

	if scalar, ok := n.(ast.ScalarNode); ok {
		node.Text = scalar.Text()
	}
	if kind == token.KeyFloat {
		node.Value = c.float(node.Text, name)
	}

	return node
}

var decimalFloat = regexp.MustCompile(`^-?(\d+\.?\d*|\.\d+)([eE][-+]?\d+)?$`)

// float returns the canonical text of a float.
//
// The name set by go-yaml went through a float64, so the digits come from the text of the document when it is decimal.
// For the other spellings, such as "!!float 0x10", ".inf" or the YAML 1.1 "1:30.5", they come from the name.
func (c converter) float(text, name string) string {
	if base, ok := token.FloatBase(text, c.schema); ok && (base == token.FloatType || base == token.IntegerType) {
		digits := strings.TrimPrefix(strings.ReplaceAll(text, "_", ""), "+") // only YAML 1.1 accepts "_" in a number
		if decimalFloat.MatchString(digits) {
			return yamlstub.CanonicalNumber(digits)
		}
	}

	if decimalFloat.MatchString(name) {
		return yamlstub.CanonicalNumber(name)
	}

	return name // .inf, -.inf or .nan
}

func nullNode() yamlstub.Node {
	return yamlstub.Node{Tag: token.KeyNull.String(), Value: token.KeyNull.String()}
}

// lineOf returns the line of a node, or 0 when it is unknown.
func lineOf(n ast.Node) int {
	// The token of a block mapping is the ":" of its first entry, which may be below an explicit key.
	if mapping, ok := n.(*ast.MappingNode); ok && !mapping.IsFlowStyle && len(mapping.Values) > 0 {
		n = mapping.Values[0].Key
	}

	tk := n.GetToken()
	if tk == nil {
		return 0
	}

	return int(tk.Position.Line)
}
