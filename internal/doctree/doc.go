// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package doctree compares JSON and YAML documents as trees of nodes.
//
// A source such as [FromJSON] parses a document into a [Node].
// [Diff] compares two nodes, and lists the differences with their path and lines.
// The order of mapping keys is checked with [KeepOrder], and ignored with [IgnoreOrder].
//
// Comparing nodes loses less than comparing Go values:
// nodes keep the order of keys, every digit of a number, and keys that a Go map does not support.
package doctree
