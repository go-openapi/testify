---
title: Choosing an Equality Assertion
description: How Equal, EqualValues, Exactly, Same and their generic versions differ.
weight: 11
---

Testify has several assertions to compare two values. Start with `Equal`, or with `EqualT` when both values have the
same comparable type.

| Assertion | Compares | Types |
|-----------|----------|-------|
| `Equal` | the content, like `reflect.DeepEqual`, and follows pointers | must be identical |
| `Exactly` | like `Equal`: the result is the same, but the message names both types when they differ | must be identical |
| `EqualValues` | the content, after converting one value to the type of the other | must be convertible |
| `EqualExportedValues` | the exported fields of structs, at every level | must be identical |
| `Same` | the addresses of two pointers | must be identical pointer types |
| `EqualT` | with the `==` operator | checked by the compiler, must be comparable |
| `SameT` | the addresses of two pointers | checked by the compiler |

## Results Side by Side

| Values | `Equal`, `Exactly` | `EqualValues` | `EqualExportedValues` | `Same` | `EqualT` |
|--------|:--:|:--:|:--:|:--:|:--:|
| `1` and `1` | ✅ | ✅ | ✅ | ❌ | ✅ |
| `int32(1)` and `int64(1)` | ❌ | ✅ | ❌ | ❌ | does not compile |
| `int(1)` and `float64(1)` | ❌ | ✅ | ❌ | ❌ | does not compile |
| `[]byte("a")` and `"a"` | ❌ | ✅ | ❌ | ❌ | does not compile |
| two pointers to equal structs | ✅ | ✅ | ✅ | ❌ | ❌ |
| the same pointer twice | ✅ | ✅ | ✅ | ✅ | ✅ |
| two slices with the same elements | ✅ | ✅ | ✅ | ❌ | does not compile |
| a nil slice and an empty slice | ❌ | ❌ | ❌ | ❌ | does not compile |
| structs with another unexported field | ❌ | ❌ | ✅ | ❌ | ❌ |
| `NaN` and `NaN` | ❌ | ❌ | ❌ | ❌ | ❌ |
| the same instant in two time zones | ❌ | ❌ | ✅ | ❌ | ❌ |
| two different `time.Time` | ❌ | ❌ | ✅ | ❌ | ❌ |

`Same` also fails on two values that are not pointers.

## Example

```go
type User struct {
	Name  string
	cache int
}

func TestUser(t *testing.T) {
	expected := &User{Name: "alice"}
	actual := &User{Name: "alice"}

	assert.Equal(t, expected, actual)     // pass: the structs have the same content
	assert.EqualT(t, *expected, *actual)  // pass: == compares the fields of two structs
	assert.NotSame(t, expected, actual)   // pass: the pointers are different
	assert.NotEqualT(t, expected, actual) // pass: == compares the addresses of two pointers

	actual.cache = 1
	assert.NotEqual(t, expected, actual)            // pass: Equal also compares unexported fields
	assert.EqualExportedValues(t, expected, actual) // pass: cache is ignored

	var id int64 = 42
	assert.NotEqual(t, 42, id)    // pass: 42 is an int
	assert.EqualValues(t, 42, id) // pass: 42 is converted
	assert.EqualT(t, 42, id)      // pass: the compiler gives the constant 42 the type int64
}
```

## Common Mistakes

### Pointers With EqualT

`EqualT` compares two pointers by address, whereas `Equal` compares the values they point to. When you replace `Equal`
with `EqualT`, dereference the pointers, or keep `Equal`.

### Times

`Equal` and `EqualT` also compare the time zone and the monotonic clock of a `time.Time`. Use `WithinDuration` to compare
instants:

```go
assert.WithinDuration(t, expected, actual, 0)
```

### EqualExportedValues and Types Without Exported Fields

`EqualExportedValues` ignores all unexported fields, at every level. It has nothing to compare in a struct type without
any exported field, so two values of such a type are always equal. `time.Time`, `big.Int`, `netip.Addr` and the errors
made by `errors.New` are examples.

Compare these fields separately:

```go
assert.EqualExportedValues(t, expected, actual)
assert.WithinDuration(t, expected.CreatedAt, actual.CreatedAt, 0)
```

### Zero and the IsZero Method

`Zero` compares a value with the zero value of its type. It does not call the `IsZero` method: `time.Time{}.Local()` may
fail even though its `IsZero` method returns true. Use `assert.True(t, value.IsZero())` in this case.

## See Also

- [Generics Guide](./GENERICS.md) - Type-safe assertions with compile-time checking
- [Usage Guide](./USAGE.md) - API conventions and options
- [Equality assertions](../api/equality.md) - Reference
