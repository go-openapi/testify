---
title: "Common"
description: "Other Uncategorized Helpers"
weight: 20
domains:
  - "common"
keywords:
  - "CallerInfo"
  - "ObjectsAreEqual"
  - "ObjectsAreEqualValues"
  - "WithHunkSize"
  - "WithJSONDuplicateKeys"
  - "WithJSONNumber"
  - "WithStringer"
  - "WithYAML11"
  - "WithYAMLDuplicateKeys"
  - "WithYAMLMergeKeys"
---

Other Uncategorized Helpers

## Assertions

[![GoDoc][godoc-badge]][godoc-url]
{class="inline-badge"}

_All links point to <https://pkg.go.dev/github.com/go-openapi/testify/v2>_

This domain exposes 10 functionalities.

```tree
```

---

## Other helpers

### CallerInfo{#callerinfo}
CallerInfo returns an array of strings containing the file and line number
of each stack frame leading from the current test to the assert call that
failed.


{{< tabs >}}
  
{{% tab title="assert" style="secondary" %}}
| Signature | Usage |
|--|--|
| [`assert.CallerInfo() []string`](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#CallerInfo) | package-level function |
{{% /tab %}}
{{% tab title="require" style="secondary" %}}
| Signature | Usage |
|--|--|
| [`require.CallerInfo() []string`](https://pkg.go.dev/github.com/go-openapi/testify/v2/require#CallerInfo) | package-level function |
{{% /tab %}}

{{% tab title="internal" style="accent" icon="wrench" %}}
| Signature | Usage |
|--|--|
| [`assertions.CallerInfo() []string`](https://pkg.go.dev/github.com/go-openapi/testify/v2/internal/assertions#CallerInfo) | internal implementation |

**Source:** [github.com/go-openapi/testify/v2/internal/assertions#CallerInfo](https://github.com/go-openapi/testify/blob/master/internal/assertions/testing.go#L71)

> **Maintainer Note**
>
> it is not necessary to export CallerInfo. This should remain an internal implementation detail.
>
{{% /tab %}}
{{< /tabs >}}

### ObjectsAreEqual{#objectsareequal}
ObjectsAreEqual determines if two objects are considered equal.

This function does no assertion of any kind.


{{< tabs >}}
  
{{% tab title="assert" style="secondary" %}}
| Signature | Usage |
|--|--|
| [`assert.ObjectsAreEqual(expected any, actual any) bool`](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#ObjectsAreEqual) | package-level function |
{{% /tab %}}
{{% tab title="require" style="secondary" %}}
| Signature | Usage |
|--|--|
| [`require.ObjectsAreEqual(expected any, actual any) bool`](https://pkg.go.dev/github.com/go-openapi/testify/v2/require#ObjectsAreEqual) | package-level function |
{{% /tab %}}

{{% tab title="internal" style="accent" icon="wrench" %}}
| Signature | Usage |
|--|--|
| [`assertions.ObjectsAreEqual(expected any, actual any) bool`](https://pkg.go.dev/github.com/go-openapi/testify/v2/internal/assertions#ObjectsAreEqual) | internal implementation |

**Source:** [github.com/go-openapi/testify/v2/internal/assertions#ObjectsAreEqual](https://github.com/go-openapi/testify/blob/master/internal/assertions/object.go#L14)
{{% /tab %}}
{{< /tabs >}}

### ObjectsAreEqualValues{#objectsareequalvalues}
ObjectsAreEqualValues gets whether two objects are equal, or if their
values are equal.


{{< tabs >}}
  
{{% tab title="assert" style="secondary" %}}
| Signature | Usage |
|--|--|
| [`assert.ObjectsAreEqualValues(expected any, actual any) bool`](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#ObjectsAreEqualValues) | package-level function |
{{% /tab %}}
{{% tab title="require" style="secondary" %}}
| Signature | Usage |
|--|--|
| [`require.ObjectsAreEqualValues(expected any, actual any) bool`](https://pkg.go.dev/github.com/go-openapi/testify/v2/require#ObjectsAreEqualValues) | package-level function |
{{% /tab %}}

{{% tab title="internal" style="accent" icon="wrench" %}}
| Signature | Usage |
|--|--|
| [`assertions.ObjectsAreEqualValues(expected any, actual any) bool`](https://pkg.go.dev/github.com/go-openapi/testify/v2/internal/assertions#ObjectsAreEqualValues) | internal implementation |

**Source:** [github.com/go-openapi/testify/v2/internal/assertions#ObjectsAreEqualValues](https://github.com/go-openapi/testify/blob/master/internal/assertions/object.go#L38)
{{% /tab %}}
{{< /tabs >}}

### WithHunkSize{#withhunksize}
WithHunkSize sets how many unchanged lines the diff shows around each change.

The diff appears in the failure message of [Equal](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#Equal), [EqualT](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#EqualT), [EqualValues](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#EqualValues),
[EqualExportedValues](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#EqualExportedValues) and [Exactly](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#Exactly), whenever both values are a struct, map, slice, array
or string. The default is 1. A value below 1 is clamped to 1, and a value larger than the
rendered value prints it whole.

[ElementsMatch](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#ElementsMatch) also shows this diff when it leaves a single element unmatched in each list.

Pass it to [New](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#New), which is the only place options are read:

	a := assert.New(t, assert.WithHunkSize(4))
	a.Equal(expected, actual)


{{< tabs >}}
  
{{% tab title="assert" style="secondary" %}}
| Signature | Usage |
|--|--|
| [`assert.WithHunkSize(n int) Option`](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#WithHunkSize) | package-level function |
{{% /tab %}}
{{% tab title="require" style="secondary" %}}
| Signature | Usage |
|--|--|
| [`require.WithHunkSize(n int) Option`](https://pkg.go.dev/github.com/go-openapi/testify/v2/require#WithHunkSize) | package-level function |
{{% /tab %}}

{{% tab title="internal" style="accent" icon="wrench" %}}
| Signature | Usage |
|--|--|
| [`assertions.WithHunkSize(n int) Option`](https://pkg.go.dev/github.com/go-openapi/testify/v2/internal/assertions#WithHunkSize) | internal implementation |

**Source:** [github.com/go-openapi/testify/v2/internal/assertions#WithHunkSize](https://github.com/go-openapi/testify/blob/master/internal/assertions/options.go#L77)
{{% /tab %}}
{{< /tabs >}}

### WithJSONDuplicateKeys{#withjsonduplicatekeys}
WithJSONDuplicateKeys sets whether JSON assertions accept a key repeated in an object.

When accepted, the last value wins. Otherwise, the assertion fails because the document is not valid.

Without this option, the last value wins, except with [JSONEqOrdered](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#JSONEqOrdered), which compares all the values of the key.

Pass it to [New](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#New), which is the only place options are read:

	a := assert.New(t, assert.WithJSONDuplicateKeys(false))
	a.JSONEq(`{"a": 2}`, `{"a": 1, "a": 2}`) // fails


{{< tabs >}}
  
{{% tab title="assert" style="secondary" %}}
| Signature | Usage |
|--|--|
| [`assert.WithJSONDuplicateKeys(allowed bool) Option`](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#WithJSONDuplicateKeys) | package-level function |
{{% /tab %}}
{{% tab title="require" style="secondary" %}}
| Signature | Usage |
|--|--|
| [`require.WithJSONDuplicateKeys(allowed bool) Option`](https://pkg.go.dev/github.com/go-openapi/testify/v2/require#WithJSONDuplicateKeys) | package-level function |
{{% /tab %}}

{{% tab title="internal" style="accent" icon="wrench" %}}
| Signature | Usage |
|--|--|
| [`assertions.WithJSONDuplicateKeys(allowed bool) Option`](https://pkg.go.dev/github.com/go-openapi/testify/v2/internal/assertions#WithJSONDuplicateKeys) | internal implementation |

**Source:** [github.com/go-openapi/testify/v2/internal/assertions#WithJSONDuplicateKeys](https://github.com/go-openapi/testify/blob/master/internal/assertions/options.go#L142)
{{% /tab %}}
{{< /tabs >}}

### WithJSONNumber{#withjsonnumber}
WithJSONNumber sets whether JSON assertions keep all the digits of numbers.

It defaults to false: [JSONEq](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#JSONEq) converts numbers to float64, so 9007199254740992 equals 9007199254740993.

When enabled:

  - [JSONEq](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#JSONEq), [JSONEqBytes](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#JSONEqBytes), [JSONEqT](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#JSONEqT) and [JSONMarshalAsT](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#JSONMarshalAsT) compare numbers with all their digits.
    1, 1.0 and 1e0 are still equal. The failure message locates each difference with its path and lines;
  - [JSONUnmarshalAsT](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#JSONUnmarshalAsT) decodes a number into an "any" as a [json.Number](https://pkg.go.dev/json#Number), not as a float64.

[JSONMarshalAsT](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#JSONMarshalAsT) cannot find digits that a float64 does not hold: math.Pi is marshaled as 3.141592653589793,
which is then different from 3.14159265358979323846.

[JSONEqOrdered](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#JSONEqOrdered) always compares all the digits.

Pass it to [New](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#New), which is the only place options are read:

	a := assert.New(t, assert.WithJSONNumber(true))
	a.JSONEq(`{"id": 9007199254740992}`, `{"id": 9007199254740993}`) // fails


{{< tabs >}}
  
{{% tab title="assert" style="secondary" %}}
| Signature | Usage |
|--|--|
| [`assert.WithJSONNumber(enabled bool) Option`](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#WithJSONNumber) | package-level function |
{{% /tab %}}
{{% tab title="require" style="secondary" %}}
| Signature | Usage |
|--|--|
| [`require.WithJSONNumber(enabled bool) Option`](https://pkg.go.dev/github.com/go-openapi/testify/v2/require#WithJSONNumber) | package-level function |
{{% /tab %}}

{{% tab title="internal" style="accent" icon="wrench" %}}
| Signature | Usage |
|--|--|
| [`assertions.WithJSONNumber(enabled bool) Option`](https://pkg.go.dev/github.com/go-openapi/testify/v2/internal/assertions#WithJSONNumber) | internal implementation |

**Source:** [github.com/go-openapi/testify/v2/internal/assertions#WithJSONNumber](https://github.com/go-openapi/testify/blob/master/internal/assertions/options.go#L124)
{{% /tab %}}
{{< /tabs >}}

### WithStringer{#withstringer}
WithStringer sets whether failure messages show values with their String method.

It applies to the "expected" and "actual" lines of [Equal](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#Equal), [EqualT](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#EqualT), [EqualValues](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#EqualValues) and [Exactly](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#Exactly),
when both values implement [fmt.Stringer](https://pkg.go.dev/fmt#Stringer). The comparison and the diff do not change.

The message shows the Go representation of the values, as it does by default, when both String methods return
the same text or when one of them panics. Values nested in a struct, a slice or a map are not affected.

Pass it to [New](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#New), which is the only place options are read:

	a := assert.New(t, assert.WithStringer(true))
	a.Equal(netip.MustParseAddr("10.0.0.1"), addr) // expected: 10.0.0.1


{{< tabs >}}
  
{{% tab title="assert" style="secondary" %}}
| Signature | Usage |
|--|--|
| [`assert.WithStringer(enabled bool) Option`](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#WithStringer) | package-level function |
{{% /tab %}}
{{% tab title="require" style="secondary" %}}
| Signature | Usage |
|--|--|
| [`require.WithStringer(enabled bool) Option`](https://pkg.go.dev/github.com/go-openapi/testify/v2/require#WithStringer) | package-level function |
{{% /tab %}}

{{% tab title="internal" style="accent" icon="wrench" %}}
| Signature | Usage |
|--|--|
| [`assertions.WithStringer(enabled bool) Option`](https://pkg.go.dev/github.com/go-openapi/testify/v2/internal/assertions#WithStringer) | internal implementation |

**Source:** [github.com/go-openapi/testify/v2/internal/assertions#WithStringer](https://github.com/go-openapi/testify/blob/master/internal/assertions/options.go#L97)
{{% /tab %}}
{{< /tabs >}}

### WithYAML11{#withyaml11}
WithYAML11 sets whether YAML assertions read documents as YAML 1.1 or as YAML 1.2.

A %YAML directive in a document takes precedence. To compare a YAML 1.1 document with a YAML 1.2 one,
write the directive in one of them.

This option requires "github.com/go-openapi/testify/enable/go-yaml/v2".
YAML assertions fail with it if another YAML library is enabled.
Without it, the version comes from the testify.yaml.v11 flag, and defaults to YAML 1.2.

Pass it to [New](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#New), which is the only place options are read:

	a := assert.New(t, assert.WithYAML11(true))
	a.YAMLEq("enabled: true", "enabled: yes")


{{< tabs >}}
  
{{% tab title="assert" style="secondary" %}}
| Signature | Usage |
|--|--|
| [`assert.WithYAML11(enabled bool) Option`](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#WithYAML11) | package-level function |
{{% /tab %}}
{{% tab title="require" style="secondary" %}}
| Signature | Usage |
|--|--|
| [`require.WithYAML11(enabled bool) Option`](https://pkg.go.dev/github.com/go-openapi/testify/v2/require#WithYAML11) | package-level function |
{{% /tab %}}

{{% tab title="internal" style="accent" icon="wrench" %}}
| Signature | Usage |
|--|--|
| [`assertions.WithYAML11(enabled bool) Option`](https://pkg.go.dev/github.com/go-openapi/testify/v2/internal/assertions#WithYAML11) | internal implementation |

**Source:** [github.com/go-openapi/testify/v2/internal/assertions#WithYAML11](https://github.com/go-openapi/testify/blob/master/internal/assertions/options.go#L163)
{{% /tab %}}
{{< /tabs >}}

### WithYAMLDuplicateKeys{#withyamlduplicatekeys}
WithYAMLDuplicateKeys sets whether YAML assertions accept a key repeated in a mapping.

When accepted, the last value wins. Otherwise, the assertion fails because the document is not valid.

This option requires "github.com/go-openapi/testify/enable/go-yaml/v2" or "github.com/go-openapi/testify/enable/yaml/v2".
YAML assertions fail with it if another YAML library is enabled.
Without it, the setting comes from the testify.yaml.allowduplicates flag, and defaults to false.

Pass it to [New](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#New), which is the only place options are read:

	a := assert.New(t, assert.WithYAMLDuplicateKeys(true))
	a.YAMLEq("a: 2", "{a: 1, a: 2}")


{{< tabs >}}
  
{{% tab title="assert" style="secondary" %}}
| Signature | Usage |
|--|--|
| [`assert.WithYAMLDuplicateKeys(allowed bool) Option`](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#WithYAMLDuplicateKeys) | package-level function |
{{% /tab %}}
{{% tab title="require" style="secondary" %}}
| Signature | Usage |
|--|--|
| [`require.WithYAMLDuplicateKeys(allowed bool) Option`](https://pkg.go.dev/github.com/go-openapi/testify/v2/require#WithYAMLDuplicateKeys) | package-level function |
{{% /tab %}}

{{% tab title="internal" style="accent" icon="wrench" %}}
| Signature | Usage |
|--|--|
| [`assertions.WithYAMLDuplicateKeys(allowed bool) Option`](https://pkg.go.dev/github.com/go-openapi/testify/v2/internal/assertions#WithYAMLDuplicateKeys) | internal implementation |

**Source:** [github.com/go-openapi/testify/v2/internal/assertions#WithYAMLDuplicateKeys](https://github.com/go-openapi/testify/blob/master/internal/assertions/options.go#L183)
{{% /tab %}}
{{< /tabs >}}

### WithYAMLMergeKeys{#withyamlmergekeys}
WithYAMLMergeKeys sets whether YAML assertions merge the mapping under a "<<" key in a YAML 1.2 document.

The merge key is a YAML 1.1 feature: without this option, YAML 1.2 reads "<<" as an ordinary key.
Other values still follow YAML 1.2: "yes" remains a string, whereas [WithYAML11](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#WithYAML11) turns it into a boolean.

This option requires "github.com/go-openapi/testify/enable/go-yaml/v2".
YAML assertions fail with it if another YAML library is enabled.
Without it, the setting comes from the testify.yaml.mergekeys flag, and defaults to false.

It has no effect on a YAML 1.1 document, which always merges.

Pass it to [New](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#New), which is the only place options are read:

	a := assert.New(t, assert.WithYAMLMergeKeys(true))
	a.YAMLEq("{a: 1, b: 2}", "{<<: {a: 1}, b: 2}")


{{< tabs >}}
  
{{% tab title="assert" style="secondary" %}}
| Signature | Usage |
|--|--|
| [`assert.WithYAMLMergeKeys(enabled bool) Option`](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#WithYAMLMergeKeys) | package-level function |
{{% /tab %}}
{{% tab title="require" style="secondary" %}}
| Signature | Usage |
|--|--|
| [`require.WithYAMLMergeKeys(enabled bool) Option`](https://pkg.go.dev/github.com/go-openapi/testify/v2/require#WithYAMLMergeKeys) | package-level function |
{{% /tab %}}

{{% tab title="internal" style="accent" icon="wrench" %}}
| Signature | Usage |
|--|--|
| [`assertions.WithYAMLMergeKeys(enabled bool) Option`](https://pkg.go.dev/github.com/go-openapi/testify/v2/internal/assertions#WithYAMLMergeKeys) | internal implementation |

**Source:** [github.com/go-openapi/testify/v2/internal/assertions#WithYAMLMergeKeys](https://github.com/go-openapi/testify/blob/master/internal/assertions/options.go#L206)
{{% /tab %}}
{{< /tabs >}}

---

Generated with github.com/go-openapi/testify/codegen/v2

[godoc-badge]: https://pkg.go.dev/badge/github.com/go-openapi/testify/v2
[godoc-url]: https://pkg.go.dev/github.com/go-openapi/testify/v2

<!--
SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
SPDX-License-Identifier: Apache-2.0


Document generated by github.com/go-openapi/testify/codegen/v2 DO NOT EDIT.
-->
