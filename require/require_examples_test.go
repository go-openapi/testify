// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Code generated with github.com/go-openapi/testify/codegen/v2; DO NOT EDIT.

package require_test

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func ExampleBlocked() {
	t := new(testing.T) // should come from testing, e.g. func TestBlocked(t *testing.T)
	require.Blocked(t, make(chan struct{}))
	fmt.Println("passed")

	// Output: passed
}

func ExampleBlockedT() {
	t := new(testing.T) // should come from testing, e.g. func TestBlockedT(t *testing.T)
	require.BlockedT(t, make(chan struct{}))
	fmt.Println("passed")

	// Output: passed
}

func ExampleCondition() {
	t := new(testing.T) // should come from testing, e.g. func TestCondition(t *testing.T)
	require.Condition(t, func() bool {
		return true
	})
	fmt.Println("passed")

	// Output: passed
}

func ExampleConsistently() {
	t := new(testing.T) // should come from testing, e.g. func TestConsistently(t *testing.T)
	require.Consistently(t, func() bool {
		return true
	}, 100*time.Millisecond, 20*time.Millisecond)
	fmt.Println("passed")

	// Output: passed
}

func ExampleContains() {
	t := new(testing.T) // should come from testing, e.g. func TestContains(t *testing.T)
	require.Contains(t, []string{"A", "B"}, "A")
	fmt.Println("passed")

	// Output: passed
}

func ExampleDirExists() {
	t := new(testing.T) // should come from testing, e.g. func TestDirExists(t *testing.T)
	require.DirExists(t, filepath.Join(testDataPath(), "existing_dir"))
	fmt.Println("passed")

	// Output: passed
}

func ExampleDirNotExists() {
	t := new(testing.T) // should come from testing, e.g. func TestDirNotExists(t *testing.T)
	require.DirNotExists(t, filepath.Join(testDataPath(), "non_existing_dir"))
	fmt.Println("passed")

	// Output: passed
}

func ExampleElementsMatch() {
	t := new(testing.T) // should come from testing, e.g. func TestElementsMatch(t *testing.T)
	require.ElementsMatch(t, []int{1, 3, 2, 3}, []int{1, 3, 3, 2})
	fmt.Println("passed")

	// Output: passed
}

func ExampleElementsMatchT() {
	t := new(testing.T) // should come from testing, e.g. func TestElementsMatchT(t *testing.T)
	require.ElementsMatchT(t, []int{1, 3, 2, 3}, []int{1, 3, 3, 2})
	fmt.Println("passed")

	// Output: passed
}

func ExampleEmpty() {
	t := new(testing.T) // should come from testing, e.g. func TestEmpty(t *testing.T)
	require.Empty(t, "")
	fmt.Println("passed")

	// Output: passed
}

func ExampleEqual() {
	t := new(testing.T) // should come from testing, e.g. func TestEqual(t *testing.T)
	require.Equal(t, 123, 123)
	fmt.Println("passed")

	// Output: passed
}

func ExampleEqualError() {
	t := new(testing.T) // should come from testing, e.g. func TestEqualError(t *testing.T)
	require.EqualError(t, require.ErrTest, "assert.ErrTest general error for testing")
	fmt.Println("passed")

	// Output: passed
}

func ExampleEqualExportedValues() {
	t := new(testing.T) // should come from testing, e.g. func TestEqualExportedValues(t *testing.T)
	require.EqualExportedValues(t, &dummyStruct{A: "a", b: 1}, &dummyStruct{A: "a", b: 2})
	fmt.Println("passed")

	// Output: passed
}

func ExampleEqualT() {
	t := new(testing.T) // should come from testing, e.g. func TestEqualT(t *testing.T)
	require.EqualT(t, 123, 123)
	fmt.Println("passed")

	// Output: passed
}

func ExampleEqualValues() {
	t := new(testing.T) // should come from testing, e.g. func TestEqualValues(t *testing.T)
	require.EqualValues(t, uint32(123), int32(123))
	fmt.Println("passed")

	// Output: passed
}

func ExampleError() {
	t := new(testing.T) // should come from testing, e.g. func TestError(t *testing.T)
	require.Error(t, require.ErrTest)
	fmt.Println("passed")

	// Output: passed
}

func ExampleErrorAs() {
	t := new(testing.T) // should come from testing, e.g. func TestErrorAs(t *testing.T)
	require.ErrorAs(t, fmt.Errorf("wrap: %w", &dummyError{}), new(*dummyError))
	fmt.Println("passed")

	// Output: passed
}

func ExampleErrorAsType() {
	t := new(testing.T) // should come from testing, e.g. func TestErrorAsType(t *testing.T)
	require.ErrorAsType(t, fmt.Errorf("wrap: %w", &dummyError{}), new(*dummyError))
	fmt.Println("passed")

	// Output: passed
}

