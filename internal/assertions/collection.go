// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package assertions

import (
	"bytes"
	"fmt"
	"iter"
	"maps"
	"reflect"
	"slices"
	"strings"
)

// Len asserts that the specified object has specific length.
//
// Len also fails if the object has a type that len() does not accept.
//
// The asserted object can be a string, a slice, a map, an array, pointer to array or a channel.
//
// # Usage
//
//	assertions.Len(t, mySlice, 3)
//	assertions.Len(t, myString, 4)
//	assertions.Len(t, myMap, 5)
//
// # Examples
//
//	success: []string{"A","B"}, 2
//	failure: []string{"A","B"}, 1
func Len(t T, object any, length int, msgAndArgs ...any) bool {
	// Domain: collection
	//
	// NOTE: (proposal for enhancement) this does not currently support iterators, or collection objects that have a Len() method.
	if h, ok := t.(H); ok {
		h.Helper()
	}

	l, ok := getLen(object)
	if !ok {
		return Fail(t, fmt.Sprintf("%q could not be applied builtin len()", truncatingFormat("%v", object)), msgAndArgs...)
	}

	if l != length {
		return Fail(t, fmt.Sprintf("%q should have %d item(s), but has %d", truncatingFormat("%v", object), length, l), msgAndArgs...)
	}
	return true
}

// Contains asserts that the specified string, list(array, slice...) or map contains the
// specified substring or element.
//
// # Usage
//
//	assertions.Contains(t, "Hello World", "World")
//	assertions.Contains(t, []string{"Hello", "World"}, "World")
//	assertions.Contains(t, map[string]string{"Hello": "World"}, "Hello")
//
// # Examples
//
//	success: []string{"A","B"}, "A"
//	failure: []string{"A","B"}, "C"
func Contains(t T, s, contains any, msgAndArgs ...any) bool {
	// Domain: collection
	// Opposite: NotContains
	if h, ok := t.(H); ok {
		h.Helper()
	}

	ok, found := containsElement(s, contains)
	if !ok {
		return Fail(t, truncatingFormat("%#v", s)+" could not be applied builtin len()", msgAndArgs...)
	}
	if !found {
		return Fail(t, fmt.Sprintf("%s does not contain %#v", truncatingFormat("%#v", s), contains), msgAndArgs...)
	}

	return true
}

// StringContainsT asserts that a string contains the specified substring.
//
// Strings may be go strings or []byte according to the type constraint [Text].
//
// # Usage
//
//	assertions.StringContainsT(t, "Hello World", "World")
//
// # Examples
//
//	success: "AB", "A"
//	failure: "AB", "C"
func StringContainsT[ADoc, EDoc Text](t T, str ADoc, substring EDoc, msgAndArgs ...any) bool {
	// Domain: collection
	// Opposite: StringNotContainsT
	if h, ok := t.(H); ok {
		h.Helper()
	}

	if !strings.Contains(string(str), string(substring)) {
		return Fail(t, fmt.Sprintf("%s does not contain %#v", truncatingFormat("%#v", str), substring), msgAndArgs...)
	}

	return true
}

// SliceContainsT asserts that the specified slice contains a comparable element.
//
// Go native comparable types are explained there: [comparable-types].
//
// # Usage
//
//	assertions.SliceContainsT(t, []{"Hello","World"}, "World")
//
// # Examples
//
//	success: []string{"A","B"}, "A"
//	failure: []string{"A","B"}, "C"
//
// [comparable-types]: https://go.dev/blog/comparable
func SliceContainsT[Slice ~[]E, E comparable](t T, s Slice, element E, msgAndArgs ...any) bool {
	// Domain: collection
	// Opposite: SliceNotContainsT
	if h, ok := t.(H); ok {
		h.Helper()
	}

	if !slices.Contains(s, element) {
		return Fail(t, fmt.Sprintf("%s does not contain %#v", truncatingFormat("%#v", s), element), msgAndArgs...)
	}

	return true
}

// SeqContainsT asserts that the specified iterator contains a comparable element.
//
// The sequence may not be consumed entirely: the iteration stops as soon as the specified element is found.
//
// Go native comparable types are explained there: [comparable-types].
//
// # Usage
//
//	assertions.SeqContainsT(t, slices.Values([]{"Hello","World"}), "World")
//
// # Examples
//
//	success: slices.Values([]string{"A","B"}), "A"
//	failure: slices.Values([]string{"A","B"}), "C"
//
// [comparable-types]: https://go.dev/blog/comparable
func SeqContainsT[E comparable](t T, iter iter.Seq[E], element E, msgAndArgs ...any) bool {
	// Domain: collection
	// Opposite: SeqNotContainsT
	if h, ok := t.(H); ok {
		h.Helper()
	}

	for iterated := range iter {
		if iterated == element {
			return true
		}
	}

	return Fail(t, fmt.Sprintf("sequence does not contain %#v", element), msgAndArgs...)
}

