---
title: "Yaml"
description: "Asserting Yaml Documents"
weight: 19
domains:
  - "yaml"
keywords:
  - "YAMLEq"
  - "YAMLEqf"
  - "YAMLEqBytes"
  - "YAMLEqBytesf"
  - "YAMLEqOrdered"
  - "YAMLEqOrderedf"
  - "YAMLEqOrderedBytes"
  - "YAMLEqOrderedBytesf"
  - "YAMLEqOrderedT"
  - "YAMLEqOrderedTf"
  - "YAMLEqT"
  - "YAMLEqTf"
  - "YAMLMarshalAsT"
  - "YAMLMarshalAsTf"
  - "YAMLUnmarshalAsT"
  - "YAMLUnmarshalAsTf"
---

Asserting Yaml Documents

## Assertions

[![GoDoc][godoc-badge]][godoc-url]
{class="inline-badge"}

_All links point to <https://pkg.go.dev/github.com/go-openapi/testify/v2>_

This domain exposes 8 functionalities.
Generic assertions are marked with a {{% icon icon="star" color=orange %}}.
Their method variants carry a {{% goversion "go1.27" %}} badge: methods take type
parameters only from go1.27 onwards, so on an older toolchain a generic assertion is available as a
package-level function alone.

```tree
- [YAMLEq](#yamleq) | angles-right
- [YAMLEqBytes](#yamleqbytes) | angles-right
- [YAMLEqOrdered](#yamleqordered) | angles-right
- [YAMLEqOrderedBytes](#yamleqorderedbytes) | angles-right
- [YAMLEqOrderedT[EDoc, ADoc RText]](#yamleqorderedtedoc-adoc-rtext) | star | orange
- [YAMLEqT[EDoc, ADoc RText]](#yamleqtedoc-adoc-rtext) | star | orange
- [YAMLMarshalAsT[EDoc RText]](#yamlmarshalastedoc-rtext) | star | orange
- [YAMLUnmarshalAsT[Object any, ADoc RText]](#yamlunmarshalastobject-any-adoc-rtext) | star | orange
```

### YAMLEq{#yamleq}
YAMLEq asserts that two YAML strings are equivalent.