func ExampleErrorContains() {
	t := new(testing.T) // should come from testing, e.g. func TestErrorContains(t *testing.T)
	require.ErrorContains(t, require.ErrTest, "general error")
	fmt.Println("passed")

	// Output: passed
}

func ExampleErrorIs() {
	t := new(testing.T) // should come from testing, e.g. func TestErrorIs(t *testing.T)
	require.ErrorIs(t, fmt.Errorf("wrap: %w", io.EOF), io.EOF)
	fmt.Println("passed")

	// Output: passed
}

func ExampleErrorNotContains() {
	t := new(testing.T) // should come from testing, e.g. func TestErrorNotContains(t *testing.T)
	require.ErrorNotContains(t, require.ErrTest, "not in message")
	fmt.Println("passed")

	// Output: passed
}

func ExampleEventually() {
	t := new(testing.T) // should come from testing, e.g. func TestEventually(t *testing.T)
	require.Eventually(t, func() bool {
		return true
	}, 100*time.Millisecond, 20*time.Millisecond)
	fmt.Println("passed")

	// Output: passed
}

func ExampleEventuallyWith() {
	t := new(testing.T) // should come from testing, e.g. func TestEventuallyWith(t *testing.T)
	require.EventuallyWith(t, func(c *assert.CollectT) {
		assert.True(c, true)
	}, 100*time.Millisecond, 20*time.Millisecond)
	fmt.Println("passed")

	// Output: passed
}

func ExampleExactly() {
	t := new(testing.T) // should come from testing, e.g. func TestExactly(t *testing.T)
	require.Exactly(t, int32(123), int32(123))
	fmt.Println("passed")

	// Output: passed
}

// func ExampleFail() {
// no success example available. Please add some examples to produce a testable example.
// }

// func ExampleFailNow() {
// no success example available. Please add some examples to produce a testable example.
// }

func ExampleFalse() {
	t := new(testing.T) // should come from testing, e.g. func TestFalse(t *testing.T)
	require.False(t, 1 == 0)
	fmt.Println("passed")

	// Output: passed
}

func ExampleFalseT() {
	t := new(testing.T) // should come from testing, e.g. func TestFalseT(t *testing.T)
	require.FalseT(t, 1 == 0)
	fmt.Println("passed")

	// Output: passed
}

func ExampleFileEmpty() {
	t := new(testing.T) // should come from testing, e.g. func TestFileEmpty(t *testing.T)
	require.FileEmpty(t, filepath.Join(testDataPath(), "empty_file"))
	fmt.Println("passed")

	// Output: passed
}

func ExampleFileExists() {
	t := new(testing.T) // should come from testing, e.g. func TestFileExists(t *testing.T)
	require.FileExists(t, filepath.Join(testDataPath(), "existing_file"))
	fmt.Println("passed")

	// Output: passed
}

func ExampleFileNotEmpty() {
	t := new(testing.T) // should come from testing, e.g. func TestFileNotEmpty(t *testing.T)
	require.FileNotEmpty(t, filepath.Join(testDataPath(), "existing_file"))
	fmt.Println("passed")

	// Output: passed
}

func ExampleFileNotExists() {
	t := new(testing.T) // should come from testing, e.g. func TestFileNotExists(t *testing.T)
	require.FileNotExists(t, filepath.Join(testDataPath(), "non_existing_file"))
	fmt.Println("passed")

	// Output: passed
}

func ExampleGreater() {
	t := new(testing.T) // should come from testing, e.g. func TestGreater(t *testing.T)
	require.Greater(t, 2, 1)
	fmt.Println("passed")

	// Output: passed
}

func ExampleGreaterOrEqual() {
	t := new(testing.T) // should come from testing, e.g. func TestGreaterOrEqual(t *testing.T)
	require.GreaterOrEqual(t, 2, 1)
	fmt.Println("passed")

	// Output: passed
}

func ExampleGreaterOrEqualT() {
	t := new(testing.T) // should come from testing, e.g. func TestGreaterOrEqualT(t *testing.T)
	require.GreaterOrEqualT(t, 2, 1)
	fmt.Println("passed")

	// Output: passed
}

func ExampleGreaterT() {
	t := new(testing.T) // should come from testing, e.g. func TestGreaterT(t *testing.T)
	require.GreaterT(t, 2, 1)
	fmt.Println("passed")

	// Output: passed
}

func ExampleHTTPBodyContains() {
	t := new(testing.T) // should come from testing, e.g. func TestHTTPBodyContains(t *testing.T)
	require.HTTPBodyContains(t, httpBody, "GET", "/", url.Values{"name": []string{"World"}}, "Hello, World!")
	fmt.Println("passed")

	// Output: passed
}

func ExampleHTTPBodyNotContains() {
	t := new(testing.T) // should come from testing, e.g. func TestHTTPBodyNotContains(t *testing.T)
	require.HTTPBodyNotContains(t, httpBody, "GET", "/", url.Values{"name": []string{"World"}}, "Hello, Bob!")
	fmt.Println("passed")

	// Output: passed
}

