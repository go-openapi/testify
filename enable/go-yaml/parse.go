// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package yaml

import (
	"fmt"
	"iter"
	"strconv"

	"github.com/go-openapi/go-yaml/ast"
	yamlerrors "github.com/go-openapi/go-yaml/errors"
	"github.com/go-openapi/go-yaml/token"

	yamlstub "github.com/go-openapi/testify/v2/enable/stubs/yaml"
)

// parse yields the documents of a stream, with aliases and merge keys expanded.
//
// An empty stream is a null document, as [YAMLEq] compares it.
func parse(data []byte, f cliFlags) iter.Seq2[yamlstub.Node, error] {
	return func(yield func(yamlstub.Node, error) bool) {
		w := newWalker(len(data), f.allowDuplicates, func(document yamlstub.Node) bool { return yield(document, nil) })

		if err := w.walk(data, f.parserOptions()); err != nil {
			// Show the lines around the error.
			yield(yamlstub.Node{}, yamlerrors.WithSource(err, yamlerrors.Source{Text: string(data), FirstLine: 1}))
		}
	}
}

// convert turns a node into a [yamlstub.Node]. It leaves out the children of a collection.
func convert(n ast.Node) (yamlstub.Node, error) {
	switch typed := n.(type) {
	case nil:
		return nullNode(), nil
	case *ast.AnchorNode:
		return convert(typed.Value)
	case *ast.TagNode:
		return tagged(typed)
	case *ast.SequenceNode:
		return yamlstub.Node{Kind: yamlstub.Sequence, Line: lineOf(n)}, nil
	case *ast.MappingNode:
		return yamlstub.Node{Kind: yamlstub.Mapping, Line: lineOf(n)}, nil
	default:
		return scalar(n), nil
	}
}

func tagged(n *ast.TagNode) (yamlstub.Node, error) {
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

		return withTag(n, n.URI, n.URI != nonSpecific)
	case ast.TagResolved:
		fallthrough
	default:
		switch resolution.Tag {
		case token.MappingTag, token.SequenceTag:
			return convert(n.Value)
		case token.SetTag, token.OrderedMapTag:
			return withTag(n, string(resolution.Tag), true)
		default:
			return scalar(n), nil
		}
	}
}

// withTag converts the node under a tag, and keeps the tag when it is significant.
func withTag(n *ast.TagNode, tag string, significant bool) (yamlstub.Node, error) {
	node, err := convert(n.Value)
	if n.Resolve().Empty { // "!foo" alone is an empty string, not a null
		node.Tag, node.Value = yamlstub.TagString, ""
	}
	if err != nil || !significant {
		return node, err
	}

	if node.Kind == yamlstub.Scalar && node.Tag == yamlstub.TagString {
		node.Text = strconv.Quote(node.Value)
	}
	node.Tag = tag

	return node, nil
}

// scalar converts a scalar, with or without a tag.
func scalar(n ast.Node) yamlstub.Node {
	name, kind, _ := ast.ComparedKeyName(n, nil)
	node := yamlstub.Node{Tag: kind.String(), Value: name, Line: lineOf(n)}

	if kind == token.KeyString || kind == token.KeyNull {
		return node
	}

	if scalar, ok := n.(ast.ScalarNode); ok {
		node.Text = scalar.Text()
	}
	if kind == token.KeyFloat {
		node.Value = float(name)
	}

	return node
}

// float returns the canonical text of a float from its go-yaml name, which keeps every digit the document wrote,
// whatever its spelling: "1.00000000000000000001", "1_000.5", "!!float 0x10" or the YAML 1.1 "1:30.5".
func float(name string) string {
	switch name {
	case ".inf", "-.inf", ".nan":
		return name
	default:
		return yamlstub.CanonicalNumber(name)
	}
}

func nullNode() yamlstub.Node {
	return yamlstub.Node{Tag: token.KeyNull.String(), Value: token.KeyNull.String()}
}

// lineOf returns the line of a node, or 0 when it is unknown.
func lineOf(n ast.Node) int {
	tk := n.GetToken()
	if tk == nil {
		return 0
	}

	return int(tk.Position.Line)
}
