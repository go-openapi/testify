// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package tracetests

import (
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/go-openapi/testify/v2/internal/assertions"
)

const (
	failingEnv = "TESTIFY_RUN_FAILING_ASYNC"
	continued  = "the test continued after the assertion"

	timeout = 50 * time.Millisecond
	tick    = 10 * time.Millisecond
)

// TestAsyncTrace runs every subtest of TestFailingAsync in a child process, then checks its output.
//
// A child process is needed, because a synctest bubble requires a real [testing.T], which has to fail.
func TestAsyncTrace(t *testing.T) {
	t.Parallel()

	for name := range failingAsyncCases() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			output := runFailing(t, name)

			// Both the location printed by the testing package and the trace refer to this file.
			if !regexp.MustCompile(`(?m)^\s+async_trace_test\.go:\d+: \n\s+Error Trace:(\s+\S*async_trace_test\.go:\d+)+\n\s+Error:`).
				MatchString(output) {
				t.Errorf("expected the failure to be located in async_trace_test.go, got:\n%s", output)
			}
			if !strings.Contains(output, continued) {
				t.Errorf("expected a non-fatal assertion to let the test continue, got:\n%s", output)
			}
			if n := strings.Count(output, "condition "); n != 1 {
				t.Errorf("expected exactly one failure message, got %d:\n%s", n, output)
			}
			if !strings.Contains(output, "case 42") {
				t.Errorf("expected the message from the caller, got:\n%s", output)
			}
		})
	}
}

// TestFailingAsync fails on purpose. It only runs in the child process started by [TestAsyncTrace].
func TestFailingAsync(t *testing.T) {
	if os.Getenv(failingEnv) == "" {
		t.Skip("only runs as a child process of TestAsyncTrace")
	}

	for name, assertion := range failingAsyncCases() {
		t.Run(name, func(t *testing.T) {
			if assertion(t) {
				t.Log("the assertion returned true")

				return
			}
			t.Log(continued)
		})
	}
}

func failingAsyncCases() map[string]func(*testing.T) bool {
	returnFalse := func() bool { return false }
	returnTrue := func() bool { return true }
	collectFailure := func(c *assertions.CollectT) { c.Errorf("collected") }

	return map[string]func(*testing.T) bool{
		"Eventually": func(t *testing.T) bool {
			t.Helper()
			return assertions.Eventually(t, returnFalse, timeout, tick, "case %d", 42)
		},
		"Never": func(t *testing.T) bool {
			t.Helper()
			return assertions.Never(t, returnTrue, timeout, tick, "case %d", 42)
		},
		"Consistently": func(t *testing.T) bool {
			t.Helper()
			return assertions.Consistently(t, returnFalse, timeout, tick, "case %d", 42)
		},
		"EventuallyWith": func(t *testing.T) bool {
			t.Helper()
			return assertions.EventuallyWith(t, collectFailure, timeout, tick, "case %d", 42)
		},
		"EventuallySynctest": func(t *testing.T) bool {
			t.Helper()
			return assertions.Eventually(t, assertions.WithSynctest(returnFalse), timeout, tick, "case %d", 42)
		},
		"NeverSynctest": func(t *testing.T) bool {
			t.Helper()
			return assertions.Never(t, assertions.WithSynctest(returnTrue), timeout, tick, "case %d", 42)
		},
		"ConsistentlySynctest": func(t *testing.T) bool {
			t.Helper()
			return assertions.Consistently(t, assertions.WithSynctest(returnFalse), timeout, tick, "case %d", 42)
		},
		"EventuallyWithSynctest": func(t *testing.T) bool {
			t.Helper()
			return assertions.EventuallyWith(t, assertions.WithSynctestCollect(collectFailure), timeout, tick, "case %d", 42)
		},
	}
}

func runFailing(t *testing.T, name string) string {
	t.Helper()

	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("cannot locate the test binary: %v", err)
	}

	cmd := exec.CommandContext(t.Context(), exe, "-test.run=^TestFailingAsync$/^"+name+"$", "-test.v")
	cmd.Env = append(os.Environ(), failingEnv+"=1")
	output, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("expected the child process to fail, got:\n%s", output)
	}

	return string(output)
}