func ExampleHTTPError() {
	t := new(testing.T) // should come from testing, e.g. func TestHTTPError(t *testing.T)
	require.HTTPError(t, httpError, "GET", "/", nil)
	fmt.Println("passed")

	// Output: passed
}

func ExampleHTTPRedirect() {
	t := new(testing.T) // should come from testing, e.g. func TestHTTPRedirect(t *testing.T)
	require.HTTPRedirect(t, httpRedirect, "GET", "/", nil)
	fmt.Println("passed")

	// Output: passed
}

func ExampleHTTPStatusCode() {
	t := new(testing.T) // should come from testing, e.g. func TestHTTPStatusCode(t *testing.T)
	require.HTTPStatusCode(t, httpOK, "GET", "/", nil, http.StatusOK)
	fmt.Println("passed")

	// Output: passed
}

func ExampleHTTPSuccess() {
	t := new(testing.T) // should come from testing, e.g. func TestHTTPSuccess(t *testing.T)
	require.HTTPSuccess(t, httpOK, "GET", "/", nil)
	fmt.Println("passed")

	// Output: passed
}

func ExampleImplements() {
	t := new(testing.T) // should come from testing, e.g. func TestImplements(t *testing.T)
	require.Implements(t, ptr(dummyInterface), new(testing.T))
	fmt.Println("passed")

	// Output: passed
}

func ExampleInDelta() {
	t := new(testing.T) // should come from testing, e.g. func TestInDelta(t *testing.T)
	require.InDelta(t, 1.0, 1.01, 0.02)
	fmt.Println("passed")

	// Output: passed
}

func ExampleInDeltaMapValues() {
	t := new(testing.T) // should come from testing, e.g. func TestInDeltaMapValues(t *testing.T)
	require.InDeltaMapValues(t, map[string]float64{"a": 1.0}, map[string]float64{"a": 1.01}, 0.02)
	fmt.Println("passed")

	// Output: passed
}

func ExampleInDeltaSlice() {
	t := new(testing.T) // should come from testing, e.g. func TestInDeltaSlice(t *testing.T)
	require.InDeltaSlice(t, []float64{1.0, 2.0}, []float64{1.01, 2.01}, 0.02)
	fmt.Println("passed")

	// Output: passed
}

func ExampleInDeltaT() {
	t := new(testing.T) // should come from testing, e.g. func TestInDeltaT(t *testing.T)
	require.InDeltaT(t, 1.0, 1.01, 0.02)
	fmt.Println("passed")

	// Output: passed
}

func ExampleInEpsilon() {
	t := new(testing.T) // should come from testing, e.g. func TestInEpsilon(t *testing.T)
	require.InEpsilon(t, 100.0, 101.0, 0.02)
	fmt.Println("passed")

	// Output: passed
}

func ExampleInEpsilonSlice() {
	t := new(testing.T) // should come from testing, e.g. func TestInEpsilonSlice(t *testing.T)
	require.InEpsilonSlice(t, []float64{100.0, 200.0}, []float64{101.0, 202.0}, 0.02)
	fmt.Println("passed")

	// Output: passed
}

func ExampleInEpsilonSymmetric() {
	t := new(testing.T) // should come from testing, e.g. func TestInEpsilonSymmetric(t *testing.T)
	require.InEpsilonSymmetric(t, 100.0, 101.0, 0.02)
	fmt.Println("passed")

	// Output: passed
}

func ExampleInEpsilonSymmetricT() {
	t := new(testing.T) // should come from testing, e.g. func TestInEpsilonSymmetricT(t *testing.T)
	require.InEpsilonSymmetricT(t, 100.0, 101.0, 0.02)
	fmt.Println("passed")

	// Output: passed
}

func ExampleInEpsilonT() {
	t := new(testing.T) // should come from testing, e.g. func TestInEpsilonT(t *testing.T)
	require.InEpsilonT(t, 100.0, 101.0, 0.02)
	fmt.Println("passed")

	// Output: passed
}

func ExampleIsDecreasing() {
	t := new(testing.T) // should come from testing, e.g. func TestIsDecreasing(t *testing.T)
	require.IsDecreasing(t, []int{3, 2, 1})
	fmt.Println("passed")

	// Output: passed
}

func ExampleIsDecreasingT() {
	t := new(testing.T) // should come from testing, e.g. func TestIsDecreasingT(t *testing.T)
	require.IsDecreasingT(t, []int{3, 2, 1})
	fmt.Println("passed")

	// Output: passed
}

func ExampleIsIncreasing() {
	t := new(testing.T) // should come from testing, e.g. func TestIsIncreasing(t *testing.T)
	require.IsIncreasing(t, []int{1, 2, 3})
	fmt.Println("passed")

	// Output: passed
}

func ExampleIsIncreasingT() {
	t := new(testing.T) // should come from testing, e.g. func TestIsIncreasingT(t *testing.T)
	require.IsIncreasingT(t, []int{1, 2, 3})
	fmt.Println("passed")

	// Output: passed
}