// MapContainsT asserts that the specified map contains a key.
//
// Go native comparable types are explained there: [comparable-types].
//
// # Usage
//
//	assertions.MapContainsT(t, map[string]string{"Hello": "x","World": "y"}, "World")
//
// # Examples
//
//	success: map[string]string{"A": "B"}, "A"
//	failure: map[string]string{"A": "B"}, "C"
//
// [comparable-types]: https://go.dev/blog/comparable
func MapContainsT[Map ~map[K]V, K comparable, V any](t T, m Map, key K, msgAndArgs ...any) bool {
	// Domain: collection
	// Opposite: MapNotContainsT
	if h, ok := t.(H); ok {
		h.Helper()
	}

	_, ok := m[key]
	if !ok {
		return Fail(t, fmt.Sprintf("%s does not contain %#v", truncatingFormat("%#v", m), key), msgAndArgs...)
	}

	return true
}

// NotContains asserts that the specified string, list(array, slice...) or map does NOT contain the
// specified substring or element.
//
// # Usage
//
//	assertions.NotContains(t, "Hello World", "Earth")
//	assertions.NotContains(t, ["Hello", "World"], "Earth")
//	assertions.NotContains(t, {"Hello": "World"}, "Earth")
//
// # Examples
//
//	success: []string{"A","B"}, "C"
//	failure: []string{"A","B"}, "B"
func NotContains(t T, s, contains any, msgAndArgs ...any) bool {
	// Domain: collection
	if h, ok := t.(H); ok {
		h.Helper()
	}

	ok, found := containsElement(s, contains)
	if !ok {
		return Fail(t, truncatingFormat("%#v", s)+" could not be applied builtin len()", msgAndArgs...)
	}
	if found {
		return Fail(t, fmt.Sprintf("%s should not contain %#v", truncatingFormat("%#v", s), contains), msgAndArgs...)
	}

	return true
}

// StringNotContainsT asserts that a string does not contain the specified substring.
//
// See [StringContainsT].
//
// # Usage
//
//	assertions.StringNotContainsT(t, "Hello World", "hi")
//
// # Examples
//
//	success: "AB", "C"
//	failure: "AB", "A"
func StringNotContainsT[ADoc, EDoc Text](t T, str ADoc, substring EDoc, msgAndArgs ...any) bool {
	// Domain: collection
	if h, ok := t.(H); ok {
		h.Helper()
	}

	if strings.Contains(string(str), string(substring)) {
		return Fail(t, fmt.Sprintf("%s should not contain %#v", truncatingFormat("%#v", str), substring), msgAndArgs...)
	}

	return true
}

// SliceNotContainsT asserts that the specified slice does not contain a comparable element.
//
// See [SliceContainsT].
//
// # Usage
//
//	assertions.SliceNotContainsT(t, []{"Hello","World"}, "hi")
//
// # Examples
//
//	success: []string{"A","B"}, "C"
//	failure: []string{"A","B"}, "A"
func SliceNotContainsT[Slice ~[]E, E comparable](t T, s Slice, element E, msgAndArgs ...any) bool {
	// Domain: collection
	if h, ok := t.(H); ok {
		h.Helper()
	}

	if slices.Contains(s, element) {
		return Fail(t, fmt.Sprintf("%s should not contain %#v", truncatingFormat("%#v", s), element), msgAndArgs...)
	}

	return true
}

// SeqNotContainsT asserts that the specified iterator does not contain a comparable element.
//
// See [SeqContainsT].
//
// # Usage
//
//	assertions.SeqContainsT(t, slices.Values([]{"Hello","World"}), "World")
//
// # Examples
//
//	success: slices.Values([]string{"A","B"}), "C"
//	failure: slices.Values([]string{"A","B"}), "A"
func SeqNotContainsT[E comparable](t T, iter iter.Seq[E], element E, msgAndArgs ...any) bool {
	// Domain: collection
	if h, ok := t.(H); ok {
		h.Helper()
	}

	for iterated := range iter {
		if iterated == element {
			return Fail(t, fmt.Sprintf("sequence should not contain %#v", element), msgAndArgs...)
		}
	}

	return true
}

