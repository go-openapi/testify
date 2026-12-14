// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package assertions

import (
	"strings"

	"github.com/go-openapi/testify/v2/internal/doctree"
)

const maxDocumentDifferences = 10

// equalNodes fails with the list of differences between two streams of documents, up to maxDocumentDifferences.
func equalNodes(t T, expected, actual []doctree.Node, order doctree.Order, msgAndArgs ...any) bool {
	if h, ok := t.(H); ok {
		h.Helper()
	}

	// Ask for one more, to know if the list is cut.
	differences := doctree.DiffStreams(expected, actual, order, maxDocumentDifferences+1)
	if len(differences) == 0 {
		return true
	}

	var message strings.Builder
	message.WriteString("Not equal:")
	for i, difference := range differences {
		if i == maxDocumentDifferences {
			message.WriteString("\n... more differences omitted")

			break
		}
		message.WriteString("\n" + difference.String())
	}

	return Fail(t, message.String(), msgAndArgs...)
}