func ExampleIsNonDecreasing() {
	t := new(testing.T) // should come from testing, e.g. func TestIsNonDecreasing(t *testing.T)
	require.IsNonDecreasing(t, []int{1, 1, 2})
	fmt.Println("passed")

	// Output: passed
}

func ExampleIsNonDecreasingT() {
	t := new(testing.T) // should come from testing, e.g. func TestIsNonDecreasingT(t *testing.T)
	require.IsNonDecreasingT(t, []int{1, 1, 2})
	fmt.Println("passed")

	// Output: passed
}

func ExampleIsNonIncreasing() {
	t := new(testing.T) // should come from testing, e.g. func TestIsNonIncreasing(t *testing.T)
	require.IsNonIncreasing(t, []int{2, 1, 1})
	fmt.Println("passed")

	// Output: passed
}

func ExampleIsNonIncreasingT() {
	t := new(testing.T) // should come from testing, e.g. func TestIsNonIncreasingT(t *testing.T)
	require.IsNonIncreasingT(t, []int{2, 1, 1})
	fmt.Println("passed")

	// Output: passed
}

func ExampleIsNotOfTypeT() {
	t := new(testing.T) // should come from testing, e.g. func TestIsNotOfTypeT(t *testing.T)
	require.IsNotOfTypeT[myType](t, 123.123)
	fmt.Println("passed")

	// Output: passed
}

func ExampleIsNotType() {
	t := new(testing.T) // should come from testing, e.g. func TestIsNotType(t *testing.T)
	require.IsNotType(t, int32(123), int64(456))
	fmt.Println("passed")

	// Output: passed
}

func ExampleIsOfTypeT() {
	t := new(testing.T) // should come from testing, e.g. func TestIsOfTypeT(t *testing.T)
	require.IsOfTypeT[myType](t, myType(123.123))
	fmt.Println("passed")

	// Output: passed
}

func ExampleIsType() {
	t := new(testing.T) // should come from testing, e.g. func TestIsType(t *testing.T)
	require.IsType(t, 123, 456)
	fmt.Println("passed")

	// Output: passed
}

func ExampleJSONEq() {
	t := new(testing.T) // should come from testing, e.g. func TestJSONEq(t *testing.T)
	require.JSONEq(t, `{"hello": "world", "foo": "bar"}`, `{"foo": "bar", "hello": "world"}`)
	fmt.Println("passed")

	// Output: passed
}

func ExampleJSONEqBytes() {
	t := new(testing.T) // should come from testing, e.g. func TestJSONEqBytes(t *testing.T)
	require.JSONEqBytes(t, []byte(`{"hello": "world", "foo": "bar"}`), []byte(`{"foo": "bar", "hello": "world"}`))
	fmt.Println("passed")

	// Output: passed
}

func ExampleJSONEqOrdered() {
	t := new(testing.T) // should come from testing, e.g. func TestJSONEqOrdered(t *testing.T)
	require.JSONEqOrdered(t, `{"hello": "world", "foo": "bar"}`, `{"hello":"world","foo":"bar"}`)
	fmt.Println("passed")

	// Output: passed
}

func ExampleJSONEqOrderedBytes() {
	t := new(testing.T) // should come from testing, e.g. func TestJSONEqOrderedBytes(t *testing.T)
	require.JSONEqOrderedBytes(t, []byte(`{"hello": "world", "foo": "bar"}`), []byte(`{"hello":"world","foo":"bar"}`))
	fmt.Println("passed")

	// Output: passed
}

func ExampleJSONEqOrderedT() {
	t := new(testing.T) // should come from testing, e.g. func TestJSONEqOrderedT(t *testing.T)
	require.JSONEqOrderedT(t, `{"hello": "world", "foo": "bar"}`, []byte(`{"hello":"world","foo":"bar"}`))
	fmt.Println("passed")

	// Output: passed
}

func ExampleJSONEqT() {
	t := new(testing.T) // should come from testing, e.g. func TestJSONEqT(t *testing.T)
	require.JSONEqT(t, `{"hello": "world", "foo": "bar"}`, []byte(`{"foo": "bar", "hello": "world"}`))
	fmt.Println("passed")

	// Output: passed
}

func ExampleJSONMarshalAsT() {
	t := new(testing.T) // should come from testing, e.g. func TestJSONMarshalAsT(t *testing.T)
	require.JSONMarshalAsT(t, []byte(`{"A": "a"}`), dummyStruct{A: "a"})
	fmt.Println("passed")

	// Output: passed
}

func ExampleJSONUnmarshalAsT() {
	t := new(testing.T) // should come from testing, e.g. func TestJSONUnmarshalAsT(t *testing.T)
	require.JSONUnmarshalAsT(t, dummyStruct{A: "a"}, []byte(`{"A": "a"}`))
	fmt.Println("passed")

	// Output: passed
}