// MapNotContainsT asserts that the specified map does not contain a key.
//
// # Usage
//
//	assertions.MapNotContainsT(t, map[string]string{"Hello": "x","World": "y"}, "hi")
//
// # Examples
//
//	success: map[string]string{"A": "B"}, "C"
//	failure: map[string]string{"A": "B"}, "A"
func MapNotContainsT[Map ~map[K]V, K comparable, V any](t T, m Map, key K, msgAndArgs ...any) bool {
	// Domain: collection
	if h, ok := t.(H); ok {
		h.Helper()
	}

	_, ok := m[key]
	if ok {
		return Fail(t, fmt.Sprintf("%s should not contain %#v", truncatingFormat("%#v", m), key), msgAndArgs...)
	}

	return true
}

const unsupportedCollectionType = "%s has an unsupported type %s"

// Subset asserts that the list (array, slice, or map) contains all elements
// given in the subset (array, slice, or map).
//
// Map elements are key-value pairs unless compared with an array or slice where
// only the map key is evaluated.
//
// nil values are considered as empty sets.
//
// # Usage
//
//	assertions.Subset(t, []int{1, 2, 3}, []int{1, 2})
//	assertions.Subset(t, []string{"x": 1, "y": 2}, []string{"x": 1})
//	assertions.Subset(t, []int{1, 2, 3}, map[int]string{1: "one", 2: "two"})
//	assertions.Subset(t, map[string]int{"x": 1, "y": 2}, []string{"x"})
//
// # Examples
//
//	success: []int{1, 2, 3}, []int{1, 2}
//	failure: []int{1, 2, 3}, []int{4, 5}
func Subset(t T, list, subset any, msgAndArgs ...any) (ok bool) {
	// Domain: collection
	// Opposite: NotSubset
	if h, ok := t.(H); ok {
		h.Helper()
	}

	subsetType := reflect.TypeOf(subset)
	listType := reflect.TypeOf(list)

	if subsetType == nil {
		if listType == nil { // ∅ ⊂ ∅
			return true // we consider nil to be equal to the nil set
		}

		listKind := listType.Kind()
		if listKind != reflect.Array && listKind != reflect.Slice && listKind != reflect.Map {
			return Fail(t, fmt.Sprintf(unsupportedCollectionType, truncatingFormat("%#v", list), listKind), msgAndArgs...)
		}

		return true
	}

	subsetKind := subsetType.Kind()
	if subsetKind != reflect.Array && subsetKind != reflect.Slice && subsetKind != reflect.Map {
		return Fail(t, fmt.Sprintf(unsupportedCollectionType, truncatingFormat("%#v", subset), subsetKind), msgAndArgs...)
	}

	if listType == nil {
		subsetList := reflect.ValueOf(subset)
		if subsetList.Len() == 0 {
			return true
		}

		return Fail(t, truncatingFormat("%#v", subset)+" is not a subset of the empty set", msgAndArgs...)
	}

	listKind := listType.Kind()
	if listKind != reflect.Array && listKind != reflect.Slice && listKind != reflect.Map {
		return Fail(t, fmt.Sprintf(unsupportedCollectionType, truncatingFormat("%#v", list), listKind), msgAndArgs...)
	}

	if subsetKind == reflect.Map && listKind == reflect.Map {
		subsetMap := reflect.ValueOf(subset)
		actualMap := reflect.ValueOf(list)

		return isSubsetMap(t, list, subset, subsetMap, actualMap, msgAndArgs...)
	}

	subsetList := reflect.ValueOf(subset)
	if subsetKind == reflect.Map {
		keys := make([]any, subsetList.Len())
		for idx, key := range subsetList.MapKeys() {
			keys[idx] = key.Interface()
		}
		subsetList = reflect.ValueOf(keys)
	}

	return isSubsetList(t, list, subsetList, msgAndArgs...)
}

// SliceSubsetT asserts that a slice of comparable elements contains all the elements given in the subset.
//
// # Usage
//
//	assertions.SliceSubsetT(t, []int{1, 2, 3}, []int{1, 2})
//
// # Examples
//
//	success: []int{1, 2, 3}, []int{1, 2}
//	failure: []int{1, 2, 3}, []int{4, 5}
func SliceSubsetT[Slice ~[]E, E comparable](t T, list, subset Slice, msgAndArgs ...any) (ok bool) {
	// Domain: collection
	// Opposite: SliceNotSubsetT
	if h, ok := t.(H); ok {
		h.Helper()
	}

	for _, element := range subset {
		if !slices.Contains(list, element) {
			return Fail(t, fmt.Sprintf("%s does not contain %#v", truncatingFormat("%#v", list), element), msgAndArgs...)
		}
	}

	return true
}

