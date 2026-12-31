// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package assertions

import (
	"iter"
	"math"
	"slices"
	"testing"
	"time"
)

func TestTimeWithinDuration(t *testing.T) {
	t.Parallel()

	mock := new(mockT)
	a := time.Now()
	b := a.Add(10 * time.Second)

	if !WithinDuration(mock, a, b, 10*time.Second) {
		t.Error("A 10s difference is within a 10s time difference")
	}
	if !WithinDuration(mock, b, a, 10*time.Second) {
		t.Error("A 10s difference is within a 10s time difference (reversed)")
	}

	if WithinDuration(mock, a, b, 9*time.Second) {
		t.Error("A 10s difference is not within a 9s time difference")
	}
	if WithinDuration(mock, b, a, 9*time.Second) {
		t.Error("A 10s difference is not within a 9s time difference (reversed)")
	}

	if WithinDuration(mock, a, b, -9*time.Second) {
		t.Error("A 10s difference is not within a -9s time difference")
	}
	if WithinDuration(mock, b, a, -9*time.Second) {
		t.Error("A 10s difference is not within a -9s time difference (reversed)")
	}

	if WithinDuration(mock, a, b, -11*time.Second) {
		t.Error("A 10s difference is not within a -11s time difference")
	}
	if WithinDuration(mock, b, a, -11*time.Second) {
		t.Error("A 10s difference is not within a -11s time difference (reversed)")
	}
}

// TestTimeWithinDurationSaturated compares times when their difference exceeds the largest [time.Duration].
func TestTimeWithinDurationSaturated(t *testing.T) {
	t.Parallel()

	start := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	largest := start.Add(math.MaxInt64)

	for name, tc := range map[string]struct {
		actual   time.Time
		delta    time.Duration
		isWithin bool
	}{
		"400 years, largest delta":       {start.AddDate(400, 0, 0), math.MaxInt64, false},
		"zero time, largest delta":       {time.Time{}, math.MaxInt64, false},
		"largest difference and delta":   {largest, math.MaxInt64, true},
		"1ns more than the largest":      {largest.Add(1), math.MaxInt64, false},
		"largest difference, less delta": {largest, math.MaxInt64 - 1, false},
		"same time, no delta":            {start, 0, true},
		"same instant, other location":   {start.In(time.FixedZone("", 3600)), 0, true},
		"1ns, no delta":                  {start.Add(1), 0, false},
		"same time, negative delta":      {start, -1, false},
		"same time, smallest delta":      {start, math.MinInt64, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			mock := new(mockT)
			shouldPassOrFail(t, mock, WithinDuration(mock, start, tc.actual, tc.delta), tc.isWithin)

			mock = new(mockT)
			shouldPassOrFail(t, mock, WithinDuration(mock, tc.actual, start, tc.delta), tc.isWithin)
		})
	}
}

func TestTimeWithinRange(t *testing.T) {
	t.Parallel()

	mock := new(mockT)
	n := time.Now()
	s := n.Add(-time.Second)
	e := n.Add(time.Second)

	if !WithinRange(mock, n, n, n) {
		t.Error("Exact same actual, start, and end values should return true")
	}

	if !WithinRange(mock, n, s, e) {
		t.Error("Time in range should be within the time range")
	}
	if !WithinRange(mock, s, s, e) {
		t.Error("The start time should be within the time range")
	}
	if !WithinRange(mock, e, s, e) {
		t.Error("The end time should be within the time range")
	}

	if WithinRange(mock, s.Add(-time.Nanosecond), s, e) {
		t.Error("Just before the start time should not be within the time range")
	}
	if WithinRange(mock, e.Add(time.Nanosecond), s, e) {
		t.Error("Just after the end time should not be within the time range")
	}

	if WithinRange(mock, n, e, s) {
		t.Error("Reversed range (start > end) should return false")
	}
}

func TestTimeErrorMessages(t *testing.T) {
	t.Parallel()

	runFailCases(t, timeFailCases())
}

// =======================================
// TestTimeErrorMessages
// =======================================

func timeFailCases() iter.Seq[failCase] {
	return slices.Values([]failCase{
		{
			name:         "Equal/time-formatting",
			assertion:    func(t T) bool { return Equal(t, time.Second*2, time.Millisecond) },
			wantContains: []string{"Not equal:", "2s", "1ms"},
		},
		{
			name:         "WithinDuration/difference",
			assertion:    func(t T) bool { return WithinDuration(t, time.Unix(0, 0), time.Unix(5, 0), time.Second) },
			wantContains: []string{"allowed is 1s, but difference was -5s"},
		},
		{
			name:         "WithinDuration/saturated-difference",
			assertion:    func(t T) bool { return WithinDuration(t, time.Unix(0, 0), time.Time{}, math.MaxInt64) },
			wantContains: []string{"but difference was more than 2562047h47m16.854775807s"},
		},
		{
			name:         "WithinDuration/negative-delta",
			assertion:    func(t T) bool { return WithinDuration(t, time.Unix(0, 0), time.Unix(0, 0), -time.Second) },
			wantContains: []string{"Delta must not be negative"},
		},
	})
}