func ExampleKind() {
	t := new(testing.T) // should come from testing, e.g. func TestKind(t *testing.T)
	require.Kind(t, reflect.String, "hello")
	fmt.Println("passed")

	// Output: passed
}

func ExampleLen() {
	t := new(testing.T) // should come from testing, e.g. func TestLen(t *testing.T)
	require.Len(t, []string{"A", "B"}, 2)
	fmt.Println("passed")

	// Output: passed
}

func ExampleLess() {
	t := new(testing.T) // should come from testing, e.g. func TestLess(t *testing.T)
	require.Less(t, 1, 2)
	fmt.Println("passed")

	// Output: passed
}

func ExampleLessOrEqual() {
	t := new(testing.T) // should come from testing, e.g. func TestLessOrEqual(t *testing.T)
	require.LessOrEqual(t, 1, 2)
	fmt.Println("passed")

	// Output: passed
}

func ExampleLessOrEqualT() {
	t := new(testing.T) // should come from testing, e.g. func TestLessOrEqualT(t *testing.T)
	require.LessOrEqualT(t, 1, 2)
	fmt.Println("passed")

	// Output: passed
}

func ExampleLessT() {
	t := new(testing.T) // should come from testing, e.g. func TestLessT(t *testing.T)
	require.LessT(t, 1, 2)
	fmt.Println("passed")

	// Output: passed
}

func ExampleMapContainsT() {
	t := new(testing.T) // should come from testing, e.g. func TestMapContainsT(t *testing.T)
	require.MapContainsT(t, map[string]string{"A": "B"}, "A")
	fmt.Println("passed")

	// Output: passed
}

func ExampleMapEqualT() {
	t := new(testing.T) // should come from testing, e.g. func TestMapEqualT(t *testing.T)
	require.MapEqualT(t, map[string]string{"1": "Hello", "2": "World"}, map[string]string{"1": "Hello", "2": "World"})
	fmt.Println("passed")

	// Output: passed
}

func ExampleMapNotContainsT() {
	t := new(testing.T) // should come from testing, e.g. func TestMapNotContainsT(t *testing.T)
	require.MapNotContainsT(t, map[string]string{"A": "B"}, "C")
	fmt.Println("passed")

	// Output: passed
}

func ExampleMapNotEqualT() {
	t := new(testing.T) // should come from testing, e.g. func TestMapNotEqualT(t *testing.T)
	require.MapNotEqualT(t, map[string]string{"2": "Hello", "1": "World"}, map[string]string{"1": "Hello", "2": "World"})
	fmt.Println("passed")

	// Output: passed
}

func ExampleNegative() {
	t := new(testing.T) // should come from testing, e.g. func TestNegative(t *testing.T)
	require.Negative(t, -1)
	fmt.Println("passed")

	// Output: passed
}

func ExampleNegativeT() {
	t := new(testing.T) // should come from testing, e.g. func TestNegativeT(t *testing.T)
	require.NegativeT(t, -1)
	fmt.Println("passed")

	// Output: passed
}

func ExampleNever() {
	t := new(testing.T) // should come from testing, e.g. func TestNever(t *testing.T)
	require.Never(t, func() bool {
		return false
	}, 100*time.Millisecond, 20*time.Millisecond)
	fmt.Println("passed")

	// Output: passed
}

func ExampleNil() {
	t := new(testing.T) // should come from testing, e.g. func TestNil(t *testing.T)
	require.Nil(t, nil)
	fmt.Println("passed")

	// Output: passed
}

func ExampleNoError() {
	t := new(testing.T) // should come from testing, e.g. func TestNoError(t *testing.T)
	require.NoError(t, nil)
	fmt.Println("passed")

	// Output: passed
}

func ExampleNoFileDescriptorLeak() {
	if runtime.GOOS != "linux" {
		// This example is only runnable on linux. On other platforms, the assertion skips the test.
		// We force the expected output below, so that tests don't fail on other platforms.
		fmt.Println("passed")

		return
	}

	t := new(testing.T) // should come from testing, e.g. func TestNoFileDescriptorLeak(t *testing.T)
	require.NoFileDescriptorLeak(t, func() {
	})
	fmt.Println("passed")

	// Output: passed
}

func ExampleNoGoRoutineLeak() {
	t := new(testing.T) // should come from testing, e.g. func TestNoGoRoutineLeak(t *testing.T)
	require.NoGoRoutineLeak(t, func() {
	})
	fmt.Println("passed")

	// Output: passed
}

func ExampleNotBlocked() {
	t := new(testing.T) // should come from testing, e.g. func TestNotBlocked(t *testing.T)
	require.NotBlocked(t, sendChanMessage())
	fmt.Println("passed")

	// Output: passed
}

func ExampleNotBlockedT() {
	t := new(testing.T) // should come from testing, e.g. func TestNotBlockedT(t *testing.T)
	require.NotBlockedT(t, sendChanMessage())
	fmt.Println("passed")

	// Output: passed
}

