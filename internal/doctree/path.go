// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package doctree

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// path locates a node from the root.
//
// It links to the path of the parent, and its text is only built for a difference.
// Building the text of every node would copy the keys of n levels n times.
type path struct {
	parent *path
	root   string // set when parent is nil
	key    *Node  // the key in a mapping, or nil in a sequence
	index  int    // the position in a sequence
}

func (p *path) String() string {
	var steps []string
	for ; p.parent != nil; p = p.parent {
		if p.key != nil {
			steps = append(steps, pathOf(*p.key))
		} else {
			steps = append(steps, "["+strconv.Itoa(p.index)+"]")
		}
	}
	steps = append(steps, p.root)
	slices.Reverse(steps)

	return strings.Join(steps, "")
}

var plainName = regexp.MustCompile(`^[\pL_][\pL\pN_-]*$`)

func pathOf(key Node) string {
	if key.Kind == Scalar && key.Tag == TagString && plainName.MatchString(key.Value) {
		return "." + key.Value
	}

	return "[" + describe(key) + "]"
}
