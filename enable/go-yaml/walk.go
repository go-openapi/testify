// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package yaml

import (
	"errors"
	"fmt"

	"github.com/go-openapi/go-yaml/ast"
	yamlerrors "github.com/go-openapi/go-yaml/errors"
	"github.com/go-openapi/go-yaml/parser"
	"github.com/go-openapi/go-yaml/token"

	yamlstub "github.com/go-openapi/testify/v2/enable/stubs/yaml"
)

// errStopped ends a walk when the caller of parse leaves its loop.
var errStopped = errors.New("the caller stopped reading documents")

// walker builds the documents of a stream while [parser.Parser.Walk] reads it.
//
// The parser reuses its nodes once they are read, so the walker converts each one when it closes.
// It holds one document at a time. All the aliases of an anchor share the children of one node.
type walker struct {
	yield           func(yamlstub.Node) bool
	allowDuplicates bool // the last value of a repeated key wins

	open    []frame      // the collections being read, the innermost last
	tag     *ast.TagNode // the last tag, until it closes or a collection takes it
	tagged  []string     // the anchors between a tag and its scalar, as in "!!int &a 5"
	anchors map[string]built
	names   keyNames

	last    built // the last complete node
	hasRoot bool
	count   int // the number of documents

	budget int // the number of nodes that aliases and merge keys may still add
	err    error
}

// built is a complete node, with the number of nodes it holds. It counts itself.
type built struct {
	node yamlstub.Node
	size int
}

// frame is a collection being read.
type frame struct {
	built

	key     built // the key waiting for its value
	hasKey  bool
	entries map[keyName]int // the position of each key in node.Entries

	repeated []yamlstub.Node // the repeated keys, unless the last value wins

	merging bool    // the next node is the value of a "<<"
	sources []built // the values of the "<<" keys
}

func newWalker(size int, allowDuplicates bool, yield func(yamlstub.Node) bool) *walker {
	// The same limit as ast.ExpandAliases.
	const (
		floor   = 1024
		perByte = 32
	)

	return &walker{
		yield:           yield,
		allowDuplicates: allowDuplicates,
		anchors:         make(map[string]built),
		names:           newKeyNames(),
		budget:          floor + perByte*size,
	}
}

// Enter opens a collection.
func (w *walker) Enter(node ast.Node, at parser.Cursor) error {
	switch n := node.(type) {
	case *ast.DirectiveNode:
		return parser.ErrSkipNode
	case *ast.TagNode:
		w.tag = n
	case *ast.MappingNode, *ast.SequenceNode:
		if w.tag != nil {
			// The tag has no value until it closes.
			tag := *w.tag
			tag.Value = node
			w.tag, node = nil, &tag
		}

		opened, err := converter{schema: at.Schema()}.node(node)
		if err != nil {
			return w.stop(err)
		}
		w.open = append(w.open, frame{built: built{node: opened, size: 1}})
	}

	return nil
}

// Leave adds a scalar or an alias to the innermost collection, or closes this collection.
func (w *walker) Leave(node ast.Node, at parser.Closing) error {
	c := converter{schema: at.Schema()}

	switch n := node.(type) {
	case *ast.DirectiveNode:
		return nil
	case *ast.MappingNode:
		return w.stop(w.closeCollection(node, n.Duplicates))
	case *ast.SequenceNode:
		return w.stop(w.closeCollection(node, n.Duplicates))
	case *ast.AnchorNode:
		w.name(n.Name.GetToken().Value)

		return nil
	case *ast.AliasNode:
		return w.stop(w.alias(n))
	case *ast.TagNode:
		return w.stop(w.closeTag(c, n))
	case *ast.MappingKeyNode:
		if n.IsMergeKey() { // "? <<"
			w.innermost().merging = true
		}

		return nil
	}

	if w.tag != nil { // closeTag adds the scalar
		return nil
	}

	if _, isMerge := node.(*ast.MergeKeyNode); isMerge {
		w.innermost().merging = true

		return nil
	}

	return w.stop(w.add(built{node: c.scalar(node), size: 1}))
}

// LeaveDocument yields a document.
func (w *walker) LeaveDocument(document *ast.DocumentNode, _ int) error {
	root, hasRoot := w.last.node, w.hasRoot
	w.last, w.hasRoot = built{}, false
	clear(w.anchors)
	w.names.reset()

	if !document.HoldsValue() { // directives or comments alone
		return nil
	}

	if !hasRoot {
		root = nullNode()
	}
	w.count++
	if !w.yield(root) {
		return w.stop(errStopped)
	}

	return nil
}

func (w *walker) walk(data []byte, opts []parser.Option) error {
	_, err := parser.New(opts...).Walk(data, w)

	switch {
	case errors.Is(w.err, errStopped):
		return nil
	case w.err != nil:
		return w.err
	case err != nil:
		return err
	}

	if w.count == 0 {
		w.yield(nullNode())
	}

	return nil
}