func ExampleNotContains() {
	t := new(testing.T) // should come from testing, e.g. func TestNotContains(t *testing.T)
	require.NotContains(t, []string{"A", "B"}, "C")
	fmt.Println("passed")

	// Output: passed
}

func ExampleNotElementsMatch() {
	t := new(testing.T) // should come from testing, e.g. func TestNotElementsMatch(t *testing.T)
	require.NotElementsMatch(t, []int{1, 2, 3}, []int{1, 2, 4})
	fmt.Println("passed")

	// Output: passed
}

func ExampleNotElementsMatchT() {
	t := new(testing.T) // should come from testing, e.g. func TestNotElementsMatchT(t *testing.T)
	require.NotElementsMatchT(t, []int{1, 2, 3}, []int{1, 2, 4})
	fmt.Println("passed")

	// Output: passed
}

func ExampleNotEmpty() {
	t := new(testing.T) // should come from testing, e.g. func TestNotEmpty(t *testing.T)
	require.NotEmpty(t, "not empty")
	fmt.Println("passed")

	// Output: passed
}

func ExampleNotEqual() {
	t := new(testing.T) // should come from testing, e.g. func TestNotEqual(t *testing.T)
	require.NotEqual(t, 123, 456)
	fmt.Println("passed")

	// Output: passed
}

func ExampleNotEqualT() {
	t := new(testing.T) // should come from testing, e.g. func TestNotEqualT(t *testing.T)
	require.NotEqualT(t, 123, 456)
	fmt.Println("passed")

	// Output: passed
}

func ExampleNotEqualValues() {
	t := new(testing.T) // should come from testing, e.g. func TestNotEqualValues(t *testing.T)
	require.NotEqualValues(t, uint32(123), int32(456))
	fmt.Println("passed")

	// Output: passed
}

func ExampleNotErrorAs() {
	t := new(testing.T) // should come from testing, e.g. func TestNotErrorAs(t *testing.T)
	require.NotErrorAs(t, require.ErrTest, new(*dummyError))
	fmt.Println("passed")

	// Output: passed
}

func ExampleNotErrorAsType() {
	t := new(testing.T) // should come from testing, e.g. func TestNotErrorAsType(t *testing.T)
	require.NotErrorAsType(t, require.ErrTest, new(*dummyError))
	fmt.Println("passed")

	// Output: passed
}

func ExampleNotErrorIs() {
	t := new(testing.T) // should come from testing, e.g. func TestNotErrorIs(t *testing.T)
	require.NotErrorIs(t, require.ErrTest, io.EOF)
	fmt.Println("passed")

	// Output: passed
}

func ExampleNotImplements() {
	t := new(testing.T) // should come from testing, e.g. func TestNotImplements(t *testing.T)
	require.NotImplements(t, (*error)(nil), new(testing.T))
	fmt.Println("passed")

	// Output: passed
}

func ExampleNotKind() {
	t := new(testing.T) // should come from testing, e.g. func TestNotKind(t *testing.T)
	require.NotKind(t, reflect.String, 0)
	fmt.Println("passed")

	// Output: passed
}

func ExampleNotNil() {
	t := new(testing.T) // should come from testing, e.g. func TestNotNil(t *testing.T)
	require.NotNil(t, "not nil")
	fmt.Println("passed")

	// Output: passed
}

func ExampleNotPanics() {
	t := new(testing.T) // should come from testing, e.g. func TestNotPanics(t *testing.T)
	require.NotPanics(t, func() {
	})
	fmt.Println("passed")

	// Output: passed
}

func ExampleNotRegexp() {
	t := new(testing.T) // should come from testing, e.g. func TestNotRegexp(t *testing.T)
	require.NotRegexp(t, "^start", "not starting")
	fmt.Println("passed")

	// Output: passed
}

func ExampleNotRegexpT() {
	t := new(testing.T) // should come from testing, e.g. func TestNotRegexpT(t *testing.T)
	require.NotRegexpT(t, "^start", "not starting")
	fmt.Println("passed")

	// Output: passed
}

func ExampleNotSame() {
	t := new(testing.T) // should come from testing, e.g. func TestNotSame(t *testing.T)
	require.NotSame(t, &staticVar, ptr("static string"))
	fmt.Println("passed")

	// Output: passed
}

func ExampleNotSameT() {
	t := new(testing.T) // should come from testing, e.g. func TestNotSameT(t *testing.T)
	require.NotSameT(t, &staticVar, ptr("static string"))
	fmt.Println("passed")

	// Output: passed
}

func ExampleNotSortedT() {
	t := new(testing.T) // should come from testing, e.g. func TestNotSortedT(t *testing.T)
	require.NotSortedT(t, []int{3, 1, 3})
	fmt.Println("passed")

	// Output: passed
}

