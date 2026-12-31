// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package tracetests checks the failure output that a caller of the assertions package gets from go test.
//
// These tests live outside of the assertions package, because CallerInfo skips the files of that package
// when it builds the "Error Trace".
package tracetests