// NotSubset asserts that the list (array, slice, or map) does NOT contain all
// elements given in the subset (array, slice, or map).
// Map elements are key-value pairs unless compared with an array or slice where
// only the map key is evaluated.
//
// # Usage
//
//	assertions.NotSubset(t, [1, 3, 4], [1, 2])
//	assertions.NotSubset(t, {"x": 1, "y": 2}, {"z": 3})
//	assertions.NotSubset(t, [1, 3, 4], {1: "one", 2: "two"})
//	assertions.NotSubset(t, {"x": 1, "y": 2}, ["z"])
//
// # Examples
//
//	success: []int{1, 2, 3}, []int{4, 5}
//	failure: []int{1, 2, 3}, []int{1, 2}
func NotSubset(t T, list, subset any, msgAndArgs ...any) (ok bool) {
	// Domain: collection
	if h, ok := t.(H); ok {
		h.Helper()
	}
	const emptySetMessage = "nil is the empty set which is a subset of every set"

	subsetType := reflect.TypeOf(subset)
	listType := reflect.TypeOf(list)

	if subsetType == nil {
		return Fail(t, emptySetMessage, msgAndArgs...)
	}

	if listType == nil {
		subsetKind := subsetType.Kind()
		if subsetKind != reflect.Array && subsetKind != reflect.Slice && subsetKind != reflect.Map {
			return Fail(t, fmt.Sprintf(unsupportedCollectionType, truncatingFormat("%#v", subset), subsetKind), msgAndArgs...)
		}

		subsetList := reflect.ValueOf(subset)
		if subsetList.Len() != 0 {
			return true
		}

		return Fail(t, emptySetMessage, msgAndArgs...)
	}

	listKind := listType.Kind()
	if listKind != reflect.Array && listKind != reflect.Slice && listKind != reflect.Map {
		return Fail(t, fmt.Sprintf(unsupportedCollectionType, truncatingFormat("%#v", list), listKind), msgAndArgs...)
	}

	subsetKind := subsetType.Kind()
	if subsetKind != reflect.Array && subsetKind != reflect.Slice && subsetKind != reflect.Map {
		return Fail(t, fmt.Sprintf(unsupportedCollectionType, truncatingFormat("%#v", subset), subsetKind), msgAndArgs...)
	}

	if subsetKind == reflect.Map && listKind == reflect.Map {
		subsetMap := reflect.ValueOf(subset)
		actualMap := reflect.ValueOf(list)

		return isNotSubsetMap(t, list, subset, subsetMap, actualMap, msgAndArgs...)
	}

	subsetList := reflect.ValueOf(subset)
	if subsetKind == reflect.Map {
		keys := make([]any, subsetList.Len())
		for idx, key := range subsetList.MapKeys() {
			keys[idx] = key.Interface()
		}
		subsetList = reflect.ValueOf(keys)
	}

	return isNotSubsetList(t, list, subset, subsetList, msgAndArgs...)
}

// SliceNotSubsetT asserts that a slice of comparable elements does not contain all the elements given in the subset.
//
// # Usage
//
//	assertions.SliceNotSubsetT(t, []int{1, 2, 3}, []int{1, 4})
//
// # Examples
//
//	success: []int{1, 2, 3}, []int{4, 5}
//	failure: []int{1, 2, 3}, []int{1, 2}
func SliceNotSubsetT[Slice ~[]E, E comparable](t T, list, subset Slice, msgAndArgs ...any) (ok bool) {
	// Domain: collection
	if h, ok := t.(H); ok {
		h.Helper()
	}

	for _, element := range subset {
		if !slices.Contains(list, element) {
			return true
		}
	}

	return Fail(t, fmt.Sprintf("%s is a subset of %s", truncatingFormat("%#v", subset), truncatingFormat("%#v", list)), msgAndArgs...)
}

