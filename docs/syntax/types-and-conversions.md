---
title: Types and conversions
---

# Types and conversions

Every value has one type. Go never converts between types for you: write the conversion `T(x)`.

## Type names and type literals {#types}

A type is a type name, a generic type with type arguments, or a type literal.

| Form | Meaning |
|---|---|
| `int`, `MyType` | Type name: a predeclared or a declared type |
| `pkg.Type` | Qualified type name from another package |
| `List[int]` | Generic type with type arguments |
| `[4]T`, `[]T`, `map[K]V`, `chan T` | Array, slice, map, and channel type literals |
| `*T`, `func(T) R`, `struct{ ... }`, `interface{ ... }` | Pointer, function, struct, and interface type literals |
| `(T)` | Parentheses around a type, for example `(*T)` |

```go body imports=fmt,time
var a [2]int
var p *string
var f func(int) bool
var d time.Duration
var m map[string][]int
var s struct{ X, Y int }
fmt.Printf("%T|%T|%T|%T|%T|%T\n", a, p, f, d, m, s)
// Output:
// [2]int|*string|func(int) bool|time.Duration|map[string][]int|struct { X int; Y int }
```

<DocLink href="https://go.dev/ref/spec#Types" />

## Numeric types {#numeric-types}

Integer types have a fixed size and a sign or no sign. Floating-point and complex types follow IEEE 754.

| Form | Meaning |
|---|---|
| `int8` | 8 bits: -128 to 127 |
| `int16` | 16 bits: -32768 to 32767 |
| `int32` | 32 bits: -2147483648 to 2147483647 |
| `int64` | 64 bits: -9223372036854775808 to 9223372036854775807 |
| `uint8` | 8 bits: 0 to 255 |
| `uint16` | 16 bits: 0 to 65535 |
| `uint32` | 32 bits: 0 to 4294967295 |
| `uint64` | 64 bits: 0 to 18446744073709551615 |
| `int`, `uint` | 32 or 64 bits, the same size for both. The size depends on the platform. |
| `uintptr` | Unsigned integer large enough to hold the bits of a pointer value |
| `float32`, `float64` | IEEE 754 binary floating-point numbers of 32 and 64 bits |
| `complex64`, `complex128` | Real and imaginary parts of type `float32` or `float64` |

```go body imports=fmt,math
fmt.Println(math.MinInt8, math.MaxInt8, math.MaxUint8)
fmt.Println(math.MinInt16, math.MaxInt16, math.MaxUint16)
fmt.Println(int64(math.MinInt64), int64(math.MaxInt64))
fmt.Println(uint64(math.MaxUint64))
a, b := 0.1, 0.2
fmt.Println(float32(a), a+b)
// Output:
// -128 127 255
// -32768 32767 65535
// -9223372036854775808 9223372036854775807
// 18446744073709551615
// 0.1 0.30000000000000004
```

**Watch out:** `int` and `int64` are different types, even on a 64-bit platform. Convert explicitly between them.

<DocLink href="https://go.dev/ref/spec#Numeric_types" />

## Aliases `byte` and `rune` {#byte-and-rune}

`byte` is another name for `uint8`. `rune` is another name for `int32` and holds one Unicode code point.

| Form | Meaning |
|---|---|
| `byte` | Alias for `uint8`. Use it for raw data, for example `[]byte`. |
| `rune` | Alias for `int32`. Use it for Unicode code points. |
| `'a'` | Untyped rune constant. Its default type is `rune`. |
| `var b byte = 'a'` | A rune constant fits in a `byte` when its value is at most 255 |

```go body imports=fmt
var b byte = 'A'
var u uint8 = b // same type: no conversion
r := 'é'
fmt.Printf("%T %T %d %c\n", u, r, r, r)
fmt.Println([]byte("hé"), []rune("hé"))
// Output:
// uint8 int32 233 é
// [104 195 169] [104 233]
```

