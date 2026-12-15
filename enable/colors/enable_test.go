// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package colors

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	target "github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func TestOptions(t *testing.T) {
	t.Parallel()

	target.Len(t, options(), 2)
}

// TestOptionsReadEnvironment checks that the go command sees the environment variables read by options.
//
// The go command passes -test.testlogfile to the test binary to collect the variables read while tests run.
// It reuses a cached result only if these variables have not changed.
func TestOptionsReadEnvironment(t *testing.T) {
	t.Parallel()

	logFile := filepath.Join(t.TempDir(), "testlog.txt")
	//nolint:gosec // the test runs its own binary
	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestOptions$", "-test.testlogfile="+logFile)
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, string(output))

	log, err := os.ReadFile(logFile)
	require.NoError(t, err)

	for _, name := range []string{envVarColorize, envVarTheme, envVarNoTTY} {
		target.StringContainsT(t, string(log), "getenv "+name+"\n")
	}
}