// ElementsMatch asserts that the specified listA(array, slice...) is equal to specified
// listB(array, slice...) ignoring the order of the elements. If there are duplicate elements,
// the number of appearances of each of them in both lists should match.
//
// # Usage
//
//	assertions.ElementsMatch(t, []int{1, 3, 2, 3}, []int{1, 3, 3, 2})
//
// # Examples
//
//	success: []int{1, 3, 2, 3}, []int{1, 3, 3, 2}
//	failure: []int{1, 2, 3}, []int{1, 2, 4}
func ElementsMatch(t T, listA, listB any, msgAndArgs ...any) (ok bool) {
	// Domain: collection
	// Opposite: NotElementsMatch
	if h, ok := t.(H); ok {
		h.Helper()
	}
	if isEmptyList(listA) && isEmptyList(listB) {
		return true
	}

	if !isList(t, listA, msgAndArgs...) || !isList(t, listB, msgAndArgs...) {
		return false
	}

	extraA, extraB := diffLists(listA, listB)

	if len(extraA) == 0 && len(extraB) == 0 {
		return true
	}

	_, o := splitArgs(msgAndArgs)

	return Fail(t, formatListDiff(listA, listB, extraA, extraB, o), msgAndArgs...)
}

// NotElementsMatch asserts that the specified listA(array, slice...) is NOT equal to specified
// listB(array, slice...) ignoring the order of the elements. If there are duplicate elements,
// the number of appearances of each of them in both lists should not match.
// This is an inverse of [ElementsMatch].
//
// # Usage
//
//	assertions.NotElementsMatch(t, []int{1, 1, 2, 3}, []int{1, 1, 2, 3}) -> false
//	assertions.NotElementsMatch(t, []int{1, 1, 2, 3}, []int{1, 2, 3}) -> true
//	assertions.NotElementsMatch(t, []int{1, 2, 3}, []int{1, 2, 4}) -> true
//
// # Examples
//
//	success: []int{1, 2, 3}, []int{1, 2, 4}
//	failure: []int{1, 3, 2, 3}, []int{1, 3, 3, 2}
func NotElementsMatch(t T, listA, listB any, msgAndArgs ...any) (ok bool) {
	// Domain: collection
	if h, ok := t.(H); ok {
		h.Helper()
	}
	if isEmptyList(listA) && isEmptyList(listB) {
		return Fail(t, "listA and listB contain the same elements", msgAndArgs...)
	}

	if !isList(t, listA, msgAndArgs...) {
		return Fail(t, "listA is not a list type", msgAndArgs...)
	}
	if !isList(t, listB, msgAndArgs...) {
		return Fail(t, "listB is not a list type", msgAndArgs...)
	}

	extraA, extraB := diffLists(listA, listB)
	if len(extraA) == 0 && len(extraB) == 0 {
		return Fail(t, "listA and listB contain the same elements", msgAndArgs...)
	}

	return true
}

// ElementsMatchT asserts that the specified listA(array, slice...) is equal to specified
// listB(array, slice...) ignoring the order of the elements. If there are duplicate elements,
// the number of appearances of each of them in both lists should match.
//
// # Usage
//
//	assertions.ElementsMatchT(t, []int{1, 3, 2, 3}, []int{1, 3, 3, 2})
//
// # Examples
//
//	success: []int{1, 3, 2, 3}, []int{1, 3, 3, 2}
//	failure: []int{1, 2, 3}, []int{1, 2, 4}
func ElementsMatchT[E comparable](t T, listA, listB []E, msgAndArgs ...any) bool {
	// Domain: collection
	// Opposite: NotElementsMatchT
	if h, ok := t.(H); ok {
		h.Helper()
	}

	lA := len(listA)
	lB := len(listB)

	if lA == 0 && lB == 0 {
		return true
	}

	extraA, extraB := diffListsT(listA, listB)
	if len(extraA) == 0 && len(extraB) == 0 {
		return true
	}

	_, o := splitArgs(msgAndArgs)

	return Fail(t, formatListDiff(listA, listB, extraA, extraB, o), msgAndArgs...)
}

