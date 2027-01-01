// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package doctree

import (
	"errors"
	"strings"
	"testing"
)

func TestFromJSONRepeatedKeys(t *testing.T) {
	t.Parallel()

	const text = `{"a": 1, "b": {"c": 2, "\u0063": 3},
 "a": 4}`

	for name, c := range map[string]struct {
		repeated RepeatedKeys
		expected string
	}{
		"KeepAll":  {KeepAll, `{"a": 1, "b": {"c": 2, "c": 3}, "a": 4}`},
		"KeepLast": {KeepLast, `{"a": 4, "b": {"c": 3}}`},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			expected, err := FromJSON([]byte(c.expected), KeepAll)
			if err != nil {
				t.Fatal(err)
			}
			actual, err := FromJSON([]byte(text), c.repeated)
			if err != nil {
				t.Fatal(err)
			}
			if d := Diff(expected, actual, KeepOrder, 1); len(d) > 0 {
				t.Errorf("unexpected differences: %v", d)
			}
		})
	}

	t.Run("Reject", func(t *testing.T) {
		t.Parallel()

		_, err := FromJSON([]byte("{\"a\": 1,\n\"a\": 1}"), Reject)
		if !errors.Is(err, ErrRepeatedKey) || !strings.Contains(err.Error(), `line 2: repeated key "a"`) {
			t.Errorf("unexpected error: %v", err)
		}

		if _, err := FromJSON([]byte(`[{"a": 1}, {"a": {"a": 1}}]`), Reject); err != nil {
			t.Errorf("the same key in two objects is valid, got: %v", err)
		}
	})
}
