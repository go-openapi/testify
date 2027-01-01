---
title: "Upstream Tracking"
description: "All issues and PRs reviewed for this fork"
weight: 16
---

## Upstream Tracking

We continue to monitor and selectively adopt changes from the upstream repository.

### Implemented from Upstream
- ✅ [#1513] - JSONEqBytes
- ✅ [#1803] - Kind/NotKind assertions
- ✅ [#1805] - IsOfTypeT[T] generic assertions
- ✅ [#1685] - Partial iterator support (SeqContainsT variants)
- ✅ [#1828] - Spew panic fixes
- ✅ [#1611] - Goroutine leak in Eventually/Never (drove the context-based pollCondition refactor)
- ✅ [#1825], [#1818], [#1223], [#1813], [#1822], [#1829] - Various bug fixes
- ✅ [#1606], [#1087] - Consistently assertion
- ✅ [#1848] - Subset error message
- ✅ [#1839] - `InEpsilonSymmetric` (number equality with symmetric role)
- ✅ [#1840] - JSON/YAML `Redactor` pattern (dynamic input redaction, inspired by Insta)
- ✅ [#1859] - Channel assertions (`Blocked` / `NotBlocked`)
- ✅ [#1860] - `ErrorAsType` / `NotErrorAsType` (go1.26+, adapted with a typed `*E` target)
- ✅ [#1940], [#1942] - `ErrorNotContains` (the opposite of `ErrorContains`)
- ✅ [#1908] - `Contains` with a rune or byte element
- ✅ [#1874], [#1875] - quoted string values in `Empty` / `NotEmpty` failures
- ✅ [#1931], [#1899] - `InEpsilonSlice` keeps the caller's message
- ✅ [#1898] - `InDeltaMapValues` names the failing key
- ✅ [#1955], [#1956] - `Empty` looks through a pointer to an interface
- ✅ [#1970], [#1971], [#1986] - async assertions fail on a nil condition or a non-positive tick
- ✅ [#1999] - `EventuallyWith` usage snippet without a data race
- ✅ [#1652] - async assertions always run the condition at least once
- ✅ [#2004] - deterministic diffs for maps with array keys in unexported fields
- ✅ [#2016] - unchanged entries of a map, slice or array stay out of the diff
- ✅ [#2026], [#2027] - TinyGo support in spew
- ✅ [#1972], [#1998], [#2011], [#1978] - no more false passes in `EqualExportedValues`, `ElementsMatch`, `HTTPBodyContains` and `WithinDuration`
- ✅ [#2036], [#2040] - no more false passes in `FileNotExists`, `DirNotExists` and `EqualValues`
- ✅ [#1963], [#1976], [#1982], [#2010] - no more panics in `Greater`, `Less`, `Subset`, `InDeltaMapValues` and `PanicsWithValue`
- ✅ [#1946], [#1968] - cyclic pointers in `EqualExportedValues`
- ✅ [#1959], [#1988], [#1997], [#2031] - status ranges and URL queries in HTTP assertions
- ✅ [#1287], [#1977], [#1994], [#1995], [#2002], [#2024], [#2030] - clearer failure messages
- ✅ [#1654] - `Never` and `Consistently` fail when no check completes before the timeout
- ✅ [#1353] - `PanicsWithErrorIs`
- ✅ [#1215], [#1969] - `WithStringer` and `WithJSONNumber` options
- ✅ [#1960] - diff in `ElementsMatch` when a single pair is unmatched
- ✅ [#2005] - `enable/yaml` uses `go.yaml.in/yaml/v4`
- ✅ [#1759], [#2028], [#2033] - guide to equality assertions, and helpers that accept a `CollectT`

### Superseded by Our Implementation
- ✅ [#1801] - Error message on large collections for `Len`
- ⛔ [#1845] - Fix Eventually/Never regression (superseded by context-based pollCondition)
- ✅ [#1830] - CollectT.Halt() (implemented as `CollectT.Cancel()` in v2.4 — see [CHANGES](./CHANGES.md))
- ✅ [#1819] - Handle unexpected exits (handled by per-tick goroutine wrap in v2.4)
- ⛔ [#1824] - Spew testing (superseded by property-based fuzzing)

[#1287]: https://github.com/stretchr/testify/pull/1287
[#1830]: https://github.com/stretchr/testify/pull/1830
[#1824]: https://github.com/stretchr/testify/pull/1824

**Review frequency**: Quarterly (last review: December 2026, next review: March 2027)

---
[#1223]: https://github.com/stretchr/testify/pull/1223
[#1513]: https://github.com/stretchr/testify/pull/1513
[#1611]: https://github.com/stretchr/testify/issues/1611
[#1685]: https://github.com/stretchr/testify/pull/1685
[#1803]: https://github.com/stretchr/testify/pull/1803
[#1805]: https://github.com/stretchr/testify/issues/1805
[#1813]: https://github.com/stretchr/testify/issues/1813
[#1818]: https://github.com/stretchr/testify/pull/1818
[#1822]: https://github.com/stretchr/testify/issues/1822
[#1825]: https://github.com/stretchr/testify/pull/1825
[#1828]: https://github.com/stretchr/testify/pull/1828
[#1829]: https://github.com/stretchr/testify/issues/1829

## Appendix: Upstream References

This table catalogs all upstream PRs and issues from [github.com/stretchr/testify](https://github.com/stretchr/testify) that we have processed.

### Implemented (Adapted or Merged)

| Reference | Type | Summary | Outcome in Fork |
|-----------|------|---------|-----------------|
| [#994] | PR | Colorize expected vs actual values | ✅ Adapted into `enable/color` module with themes and configuration |
| [#1087] | Issue | Consistently assertion | ✅ Adapted |
| [#1223] | PR | Display uint values in decimal instead of hex | ✅ Merged - Applied to diff output |
| [#1232] | PR | Colorized output for expected/actual/errors | ✅ Adapted into `enable/color` module |
| [#1356] | PR | panic(nil) handling for Go 1.21+ | ✅ Merged - Updated panic assertions |
| [#1467] | PR | Colorized output with terminal detection | ✅ Adapted into `enable/color` module (most mature implementation) |
| [#1480] | PR | Colorized diffs via TESTIFY_COLORED_DIFF env var | ✅ Adapted with env var support in `enable/color` |
| [#1513] | PR | JSONEqBytes for byte slice JSON comparison | ✅ Merged - Added to JSON domain |
| [#1606] | PR | Consistently assertion | ✅ Adapted |
| [#1611] | Issue | Goroutine leak in Eventually/Never | ✅ Fixed by using context.Context (consolidation into single pollCondition function) |
| [#1685] | PR | Iterator support (`iter.Seq`) for Contains/ElementsMatch | ✅ Partial - Implemented SeqContainsT and SeqNotContainsT only |
| [#1772] | PR | YAML library migration to maintained fork | ✅ Adapted - Used gopkg.in/yaml.v3 in optional `enable/yaml` module |
| [#1797] | PR | Codegen package consolidation and licensing | ✅ Adapted - Complete rewrite of code generation system |
| [#1803] | PR | Kind/NotKind assertions | ✅ Merged - Added to Type domain |
| [#1805] | Issue | Generic `IsOfType[T]()` without dummy value | ✅ Implemented - IsOfTypeT and IsNotOfTypeT in Type domain |
| [#1813] | Issue | Panic with unexported fields | ✅ Fixed via #1828 in internalized spew |
| [#1816] | Issue | Fix panic on unexported struct key in map | ✅ Fixed in internalized go-spew |
| [#1818] | PR | Fix panic on invalid regex in Regexp/NotRegexp | ✅ Merged - Added graceful error handling |
| [#1822] | Issue | Deterministic map ordering in diffs | ✅ Fixed in internalized go-spew |
| [#1825] | PR | Fix panic using EqualValues with incomparable types | ✅ Merged - Enhanced type safety in EqualValues |
| [#1826] | Issue | Type safety with spew (meta-issue) | ✅ Addressed through comprehensive fuzzing and fixes |
| [#1828] | PR | Fixed panic with unexported fields in maps | ✅ Merged into internalized go-spew |
| [#1829] | Issue | Fix time.Time rendering in diffs | ✅ Fixed in internalized go-spew |
| [#1848] | PR | Subset (garbled error message) | ✅ Adapted |
| [#1839] | PR | Number equality with symmetric role | ✅ Adapted  |
| [#1840] | Issue | JSON presence check without exact values | ✅ Adapted  |
| [#1859] | Issue | Channel assertions | ✅ Adapted |
| [#1860] | Issue (PR [#1861]) | `ErrorAsType[E]` for Go 1.26+ | ✅ Adapted - implemented as `ErrorAsType` / `NotErrorAsType` with a typed `*E` target and a `bool` return (not the upstream `(E, bool)` shape), guarded by `//go:build go1.26`. First user of the codegen go-version guard. |
| [#1915] | Issue | Stack overflow on recursive walk | ✅ Fixed (detected and fixed independently) |
| [#1874], [#1875] | PR | Quote string values in empty assertion failures | ✅ Adapted - `Empty`/`NotEmpty` render a string value with `%q`, so whitespace and the empty string stay visible. `NotEmpty` also gained the truncation every other failure message has. |
| [#1898] | PR | Include the map key in `InDeltaMapValues` error message | ✅ Adapted - the per-key call carries `at key <k>`, alongside the caller's own message. |
| [#1899], [#1931] | PR | Pass the custom message through `InEpsilonSlice` | ✅ Adapted - the index context no longer replaces the caller's message; both are joined. |
| [#1908] | PR | `Contains` is not rune-safe on Unicode strings | ✅ Adapted - `Contains(t, "héllo", 'é')` compared against the literal `"<int32 Value>"`. Dispatch is now on the element kind (string, rune, byte, defined string type). The invalid-UTF-8 half of the upstream report is deliberately left as byte semantics. |
| [#1940], [#1942] | Issue/PR | `ErrorNotContains` assertion | ✅ Adapted - implemented as `ErrorNotContains` in the error domain, the opposite of `ErrorContains`: a nil error fails, and so does an error whose message contains the substring. |
| [#1955], [#1956] | Issue/PR | `Empty` on a pointer to an interface | ✅ Fixed - `Empty(&x)` now agrees with `Empty(x)` when `x` is an interface. Before, `Empty` failed and `NotEmpty` passed on any pointer to a non-nil interface. |
| [#1970], [#1971], [#1986] | Issue/PR | `Eventually` and `Never` panic on a nil condition or a non-positive tick | ✅ Adapted - `Eventually`, `Never`, `Consistently` and `EventuallyWith` fail before polling, with "condition must not be nil" or "tick must be positive". A nil condition did not panic here, but `Eventually` failed only after the full timeout. |
| [#1999] | PR | Data race in the `EventuallyWithT` doc example | ✅ Adapted - the usage snippet of `EventuallyWith` shares its state with an `atomic.Bool`. |
| [#1652] | Issue | `Eventually` can fail having never run the condition | ✅ Fixed - all async assertions run the condition at least once, even if the timeout expires before the first check. When a check succeeds after the deadline, `Eventually` still fails, with a message that explains it. |
| [#2004] | PR | Sort array map keys obtained from unexported fields | ✅ Adapted - no panic here since #1828, but the order was random. Arrays are compared element by element. Struct, interface and pointer keys from unexported fields did panic: fixed as well. |
| [#2016] | PR | False changes to map entries in equality diffs | ✅ Adapted - extended to slices and arrays. Every entry ends with a comma, so adding one no longer marks the previous last entry as changed. |
| [#2026], [#2027] | Issue/PR | spew panics at init under TinyGo | ✅ Adapted - the `tinygo` build tag selects the implementation without `unsafe`. CI runs it with `-tags safe` and `-tags tinygo`, not with the TinyGo compiler. |
| [#1963] | PR | Panic when comparing mismatched types in `Greater` and `Less` | ✅ Adapted - `Greater`, `GreaterOrEqual`, `Less` and `LessOrEqual` fail and name both types. |
| [#1976], [#1982] | PR | Panic on maps with different key types | ✅ Adapted - `Subset`, `NotSubset` and `InDeltaMapValues` treat a key of another type as missing. The keys of a `map[any]V` are compared by their dynamic type. |
| [#1977] | PR | `NotElementsMatch` garbles the custom message | ✅ Adapted - also fixed in `NotElementsMatchT`, `SliceEqualT`, `SliceNotEqualT`, `MapEqualT` and `MapNotEqualT`. |
| [#1998] | PR | `ElementsMatch` takes a zero-filled array for an empty list | ✅ Adapted - `ElementsMatch` and `NotElementsMatch` check the length, so `[2]int{}` no longer matches `[]int{}`. Unlike upstream, `nil` still matches `nil` and an empty list. |
| [#2030] | PR | Print non-string values with `%#v` instead of `%q` | ✅ Adapted - `Subset`, `NotSubset`, `ElementsMatch`, `NotElementsMatch` and `InDeltaMapValues` print the integer 42 as `42`, not `'*'`. |
| [#1287], [#1995], [#2024] | PR | Show the values behind pointers to scalars | ✅ Adapted - the diff shows the values, e.g. `-(*int)(5)` and `+(*int)(10)`. It is omitted when there is no difference to show. |
| [#1946], [#1968] | PR | Cyclic values in `EqualExportedValues` | ✅ Adapted - cyclic pointers are compared by their exported fields. Slices and maps that contain themselves still fail with an error. |
| [#1972] | PR | `EqualExportedValues` ignores nil map values | ✅ Adapted - `{"a": nil}` no longer equals `{}`. |
| [#1994] | PR | Print unsigned integers in decimal when types differ | ✅ Adapted - `uint(1701)` instead of `uint(0x6a5)`. |
| [#1959], [#1997] | PR | Accept all 2xx and 3xx status codes | ✅ Adapted - `HTTPSuccess` accepts 200 to 299, `HTTPRedirect` accepts 300 to 399. |
| [#1988], [#2031] | PR | Keep the query of the URL in HTTP assertions | ✅ Adapted - all HTTP assertions add the values to the existing query. Failures show the URL of the request. |
| [#2011] | PR | `HTTPBodyContains` passes when the request cannot be built | ✅ Adapted - `HTTPBodyContains` and `HTTPBodyNotContains` fail with the error. |
| [#2010] | PR | `PanicsWithValue` panics on slices and maps | ✅ Adapted - values that `==` cannot compare are compared like `Equal` does. Pointers and errors are still compared by identity. |
| [#1978] | PR | `WithinDuration` passes on differences above 292 years | ✅ Adapted - the times are compared directly, because `time.Time.Sub` caps the difference. A negative delta has its own message. |
| [#2002] | PR | Keep the message of `InEpsilonSlice` without formatting it eagerly | ✅ Adapted - the message is kept when types or lengths differ, and formatted only on failure. Also applies to `InDeltaMapValues`. |
| [#2036] | PR | `NoFileExists` and `NoDirExists` pass on any error | ✅ Adapted - `FileNotExists` and `DirNotExists` fail when the path cannot be checked, for instance when a permission is denied. Unlike upstream, they still pass when a parent of the path is a regular file. |
| [#2040] | PR | `EqualValues` converts integers to strings | ✅ Adapted - `EqualValues(97, "a")` fails, like `EqualValues("a", 97)`. |
| [#1215] | Issue | Use `String()` in failure messages | ✅ Adapted (forward only) - opt-in with `WithStringer`. |
| [#1353] | PR | `PanicsWithErrorIs` assertion | ✅ Adapted - uses `errors.Is`. `PanicsWithError` still compares the text of the error. |
| [#1654] | Issue | `Never` passes when no check completes before the timeout | ✅ Fixed - `Never` and `Consistently` fail with their own message. |
| [#1759] | Issue | Document that `Zero` ignores the `IsZero` method | ✅ Documented - see [Choosing an Equality Assertion](./EQUALITY.md). |
| [#1960] | PR | Show a diff when `ElementsMatch` has one unmatched pair of structs | ✅ Adapted - also for maps, slices and arrays, and in `ElementsMatchT`. |
| [#1969] | PR | Compare JSON numbers without rounding | ✅ Adapted (forward only) - opt-in with `WithJSONNumber`. `JSONEq` still rounds by default, `JSONEqOrdered` never does. |
| [#2005] | PR | Upgrade to `go.yaml.in/yaml/v4` | ✅ Adapted - in the optional `enable/yaml` module, with support for `WithYAMLDuplicateKeys`. |
| [#2028] | PR | Document custom helpers in `EventuallyWithT` | ✅ Documented - see [Helper Functions](./EXAMPLES.md#helper-functions). |
| [#2033] | PR | Document how `Equal`, `EqualValues` and `Exactly` compare types | ✅ Documented - see [Choosing an Equality Assertion](./EQUALITY.md). |
| [#1878] | Issue    | diff hunk size | ✅ Implemented (forward only) - parameterized hunk size is an API challenge |

[#994]: https://github.com/stretchr/testify/pull/994
[#1215]: https://github.com/stretchr/testify/issues/1215
[#1353]: https://github.com/stretchr/testify/pull/1353
[#1654]: https://github.com/stretchr/testify/issues/1654
[#1759]: https://github.com/stretchr/testify/issues/1759
[#1960]: https://github.com/stretchr/testify/pull/1960
[#1969]: https://github.com/stretchr/testify/pull/1969
[#2005]: https://github.com/stretchr/testify/pull/2005
[#2028]: https://github.com/stretchr/testify/pull/2028
[#2033]: https://github.com/stretchr/testify/pull/2033
[#1232]: https://github.com/stretchr/testify/pull/1232
[#1356]: https://github.com/stretchr/testify/pull/1356
[#1467]: https://github.com/stretchr/testify/pull/1467
[#1480]: https://github.com/stretchr/testify/pull/1480
[#1576]: https://github.com/stretchr/testify/pull/1576
[#1601]: https://github.com/stretchr/testify/issues/1601
[#1772]: https://github.com/stretchr/testify/pull/1772
[#1797]: https://github.com/stretchr/testify/pull/1797
[#1816]: https://github.com/stretchr/testify/issues/1816
[#1826]: https://github.com/stretchr/testify/issues/1826
[#1087]: https://github.com/stretchr/testify/issues/1087
[#1606]: https://github.com/stretchr/testify/pull/1606
[#1839]: https://github.com/stretchr/testify/pull/1839
[#1840]: https://github.com/stretchr/testify/issues/1840
[#1848]: https://github.com/stretchr/testify/pull/1848
[#1859]: https://github.com/stretchr/testify/pull/1859
[#1915]: https://github.com/stretchr/testify/issues/1915
[#1874]: https://github.com/stretchr/testify/pull/1874
[#1875]: https://github.com/stretchr/testify/pull/1875
[#1878]: https://github.com/stretchr/testify/pull/1878
[#1898]: https://github.com/stretchr/testify/pull/1898
[#1899]: https://github.com/stretchr/testify/pull/1899
[#1908]: https://github.com/stretchr/testify/pull/1908
[#1931]: https://github.com/stretchr/testify/pull/1931
[#1937]: https://github.com/stretchr/testify/pull/1937
[#1940]: https://github.com/stretchr/testify/pull/1940
[#1942]: https://github.com/stretchr/testify/pull/1942
[#1946]: https://github.com/stretchr/testify/pull/1946
[#1955]: https://github.com/stretchr/testify/issues/1955
[#1956]: https://github.com/stretchr/testify/pull/1956
[#1652]: https://github.com/stretchr/testify/issues/1652
[#1959]: https://github.com/stretchr/testify/pull/1959
[#1963]: https://github.com/stretchr/testify/pull/1963
[#1968]: https://github.com/stretchr/testify/pull/1968
[#1970]: https://github.com/stretchr/testify/issues/1970
[#1971]: https://github.com/stretchr/testify/pull/1971
[#1972]: https://github.com/stretchr/testify/pull/1972
[#1976]: https://github.com/stretchr/testify/pull/1976
[#1977]: https://github.com/stretchr/testify/pull/1977
[#1978]: https://github.com/stretchr/testify/pull/1978
[#1982]: https://github.com/stretchr/testify/pull/1982
[#1986]: https://github.com/stretchr/testify/pull/1986
[#1988]: https://github.com/stretchr/testify/pull/1988
[#1994]: https://github.com/stretchr/testify/pull/1994
[#1995]: https://github.com/stretchr/testify/pull/1995
[#1997]: https://github.com/stretchr/testify/pull/1997
[#1998]: https://github.com/stretchr/testify/pull/1998
[#1999]: https://github.com/stretchr/testify/pull/1999
[#2002]: https://github.com/stretchr/testify/pull/2002
[#2004]: https://github.com/stretchr/testify/pull/2004
[#2010]: https://github.com/stretchr/testify/pull/2010
[#2011]: https://github.com/stretchr/testify/pull/2011
[#2016]: https://github.com/stretchr/testify/pull/2016
[#2024]: https://github.com/stretchr/testify/pull/2024
[#2026]: https://github.com/stretchr/testify/issues/2026
[#2027]: https://github.com/stretchr/testify/pull/2027
[#2031]: https://github.com/stretchr/testify/pull/2031
[#2036]: https://github.com/stretchr/testify/pull/2036
[#2040]: https://github.com/stretchr/testify/pull/2040

### Superseded by Our Implementation

| Reference | Type | Summary | Why Superseded |
|-----------|------|---------|----------------|
| [#1801] | Issue | `Len` error printing large collections | Duplicate issue upstream. This is fixed by generalized truncation |
| [#1845] | PR | Fix Eventually/Never regression | Superseded by context-based pollCondition implementation (we don't have this bug) |
| [#1819] | PR | Handle unexpected exits in Eventually | Implemented in v2.4 via per-tick goroutine wrap — a `runtime.Goexit` in the condition only aborts the current tick |
| [#1824] | PR | Spew testing improvements | Superseded by property-based fuzzing with random type generator |
| [#1830] | PR | `CollectT.Halt()` for stopping tests | Implemented in v2.4 as `CollectT.Cancel()` — see [CHANGES](./CHANGES.md) |
| [#1937] | PR | `ErrorAsType` (go1.27) | Superseded by our implementation |


### Under Consideration (Monitoring)

| Reference | Type | Summary | Status |
|-----------|------|---------|--------|
| [#1576] | Issue/PR | `EqualValues` assertion | 🔍 Monitoring [#1863]- Wrong equality when comparing float32 and float64|
| [#1563] | PR | Declare the `*AssertionFunc` types as aliases | 🔍 Monitoring - merged upstream. Ours are defined types |
| [#1910] | PR | Continuous fuzzing with OSS-Fuzz | 🔍 Monitoring - our CI already runs fuzz tests |
| [#1928] | PR | Compare nested slices in any order | 🔍 Monitoring - closed upstream |
| [#1929] | PR | `Comparer` interface to customize `Equal` | 🔍 Monitoring - closed upstream |
| [#1930] | PR | Make `file:line` a link in more IDEs | 🔍 Monitoring - adds a space before the file name in error traces |
| [#2034] | PR | `NotNil` fails on types that cannot be nil | 🔍 Monitoring - `NotNil(t, 42)` passes. The change would make passing tests fail |
| [#2042] | PR | Format the messages of `Greater` and `Less` only on failure | 🔍 Monitoring - performance only. `GreaterT` and `LessT` don't have this cost |
| [#2044], [#2056] | PR | Faster `ElementsMatch` on large lists | 🔍 Monitoring - performance only. `ElementsMatchT` is already faster |
| [#2049] | PR | Compare scalars without reflection in `Equal` | 🔍 Monitoring - performance only. `EqualT` doesn't use reflection |
| [#2050] | PR | Fewer allocations in `CallerInfo` | 🔍 Monitoring - performance of failing assertions only |
| [#2053] | PR | Show the diff before the values in `Equal` | 🔍 Monitoring - would change the message of every failure |

[#1563]: https://github.com/stretchr/testify/pull/1563
[#1910]: https://github.com/stretchr/testify/pull/1910
[#1928]: https://github.com/stretchr/testify/pull/1928
[#1929]: https://github.com/stretchr/testify/pull/1929
[#1930]: https://github.com/stretchr/testify/pull/1930
[#2034]: https://github.com/stretchr/testify/pull/2034
[#2042]: https://github.com/stretchr/testify/pull/2042
[#2044]: https://github.com/stretchr/testify/pull/2044
[#2049]: https://github.com/stretchr/testify/pull/2049
[#2050]: https://github.com/stretchr/testify/pull/2050
[#2053]: https://github.com/stretchr/testify/pull/2053
[#2056]: https://github.com/stretchr/testify/pull/2056

### Informational (Not Implemented)

| Reference | Type | Summary | Outcome |
|-----------|------|---------|---------|
| [#1147] | Issue | General discussion about generics adoption | ℹ️ Marked "Not Planned" upstream - We implemented our own generics approach ({{% siteparam "metrics.generics" %}} functions) |
| [#1308] | PR | Comprehensive refactor with generic type parameters | ℹ️ Draft for v2.0.0 upstream - We took a different approach with the same objective |
| [#1373] | PR | Compare `time.Time` fields in `EqualExportedValues` | ⛔ **Won't do** - Closed upstream. An exception for `time.Time` raises the question of every other type without exported fields, such as `big.Int` or `netip.Addr`. See [Choosing an Equality Assertion](./EQUALITY.md#equalexportedvalues-and-types-without-exported-fields). |
| [#1591], [#1601] | PR + Issue | `NoFieldIsZero` recursive zero-value assertion | ⛔ **Won't do** - Considered and prototyped (2026-04-26). Same conclusion as upstream maintainers: semantics is too ambiguous (map keys, []byte, pointer targets, unexported fields, cycles, time.Time-style smart-zero types) and overlaps too heavily with [Equal](...) for legitimate use cases. Each pitfall fix adds a knob; full version is a struct validator, not an assertion. |
| [#1934] | PR | Compare equivalent YAML numbers | ⛔ **Won't do** - Closed upstream. An integer and a float, such as `1` and `1.0`, are different values. |
| [#1945] | PR | `Must` helper | ⛔ **Won't do** - Prototyped (2026-09-07). After a failure, `assert.Must` would return a zero value and the test would continue with it, so only `require` could offer it. The gain is too small to justify this asymmetry. |
| [#1989] | PR | Compare the targets of two `atomic.Pointer` in `Equal` | ⛔ **Won't do** - A special case for a single type of the standard library. |
| [#1862] | Issue | `CollectT` redesign / `testing.TB` interop | ⛔ **Won't do (for now)** - Studied in depth (2026-04-17). All four design options (interface widening, embedding `*testing.T`, opt-in `CollectTB` wrapper, `CollectT`-as-interface) carry visible costs; Go's `testing.TB.private()` blocks any clean proxy. Workaround for affected users is a 3-line per-helper adapter. Revisit if traction warrants the breaking churn. |

[#1373]: https://github.com/stretchr/testify/pull/1373
[#1934]: https://github.com/stretchr/testify/pull/1934
[#1945]: https://github.com/stretchr/testify/pull/1945
[#1989]: https://github.com/stretchr/testify/pull/1989
[#1147]: https://github.com/stretchr/testify/issues/1147
[#1308]: https://github.com/stretchr/testify/pull/1308
[#1591]: https://github.com/stretchr/testify/pull/1591
[#1801]: https://github.com/stretchr/testify/pull/1801
[#1819]: https://github.com/stretchr/testify/pull/1819
[#1845]: https://github.com/stretchr/testify/pull/1845
[#1860]: https://github.com/stretchr/testify/pull/1860
[#1861]: https://github.com/stretchr/testify/pull/1861
[#1862]: https://github.com/stretchr/testify/pull/1862
[#1863]: https://github.com/stretchr/testify/pull/1863
[#2030]: https://github.com/stretchr/testify/pull/2030

### Checked, Not Affected

We checked these against our code, and found nothing to fix.

| Reference | Type | Summary | Our Behavior |
|-----------|------|---------|--------------|
| [#810] | Issue | `HTTPSuccess` sends a nil body | `HTTPSuccess` sends `http.NoBody` |
| [#1776] | Issue | `require` examples call functions that return no value | The signature tables of our API pages had a similar defect, already fixed |
| [#1832] | Issue | `New` is not documented | `New` is documented, with its options |
| [#1892] | Issue | Retract the module `github.com/stretchrcom/testify` | We don't use this path |
| [#1893], [#1919] | PR | Document goroutines and `FailNow` in `EventuallyWithT` | `EventuallyWith` documents both |
| [#1925] | PR | Lines above 64 KiB hide the failure message | Long values are truncated, and the message is shown |
| [#1961], [#2000] | PR | `InDeltaSlice` ignores a length mismatch | `InDeltaSlice` fails and shows both lengths |
| [#1962] | PR | `Positive` and `Negative` on nil | Both fail without a panic |
| [#1967] | PR | `InDelta` accepts a NaN delta | `InDelta` and `InDeltaT` reject NaN |
| [#1973], [#2021] | PR | `Empty` on a pointer to an interface | Fixed with [#1955] |
| [#1974] | PR | `Regexp` panics on a typed nil | `Regexp` and `NotRegexp` fail with "regexp must not be nil" |
| [#1975] | PR | `EqualValues` wraps negative integers | `int64(-1)` differs from `uint64(math.MaxUint64)` |
| [#1980] | PR | Nil condition in `Eventually` and `Never` | Fixed with [#1970] |
| [#1987] | PR | Order assertions on a nil collection | They fail with "object &lt;nil&gt; is not an ordered collection" |
| [#2008] | PR | Format of the generated examples | Our format variants carry no usage example |
| [#2013] | PR | Repeated words in the comments of spew | Our comments don't repeat them |
| [#2032] | PR | Nil interfaces in `EqualExportedValues` | Nil interfaces compare correctly |
| [#2037], [#2038] | Issue/PR | `Contains` finds 42 in `"<int Value>"` | Fixed with [#1908] |
| [#2045], [#2046], [#2047] | Issue/PR | `IsIncreasing` panics on nil | Same as [#1987] |
| [#2051] | PR | HTTP assertions fail twice when the request cannot be built | They fail once, with the error |
| [#2054] | PR | `NotSame` returns true on values that are not pointers | `NotSame` returns false |
| [#2055] | PR | `Greater` and `Less` panic on incompatible types | Fixed with [#1963] |

[#810]: https://github.com/stretchr/testify/issues/810
[#1776]: https://github.com/stretchr/testify/issues/1776
[#1832]: https://github.com/stretchr/testify/issues/1832
[#1892]: https://github.com/stretchr/testify/issues/1892
[#1893]: https://github.com/stretchr/testify/pull/1893
[#1919]: https://github.com/stretchr/testify/pull/1919
[#1925]: https://github.com/stretchr/testify/pull/1925
[#1961]: https://github.com/stretchr/testify/pull/1961
[#1962]: https://github.com/stretchr/testify/pull/1962
[#1967]: https://github.com/stretchr/testify/pull/1967
[#1973]: https://github.com/stretchr/testify/pull/1973
[#1974]: https://github.com/stretchr/testify/pull/1974
[#1975]: https://github.com/stretchr/testify/pull/1975
[#1980]: https://github.com/stretchr/testify/pull/1980
[#1987]: https://github.com/stretchr/testify/pull/1987
[#2000]: https://github.com/stretchr/testify/pull/2000
[#2008]: https://github.com/stretchr/testify/pull/2008
[#2013]: https://github.com/stretchr/testify/pull/2013
[#2021]: https://github.com/stretchr/testify/pull/2021
[#2032]: https://github.com/stretchr/testify/pull/2032
[#2037]: https://github.com/stretchr/testify/issues/2037
[#2038]: https://github.com/stretchr/testify/pull/2038
[#2045]: https://github.com/stretchr/testify/issues/2045
[#2046]: https://github.com/stretchr/testify/pull/2046
[#2047]: https://github.com/stretchr/testify/pull/2047
[#2051]: https://github.com/stretchr/testify/pull/2051
[#2054]: https://github.com/stretchr/testify/pull/2054
[#2055]: https://github.com/stretchr/testify/pull/2055

### Summary Statistics

| Category | Count |
|----------|-------|
| **Implemented/Merged** | 68 |
| **Superseded** | 6 |
| **Monitoring** | 12 |
| **Informational** | 8 |
| **Not Affected** | 22 |
| **Total Processed** | 116 |

**Note**: This fork maintains an active relationship with upstream, regularly reviewing new PRs and issues. The quarterly review process ensures we stay informed about upstream developments while maintaining our architectural independence.

---

## See Also

- [Changes from v1](./CHANGES.md) - Complete list of all implemented changes and new features
- [Roadmap](../project/maintainers/ROADMAP.md) - Future plans and development priorities
- [Architecture](../project/maintainers/ARCHITECTURE.md) - Technical architecture and design decisions
- [Original Project](../project/maintainers/ORIGINAL.md) - History and acknowledgments

---
