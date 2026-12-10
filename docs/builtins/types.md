---
title: Predeclared types
---

# Predeclared types

Every type name that Go defines in the universe block, with size, zero value, and range.

## All predeclared types {#overview}

One table of all predeclared types. See [Types and conversions](../syntax/types-and-conversions) for conversion rules.

| Form | Meaning |
|---|---|
| `bool` | 1 byte (Implementation detail); zero `false`; values `true`, `false` |
| `string` | 16 bytes on 64-bit platforms (Implementation detail); zero `""`; immutable bytes |
| `int`, `uint`, `uintptr` | 32 or 64 bits (implementation-specific); zero `0` |
| `int8`, `int16`, `int32`, `int64` | 1, 2, 4, 8 bytes; zero `0`; -2^(n-1) to 2^(n-1)-1 |
| `uint8`, `uint16`, `uint32`, `uint64` | 1, 2, 4, 8 bytes; zero `0`; 0 to 2^n-1 |
| `float32`, `float64` | 4, 8 bytes; zero `0`; IEEE 754 |
| `complex64`, `complex128` | 8, 16 bytes; zero `(0+0i)`; two floats |
| `byte`, `rune` | Aliases of `uint8` and `int32` |
| `error`, `any`, `comparable` | Interfaces; zero `nil` (`comparable` is a constraint only) |

```go body imports=fmt,unsafe
fmt.Println(unsafe.Sizeof(int8(0)), unsafe.Sizeof(int16(0)), unsafe.Sizeof(float64(0)))
fmt.Println(unsafe.Sizeof(complex64(0)), unsafe.Sizeof(complex128(0)))
// Output:
// 1 2 8
// 8 16
```

**Watch out:** The spec fixes the sizes of the sized numeric types only. The sizes of `bool`, `string`, and `int` can change by platform.

<DocLink href="https://go.dev/ref/spec#Size_and_alignment_guarantees" />

## Boolean (`bool`) {#bool}

`bool` holds `true` or `false`. Comparisons produce untyped boolean values.

| Form | Meaning |
|---|---|
| `var b bool` | Zero value is `false` |
| `a && b`, `a \|\| b` | Logical AND and OR; the right side may be skipped |
| `!b` | Logical NOT |
| `bool(1)` | Not valid: no conversion from numbers |

```go body imports=fmt
var ok bool
n := 3
ok = n > 2 && n < 5
fmt.Println(ok, !ok)
// Output:
// true false
```

**Watch out:** Go has no truthy values. `if n {` does not compile for an integer `n`.

<DocLink href="https://go.dev/ref/spec#Boolean_types" />

## String (`string`) {#string}

`string` holds an immutable sequence of bytes, usually UTF-8 text. `len` counts bytes.

| Form | Meaning |
|---|---|
| `var s string` | Zero value is `""` (not nil) |
| `len(s)` | Number of bytes |
| `s[i]` | Byte at index `i`, of type `byte` |
| `s + t` | Concatenation |
| `s == t`, `s < t` | Comparison in byte order |

```go body imports=fmt
s := "héllo"
fmt.Println(len(s), len([]rune(s)), s[0])
fmt.Println(s > "hz", s+"!")
// Output:
// 6 5 104
// true héllo!
```

**Watch out:** You cannot assign to `s[i]`. See [Strings, bytes, and runes](../syntax/strings-bytes-runes) for more.

<DocLink href="https://go.dev/ref/spec#String_types" />

## Integer types (`int`, `uint`, `int8` ... `uint64`) {#integers}

Integer types hold whole numbers. Package `math` has constants for the limits.

| Form | Meaning |
|---|---|
| `int`, `uint` | 32 or 64 bits, set by the platform |
| `int8`, `int16`, `int32`, `int64` | Signed; `math.MinInt8` to `math.MaxInt8`, and so on |
| `uint8`, `uint16`, `uint32`, `uint64` | Unsigned; 0 to `math.MaxUint8`, and so on |
| `math.MaxInt`, `math.MinInt`, `math.MaxUint` | Limits of `int` and `uint` on this platform |
| `math.MaxInt64` | 9223372036854775807 |

```go body imports=fmt,math
fmt.Println(math.MinInt8, math.MaxInt8, math.MaxUint8)
fmt.Println(math.MaxInt16, math.MaxInt32, math.MaxUint32)
fmt.Println(int64(math.MinInt64), uint64(math.MaxUint64))
var x int8 = math.MaxInt8
x++
fmt.Println(x)
// Output:
// -128 127 255
// 32767 2147483647 4294967295
// -9223372036854775808 18446744073709551615
// -128
```

**Watch out:** Integer overflow wraps around without error. A constant that does not fit is a compile error.

<DocLink href="https://go.dev/ref/spec#Numeric_types" />

## Floating-point types (`float32`, `float64`) {#floats}

`float32` and `float64` follow IEEE 754. A floating-point literal defaults to `float64`.

| Form | Meaning |
|---|---|
| `float32` | About 7 decimal digits; max `math.MaxFloat32` (about 3.4e38) |
| `float64` | About 15 decimal digits; max `math.MaxFloat64` (about 1.8e308) |
| `math.Inf(1)`, `math.NaN()` | Infinity and not-a-number values |
| `x != x` | True only when `x` is NaN |

```go body imports=fmt,math
var f float32 = 0.1
fmt.Println(float64(f) == 0.1, f == 0.1)
fmt.Println(math.MaxFloat32, math.MaxFloat64)
n := math.NaN()
fmt.Println(n == n, n != n)
// Output:
// false true
// 3.4028234663852886e+38 1.7976931348623157e+308
// false true
```