**Watch out:** `%T` prints `uint8` and `int32`, not `byte` and `rune`, because an alias is the same type.

<DocLink href="https://go.dev/ref/spec#Numeric_types" />

## Type `uintptr` {#uintptr}

`uintptr` is an unsigned integer that can hold a pointer value as a number.

| Form | Meaning |
|---|---|
| `uintptr(unsafe.Pointer(p))` | The address of `p` as an integer |
| `unsafe.Sizeof(x)` | Returns a `uintptr` |
| `reflect.Value.Pointer()` | Returns a `uintptr` |

```go body imports=fmt,unsafe
var x int32
size := unsafe.Sizeof(x)
fmt.Printf("%T %d\n", size, size)
// Output:
// uintptr 4
```

**Watch out:** A `uintptr` is a number, not a reference. The garbage collector does not keep the object alive for it.
See [Reflection and unsafe](./reflection-and-unsafe) for the rules.

<DocLink href="https://go.dev/ref/spec#Numeric_types" />

## Conversion (`T(x)`) {#conversion}

A conversion changes the type of an expression to the type `T`.

| Form | Meaning |
|---|---|
| `T(x)` | Converts `x` to type `T` |
| `(*T)(p)` | Parentheses are necessary when the type starts with `*` |
| `(<-chan int)(ch)` | Parentheses are necessary when the type starts with `<-` |
| `(func())(f)` | Parentheses are necessary for a function type without a result |
| `T(x,)` | A trailing comma is allowed |

```go body imports=fmt
type Celsius float64
var f float64 = 21.5
c := Celsius(f)
n := 7
x := float64(n) / 2
p := (*int)(&n)
fmt.Println(c, x, *p)
// Output:
// 21.5 3.5 7
```

**Watch out:** A conversion is not a type assertion. Use `x.(T)` to get the dynamic value out of an interface.

<DocLink href="https://go.dev/ref/spec#Conversions" />

## No implicit conversion {#no-implicit-conversion}

Go does not convert between named types or numeric types automatically. Each mix of types needs an explicit conversion.

| Form | Meaning |
|---|---|
| `i + f` with `int` and `float64` | Compile error: mismatched types |
| `float64(i) + f` | Correct: both operands have type `float64` |
| `var d time.Duration = n` with `n int` | Compile error. Write `time.Duration(n)`. |
| `x + 1.0` with `x float32` | Allowed: an untyped constant takes the type of the other operand |

```go norun
// norun: does not compile
// error: invalid operation: i + f (mismatched types int and float64)
package main

func main() {
	i, f := 1, 2.5
	_ = i + f
}
```

```go body imports=fmt,time
n := 3
d := time.Duration(n) * time.Second
var x float32 = 1.5
fmt.Println(d, x+1) // the constant 1 becomes a float32
// Output:
// 3s 2.5
```

<DocLink href="https://go.dev/ref/spec#Conversions" />

## Numeric conversions {#numeric-conversions}

A conversion between numeric types changes the representation. It can drop bits or the fraction.

| Form | Meaning |
|---|---|
| `int8(x)` with an integer `x` | Keeps the low bits. A large value wraps around. |
| `int(f)` with a float `f` | Drops the fraction: the result rounds toward zero |
| `float64(i)` | Nearest representable `float64` value |
| `float32(d)` with a `float64` `d` | Rounds to `float32` precision |
| `int8(200)` with a constant | Compile error: the constant overflows `int8` |

```go body imports=fmt
x := 200
f := -2.7
var big int64 = 1 << 40
fmt.Println(int8(x), uint8(x+100), int(f), int32(big))
d := 0.1
fmt.Println(float64(float32(d)) == d, float64(float32(d)))
// Output:
// -56 44 -2 0
// false 0.10000000149011612
```

**Watch out:** If a float value does not fit in the integer type, the result value depends on the implementation.
A numeric conversion never causes a panic.

