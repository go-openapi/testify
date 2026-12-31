// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package assertions

import "github.com/go-openapi/testify/v2/internal/spew"

// dumper formats values for a failure message.
func dumper(a ...any) string {
	config := dumperConfig()

	return config.Sdump(a...)
}

// diffDumper formats values to be compared line by line.
//
// The comma after the last entry of a collection keeps that line unchanged when another entry follows.
func diffDumper(a ...any) string {
	config := dumperConfig()
	config.TrailingComma = true

	return config.Sdump(a...)
}

func dumperConfig() spew.ConfigState {
	const spewMaxDepth = 10

	return spew.ConfigState{
		Indent:                  " ",
		DisablePointerAddresses: true,
		DisableCapacities:       true,
		SortKeys:                true,
		SpewKeys:                true,
		DisableMethods:          true,
		EnableTimeStringer:      true,
		MaxDepth:                spewMaxDepth,
	}
}