// stop ends the walk when err is not nil.
func (w *walker) stop(err error) error {
	if err == nil {
		return nil
	}
	w.err = err

	return parser.ErrStopWalk
}

func (w *walker) innermost() *frame {
	return &w.open[len(w.open)-1]
}

// name records the anchor of the last node.
func (w *walker) name(anchor string) {
	if w.tag != nil {
		w.tagged = append(w.tagged, anchor)

		return
	}
	w.anchors[anchor] = w.last
}

func (w *walker) closeTag(c converter, n *ast.TagNode) error {
	if w.tag == nil { // a collection took it
		return nil
	}
	w.tag = nil

	if n.IsMergeKey() {
		w.innermost().merging = true

		return nil
	}

	scalar, err := c.tagged(n)
	if err != nil {
		return err
	}
	if err := w.add(built{node: scalar, size: 1}); err != nil {
		return err
	}

	for _, anchor := range w.tagged {
		w.anchors[anchor] = w.last
	}
	w.tagged = w.tagged[:0]

	return nil
}

func (w *walker) alias(n *ast.AliasNode) error {
	name := n.Value.GetToken().Value
	target, known := w.anchors[name]
	if !known || n.Target == nil { // the anchor is still open
		return fmt.Errorf("expanding aliases: %w: *%s", ast.ErrAliasCycle, name)
	}
	if err := w.spend(target.size); err != nil {
		return fmt.Errorf("expanding aliases: %w: at *%s", err, name)
	}

	return w.add(target)
}

func (w *walker) spend(size int) error {
	w.budget -= size
	if w.budget < 0 {
		return ast.ErrAliasBudget
	}

	return nil
}

func (w *walker) closeCollection(node ast.Node, repeats []ast.DuplicateKey) error {
	// Keys are compared by type and value, so 1 and "1" are two keys.
	if repeat, found := ast.FirstRefused(repeats, false); found && !w.allowDuplicates {
		return yamlerrors.NewDuplicateKeyOf(repeat, token.New(repeat.Name, repeat.Name, repeat.At))
	}

	if repeated := w.innermost().repeated; len(repeated) > 0 {
		// The parser does not compare very long or deep keys.
		return fmt.Errorf("%w: line %d", yamlerrors.ErrDuplicateKey, repeated[0].Line)
	}

	if err := w.merge(node); err != nil {
		return fmt.Errorf("expanding merge keys: %w", err)
	}

	closed := w.innermost().built
	w.open = w.open[:len(w.open)-1]

	return w.add(closed)
}

// merge adds the entries of the "<<" keys to the innermost mapping, except the keys it has already.
func (w *walker) merge(node ast.Node) error {
	f := w.innermost()

	for _, source := range f.sources {
		// A source may be copied at each level of nested "<<" keys.
		if err := w.spend(source.size); err != nil {
			return err
		}

		mappings := []yamlstub.Node{source.node}
		if source.node.Kind == yamlstub.Sequence {
			mappings = source.node.Items
		}

		for _, mapping := range mappings {
			if mapping.Kind != yamlstub.Mapping {
				return fmt.Errorf("%w: line %d", ast.ErrMergeRefused, lineOf(node))
			}
			for _, entry := range mapping.Entries {
				name := w.names.of(entry.Key)
				if _, known := f.entries[name]; !known {
					f.addEntry(name, entry, sizeOf(entry.Key)+sizeOf(entry.Value))
				}
			}
		}
	}

	return nil
}

// add adds a complete node to the innermost collection.
func (w *walker) add(n built) error {
	w.last = n
	if len(w.open) == 0 {
		w.hasRoot = true

		return nil
	}

	f := w.innermost()
	switch {
	case f.merging:
		f.merging = false
		f.sources = append(f.sources, n)
	case f.node.Kind == yamlstub.Sequence:
		f.node.Items = append(f.node.Items, n.node)
		f.size += n.size
	case !f.hasKey:
		f.key, f.hasKey = n, true
	default:
		f.hasKey = false
		name := w.names.of(f.key.node)
		at, repeated := f.entries[name]
		switch {
		case !repeated:
			f.addEntry(name, yamlstub.Entry{Key: f.key.node, Value: n.node}, f.key.size+n.size)
		case w.allowDuplicates:
			f.node.Entries[at].Value = n.node
			f.size += n.size
		default:
			f.repeated = append(f.repeated, f.key.node)
		}
	}

	return nil
}

func (f *frame) addEntry(name keyName, entry yamlstub.Entry, size int) {
	if f.entries == nil {
		f.entries = make(map[keyName]int)
	}
	f.entries[name] = len(f.node.Entries)
	f.node.Entries = append(f.node.Entries, entry)
	f.size += size
}

func sizeOf(n yamlstub.Node) int {
	size := 1
	for _, item := range n.Items {
		size += sizeOf(item)
	}
	for _, entry := range n.Entries {
		size += sizeOf(entry.Key) + sizeOf(entry.Value)
	}

	return size
}
