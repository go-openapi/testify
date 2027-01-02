// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package assertions

import (
	"math"
	"testing"
	"time"
)

type guideUser struct {
	Name  string
	cache int
}

// TestEqualityGuide checks the table of docs/doc-site/usage/EQUALITY.md. Update both together.
func TestEqualityGuide(t *testing.T) {
	t.Parallel()

	var (
		user    = &guideUser{Name: "alice"}
		instant = time.Date(2027, time.January, 1, 12, 0, 0, 0, time.UTC)
		paris   = time.FixedZone("CET", 3600)
	)

	for _, c := range []struct {
		name             string
		expected, actual any
		equal            bool // also the result of Exactly
		values           bool
		exported         bool
		same             bool
		equalT           func(T) bool // nil when it does not compile
		wantT            bool
	}{
		{
			name: "same type and value", expected: 1, actual: 1, equal: true, values: true, exported: true,
			equalT: func(t T) bool { return EqualT(t, 1, 1) }, wantT: true,
		},
		{name: "int32 and int64", expected: int32(1), actual: int64(1), values: true},
		{name: "int and float64", expected: 1, actual: 1.0, values: true},
		{name: "[]byte and string", expected: []byte("a"), actual: "a", values: true},
		{
			name: "two pointers to equal structs", expected: user, actual: &guideUser{Name: "alice"},
			equal: true, values: true, exported: true,
			equalT: func(t T) bool { return EqualT(t, user, &guideUser{Name: "alice"}) },
		},
		{
			name: "the same pointer", expected: user, actual: user, equal: true, values: true, exported: true, same: true,
			equalT: func(t T) bool { return EqualT(t, user, user) }, wantT: true,
		},
		{name: "two slices with the same elements", expected: []int{1}, actual: []int{1}, equal: true, values: true, exported: true},
		{name: "nil and empty slice", expected: []int(nil), actual: []int{}},
		{
			name: "another unexported field", expected: guideUser{"alice", 1}, actual: guideUser{"alice", 2}, exported: true,
			equalT: func(t T) bool { return EqualT(t, guideUser{"alice", 1}, guideUser{"alice", 2}) },
		},
		{
			name: "NaN and NaN", expected: math.NaN(), actual: math.NaN(),
			equalT: func(t T) bool { return EqualT(t, math.NaN(), math.NaN()) },
		},
		{
			name: "the same instant in two time zones", expected: instant, actual: instant.In(paris), exported: true,
			equalT: func(t T) bool { return EqualT(t, instant, instant.In(paris)) },
		},
		{
			name: "two different times", expected: instant, actual: instant.Add(time.Hour), exported: true,
			equalT: func(t T) bool { return EqualT(t, instant, instant.Add(time.Hour)) },
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			check := func(name string, want, got bool) {
				if got != want {
					t.Errorf("%s: expected %t, got %t", name, want, got)
				}
			}
			check("Equal", c.equal, Equal(new(mockT), c.expected, c.actual))
			check("Exactly", c.equal, Exactly(new(mockT), c.expected, c.actual))
			check("EqualValues", c.values, EqualValues(new(mockT), c.expected, c.actual))
			check("EqualExportedValues", c.exported, EqualExportedValues(new(mockT), c.expected, c.actual))
			check("Same", c.same, Same(new(mockT), c.expected, c.actual))
			if c.equalT != nil {
				check("EqualT", c.wantT, c.equalT(new(mockT)))
			}
		})
	}

	t.Run("WithinDuration and Zero", func(t *testing.T) {
		t.Parallel()

		if !WithinDuration(new(mockT), instant, instant.In(paris), 0) {
			t.Error("WithinDuration should ignore time zones")
		}
		zero := time.Time{}.In(paris)
		if !zero.IsZero() || Zero(new(mockT), zero) {
			t.Error("Zero should ignore the IsZero method")
		}
	})
}