func ExampleNotSubset() {
	t := new(testing.T) // should come from testing, e.g. func TestNotSubset(t *testing.T)
	require.NotSubset(t, []int{1, 2, 3}, []int{4, 5})
	fmt.Println("passed")

	// Output: passed
}

func ExampleNotZero() {
	t := new(testing.T) // should come from testing, e.g. func TestNotZero(t *testing.T)
	require.NotZero(t, 1)
	fmt.Println("passed")

	// Output: passed
}

func ExamplePanics() {
	t := new(testing.T) // should come from testing, e.g. func TestPanics(t *testing.T)
	require.Panics(t, func() {
		panic("panicking")
	})
	fmt.Println("passed")

	// Output: passed
}

func ExamplePanicsWithError() {
	t := new(testing.T) // should come from testing, e.g. func TestPanicsWithError(t *testing.T)
	require.PanicsWithError(t, assert.ErrTest.Error(), func() {
		panic(assert.ErrTest)
	})
	fmt.Println("passed")

	// Output: passed
}

func ExamplePanicsWithErrorIs() {
	t := new(testing.T) // should come from testing, e.g. func TestPanicsWithErrorIs(t *testing.T)
	require.PanicsWithErrorIs(t, require.ErrTest, func() {
		panic(fmt.Errorf("wrap: %w", assert.ErrTest))
	})
	fmt.Println("passed")

	// Output: passed
}

func ExamplePanicsWithValue() {
	t := new(testing.T) // should come from testing, e.g. func TestPanicsWithValue(t *testing.T)
	require.PanicsWithValue(t, "panicking", func() {
		panic("panicking")
	})
	fmt.Println("passed")

	// Output: passed
}

func ExamplePositive() {
	t := new(testing.T) // should come from testing, e.g. func TestPositive(t *testing.T)
	require.Positive(t, 1)
	fmt.Println("passed")

	// Output: passed
}

func ExamplePositiveT() {
	t := new(testing.T) // should come from testing, e.g. func TestPositiveT(t *testing.T)
	require.PositiveT(t, 1)
	fmt.Println("passed")

	// Output: passed
}

func ExampleRegexp() {
	t := new(testing.T) // should come from testing, e.g. func TestRegexp(t *testing.T)
	require.Regexp(t, "^start", "starting")
	fmt.Println("passed")

	// Output: passed
}

func ExampleRegexpT() {
	t := new(testing.T) // should come from testing, e.g. func TestRegexpT(t *testing.T)
	require.RegexpT(t, "^start", "starting")
	fmt.Println("passed")

	// Output: passed
}

func ExampleSame() {
	t := new(testing.T) // should come from testing, e.g. func TestSame(t *testing.T)
	require.Same(t, &staticVar, staticVarPtr)
	fmt.Println("passed")

	// Output: passed
}

func ExampleSameT() {
	t := new(testing.T) // should come from testing, e.g. func TestSameT(t *testing.T)
	require.SameT(t, &staticVar, staticVarPtr)
	fmt.Println("passed")

	// Output: passed
}

func ExampleSeqContainsT() {
	t := new(testing.T) // should come from testing, e.g. func TestSeqContainsT(t *testing.T)
	require.SeqContainsT(t, slices.Values([]string{"A", "B"}), "A")
	fmt.Println("passed")

	// Output: passed
}

func ExampleSeqNotContainsT() {
	t := new(testing.T) // should come from testing, e.g. func TestSeqNotContainsT(t *testing.T)
	require.SeqNotContainsT(t, slices.Values([]string{"A", "B"}), "C")
	fmt.Println("passed")

	// Output: passed
}

func ExampleSliceContainsT() {
	t := new(testing.T) // should come from testing, e.g. func TestSliceContainsT(t *testing.T)
	require.SliceContainsT(t, []string{"A", "B"}, "A")
	fmt.Println("passed")

	// Output: passed
}

func ExampleSliceEqualT() {
	t := new(testing.T) // should come from testing, e.g. func TestSliceEqualT(t *testing.T)
	require.SliceEqualT(t, []string{"Hello", "World"}, []string{"Hello", "World"})
	fmt.Println("passed")

	// Output: passed
}

func ExampleSliceNotContainsT() {
	t := new(testing.T) // should come from testing, e.g. func TestSliceNotContainsT(t *testing.T)
	require.SliceNotContainsT(t, []string{"A", "B"}, "C")
	fmt.Println("passed")

	// Output: passed
}

func ExampleSliceNotEqualT() {
	t := new(testing.T) // should come from testing, e.g. func TestSliceNotEqualT(t *testing.T)
	require.SliceNotEqualT(t, []string{"Hello", "World"}, []string{"Hello"})
	fmt.Println("passed")

	// Output: passed
}

func ExampleSliceNotSubsetT() {
	t := new(testing.T) // should come from testing, e.g. func TestSliceNotSubsetT(t *testing.T)
	require.SliceNotSubsetT(t, []int{1, 2, 3}, []int{4, 5})
	fmt.Println("passed")

	// Output: passed
}