See [YAMLEqBytes](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#YAMLEqBytes).

{{< details summary="Examples" >}}
{{< tabs >}}
{{% tab title="Examples" %}}
```go
	panic: "key: value", "key: value"
	should panic without the yaml feature enabled.
```
{{< /tab >}}
{{< /tabs >}}
{{< /details >}}

{{< tabs >}}
  
{{% tab title="assert" style="secondary" %}}
| Signature | Usage |
|--|--|
| [`assert.YAMLEq(t T, expected string, actual string, msgAndArgs ...any) bool`](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#YAMLEq) | package-level function |
| [`assert.YAMLEqf(t T, expected string, actual string, msg string, args ...any) bool`](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#YAMLEqf) | formatted variant |
| [`assert.(*Assertions).YAMLEq(expected string, actual string) bool`](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#Assertions.YAMLEq) | method variant |
| [`assert.(*Assertions).YAMLEqf(expected string, actual string, msg string, args ...any) bool`](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#Assertions.YAMLEqf) | method formatted variant |
{{% /tab %}}
{{% tab title="require" style="secondary" %}}
| Signature | Usage |
|--|--|
| [`require.YAMLEq(t T, expected string, actual string, msgAndArgs ...any)`](https://pkg.go.dev/github.com/go-openapi/testify/v2/require#YAMLEq) | package-level function |
| [`require.YAMLEqf(t T, expected string, actual string, msg string, args ...any)`](https://pkg.go.dev/github.com/go-openapi/testify/v2/require#YAMLEqf) | formatted variant |
| [`require.(*Assertions).YAMLEq(expected string, actual string)`](https://pkg.go.dev/github.com/go-openapi/testify/v2/require#Assertions.YAMLEq) | method variant |
| [`require.(*Assertions).YAMLEqf(expected string, actual string, msg string, args ...any)`](https://pkg.go.dev/github.com/go-openapi/testify/v2/require#Assertions.YAMLEqf) | method formatted variant |
{{% /tab %}}

{{% tab title="internal" style="accent" icon="wrench" %}}
| Signature | Usage |
|--|--|
| [`assertions.YAMLEq(t T, expected string, actual string, msgAndArgs ...any) bool`](https://pkg.go.dev/github.com/go-openapi/testify/v2/internal/assertions#YAMLEq) | internal implementation |

**Source:** [github.com/go-openapi/testify/v2/internal/assertions#YAMLEq](https://github.com/go-openapi/testify/blob/master/internal/assertions/yaml.go#L104)
{{% /tab %}}
{{< /tabs >}}

### YAMLEqBytes{#yamleqbytes}
YAMLEqBytes asserts that two YAML slices of bytes are equivalent.

Expected and actual must be valid YAML.

#### Important

By default, this function is disabled and will panic.

To enable it, you should add a blank import like so:

	import(
	  "github.com/go-openapi/testify/enable/yaml/v2"
	)

For dynamic redaction of the input text via a callback, use [YAMLEqT](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#YAMLEqT).

#### Comparison

Only the first document of each input is compared, and the order of keys is ignored.

With "github.com/go-openapi/testify/enable/yaml/v2", documents are decoded then compared as Go values.

With "github.com/go-openapi/testify/enable/go-yaml/v2", documents are compared as YAML values:

  - aliases and merge keys are expanded, and each document is read with its own YAML version:
    "yes" in YAML 1.1 equals "true" in YAML 1.2;
  - sequences and mappings are supported as keys;
  - numbers are compared with all their digits, and an integer is different from a float;
  - application tags are compared: "!a x" is different from "!b x", and from "x".

{{< details summary="Examples" >}}
{{< tabs >}}
{{% tab title="Usage" %}}
```go
	expected := `---
	key: value
	---
	key: this is a second document, it is not evaluated
	`
	actual := `---
	key: value
	---
	key: this is a subsequent document, it is not evaluated
	`
	assertions.YAMLEq(t, expected, actual)
```
{{< /tab >}}
{{% tab title="Examples" %}}
```go
	panic: []byte("key: value"), []byte("key: value")
	should panic without the yaml feature enabled.
```
{{< /tab >}}
{{< /tabs >}}
{{< /details >}}

{{< tabs >}}
  
{{% tab title="assert" style="secondary" %}}
| Signature | Usage |
|--|--|
| [`assert.YAMLEqBytes(t T, expected []byte, actual []byte, msgAndArgs ...any) bool`](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#YAMLEqBytes) | package-level function |
| [`assert.YAMLEqBytesf(t T, expected []byte, actual []byte, msg string, args ...any) bool`](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#YAMLEqBytesf) | formatted variant |
| [`assert.(*Assertions).YAMLEqBytes(expected []byte, actual []byte) bool`](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#Assertions.YAMLEqBytes) | method variant |
| [`assert.(*Assertions).YAMLEqBytesf(expected []byte, actual []byte, msg string, args ...any) bool`](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#Assertions.YAMLEqBytesf) | method formatted variant |
{{% /tab %}}
{{% tab title="require" style="secondary" %}}
| Signature | Usage |
|--|--|
| [`require.YAMLEqBytes(t T, expected []byte, actual []byte, msgAndArgs ...any)`](https://pkg.go.dev/github.com/go-openapi/testify/v2/require#YAMLEqBytes) | package-level function |
| [`require.YAMLEqBytesf(t T, expected []byte, actual []byte, msg string, args ...any)`](https://pkg.go.dev/github.com/go-openapi/testify/v2/require#YAMLEqBytesf) | formatted variant |
| [`require.(*Assertions).YAMLEqBytes(expected []byte, actual []byte)`](https://pkg.go.dev/github.com/go-openapi/testify/v2/require#Assertions.YAMLEqBytes) | method variant |
| [`require.(*Assertions).YAMLEqBytesf(expected []byte, actual []byte, msg string, args ...any)`](https://pkg.go.dev/github.com/go-openapi/testify/v2/require#Assertions.YAMLEqBytesf) | method formatted variant |
{{% /tab %}}

{{% tab title="internal" style="accent" icon="wrench" %}}
| Signature | Usage |
|--|--|
| [`assertions.YAMLEqBytes(t T, expected []byte, actual []byte, msgAndArgs ...any) bool`](https://pkg.go.dev/github.com/go-openapi/testify/v2/internal/assertions#YAMLEqBytes) | internal implementation |

**Source:** [github.com/go-openapi/testify/v2/internal/assertions#YAMLEqBytes](https://github.com/go-openapi/testify/blob/master/internal/assertions/yaml.go#L63)
{{% /tab %}}
{{< /tabs >}}

### YAMLEqOrdered{#yamleqordered}
YAMLEqOrdered asserts that two YAML strings are equivalent, with mapping keys in the same order.

See [YAMLEqOrderedBytes](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#YAMLEqOrderedBytes).

{{< details summary="Examples" >}}
{{< tabs >}}
{{% tab title="Usage" %}}
```go
	assertions.YAMLEqOrdered(t, "{a: 1, b: 2}", "a: 1\nb: 2")
```
{{< /tab >}}
{{% tab title="Examples" %}}
```go
	panic: "key: value", "key: value"
	should panic without the yaml feature enabled.
```
{{< /tab >}}
{{< /tabs >}}
{{< /details >}}

{{< tabs >}}
  
{{% tab title="assert" style="secondary" %}}
| Signature | Usage |
|--|--|
| [`assert.YAMLEqOrdered(t T, expected string, actual string, msgAndArgs ...any) bool`](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#YAMLEqOrdered) | package-level function |
| [`assert.YAMLEqOrderedf(t T, expected string, actual string, msg string, args ...any) bool`](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#YAMLEqOrderedf) | formatted variant |
| [`assert.(*Assertions).YAMLEqOrdered(expected string, actual string) bool`](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#Assertions.YAMLEqOrdered) | method variant |
| [`assert.(*Assertions).YAMLEqOrderedf(expected string, actual string, msg string, args ...any) bool`](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#Assertions.YAMLEqOrderedf) | method formatted variant |
{{% /tab %}}
{{% tab title="require" style="secondary" %}}
| Signature | Usage |
|--|--|
| [`require.YAMLEqOrdered(t T, expected string, actual string, msgAndArgs ...any)`](https://pkg.go.dev/github.com/go-openapi/testify/v2/require#YAMLEqOrdered) | package-level function |
| [`require.YAMLEqOrderedf(t T, expected string, actual string, msg string, args ...any)`](https://pkg.go.dev/github.com/go-openapi/testify/v2/require#YAMLEqOrderedf) | formatted variant |
| [`require.(*Assertions).YAMLEqOrdered(expected string, actual string)`](https://pkg.go.dev/github.com/go-openapi/testify/v2/require#Assertions.YAMLEqOrdered) | method variant |
| [`require.(*Assertions).YAMLEqOrderedf(expected string, actual string, msg string, args ...any)`](https://pkg.go.dev/github.com/go-openapi/testify/v2/require#Assertions.YAMLEqOrderedf) | method formatted variant |
{{% /tab %}}

{{% tab title="internal" style="accent" icon="wrench" %}}
| Signature | Usage |
|--|--|
| [`assertions.YAMLEqOrdered(t T, expected string, actual string, msgAndArgs ...any) bool`](https://pkg.go.dev/github.com/go-openapi/testify/v2/internal/assertions#YAMLEqOrdered) | internal implementation |

**Source:** [github.com/go-openapi/testify/v2/internal/assertions#YAMLEqOrdered](https://github.com/go-openapi/testify/blob/master/internal/assertions/yaml.go#L195)
{{% /tab %}}
{{< /tabs >}}

### YAMLEqOrderedBytes{#yamleqorderedbytes}
YAMLEqOrderedBytes asserts that two YAML slices of bytes are equivalent, with mapping keys in the same order.

Expected and actual must be valid YAML.

#### Important

By default, this function is disabled and will panic.

To enable it, you should add a blank import like so:

	import(
	  _ "github.com/go-openapi/testify/enable/go-yaml/v2"
	)

It panics if "github.com/go-openapi/testify/enable/yaml/v2" is enabled instead.

#### Comparison

Values are compared like [YAMLEqBytes](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#YAMLEqBytes) does with the go-yaml library, with two differences:

  - keys must be in the same order, at every level;
  - all the documents of a stream are compared, not only the first one.

When a merge key is expanded, the keys of the mapping itself come first, followed by the merged ones.

Comments, quotes, indentation and flow or block style are ignored.
The failure message locates each difference with its path and lines.

For dynamic redaction of the input text via a callback, use [YAMLEqOrderedT](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#YAMLEqOrderedT).

{{< details summary="Examples" >}}
{{< tabs >}}
{{% tab title="Usage" %}}
```go
	assertions.YAMLEqOrderedBytes(t, []byte("{a: 1, b: 2}"), []byte("a: 1\nb: 2"))
```
{{< /tab >}}
{{% tab title="Examples" %}}
```go
	panic: []byte("key: value"), []byte("key: value")
	should panic without the yaml feature enabled.
```
{{< /tab >}}
{{< /tabs >}}
{{< /details >}}

{{< tabs >}}
  
{{% tab title="assert" style="secondary" %}}
| Signature | Usage |
|--|--|
| [`assert.YAMLEqOrderedBytes(t T, expected []byte, actual []byte, msgAndArgs ...any) bool`](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#YAMLEqOrderedBytes) | package-level function |
| [`assert.YAMLEqOrderedBytesf(t T, expected []byte, actual []byte, msg string, args ...any) bool`](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#YAMLEqOrderedBytesf) | formatted variant |
| [`assert.(*Assertions).YAMLEqOrderedBytes(expected []byte, actual []byte) bool`](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#Assertions.YAMLEqOrderedBytes) | method variant |
| [`assert.(*Assertions).YAMLEqOrderedBytesf(expected []byte, actual []byte, msg string, args ...any) bool`](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#Assertions.YAMLEqOrderedBytesf) | method formatted variant |
{{% /tab %}}
{{% tab title="require" style="secondary" %}}
| Signature | Usage |
|--|--|
| [`require.YAMLEqOrderedBytes(t T, expected []byte, actual []byte, msgAndArgs ...any)`](https://pkg.go.dev/github.com/go-openapi/testify/v2/require#YAMLEqOrderedBytes) | package-level function |
| [`require.YAMLEqOrderedBytesf(t T, expected []byte, actual []byte, msg string, args ...any)`](https://pkg.go.dev/github.com/go-openapi/testify/v2/require#YAMLEqOrderedBytesf) | formatted variant |
| [`require.(*Assertions).YAMLEqOrderedBytes(expected []byte, actual []byte)`](https://pkg.go.dev/github.com/go-openapi/testify/v2/require#Assertions.YAMLEqOrderedBytes) | method variant |
| [`require.(*Assertions).YAMLEqOrderedBytesf(expected []byte, actual []byte, msg string, args ...any)`](https://pkg.go.dev/github.com/go-openapi/testify/v2/require#Assertions.YAMLEqOrderedBytesf) | method formatted variant |
{{% /tab %}}

{{% tab title="internal" style="accent" icon="wrench" %}}
| Signature | Usage |
|--|--|
| [`assertions.YAMLEqOrderedBytes(t T, expected []byte, actual []byte, msgAndArgs ...any) bool`](https://pkg.go.dev/github.com/go-openapi/testify/v2/internal/assertions#YAMLEqOrderedBytes) | internal implementation |

**Source:** [github.com/go-openapi/testify/v2/internal/assertions#YAMLEqOrderedBytes](https://github.com/go-openapi/testify/blob/master/internal/assertions/yaml.go#L172)
{{% /tab %}}
{{< /tabs >}}

### YAMLEqOrderedT[EDoc, ADoc RText] {{% icon icon="star" color=orange %}}{#yamleqorderedtedoc-adoc-rtext}
YAMLEqOrderedT asserts that two YAML documents are equivalent, with mapping keys in the same order.

The expected and actual arguments may be string or []byte. They do not need to be of the same type.

See [YAMLEqOrderedBytes](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#YAMLEqOrderedBytes).

NOTE: passed values (expected, actual) may be wrapped as functions to redact the input text dynamically.

{{< details summary="Examples" >}}
{{< tabs >}}
{{% tab title="Usage" %}}
```go
	assertions.YAMLEqOrderedT(t, "{a: 1, b: 2}", []byte("a: 1\nb: 2"))
```
{{< /tab >}}
{{% tab title="Examples" %}}
```go
	panic: "key: value", "key: value"
	should panic without the yaml feature enabled.
```
{{< /tab >}}
{{< /tabs >}}
{{< /details >}}

{{< tabs >}}
  
{{% tab title="assert" style="secondary" %}}
| Signature | Usage |
|--|--|
| [`assert.YAMLEqOrderedT[EDoc, ADoc RText](t T, expected EDoc, actual ADoc, msgAndArgs ...any) bool`](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#YAMLEqOrderedT) | package-level function |
| [`assert.YAMLEqOrderedTf[EDoc, ADoc RText](t T, expected EDoc, actual ADoc, msg string, args ...any) bool`](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#YAMLEqOrderedTf) | formatted variant |
| [`assert.(*Assertions).YAMLEqOrderedT[EDoc, ADoc RText](expected EDoc, actual ADoc) bool`](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#Assertions.YAMLEqOrderedT) | method variant {{% goversion "go1.27" %}} |
| [`assert.(*Assertions).YAMLEqOrderedTf[EDoc, ADoc RText](expected EDoc, actual ADoc, msg string, args ...any) bool`](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#Assertions.YAMLEqOrderedTf) | method formatted variant {{% goversion "go1.27" %}} |
{{% /tab %}}
{{% tab title="require" style="secondary" %}}
| Signature | Usage |
|--|--|
| [`require.YAMLEqOrderedT[EDoc, ADoc RText](t T, expected EDoc, actual ADoc, msgAndArgs ...any)`](https://pkg.go.dev/github.com/go-openapi/testify/v2/require#YAMLEqOrderedT) | package-level function |
| [`require.YAMLEqOrderedTf[EDoc, ADoc RText](t T, expected EDoc, actual ADoc, msg string, args ...any)`](https://pkg.go.dev/github.com/go-openapi/testify/v2/require#YAMLEqOrderedTf) | formatted variant |
| [`require.(*Assertions).YAMLEqOrderedT[EDoc, ADoc RText](expected EDoc, actual ADoc)`](https://pkg.go.dev/github.com/go-openapi/testify/v2/require#Assertions.YAMLEqOrderedT) | method variant {{% goversion "go1.27" %}} |
| [`require.(*Assertions).YAMLEqOrderedTf[EDoc, ADoc RText](expected EDoc, actual ADoc, msg string, args ...any)`](https://pkg.go.dev/github.com/go-openapi/testify/v2/require#Assertions.YAMLEqOrderedTf) | method formatted variant {{% goversion "go1.27" %}} |
{{% /tab %}}

{{% tab title="internal" style="accent" icon="wrench" %}}
| Signature | Usage |
|--|--|
| [`assertions.YAMLEqOrderedT[EDoc, ADoc RText](t T, expected EDoc, actual ADoc, msgAndArgs ...any) bool`](https://pkg.go.dev/github.com/go-openapi/testify/v2/internal/assertions#YAMLEqOrderedT) | internal implementation |

**Source:** [github.com/go-openapi/testify/v2/internal/assertions#YAMLEqOrderedT](https://github.com/go-openapi/testify/blob/master/internal/assertions/yaml.go#L220)
{{% /tab %}}
{{< /tabs >}}

### YAMLEqT[EDoc, ADoc RText] {{% icon icon="star" color=orange %}}{#yamleqtedoc-adoc-rtext}
YAMLEqT asserts that two YAML documents are equivalent.

The expected and actual arguments may be string or []byte. They do not need to be of the same type.

See [YAMLEqBytes](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#YAMLEqBytes).

NOTE: passed values (expected, actual) may be wrapped as functions to redact the input text dynamically.

{{< details summary="Examples" >}}
{{< tabs >}}
{{% tab title="Examples" %}}
```go
	panic: "key: value", "key: value"
	should panic without the yaml feature enabled.
```
{{< /tab >}}
{{< /tabs >}}
{{< /details >}}

{{< tabs >}}
  
{{% tab title="assert" style="secondary" %}}
| Signature | Usage |
|--|--|
| [`assert.YAMLEqT[EDoc, ADoc RText](t T, expected EDoc, actual ADoc, msgAndArgs ...any) bool`](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#YAMLEqT) | package-level function |
| [`assert.YAMLEqTf[EDoc, ADoc RText](t T, expected EDoc, actual ADoc, msg string, args ...any) bool`](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#YAMLEqTf) | formatted variant |
| [`assert.(*Assertions).YAMLEqT[EDoc, ADoc RText](expected EDoc, actual ADoc) bool`](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#Assertions.YAMLEqT) | method variant {{% goversion "go1.27" %}} |
| [`assert.(*Assertions).YAMLEqTf[EDoc, ADoc RText](expected EDoc, actual ADoc, msg string, args ...any) bool`](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#Assertions.YAMLEqTf) | method formatted variant {{% goversion "go1.27" %}} |
{{% /tab %}}
{{% tab title="require" style="secondary" %}}
| Signature | Usage |
|--|--|
| [`require.YAMLEqT[EDoc, ADoc RText](t T, expected EDoc, actual ADoc, msgAndArgs ...any)`](https://pkg.go.dev/github.com/go-openapi/testify/v2/require#YAMLEqT) | package-level function |
| [`require.YAMLEqTf[EDoc, ADoc RText](t T, expected EDoc, actual ADoc, msg string, args ...any)`](https://pkg.go.dev/github.com/go-openapi/testify/v2/require#YAMLEqTf) | formatted variant |
| [`require.(*Assertions).YAMLEqT[EDoc, ADoc RText](expected EDoc, actual ADoc)`](https://pkg.go.dev/github.com/go-openapi/testify/v2/require#Assertions.YAMLEqT) | method variant {{% goversion "go1.27" %}} |
| [`require.(*Assertions).YAMLEqTf[EDoc, ADoc RText](expected EDoc, actual ADoc, msg string, args ...any)`](https://pkg.go.dev/github.com/go-openapi/testify/v2/require#Assertions.YAMLEqTf) | method formatted variant {{% goversion "go1.27" %}} |
{{% /tab %}}

{{% tab title="internal" style="accent" icon="wrench" %}}
| Signature | Usage |
|--|--|
| [`assertions.YAMLEqT[EDoc, ADoc RText](t T, expected EDoc, actual ADoc, msgAndArgs ...any) bool`](https://pkg.go.dev/github.com/go-openapi/testify/v2/internal/assertions#YAMLEqT) | internal implementation |

**Source:** [github.com/go-openapi/testify/v2/internal/assertions#YAMLEqT](https://github.com/go-openapi/testify/blob/master/internal/assertions/yaml.go#L125)
{{% /tab %}}
{{< /tabs >}}

### YAMLMarshalAsT[EDoc RText] {{% icon icon="star" color=orange %}}{#yamlmarshalastedoc-rtext}
YAMLMarshalAsT wraps [YAMLEq](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#YAMLEq) after [yaml.Marshal](https://pkg.go.dev/yaml#Marshal).

The input YAML may be a string or []byte.

It fails if the marshaling returns an error or if the expected YAML bytes differ semantically
from the expected ones.

NOTE: passed expected value may be wrapped as a function to redact the input text dynamically.

{{< details summary="Examples" >}}
{{< tabs >}}
{{% tab title="Usage" %}}
```go
	expected := struct {
		A int `yaml:"a"`
	}{
		A: 10,
	}
	assertions.YAMLUnmarshalAsT(t,expected, `{"a": 10}`)
```
{{< /tab >}}
{{% tab title="Examples" %}}
```go
	panic: "key: value", "key: value"
	should panic without the yaml feature enabled.
```
{{< /tab >}}
{{< /tabs >}}
{{< /details >}}

{{< tabs >}}
  
{{% tab title="assert" style="secondary" %}}
| Signature | Usage |
|--|--|
| [`assert.YAMLMarshalAsT[EDoc RText](t T, expected EDoc, object any, msgAndArgs ...any) bool`](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#YAMLMarshalAsT) | package-level function |
| [`assert.YAMLMarshalAsTf[EDoc RText](t T, expected EDoc, object any, msg string, args ...any) bool`](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#YAMLMarshalAsTf) | formatted variant |
| [`assert.(*Assertions).YAMLMarshalAsT[EDoc RText](expected EDoc, object any) bool`](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#Assertions.YAMLMarshalAsT) | method variant {{% goversion "go1.27" %}} |
| [`assert.(*Assertions).YAMLMarshalAsTf[EDoc RText](expected EDoc, object any, msg string, args ...any) bool`](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#Assertions.YAMLMarshalAsTf) | method formatted variant {{% goversion "go1.27" %}} |
{{% /tab %}}
{{% tab title="require" style="secondary" %}}
| Signature | Usage |
|--|--|
| [`require.YAMLMarshalAsT[EDoc RText](t T, expected EDoc, object any, msgAndArgs ...any)`](https://pkg.go.dev/github.com/go-openapi/testify/v2/require#YAMLMarshalAsT) | package-level function |
| [`require.YAMLMarshalAsTf[EDoc RText](t T, expected EDoc, object any, msg string, args ...any)`](https://pkg.go.dev/github.com/go-openapi/testify/v2/require#YAMLMarshalAsTf) | formatted variant |
| [`require.(*Assertions).YAMLMarshalAsT[EDoc RText](expected EDoc, object any)`](https://pkg.go.dev/github.com/go-openapi/testify/v2/require#Assertions.YAMLMarshalAsT) | method variant {{% goversion "go1.27" %}} |
| [`require.(*Assertions).YAMLMarshalAsTf[EDoc RText](expected EDoc, object any, msg string, args ...any)`](https://pkg.go.dev/github.com/go-openapi/testify/v2/require#Assertions.YAMLMarshalAsTf) | method formatted variant {{% goversion "go1.27" %}} |
{{% /tab %}}

{{% tab title="internal" style="accent" icon="wrench" %}}
| Signature | Usage |
|--|--|
| [`assertions.YAMLMarshalAsT[EDoc RText](t T, expected EDoc, object any, msgAndArgs ...any) bool`](https://pkg.go.dev/github.com/go-openapi/testify/v2/internal/assertions#YAMLMarshalAsT) | internal implementation |

**Source:** [github.com/go-openapi/testify/v2/internal/assertions#YAMLMarshalAsT](https://github.com/go-openapi/testify/blob/master/internal/assertions/yaml.go#L296)
{{% /tab %}}
{{< /tabs >}}

### YAMLUnmarshalAsT[Object any, ADoc RText] {{% icon icon="star" color=orange %}}{#yamlunmarshalastobject-any-adoc-rtext}
YAMLUnmarshalAsT wraps [Equal](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#Equal) after [yaml.Unmarshal](https://pkg.go.dev/yaml#Unmarshal).

The input YAML may be a string or []byte.

It fails if the unmarshaling returns an error or if the resulting object is not equal to the expected one.

Be careful not to wrap the expected object into an "any" interface if this is not what you expected:
the unmarshaling would take this type to unmarshal as a map[string](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#string)any.

NOTE: passed yamlDoc value may be wrapped as a function to redact the input text dynamically.

{{< details summary="Examples" >}}
{{< tabs >}}
{{% tab title="Usage" %}}
```go
	expected := struct {
		A int `yaml:"a"`
	}{
		A: 10,
	}
	assertions.YAMLUnmarshalAsT(t,expected, `{"a": 10}`)
```
{{< /tab >}}
{{% tab title="Examples" %}}
```go
	panic: "key: value", "key: value"
	should panic without the yaml feature enabled.
```
{{< /tab >}}
{{< /tabs >}}
{{< /details >}}

{{< tabs >}}
  
{{% tab title="assert" style="secondary" %}}
| Signature | Usage |
|--|--|
| [`assert.YAMLUnmarshalAsT[Object any, ADoc RText](t T, expected Object, yamlDoc ADoc, msgAndArgs ...any) bool`](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#YAMLUnmarshalAsT) | package-level function |
| [`assert.YAMLUnmarshalAsTf[Object any, ADoc RText](t T, expected Object, yamlDoc ADoc, msg string, args ...any) bool`](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#YAMLUnmarshalAsTf) | formatted variant |
| [`assert.(*Assertions).YAMLUnmarshalAsT[Object any, ADoc RText](expected Object, yamlDoc ADoc) bool`](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#Assertions.YAMLUnmarshalAsT) | method variant {{% goversion "go1.27" %}} |
| [`assert.(*Assertions).YAMLUnmarshalAsTf[Object any, ADoc RText](expected Object, yamlDoc ADoc, msg string, args ...any) bool`](https://pkg.go.dev/github.com/go-openapi/testify/v2/assert#Assertions.YAMLUnmarshalAsTf) | method formatted variant {{% goversion "go1.27" %}} |
{{% /tab %}}
{{% tab title="require" style="secondary" %}}
| Signature | Usage |
|--|--|
| [`require.YAMLUnmarshalAsT[Object any, ADoc RText](t T, expected Object, yamlDoc ADoc, msgAndArgs ...any)`](https://pkg.go.dev/github.com/go-openapi/testify/v2/require#YAMLUnmarshalAsT) | package-level function |
| [`require.YAMLUnmarshalAsTf[Object any, ADoc RText](t T, expected Object, yamlDoc ADoc, msg string, args ...any)`](https://pkg.go.dev/github.com/go-openapi/testify/v2/require#YAMLUnmarshalAsTf) | formatted variant |
| [`require.(*Assertions).YAMLUnmarshalAsT[Object any, ADoc RText](expected Object, yamlDoc ADoc)`](https://pkg.go.dev/github.com/go-openapi/testify/v2/require#Assertions.YAMLUnmarshalAsT) | method variant {{% goversion "go1.27" %}} |
| [`require.(*Assertions).YAMLUnmarshalAsTf[Object any, ADoc RText](expected Object, yamlDoc ADoc, msg string, args ...any)`](https://pkg.go.dev/github.com/go-openapi/testify/v2/require#Assertions.YAMLUnmarshalAsTf) | method formatted variant {{% goversion "go1.27" %}} |
{{% /tab %}}

{{% tab title="internal" style="accent" icon="wrench" %}}
| Signature | Usage |
|--|--|
| [`assertions.YAMLUnmarshalAsT[Object any, ADoc RText](t T, expected Object, yamlDoc ADoc, msgAndArgs ...any) bool`](https://pkg.go.dev/github.com/go-openapi/testify/v2/internal/assertions#YAMLUnmarshalAsT) | internal implementation |

**Source:** [github.com/go-openapi/testify/v2/internal/assertions#YAMLUnmarshalAsT](https://github.com/go-openapi/testify/blob/master/internal/assertions/yaml.go#L254)
{{% /tab %}}
{{< /tabs >}}

---

---

Generated with github.com/go-openapi/testify/codegen/v2

[godoc-badge]: https://pkg.go.dev/badge/github.com/go-openapi/testify/v2
[godoc-url]: https://pkg.go.dev/github.com/go-openapi/testify/v2

<!--
SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
SPDX-License-Identifier: Apache-2.0


Document generated by github.com/go-openapi/testify/codegen/v2 DO NOT EDIT.
-->