// NotElementsMatchT asserts that the specified listA(array, slice...) is NOT equal to specified
// listB(array, slice...) ignoring the order of the elements. If there are duplicate elements,
// the number of appearances of each of them in both lists should not match.
// This is an inverse of [ElementsMatch].
//
// # Usage
//
//	assertions.NotElementsMatchT(t, []int{1, 1, 2, 3}, []int{1, 1, 2, 3}) -> false
//	assertions.NotElementsMatchT(t, []int{1, 1, 2, 3}, []int{1, 2, 3}) -> true
//	assertions.NotElementsMatchT(t, []int{1, 2, 3}, []int{1, 2, 4}) -> true
//
// # Examples
//
//	success: []int{1, 2, 3}, []int{1, 2, 4}
//	failure: []int{1, 3, 2, 3}, []int{1, 3, 3, 2}
func NotElementsMatchT[E comparable](t T, listA, listB []E, msgAndArgs ...any) (ok bool) {
	// Domain: collection
	if h, ok := t.(H); ok {
		h.Helper()
	}

	lA := len(listA)
	lB := len(listB)

	if lA == 0 && lB == 0 {
		return Fail(t, "listA and listB contain the same elements", msgAndArgs...)
	}

	extraA, extraB := diffListsT(listA, listB)
	if len(extraA) == 0 && len(extraB) == 0 {
		return Fail(t, "listA and listB contain the same elements", msgAndArgs...)
	}

	return true
}

// SliceEqualT asserts that 2 slices of comparable elements are equal,
// that is have the same length and contain the same elements in the same order.
//
// See also [slices.Equal].
//
// # Usage
//
//	assertions.SliceEqualT(t, []string{"Hello","World"}, []string{"Hello","World"})
//
// # Examples
//
//	success: []string{"Hello","World"}, []string{"Hello","World"}
//	failure: []string{"Hello","World"}, []string{"Hello"}
//
// [comparable-types]: https://go.dev/blog/comparable
func SliceEqualT[E comparable](t T, listA, listB []E, msgAndArgs ...any) (ok bool) {
	// Domain: collection
	// Opposite: SliceNotEqualT
	ok = slices.Equal(listA, listB)
	if !ok {
		return Fail(t, "listA and listB are not equal", msgAndArgs...)
	}

	return true
}

// SliceNotEqualT asserts that 2 slices of comparable elements are not equal.
//
// See also [SliceEqualT].
//
// # Usage
//
//	assertions.SliceNotEqualT(t, []string{"Hello","World"}, []string{"Hello"})
//
// # Examples
//
//	success: []string{"Hello","World"}, []string{"Hello"}
//	failure: []string{"Hello","World"}, []string{"Hello","World"}
//
// [comparable-types]: https://go.dev/blog/comparable
func SliceNotEqualT[E comparable](t T, listA, listB []E, msgAndArgs ...any) (ok bool) {
	// Domain: collection
	ok = slices.Equal(listA, listB)
	if ok {
		return Fail(t, "listA and listB are equal", msgAndArgs...)
	}

	return true
}

// MapEqualT asserts that 2 maps of comparable elements are equal,
// that is have the same length and contain the keys with the same elements.
//
// See also [maps.Equal].
//
// # Usage
//
//	assertions.MapEqualT(t, map[string]string{"1": "Hello", "2": "World"}, map[string]string{"1": "Hello", "2": "World"})
//
// # Examples
//
//	success: map[string]string{"1": "Hello", "2": "World"}, map[string]string{"1": "Hello", "2": "World"}
//	failure: map[string]string{"2": "Hello", "1": "World"}, map[string]string{"1": "Hello", "2": "World"}
//
// [comparable-types]: https://go.dev/blog/comparable
func MapEqualT[K, V comparable](t T, listA, listB map[K]V, msgAndArgs ...any) (ok bool) {
	// Domain: collection
	// Opposite: MapNotEqualT
	ok = maps.Equal(listA, listB)
	if !ok {
		return Fail(t, "listA and listB are not equal", msgAndArgs...)
	}

	return true
}

// MapNotEqualT asserts that 2 maps of comparable elements are not equal.
//
// See also [MapEqualT].
//
// # Usage
//
//	assertions.MapNotEqualT(t, map[string]string{"2": "Hello", "1": "World"}, map[string]string{"1": "Hello", "2": "World"})
//
// # Examples
//
//	success: map[string]string{"2": "Hello", "1": "World"}, map[string]string{"1": "Hello", "2": "World"}
//	failure: map[string]string{"1": "Hello", "2": "World"}, map[string]string{"1": "Hello", "2": "World"}
//
// [comparable-types]: https://go.dev/blog/comparable
func MapNotEqualT[K, V comparable](t T, listA, listB map[K]V, msgAndArgs ...any) (ok bool) {
	// Domain: collection
	ok = maps.Equal(listA, listB)
	if ok {
		return Fail(t, "listA and listB are equal", msgAndArgs...)
	}

	return true
}