func ExampleSliceSubsetT() {
	t := new(testing.T) // should come from testing, e.g. func TestSliceSubsetT(t *testing.T)
	require.SliceSubsetT(t, []int{1, 2, 3}, []int{1, 2})
	fmt.Println("passed")

	// Output: passed
}

func ExampleSortedT() {
	t := new(testing.T) // should come from testing, e.g. func TestSortedT(t *testing.T)
	require.SortedT(t, []int{1, 1, 3})
	fmt.Println("passed")

	// Output: passed
}

func ExampleStringContainsT() {
	t := new(testing.T) // should come from testing, e.g. func TestStringContainsT(t *testing.T)
	require.StringContainsT(t, "AB", "A")
	fmt.Println("passed")

	// Output: passed
}

func ExampleStringNotContainsT() {
	t := new(testing.T) // should come from testing, e.g. func TestStringNotContainsT(t *testing.T)
	require.StringNotContainsT(t, "AB", "C")
	fmt.Println("passed")

	// Output: passed
}

func ExampleSubset() {
	t := new(testing.T) // should come from testing, e.g. func TestSubset(t *testing.T)
	require.Subset(t, []int{1, 2, 3}, []int{1, 2})
	fmt.Println("passed")

	// Output: passed
}

func ExampleTrue() {
	t := new(testing.T) // should come from testing, e.g. func TestTrue(t *testing.T)
	require.True(t, 1 == 1)
	fmt.Println("passed")

	// Output: passed
}

func ExampleTrueT() {
	t := new(testing.T) // should come from testing, e.g. func TestTrueT(t *testing.T)
	require.TrueT(t, 1 == 1)
	fmt.Println("passed")

	// Output: passed
}

func ExampleURLEq() {
	t := new(testing.T) // should come from testing, e.g. func TestURLEq(t *testing.T)
	require.URLEq(t, "/pets/5?tag=a&verbose=true", "/pets/5?verbose=true&tag=a")
	fmt.Println("passed")

	// Output: passed
}

func ExampleWithinDuration() {
	t := new(testing.T) // should come from testing, e.g. func TestWithinDuration(t *testing.T)
	require.WithinDuration(t, time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC), time.Date(2024, 1, 1, 12, 0, 1, 0, time.UTC), 2*time.Second)
	fmt.Println("passed")

	// Output: passed
}

func ExampleWithinRange() {
	t := new(testing.T) // should come from testing, e.g. func TestWithinRange(t *testing.T)
	require.WithinRange(t, time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC), time.Date(2024, 1, 1, 11, 0, 0, 0, time.UTC), time.Date(2024, 1, 1, 13, 0, 0, 0, time.UTC))
	fmt.Println("passed")

	// Output: passed
}

// func ExampleYAMLEq() {
// no success example available. Please add some examples to produce a testable example.
// }

// func ExampleYAMLEqBytes() {
// no success example available. Please add some examples to produce a testable example.
// }

// func ExampleYAMLEqOrdered() {
// no success example available. Please add some examples to produce a testable example.
// }

// func ExampleYAMLEqOrderedBytes() {
// no success example available. Please add some examples to produce a testable example.
// }

// func ExampleYAMLEqOrderedT() {
// no success example available. Please add some examples to produce a testable example.
// }

// func ExampleYAMLEqT() {
// no success example available. Please add some examples to produce a testable example.
// }

// func ExampleYAMLMarshalAsT() {
// no success example available. Please add some examples to produce a testable example.
// }

// func ExampleYAMLUnmarshalAsT() {
// no success example available. Please add some examples to produce a testable example.
// }

func ExampleZero() {
	t := new(testing.T) // should come from testing, e.g. func TestZero(t *testing.T)
	require.Zero(t, 0)
	fmt.Println("passed")

	// Output: passed
}

// Test helpers (also in the tests for package require.
//
// This code is duplicated because the current test is run as a separate test package: require_test.

func testDataPath() string {
	return filepath.Join("..", "internal", "assertions", "testdata")
}

func httpOK(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
}

func httpError(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusInternalServerError)
}

func httpRedirect(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusTemporaryRedirect)
}

func httpBody(w http.ResponseWriter, r *http.Request) {
	name := r.FormValue("name")
	_, _ = fmt.Fprintf(w, "Hello, %s!", name)
}

func sendChanMessage() chan struct{} {
	ch := make(chan struct{}, 1)
	ch <- struct{}{}

	return ch
}

//nolint:gochecknoglobals // this is on purpose to share a common pointer when testing
var (
	staticVar      = "static string"
	staticVarPtr   = &staticVar
	dummyInterface require.T
)

func ptr[T any](value T) *T {
	p := value

	return &p
}

type dummyStruct struct {
	A string
	b int
}

type dummyError struct {
}

func (d *dummyError) Error() string {
	return "dummy error"
}

var dummyChan = make(chan struct{})

type myType float64