**Watch out:** Float division by zero gives `+Inf` or `NaN`. Integer division by zero panics.

<DocLink href="https://go.dev/ref/spec#Numeric_types" />

## Complex types (`complex64`, `complex128`) {#complex-types}

Complex types hold a real and an imaginary part. `complex64` uses `float32` parts; `complex128` uses `float64`.

| Form | Meaning |
|---|---|
| `complex128` | Default type of an untyped complex constant such as `1 + 2i` |
| `complex(r, i)` | Builds a complex value from two floats |
| `real(c)`, `imag(c)` | Extract the parts |
| `c1 == c2` | Comparison; only `==` and `!=` are defined |

```go body imports=fmt
c := complex(3, 4)
fmt.Println(c, real(c), imag(c))
var d complex64 = 1 + 2i
fmt.Printf("%v %T\n", d*d, d)
// Output:
// (3+4i) 3 4
// (-3+4i) complex64
```

**Watch out:** Complex values have no `<` or `>`. Package `math/cmplx` has the math functions.

<DocLink href="https://go.dev/ref/spec#Numeric_types" />

## Aliases (`byte`, `rune`) {#byte-rune}

`byte` is an alias for `uint8`. `rune` is an alias for `int32` and holds one Unicode code point.

| Form | Meaning |
|---|---|
| `byte` | Same type as `uint8`; use for raw data |
| `rune` | Same type as `int32`; use for characters |
| `'a'` | Untyped rune constant; default type `rune` |
| `[]byte(s)`, `[]rune(s)` | Convert a string to bytes or code points |

```go body imports=fmt
var b byte = 'A'
var r rune = '世'
fmt.Println(b, r, string(r))
fmt.Printf("%T %T\n", b, r)
// Output:
// 65 19990 世
// uint8 int32
```

**Watch out:** `%T` prints `uint8` and `int32`. The names `byte` and `rune` are only spellings. See [Strings, bytes, and runes](../syntax/strings-bytes-runes).

<DocLink href="https://go.dev/ref/spec#Numeric_types" />

## Pointer-sized integer (`uintptr`) {#uintptr}

`uintptr` is an unsigned integer big enough to hold the bits of a pointer. It is not a pointer.

| Form | Meaning |
|---|---|
| `uintptr(unsafe.Pointer(p))` | Address of `p` as a number |
| `unsafe.Sizeof(uintptr(0))` | 4 or 8 bytes, set by the platform |

```go body imports=fmt,unsafe
x := 42
u := uintptr(unsafe.Pointer(&x))
fmt.Println(u != 0, unsafe.Sizeof(u) == unsafe.Sizeof(&x))
// Output:
// true true
```

**Watch out:** A `uintptr` does not keep an object alive. The garbage collector can free or move the object. See [Types and conversions](../syntax/types-and-conversions#uintptr).

<DocLink href="https://go.dev/ref/spec#Numeric_types" />

## Error interface (`error`) {#error}

`error` is a predeclared interface with one method, `Error() string`. A nil `error` means success.

| Form | Meaning |
|---|---|
| `type error interface { Error() string }` | The definition |
| `errors.New("msg")` | Makes a simple error value |
| `fmt.Errorf("x: %w", err)` | Makes an error that wraps `err` |
| `err != nil` | The usual failure check |

```go body imports=errors,fmt
var err error
fmt.Println(err == nil)
err = errors.New("disk full")
fmt.Println(err, err.Error())
// Output:
// true
// disk full disk full
```

**Watch out:** A nil pointer of a concrete error type, stored in an `error`, is not nil. See [Nil interface](../syntax/interfaces#nil-interface).

<DocLink href="https://go.dev/ref/spec#Errors" />

## Empty interface (`any`) {#any}

`any` is an alias for `interface{}`. Every type satisfies it.

| Form | Meaning |
|---|---|
| `any` | Same type as `interface{}` |
| `var v any = 1` | Holds a value of any type |
| `v.(int)` | Type assertion to get the value back |
| `[]any{1, "a"}` | Slice of mixed values |

```go body imports=fmt
var v any = 7
fmt.Printf("%T %v\n", v, v)
v = "hi"
s, ok := v.(string)
_, isInt := v.(int)
fmt.Println(s, ok, isInt)
// Output:
// int 7
// hi true false
```

<SinceBadge v="1.18" />

<DocLink href="https://go.dev/ref/spec#Interface_types" />

## Comparable constraint (`comparable`) {#comparable}

`comparable` is a constraint for type parameters. It allows `==` and `!=` on values of the parameter type.

| Form | Meaning |
|---|---|
| `[K comparable]` | `K` must support `==` |
| `comparable` as a variable type | Not valid; use it only as a constraint |
| `Eq[string]` | Strictly comparable types satisfy it |
| `Eq[any]` (Go 1.20+) | Interfaces satisfy it; comparing can panic at run time |

```go
package main

import "fmt"

func Eq[T comparable](a, b T) bool { return a == b }

func main() {
	fmt.Println(Eq("a", "a"), Eq[any](1, "x"))
	// Output:
	// true false
}
```

**Watch out:** Before Go 1.20, interface types did not satisfy `comparable`. A comparison of non-comparable dynamic values panics. See [Comparable constraint](../syntax/interfaces#comparable).

<SinceBadge v="1.18" />

<DocLink href="https://go.dev/ref/spec#Type_constraints" />
