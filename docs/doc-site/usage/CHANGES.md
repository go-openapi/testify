---
title: "Changes from v1"
description: "All changes from testify/v1"
weight: 15
---

## Summary

**Key Changes:**
- ✅ **Zero Dependencies**: Completely self-contained
- ✅ **New functions**: 61 additional assertions (44 generic + 17 reflection-based)
- ✅ **Performance**: ~10x for generic variants (from 1.2x to 81x, your mileage may vary)
- ✅ **Breaking changes**: Requires go1.25, removed suites, mocks, http tooling, and deprecated functions. YAMLEq becomes optional (panics by default).

---

**Testify v2 represents a comprehensive modernization**

- ✅ **Type Safety**: generic assertions catch errors at compile time
- ✅ **Documentation**: compelling documentation site to search the API by use-case domain
- ✅ **Maintainability**: 100% code generation from single source
- ✅ **Quality**: 96% test coverage, use unified test scenarios, extensive fuzzing & benchmarking

This fork maintains compatibility where possible while making bold improvements in architecture, safety, and performance.

The original philosophy of `testify` is preserved, and the new API is 90% compatible.

**Fork Information:**
- **Upstream repository**: [github.com/stretchr/testify](https://github.com/stretchr/testify)
- **Fork date**: 2025-01-09
- **Fork commit**: `feb1324bc3d000fed7b21dfe20bec72ecca27502`

See also a quick [migration guide](./MIGRATION.md).

## Cross-Domain Changes

{{% tabs %}}
{{% tab title="Additions" color=green %}}
### Major Additions

#### Usage

| Change | Origin | Description |
|--------|--------|-------------|
| **Generic assertions** | Multiple upstream proposals | Added {{% siteparam "metrics.generics" %}} type-safe assertion functions with `T` suffix across {{% siteparam "metrics.domains" %}} domains |
| **Zero dependencies** | Design goal | Internalized go-spew and difflib; removed all external dependencies |
| **Optional YAML support** | Design goal | YAML assertions are now enabled via opt-in `enable/yaml` module |
| **Colorized output** | [#1467], [#1480], [#1232], [#994] | Optional colorization via `enable/color` module with themes |
| **Enhanced diff output** | [#1829] | Improved time.Time rendering, deterministic map ordering |
| **Tunable diff context** | [#1878] | `assert.New(t, assert.WithHunkSize(n))` widens the unchanged context shown around each change |
| **Alternative YAML library** | Design goal | `enable/go-yaml` replaces `enable/yaml`, and compares documents without decoding them |
| **Values shown with `String()`** | [#1215] | `assert.New(t, assert.WithStringer(true))` uses `fmt.Stringer` in the messages of the Equal family |
| **JSON options** | [#1969] | `WithJSONNumber` compares all the digits of numbers, `WithJSONDuplicateKeys` accepts or rejects repeated keys |
| **YAML options** | Design goal | `WithYAML11`, `WithYAMLDuplicateKeys` and `WithYAMLMergeKeys` change how documents are read (requires `enable/go-yaml`) |

[#1829]: https://github.com/stretchr/testify/issues/1829
[#1878]: https://github.com/stretchr/testify/pull/1878
[#1215]: https://github.com/stretchr/testify/issues/1215
[#1969]: https://github.com/stretchr/testify/pull/1969

#### Maintainability

| Change | Origin | Description |
|--------|--------|-------------|
| **Code generation** | Design goal | 100% generated assert/require packages from {{% siteparam "metrics.functions" %}} core functions (see [API metrics](../api/metrics.md)) |
| **Code modernization** | Design goal | Relinted, refactored and modernized the code base, including internalized difflib and go-spew|
| **Refactored tests** | Design goal | Full refactoring of tests on assertion functions, with unified test scenarios for reflection-based/generic assertions |

[#1232]: https://github.com/stretchr/testify/pull/1232
[#1467]: https://github.com/stretchr/testify/pull/1467
[#1480]: https://github.com/stretchr/testify/pull/1480
[#1829]: https://github.com/stretchr/testify/issues/1829
[#994]: https://github.com/stretchr/testify/pull/994
{{% /tab %}}
{{% tab title="Removals" style=warning %}}

### Major Removals (Breaking Changes)

| Removed | Reason |
|---------|--------|
| **Suite package** | Complex interactions with dependencies; might re-introduce this feature later  |
| **Mock package** | Use specialized [mockery](https://github.com/vektra/mockery) tool instead |
| **HTTP package** | Simplified focus; may be reintroduced later |
| **Deprecated functions** | Clean slate for v2 |
| **Renaming** | `NoDirExists` renamed into `DirNotExists`. `NoFileExists` renamed into `FileNotExists`|

### Infrastructure Improvements

| Change | Description |
|--------|-------------|
| **Internalized dependencies** | go-spew and difflib internalized with modernized code |
| **Module structure** | Clean separation: core (zero deps), enable modules (optional) |
| **Documentation site** | Hugo-based site with domain-organized API reference |
| **Fuzz testing** | Fuzz test on spew.Sdump based on random data structures generation |
| **Comprehensive benchmarks** | 37 benchmarks comparing generic vs reflection performance |
| **Advanced CI** | Reuse go-openapi workflows with tests and coverage reporting, fuzz testing, release automation |
{{% /tab %}}
{{% /tabs %}}



## Bug Fixes and Safety Improvements

{{% tabs %}}
{{% tab title="Bug fixes" color=green %}}

### Critical Fixes reported upstream

| Issue/PR | Domain | Description |
|----------|--------|-------------|
| [#1223] | Display | Display uint values in decimal instead of hex |
| [#1611] | Condition | Fixed goroutine leak in Eventually/Never |
| [#1813] | Internal (spew) | Fixed panic with unexported fields (via #1828) |
| [#1818] | String | Fixed panic on invalid regex in Regexp/NotRegexp |
| [#1822] | Internal (spew) | Deterministic map ordering in diffs |
| [#1825] | Equality | Fixed panic when using EqualValues with incomparable types |
| [#1828] | Internal (spew) | Fixed panic with unexported fields in maps |

[#1223]: https://github.com/stretchr/testify/pull/1223
[#1611]: https://github.com/stretchr/testify/issues/1611
[#1813]: https://github.com/stretchr/testify/issues/1813
[#1818]: https://github.com/stretchr/testify/pull/1818
[#1822]: https://github.com/stretchr/testify/issues/1822
[#1825]: https://github.com/stretchr/testify/pull/1825
[#1828]: https://github.com/stretchr/testify/pull/1828
{{% /tab %}}
{{% tab title="Safety Improvements" color=blue %}}

### Comprehensive Spew Testing

- Added property-based fuzzing for go-spew with random type generator
- Fixed circular reference edge cases (pointer wrapped in interface, circular map reference)
- Supersedes upstream [#1824]

[#1824]: https://github.com/stretchr/testify/pull/1824

### Reflection Safety

- More defensive guards re-reflect panic risk in `EqualExportedValues`
- Fixed 50 unchecked type assertions across test codebase
- Zero linting issues with `forcetypeassert` linter
{{% /tab %}}
{{% /tabs %}}

## Changes by Domain
### Boolean

{{< details summary="Generics" >}}

#### New Generic Functions (2)

| Function | Type | Origin | Description |
|----------|------|--------|-------------|
| `TrueT[B ~bool]` | Generic | Generics initiative | Type-safe boolean true assertion |
| `FalseT[B ~bool]` | Generic | Generics initiative | Type-safe boolean false assertion |

{{< /details >}}

**Behavior changes**: None

### Collection

{{< details summary="Generics" >}}

#### New Generic Functions (12)

| Function | Type Parameters | Description |
|----------|-----------------|-------------|
| `StringContainsT[S Text]` | String or []byte | Type-safe string/bytes contains check |
| `StringNotContainsT[S Text]` | String or []byte | Type-safe string/bytes not-contains check |
| `SliceContainsT[E comparable]` | Comparable element | Type-safe slice membership check |
| `SliceNotContainsT[E comparable]` | Comparable element | Type-safe slice non-membership check |
| `MapContainsT[K comparable, V any]` | Key type | Type-safe map key check |
| `MapNotContainsT[K comparable, V any]` | Key type | Type-safe map key absence check |
| `SeqContainsT[E comparable]` | Iterator element | Type-safe iterator membership check (Go 1.23+) |
| `SeqNotContainsT[E comparable]` | Iterator element | Type-safe iterator non-membership check (Go 1.23+) |
| `ElementsMatchT[E comparable]` | Slice element | Type-safe slice equality (any order) |
| `NotElementsMatchT[E comparable]` | Slice element | Type-safe slice inequality |
| `SliceSubsetT[E comparable]` | Slice element | Type-safe subset relationship check |
| `SliceNotSubsetT[E comparable]` | Slice element | Type-safe non-subset check |

**Origin**: Generic initiative + [#1685] (partial - SeqContains variants only)

**Performance**: 16-81x faster than reflection-based variants (see [benchmarks](../project/maintainers/BENCHMARKS.md))

[#1685]: https://github.com/stretchr/testify/pull/1685
{{< /details >}}


**Behavior changes**: None

### Comparison

{{< details summary="Generics" >}}

#### New Generic Functions (6)

| Function | Type Parameters | Description |
|----------|-----------------|-------------|
| `GreaterT[V Ordered]` | extended Ordered type[^1] | Type-safe greater-than comparison |
| `GreaterOrEqualT[V Ordered]` | Ordered type | Type-safe >= comparison |
| `LessT[V Ordered]` | Ordered type | Type-safe less-than comparison |
| `LessOrEqualT[V Ordered]` | Ordered type | Type-safe <= comparison |
| `PositiveT[V Ordered]` | Ordered type | Type-safe positive value check (> 0) |
| `NegativeT[V Ordered]` | Ordered type | Type-safe negative value check (< 0) |

[^1]: Ordered is defined as the union of standard go ordered types, plus `[]byte` and `time.Time`.

**Origin**: Generics initiative

**Performance**: 10-22x faster than reflection-based variants. See [Benchmarks](../project/maintainers/BENCHMARKS.md)
{{< /details >}}

**Behavior changes**: None

### Condition

#### New Functions (2)

| Function | Type Parameters | Description |
|----------|-----------------|-------------|
| `Consistently[C Conditioner]` | `func() bool` or `func(context.Context) error` | async assertion to express "always true" (adapted proposal [#1606], [#1087]) |
| `(*CollectT).Cancel` | — | explicit escape hatch to abort an `EventuallyWith` assertion immediately (adapted proposal [#1830]) |

#### New Types — synctest opt-in (4)

| Type | Underlying | Purpose |
|------|------------|---------|
| `WithSynctest` | `func() bool` | Opt-in wrapper for `Eventually`, `Never`, `Consistently` — runs the polling loop inside a [`testing/synctest`](https://pkg.go.dev/testing/synctest) bubble with a fake clock |
| `WithSynctestContext` | `func(context.Context) error` | Same as above, for the context/error condition form (`Eventually`, `Consistently`) |
| `WithSynctestCollect` | `func(*CollectT)` | Same as above, for `EventuallyWith` |
| `WithSynctestCollectContext` | `func(context.Context, *CollectT)` | Same as above, for the `EventuallyWith` context variant |

**Benefits**: deterministic tick counts, zero real wall-clock time for long timeouts, elimination of timing-induced flakiness in test suites.

**Constraints**: requires Go 1.25+; caller must pass a concrete `*testing.T`; condition must not perform real I/O and must not be started from an external goroutine driving state change via real time. See the [`WithSynctest` godoc](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#WithSynctest) and the [Async Testing section of EXAMPLES.md](./EXAMPLES.md#deterministic-polling-with-synctest-opt-in).

[#1087]: https://github.com/stretchr/testify/issues/1087
[#1606]: https://github.com/stretchr/testify/pulls/1606

#### ⚠️ Behavior Changes

| Change | Origin | Description |
|--------|--------|-------------|
| Fixed goroutine leak | [#1611] | Consolidated `Eventually`, `Never`, and `EventuallyWith` into single `pollCondition` function |
| Context-based polling | Internal refactoring | Reimplemented with context-based approach for better resource management |
| Unified implementation | Internal refactoring | Single implementation eliminates code duplication and prevents resource leaks |
| `func(context.Context) error` conditions | extensions to the async domain | control over context allows for more complex cases to be supported |
| Type parameter | Internal refactoring | `Eventually` now accepts several signatures for its condition and uses a type parameter (non-breaking) |
| `Never[C NeverConditioner]` now generic | synctest opt-in | `Never` gained a narrow type constraint (`func() bool | WithSynctest`) to accept the synctest wrapper. Existing call sites are unaffected; only code that stores `Never` in a function value of type `func(T, func() bool, ...)` needs to specify `Never[func() bool]` (non-breaking for typical use) |
| `CollectT.FailNow` now per-tick | aligns with [stretchr/testify] semantics and [#1819] | `FailNow` aborts the current tick only; the poller retries on the next tick. This makes `require`-style assertions inside `EventuallyWith` behave naturally (was: cancel the whole assertion immediately) |
| New `CollectT.Cancel` | implements [#1830] | Explicit escape hatch to abort the whole `EventuallyWith` assertion immediately, cancelling the polling context before exiting via `runtime.Goexit` |
| Per-tick goroutine wrap | implements [#1819] | The condition function is evaluated in its own goroutine so that `runtime.Goexit` (including transitively via `require`) only aborts the current tick and not the surrounding poll loop |
| `Never` and `Consistently` need a completed check | [#1654] | They fail when no check of the condition completes before the timeout (was: pass) |
| Channels now bubble-owned | synctest opt-in | `conditionChan` and `doneChan` moved from `newConditionPoller` into `pollCondition` so that they are created inside a synctest bubble when the caller opts in. This is a correctness fix for synctest activation AND a general lifecycle cleanup (per-call, not per-struct). |

**Impact**: This fix eliminates goroutine leaks that could occur when using `Eventually` or `Never` assertions. The new implementation uses a context-based approach that properly manages resources and provides a cleaner shutdown mechanism. Callers should **NOT** assume that the call to `Eventually` or `Never` exits before the condition is evaluated.

**⚠️ Breaking behavior change for `EventuallyWith`**: Existing code that relied on `collect.FailNow()` aborting the whole assertion must switch to `collect.Cancel()`. Code that used `require.*(collect, …)` inside `EventuallyWith` expecting retry semantics now works as intended (previously it short-circuited on the first failure). See [MIGRATION](./MIGRATION.md#collectt-failnow-vs-cancel).

**Supersedes**: This implementation honors upstream proposals [#1819] (handle unexpected exits, via the per-tick goroutine wrap) and [#1830] (`CollectT.Halt`, exposed as `CollectT.Cancel`).

[stretchr/testify]: https://github.com/stretchr/testify

[#1611]: https://github.com/stretchr/testify/issues/1611
[#1654]: https://github.com/stretchr/testify/issues/1654
[#1819]: https://github.com/stretchr/testify/pull/1819
[#1830]: https://github.com/stretchr/testify/pull/1830

### Breaking Changes

| Change | Origin | Description |
|--------|--------|-------------|
| **Renaming** | Internal refactoring | `EventuallyWithT` renamed into `EventuallyWith` (conflicted with the convention adopted for generics) |
| **Removal**  | API simplification    | `Comparison` type is removed as a mere alias to `func() bool` |

### Equality

{{< details summary="Generics" >}}

#### New Generic Functions (4)

| Function | Type Parameters | Description |
|----------|-----------------|-------------|
| `EqualT[V comparable]` | Comparable type | Type-safe equality check |
| `NotEqualT[V comparable]` | Comparable type | Type-safe inequality check |
| `SameT[V comparable]` | Comparable type | Type-safe pointer identity check |
| `NotSameT[V comparable]` | Comparable type | Type-safe pointer difference check |

**Origin**: Generics initiative

**Performance**: 10-13x faster for Equal/NotEqual, 1.5-2x for Same/NotSame
{{< /details >}}

#### ⚠️ Behavior Changes

| Function | Change | Reason |
|----------|--------|--------|
| `EqualValues` | Now fails with function types (like `Equal`) | [#1825] - Consistency and safety |
| `Same`/`NotSame` | Two nil pointers of same type now correctly considered "same" | Edge case fix |

[#1825]: https://github.com/stretchr/testify/pull/1825

### Error

{{< details summary="Generics" >}}

#### New Generic Functions (2)

| Function | Type Parameters | Origin | Description |
|----------|-----------------|--------|-------------|
| `ErrorAsType[E error]` | Expected error type | [#1860] | Type-safe `ErrorAs` built on go1.26 `errors.AsType`; writes the matched error to a typed `*E` target (pass `nil` to only check) |
| `NotErrorAsType[E error]` | Expected error type | [#1860] | Negative type-safe error-type check |

**Origin**: [#1860] — adapted. We keep the `bool`-returning assertion convention and pass a typed `*E` target (the type-safe counterpart of `ErrorAs`'s untyped `any`), rather than the upstream `(E, bool)` return shape.

**Note**: these assertions are guarded by `//go:build go1.26` and are only available when building with Go 1.26 or newer. On older toolchains they are transparently absent — the library still targets go1.25 oldstable. This is the first use of the codegen's go-version guard mechanism (see [ROADMAP](../project/maintainers/ROADMAP.md)).

[#1860]: https://github.com/stretchr/testify/issues/1860

{{< /details >}}

**Behavior changes**: None

### File

| Function | Type | Origin | Description |
|----------|------|--------|-------------|
| `FileEmpty` | Reflection | New addition | Assert file exists and is empty (0 bytes) |
| `FileNotEmpty` | Reflection | New addition | Assert file exists and is not empty |

**Note**: `DirExists` was already present in upstream, `NoDirExists` renamed into `DirNotExists`. `NoFileExists` renamed into `FileNotExists`.²

**Behavior changes**: None

### HTTP

| Function | Type | Origin | Description |
|----------|------|--------|-------------|
| `URLEq` | Reflection | New addition | Assert two URLs are equivalent: compares the decoded path segments and ignores the order of query keys |

**Behavior changes**: None

### JSON

{{< details summary="Generics" >}}

#### New Generic Functions (4)

| Function | Type Parameters | Description |
|----------|-----------------|-------------|
| `JSONEqT[S Text]` | String or []byte | Type-safe JSON semantic equality |
| `JSONEqOrderedT[EDoc, ADoc RText]` | String or []byte | Type-safe JSON equality that checks the order of keys |
| `JSONMarshalAsT[EDoc Text]` | String or []byte | Type-safe JSON marshal and equality check |
| `JSONUnmarshalAsT[ADoc Text, Object any]` | String or []byte | Type-safe JSON unmarshal and equality check |

**Performance**: Comparable (JSON parsing dominates)
{{< /details >}}

{{< details summary="Reflection-based" >}}

#### New Reflection Functions (3)

| Function | Origin | Description |
|----------|--------|-------------|
| `JSONEqBytes` | [#1513] | JSON equality for byte slices |
| `JSONEqOrdered` | New | JSON equality that checks the order of keys |
| `JSONEqOrderedBytes` | New | Same as `JSONEqOrdered`, for byte slices |

[#1513]: https://github.com/stretchr/testify/pull/1513
{{< /details >}}

**Behavior changes**: None

### Number

{{< details summary="Generics" >}}

#### New Generic Functions (2)

| Function | Type Parameters | Description |
|----------|-----------------|-------------|
| `InDeltaT[V Float\|Integer]` | Numeric type | Type-safe float comparison with absolute delta |
| `InEpsilonT[V Float]` | Float type | Type-safe float comparison with relative epsilon |

**Origin**: Generics initiative

**Performance**: 1.2-1.5x faster
{{< /details >}}

#### ⚠️ Behavior Changes

- Fixed IEEE 754 edge case handling (NaN, Inf)
- Added support for zero expected value in `InEpsilon` (falls back to absolute error)
- Fixed invalid type conversion for `uintptr` in reflect-based compare

### Ordering

{{< details summary="Generics" >}}

#### New Generic Functions (6)

| Function | Type Parameters | Description |
|----------|-----------------|-------------|
| `IsIncreasingT[E Ordered]` | Ordered[^1] slice element | Type-safe strictly increasing check |
| `IsDecreasingT[E Ordered]` | Ordered slice element | Type-safe strictly decreasing check |
| `IsNonIncreasingT[E Ordered]` | Ordered slice element | Type-safe non-increasing check (allows equal) |
| `IsNonDecreasingT[E Ordered]` | Ordered slice element | Type-safe non-decreasing check (allows equal) |
| `SortedT[E cmp.Ordered]` | Ordered slice element | Type-safe sorted check (generic-only function) |
| `NotSortedT[E cmp.Ordered]` | Ordered slice element | Type-safe unsorted check (generic-only function) |

**Origin**: Generics initiative

**Performance**: 6.5-9.5x faster

**Note**: `SortedT` and `NotSortedT` are generic-only (no reflection equivalents)
{{< /details >}}

#### ⚠️ Behavior Changes

| Function | Change | Reason |
|----------|--------|--------|
| `IsNonDecreasing` | Logic corrected to match documentation | Inverted logic fixed |
| `IsNonIncreasing` | Logic corrected to match documentation | Inverted logic fixed |

### Panic

#### New Functions (1)

| Function | Origin | Description |
|----------|--------|-------------|
| `PanicsWithErrorIs` | [#1353] | the function panics with an error that matches a target with `errors.Is` |

[#1353]: https://github.com/stretchr/testify/pull/1353

#### ⚠️ Behavior Changes

Removed extraneous type declaration `PanicTestFunc` (`func()`).

### Safety

**New domain** for resource leak detection.

| Function | Type | Description |
|----------|------|-------------|
| `NoGoRoutineLeak` | Reflection | Assert that no goroutines leak from a tested function |
| `NoFileDescriptorLeak` | Reflection | Assert that no file descriptors leak from a tested function (Linux, macOS) |

#### Implementation

`NoGoRoutineLeak` uses **pprof labels** instead of stack-trace heuristics (like `go.uber.org/goleak`):
- Only goroutines spawned by the tested function are checked
- Pre-existing goroutines (runtime, pools, parallel tests) are ignored automatically
- No configuration or filter lists needed
- Works safely with `t.Parallel()`

`NoFileDescriptorLeak` compares open file descriptors before and after the tested function.
Linux uses `/proc/self/fd`; macOS probes the process FD table with `fstat` and resolves vnode paths via `fcntl(F_GETPATH)`.
On other platforms the assertion skips cleanly.

See [Examples](./EXAMPLES.md#goroutine-leak-detection) for usage patterns.

### String

{{< details summary="Generics" >}}

#### New Generic Functions (2)

| Function | Type Parameters | Description |
|----------|-----------------|-------------|
| `RegexpT[S Text]` | String or []byte | Type-safe regex match check |
| `NotRegexpT[S Text]` | String or []byte | Type-safe regex non-match check |

**Origin**: Generics initiative

**Performance**: 1.2x faster (regex compilation dominates)
{{< /details >}}

#### ⚠️ Behavior Changes

| Change | Origin | Description |
|--------|--------|-------------|
| Fix panic on invalid regex | [#1818] | Handle invalid regex patterns gracefully |
| Refactored regex handling | Internal | Fixed quirks with unexpected behavior on some input types |

[#1818]: https://github.com/stretchr/testify/pull/1818

### Testing

**New functions**: None

**Behavior changes**: None

### Time

**New functions**: None

#### ⚠️ Behavior Changes

| Change | Origin | Description |
|--------|--------|-------------|
| Fix time.Time rendering in diffs | [#1829] | Improved time display in failure messages |

[1829]: https://github.com/stretchr/testify/issues/1829

### Type

{{< details summary="Generics" >}}

#### New Generic Functions (2)

| Function | Type Parameters | Description |
|----------|-----------------|-------------|
| `IsOfTypeT[EType any]` | Expected type | Type assertion without dummy value |
| `IsNotOfTypeT[EType any]` | Expected type | Negative type assertion without dummy value |

**Origin**: [#1805]
**Performance**: 9-11x faster

[#1805]: https://github.com/stretchr/testify/issues/1805

{{< /details >}}

{{< details summary="Reflection-based" >}}
#### New Reflection Functions (2)

| Function | Origin | Description |
|----------|--------|-------------|
| `Kind` | [#1803] | Assert value is of specific reflect.Kind |
| `NotKind` | [#1803] | Assert value is not of specific reflect.Kind |

[#1803]: https://github.com/stretchr/testify/pull/1803
{{< /details >}}

**Behavior changes**: None

### YAML

{{< details summary="Generics" >}}

#### New Generic Functions (4)

| Function | Type Parameters | Description |
|----------|-----------------|-------------|
| `YAMLEqT[S Text]` | String or []byte | Type-safe YAML semantic equality |
| `YAMLEqOrderedT[EDoc, ADoc RText]` | String or []byte | Type-safe YAML equality that checks the order of keys (requires `enable/go-yaml`) |
| `YAMLMarshalAsT[EDoc Text]` | String or []byte | Type-safe YAML marshal and equality check |
| `YAMLUnmarshalAsT[ADoc Text, Object any]` | String or []byte | Type-safe YAML unmarshal and equality check |

**Performance**: Comparable (YAML parsing dominates)
{{< /details >}}

{{< details summary="Reflection-based" >}}

#### New Reflection Functions (3)

| Function | Origin | Description |
|----------|--------|-------------|
| `YAMLEqBytes` | Consistency | YAML equality for byte slices (matches JSONEqBytes) |
| `YAMLEqOrdered` | New | YAML equality that checks the order of keys (requires `enable/go-yaml`) |
| `YAMLEqOrderedBytes` | New | Same as `YAMLEqOrdered`, for byte slices |
{{< /details >}}


#### ⚠️ Behavior Changes

**Architecture change**: YAML support is now opt-in via `import _ "github.com/go-openapi/testify/enable/yaml/v2"`

**YAML library**: `enable/yaml` uses `go.yaml.in/yaml/v4` ([#2005]). It reads some valid documents that `yaml/v3` rejects, such as `[!!str]`,
and rejects some invalid ones that `yaml/v3` accepts, such as `[a]#c`.

[#2005]: https://github.com/stretchr/testify/pull/2005

## Other changes

### Performance Improvements

See [Performance Benchmarks](../project/maintainers/BENCHMARKS.md) for a detailed presentation.

#### Generic vs Reflection Performance

| Domain | Function | Speedup | Key Benefit |
|--------|----------|---------|-------------|
| Collection | ElementsMatchT | **21-81x** | Scales with collection size |
| Equality | EqualT | **10-13x** | Zero allocations |
| Comparison | GreaterT/LessT | **10-22x** | Zero allocations |
| Collection | SliceContainsT | **16x** | Zero allocations |
| Collection | SeqContainsT | **25x** | Iterator optimization |
| Ordering | IsIncreasingT | **7-9x** | Zero allocations |
| Type | IsOfTypeT | **9-11x** | No reflection overhead |

**Memory savings**: Up to 99% reduction in allocations for large collections

### Architecture Changes

These affect the way the project is maintained, but not how it is used.

#### Code Generation

All assert and require packages are 100% generated from a single source:
- **Source**: `internal/assertions/` (~6,000 LOC)
- **Generated**: ~800+ functions across assert/require packages
- **Variants**: 8 variants per assertion (assert/require x standard/format/forward/forward+format),
  4 variants for generic assertions (assert/require x standard/format)

> NOTE: generic assertions obviously can't be propagated as a "forward variant", i.e
> as a method of the `Assertion` object.

#### Module Structure

The project adopts a mono-repo structure (with the appropriate changes made in CI).

This means that the github repo exposes several independent go modules.

```
github.com/go-openapi/testify/v2           # Core (zero deps) [go.mod]
├── assert/                                # Generated package
├── require/                               # Generated package
├── internal/                              # Internalized dependencies
│   ├── spew/                              # Internalized go-spew
│   ├── difflib/                           # Internalized go-difflib
│   └── assertions/                        # Single source of truth
├── enable/                                # Modules for optional features
│   ├── yaml/                              # Optional YAML support [go.mod]
│   └── color/                             # Optional colorization [go.mod]
│
└── codegen/                               # Code and documentation generator [go.mod]
```

### Documentation

- Hugo-based documentation site
- Domain-organized API reference ({{% siteparam "metrics.domains" %}} domains)
- Comprehensive examples and tutorials
- Performance benchmarks

## Project Metrics

| Metric | Value |
|--------|-------|
| **Total functions** | {{% siteparam "metrics.functions" %}} (see [API metrics](../api/metrics.md)) |
| **Total assertions** | {{% siteparam "metrics.assertions" %}} base assertions |
| **Generic assertions** | {{% siteparam "metrics.generics" %}} |
| **Performance improvement** | 1.2x to 81x faster |
| **Dependencies** | 0 external (was 2 required) |
| **Test coverage** | 96% overall, 99% on public APIs |
| **Documentation domains** | {{% siteparam "metrics.domains" %}} logical categories |

---

## See Also

- [Migration Guide](./MIGRATION.md) - Step-by-step guide to migrating from testify v1
- [Generics Guide](./GENERICS.md) - Detailed documentation of all {{% siteparam "metrics.generics" %}} generic assertions
- [Performance Benchmarks](../project/maintainers/BENCHMARKS.md) - Comprehensive performance analysis
- [Examples](./EXAMPLES.md) - Practical usage examples showing new features
- [Tutorial](./TUTORIAL.md) - Best practices for writing tests with testify v2
- [API Reference](../api/_index.md) - Complete assertion catalog organized by domain