// mapLookup returns the value of m for a key that comes from another map.
//
// It returns an invalid [reflect.Value] if the key is missing, or if m can't hold a key of this type,
// for which [reflect.Value.MapIndex] panics.
func mapLookup(m, key reflect.Value) reflect.Value {
	if key.Kind() == reflect.Interface && !key.IsNil() {
		key = key.Elem()
	}

	if !key.Type().AssignableTo(m.Type().Key()) {
		return reflect.Value{}
	}

	return m.MapIndex(key)
}

func isSubsetMap(t T, list, subset any, subsetMap, actualMap reflect.Value, msgAndArgs ...any) bool {
	for _, k := range subsetMap.MapKeys() {
		ev := subsetMap.MapIndex(k)
		av := mapLookup(actualMap, k)

		if !av.IsValid() {
			return Fail(t, fmt.Sprintf("%s does not contain %s", truncatingFormat("%#v", list), truncatingFormat("%#v", subset)), msgAndArgs...)
		}
		if !ObjectsAreEqual(ev.Interface(), av.Interface()) {
			return Fail(t, fmt.Sprintf("%s does not contain %s", truncatingFormat("%#v", list), truncatingFormat("%#v", subset)), msgAndArgs...)
		}
	}

	return true
}

func isNotSubsetMap(t T, list, subset any, subsetMap, actualMap reflect.Value, msgAndArgs ...any) bool {
	for _, k := range subsetMap.MapKeys() {
		ev := subsetMap.MapIndex(k)
		av := mapLookup(actualMap, k)

		if !av.IsValid() {
			return true
		}

		if !ObjectsAreEqual(ev.Interface(), av.Interface()) {
			return true
		}
	}

	return Fail(t, fmt.Sprintf("%s is a subset of %s", truncatingFormat("%#v", subset), truncatingFormat("%#v", list)), msgAndArgs...)
}

func isSubsetList(t T, list any, subsetList reflect.Value, msgAndArgs ...any) bool {
	for i := range subsetList.Len() {
		element := subsetList.Index(i).Interface()
		_, found := containsElement(list, element) // containsElement will work for this type: no need to check the ok bool
		if !found {
			return Fail(t, fmt.Sprintf("%s does not contain %#v", truncatingFormat("%#v", list), element), msgAndArgs...)
		}
	}

	return true
}

func isNotSubsetList(t T, list, subset any, subsetList reflect.Value, msgAndArgs ...any) bool {
	for i := range subsetList.Len() {
		element := subsetList.Index(i).Interface()
		_, found := containsElement(list, element)
		if !found {
			return true
		}
	}

	return Fail(t, fmt.Sprintf("%s is a subset of %s", truncatingFormat("%#v", subset), truncatingFormat("%#v", list)), msgAndArgs...)
}

// containsElement tries to loop over the list check if the list includes the element.
//
// return (false, false) if impossible.
// return (true, false) if element was not found.
// return (true, true) if element was found.
// stringContainsElement reports whether str contains element, where element is either a
// substring or a single character.
//
// A character reaches us as a rune or a byte, and [reflect.Value.String] renders those as
// "<int32 Value>" and "<uint8 Value>" rather than as the character, so a plain
// strings.Contains on that rendering never matches: Contains(t, "héllo", 'é') has to be
// dispatched on the element's kind instead.
func stringContainsElement(str string, element any) bool {
	switch e := element.(type) {
	case string:
		return strings.Contains(str, e)
	case rune: // int32
		return strings.ContainsRune(str, e)
	case byte: // uint8
		return strings.IndexByte(str, e) >= 0
	}

	// a named string type, e.g. type Doc string
	if elementValue := reflect.ValueOf(element); elementValue.Kind() == reflect.String {
		return strings.Contains(str, elementValue.String())
	}

	// anything else cannot occur in a string
	return false
}

func containsElement(list any, element any) (ok, found bool) {
	listValue := reflect.ValueOf(list)
	listType := reflect.TypeOf(list)
	if listType == nil {
		return false, false
	}
	listKind := listType.Kind()
	defer func() {
		if e := recover(); e != nil {
			ok = false
			found = false
		}
	}()

	if listKind == reflect.String {
		return true, stringContainsElement(listValue.String(), element)
	}

	if listKind == reflect.Map {
		mapKeys := listValue.MapKeys()
		for i := range mapKeys {
			if ObjectsAreEqual(mapKeys[i].Interface(), element) {
				return true, true
			}
		}
		return true, false
	}

	for i := range listValue.Len() {
		if ObjectsAreEqual(listValue.Index(i).Interface(), element) {
			return true, true
		}
	}
	return true, false
}