<DocLink href="https://go.dev/ref/spec#Conversions" />

## String, byte slice, and rune slice conversions {#string-conversions}

Conversions between `string`, `[]byte`, and `[]rune` copy the data. `[]rune` decodes UTF-8 into code points.

| Form | Meaning |
|---|---|
| `[]byte(s)` | The UTF-8 bytes of `s`, in a new slice |
| `string(b)` | A new string from the bytes in `b` |
| `[]rune(s)` | One rune for each UTF-8 encoded code point |
| `string(rs)` | UTF-8 encodes each rune of `rs` |
| `string(r)` with a `rune` | A one-character string |
| `string(i)` with an `int` | Also gives a character, not digits. `go vet` reports it. Use `strconv.Itoa`. |

```go body imports=fmt,strconv
s := "héllo"
b := []byte(s)
rs := []rune(s)
fmt.Println(len(b), len(rs), string(rs[1]))
b[0] = 'H' // s does not change: b is a copy
fmt.Println(string(b), s)
fmt.Println(string(rune(65)), strconv.Itoa(65))
// Output:
// 6 5 é
// Héllo héllo
// A 65
```

**Watch out:** An invalid UTF-8 byte sequence becomes `U+FFFD` (`�`) in a conversion to `[]rune`.

<DocLink href="https://go.dev/ref/spec#Conversions_to_and_from_a_string_type" />

## Conversion from slice to array (`[N]T(s)`) {#slice-to-array}

A slice converts to an array type, which copies, or to an array pointer type, which shares the backing array.

| Form | Meaning |
|---|---|
| `[N]T(s)` | New array with a copy of the first `N` elements |
| `(*[N]T)(s)` | Pointer to the backing array of `s` |
| `len(s) < N` | Run-time panic |

```go body imports=fmt
s := []byte("abcd")
a := [2]byte(s)
p := (*[4]byte)(s)
p[0] = 'X'
fmt.Println(string(a[:]), string(s))
// Output:
// ab Xbcd
```

**Watch out:** The pointer form needs Go 1.17. The array form needs Go 1.20. See [Slices](./slices) for more examples.

<SinceBadge v="1.20" />

<DocLink href="https://go.dev/ref/spec#Conversions_from_slice_to_array_or_array_pointer" />

## Type definition (`type T U`) {#type-definitions}

Makes a new, different type with the same underlying type as `U`. The new type has its own method set.

| Form | Meaning |
|---|---|
| `type T U` | New defined type `T` with the underlying type of `U` |
| `type ( A int; B string )` | Grouped type declarations |
| `type Point struct{ X, Y int }` | Names a struct type |
| `type List[T any] []T` | Generic type, see [Generics](./generics) |
| `U(t)`, `T(u)` | Conversion in both directions is allowed |

```go
package main

import "fmt"

type Celsius float64

func (c Celsius) String() string { return fmt.Sprintf("%.1f°C", float64(c)) }

type Temp Celsius // new type: it does not get the String method

func main() {
	fmt.Println(Celsius(20), Temp(20))
	// Output:
	// 20.0°C 20
}
```

**Watch out:** A defined type does not get the methods of its source type. An embedded field in a struct keeps its promoted methods.

<DocLink href="https://go.dev/ref/spec#Type_definitions" />

## Type alias (`type T = U`) {#type-aliases}

Gives a second name to an existing type. `T` and `U` are the same type.

| Form | Meaning |
|---|---|
| `type T = U` | Alias: `T` and `U` are identical, with the same methods |
| `type MyErr = error` | An alias for an interface type |
| `type Old = newpkg.New` | Moves a type to a new package and keeps the old name |

```go body imports=fmt
type Name = string
type Label string
var n Name = "go"
var s string = n // no conversion: same type
var l Label = Label(s)
fmt.Printf("%T %T %v\n", n, s, l)
// Output:
// string string go
```

