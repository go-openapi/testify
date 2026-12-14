// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package assertions

import (
	"strings"

	"github.com/go-openapi/testify/v2/internal/doctree"
)

const maxDocumentDifferences = 10

// noDifferences fails with the list of differences between two documents, up to maxDocumentDifferences.
//
// Ask for one more difference, so that the message tells when the list is cut.
func noDifferences(t T, differences []doctree.Difference, msgAndArgs ...any) bool {
	if h, ok := t.(H); ok {
		h.Helper()
	}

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