// isEmptyList checks that the provided value is nil or has length 0.
//
// Unlike isEmpty, it does not consider a zero-filled array as empty.
func isEmptyList(list any) bool {
	if list == nil {
		return true
	}
	length, ok := getLen(list)

	return ok && length == 0
}

// isList checks that the provided value is array or slice.
func isList(t T, list any, msgAndArgs ...any) (ok bool) {
	listType := reflect.TypeOf(list)
	if listType == nil {
		return Fail(t, fmt.Sprintf("%#v has an unsupported type <nil>, expecting array or slice", list),
			msgAndArgs...)
	}
	kind := listType.Kind()
	if kind != reflect.Array && kind != reflect.Slice {
		return Fail(t, fmt.Sprintf("%s has an unsupported type %s, expecting array or slice", truncatingFormat("%#v", list), kind),
			msgAndArgs...)
	}
	return true
}

// diffLists diffs two arrays/slices and returns slices of elements that are only in A and only in B.
//
// If some element is present multiple times, each instance is counted separately (e.g. if something is 2x in A and
// 5x in B, it will be 0x in extraA and 3x in extraB). The order of items in both lists is ignored.
func diffLists(listA, listB any) (extraA, extraB []any) {
	aValue := reflect.ValueOf(listA)
	bValue := reflect.ValueOf(listB)

	aLen := aValue.Len()
	bLen := bValue.Len()

	// Mark indexes in bValue that we already used
	visited := make([]bool, bLen)
	for i := range aLen {
		element := aValue.Index(i).Interface()
		found := false
		for j := range bLen {
			if visited[j] {
				continue
			}
			if ObjectsAreEqual(bValue.Index(j).Interface(), element) {
				visited[j] = true
				found = true
				break
			}
		}
		if !found {
			extraA = append(extraA, element)
		}
	}

	for j := range bLen {
		if visited[j] {
			continue
		}
		extraB = append(extraB, bValue.Index(j).Interface())
	}

	return extraA, extraB
}

func diffListsT[E comparable](listA, listB []E) (extraA, extraB []any) {
	aLen := len(listA)
	bLen := len(listB)

	extraA = make([]any, 0, aLen)
	extraB = make([]any, 0, bLen)
	visited := make([]bool, bLen)

	for i := range aLen {
		element := listA[i]
		found := false
		for j := range bLen {
			if visited[j] {
				continue
			}
			if element == listB[j] {
				visited[j] = true
				found = true
				break
			}
		}
		if !found {
			extraA = append(extraA, element)
		}
	}

	for j := range bLen {
		if visited[j] {
			continue
		}
		extraB = append(extraB, listB[j])
	}

	return extraA, extraB
}

func formatListDiff(listA, listB any, extraA, extraB []any, o options) string {
	var msg bytes.Buffer

	msg.WriteString("elements differ")
	if len(extraA) > 0 {
		msg.WriteString("\n\nextra elements in list A:\n")
		msg.WriteString(dumper(extraA))
	}
	if len(extraB) > 0 {
		msg.WriteString("\n\nextra elements in list B:\n")
		msg.WriteString(dumper(extraB))
	}
	if len(extraA) == 1 && len(extraB) == 1 {
		msg.WriteString(elementDiff(extraA[0], extraB[0], o))
	}
	msg.WriteString("\n\nlistA:\n")
	msg.WriteString(dumper(listA))
	msg.WriteString("\n\nlistB:\n")
	msg.WriteString(dumper(listB))

	return msg.String()
}

// elementDiff returns a diff of two structs, maps, slices or arrays of the same type, or of pointers to them.
//
// Otherwise, it returns an empty string: the message already shows the two values.
func elementDiff(a, b any, o options) string {
	if isNil(a) || isNil(b) || reflect.TypeOf(a) != reflect.TypeOf(b) {
		return ""
	}

	switch _, kind := typeAndKind(a); kind {
	case reflect.Struct, reflect.Map, reflect.Slice, reflect.Array:
		return diff(a, b, o)
	default:
		return ""
	}
}

// getLen tries to get the length of an object.
//
// It returns (0, false) if impossible.
func getLen(x any) (length int, ok bool) {
	v := reflect.ValueOf(x)
	switch v.Kind() {
	case reflect.Array, reflect.Chan, reflect.Map, reflect.Slice, reflect.String:
		return v.Len(), true
	case reflect.Pointer:
		v = v.Elem()
		if v.Kind() != reflect.Array {
			return 0, false
		}
		return v.Len(), true
	default:
		return 0, false
	}
}