**Watch out:** You cannot declare methods on an alias of a type from another package, such as `type B = strings.Builder`.

<DocLink href="https://go.dev/ref/spec#Alias_declarations" />

## Generic type alias (`type A[P any] = T`) {#generic-type-aliases}

An alias declaration can have type parameters. Each use of the alias needs type arguments.

| Form | Meaning |
|---|---|
| `type Set[K comparable] = map[K]struct{}` | Generic alias for a map type |
| `type Vec[T any] = []T` | Generic alias for a slice type |
| `Set[string]` | Instantiation: the same type as `map[string]struct{}` |

```go
package main

import "fmt"

type Set[K comparable] = map[K]struct{}

func main() {
	s := Set[string]{"a": {}}
	var m map[string]struct{} = s // the same type
	m["b"] = struct{}{}
	fmt.Println(len(s))
	// Output:
	// 2
}
```

<SinceBadge v="1.24" />

<DocLink href="https://go.dev/ref/spec#Alias_declarations" />

## Underlying type {#underlying-types}

Each type has an underlying type. It decides the operations, conversions, and assignability of the type.

| Form | Meaning |
|---|---|
| `int`, `string`, `[]T`, `struct{...}` | Predeclared types and type literals are their own underlying type |
| `type T U` | The underlying type of `T` is the underlying type of `U` |
| `type A = B` | An alias has the same underlying type as `B` |
| `~int` in a constraint | All types whose underlying type is `int`, see [Generics](./generics) |

```go body imports=fmt
type MyInt int
type YourInt MyInt // underlying type: int
var y YourInt = 3
fmt.Println(y+1, int(y)*2) // YourInt has the operators of int
// Output:
// 4 6
```

<DocLink href="https://go.dev/ref/spec#Underlying_types" />

## Assignability {#assignability}

A value `x` is assignable to a variable of type `T` when one of a few rules applies.

| Form | Meaning |
|---|---|
| Identical types | `x` has type `T` |
| Same underlying type | At least one of the two types is not a named type, for example `[]int` |
| Interface | `T` is an interface and `x` implements it |
| Channel | `chan T` is assignable to `<-chan T` and `chan<- T` |
| `nil` | Assignable to pointer, function, slice, map, channel, and interface types |
| Untyped constant | The value is representable in `T` |

```go body imports=fmt
type IDs []int
var ids IDs = []int{1, 2} // []int is not a named type
var e error = fmt.Errorf("x")
ch := make(chan int, 1)
var recv <-chan int = ch
var f float64 = 3 // untyped constant
fmt.Println(ids, e, cap(recv), f)
// Output:
// [1 2] x 1 3
```

**Watch out:** Two named types with the same underlying type are not assignable. `type A int` and `type B int` need a conversion.

<DocLink href="https://go.dev/ref/spec#Assignability" />

## Comparable types {#comparable-types}

Values of a comparable type work with `==` and `!=` and can be map keys.

| Form | Meaning |
|---|---|
| Boolean, numeric, string, pointer, channel | Comparable |
| Interface | Comparable. Panics at run time if the dynamic types are not comparable. |
| Struct, array | Comparable when all fields or elements are comparable |
| Slice, map, function | Not comparable. You can compare them only to `nil`. |
| `comparable` | Constraint for type parameters, see [Generics](./generics) |

```go body imports=fmt
type P struct{ X, Y int }
fmt.Println(P{1, 2} == P{1, 2}, [2]string{"a"} == [2]string{"a", ""})
var a, b any = 1, 1
fmt.Println(a == b)
defer func() { fmt.Println("panic:", recover() != nil) }()
var s1, s2 any = []int{1}, []int{1}
fmt.Println(s1 == s2) // slices in interfaces: run-time panic
// Output:
// true true
// true
// panic: true
```

**Watch out:** A struct with a slice, map, or function field is not comparable. It cannot be a map key.

<DocLink href="https://go.dev/ref/spec#Comparison_operators" />
