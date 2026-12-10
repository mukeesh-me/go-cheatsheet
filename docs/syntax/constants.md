---
title: Constants
---

# Constants

A constant is a value that the compiler knows. It cannot change while the program runs.

## Constant declaration (`const`) {#const-declaration}

The keyword `const` binds names to constant values. The values must be known at compile time.

| Form | Meaning |
|---|---|
| `const Pi = 3.14159` | Untyped constant |
| `const Max int = 100` | Typed constant of type `int` |
| `const a, b = 1, "x"` | Many names; one value for each name |
| `const Big = 1 << 62` | The value can be a constant expression |
| `const n = len("abc")` | Some built-in calls give constants: `len` of a constant string, `min`, `max`, `unsafe.Sizeof` |

```go body imports=fmt
const Pi = 3.14159
const Max int = 100
const greeting, n = "hi", len("hi")
fmt.Println(Pi, Max, greeting, n)
// Output:
// 3.14159 100 hi 2
```

```go norun
// norun: does not compile
// error: is not constant
s := []int{1, 2}
const n = len(s) // len of a slice is not a constant
```

**Watch out:** Only boolean, numeric, rune, and string values can be constants. A slice, map, struct, or pointer constant does not exist.

<DocLink href="https://go.dev/ref/spec#Constant_declarations" />

## Grouped constants (`const ( ... )`) {#grouped-constants}

Parentheses group many constant specifications in one declaration.

| Form | Meaning |
|---|---|
| `const ( A = 1; B = 2 )` | Two constants in one group |
| One specification on each line | The usual layout; `gofmt` aligns the `=` signs |
| `const ()` | An empty group is allowed |

```go
package main

import "fmt"

const (
	KB = 1024
	MB = KB * 1024
	GB = MB * 1024
)

func main() {
	fmt.Println(KB, MB, GB)
	// Output:
	// 1024 1048576 1073741824
}
```

**Watch out:** A group is more than layout. It enables implicit repetition and resets `iota` to 0.

<DocLink href="https://go.dev/ref/spec#Constant_declarations" />

## Typed and untyped constants {#typed-and-untyped}

An untyped constant has no fixed type until it is used. A typed constant has one type.

| Form | Meaning |
|---|---|
| `const x = 10` | Untyped integer constant: fits any numeric type that can hold 10 |
| `const y int32 = 10` | Typed: only `int32` contexts accept it without a conversion |
| `const z = int32(10)` | Typed, by a conversion |
| `const c = 'a'` | Untyped rune constant |

```go body imports=fmt,time
const x = 10
var f float64 = x // untyped 10 becomes float64
var b byte = x
d := x * time.Second
fmt.Println(f, b, d)
// Output:
// 10 10 10s
```

```go norun
// norun: does not compile
// error: mismatched types
const y int32 = 10
var f float64 = 2.5
fmt.Println(f * y)
```

<DocLink href="https://go.dev/ref/spec#Constants" />

## Default types {#default-types}

An untyped constant gets its default type when the context does not give a type.

| Form | Meaning |
|---|---|
| `true`, `1 == 1` | Default type `bool` |
| `'a'` | Default type `rune` |
| `10` | Default type `int` |
| `1.5`, `1e3` | Default type `float64` |
| `2i` | Default type `complex128` |
| `"go"` | Default type `string` |

```go body imports=fmt
a, b, c, d, e, f := true, 'a', 10, 1e3, 2i, "go"
fmt.Printf("%T %T %T %T %T %T\n", a, b, c, d, e, f)
var i any = 1.0
fmt.Printf("%T\n", i)
// Output:
// bool int32 int float64 complex128 string
// float64
```

**Watch out:** `x := 1e3` gives a `float64`, even though the value is a whole number.

<DocLink href="https://go.dev/ref/spec#Constants" />

## Constant expressions {#constant-expressions}

An expression with only constant operands is a constant. The compiler evaluates it exactly.

| Form | Meaning |
|---|---|
| `1 << 100 >> 98` | Exact: untyped integer constants have at least 256 bits |
| `7 / 2` | Integer division of untyped integers: 3 |
| `7 / 2.0` | One operand is a float, so the result is a float: 3.5 |
| `'a' + 1` | A rune and an integer give a rune constant |
| `"go" + "pher"` | String constants can be concatenated |
| `len("abc") == 3` | Comparison gives an untyped boolean constant |

```go body imports=fmt
const big = 1 << 100
fmt.Println(big>>98, 7/2, 7/2.0)
fmt.Println('a'+1, "go"+"pher", len("abc") == 3)
// Output:
// 4 3 3.5
// 98 gopher true
```

**Watch out:** Untyped division is exact only for floats. `1 / 3 * 3` is 0, but `1.0 / 3 * 3` is 1.

<DocLink href="https://go.dev/ref/spec#Constant_expressions" />

## Iota (`iota`) {#iota}

`iota` is the index of the specification in a `const` group: 0, then 1, 2, and so on.

| Form | Meaning |
|---|---|
| `A = iota` | 0 in the first line of a group |
| `B` | The next line repeats `iota`: 1 |
| `_` | Skips a value |
| `C = iota + 1` | An expression with `iota`; the next lines repeat it |
| `X, Y = iota, iota * 10` | `iota` has the same value on one line |

```go body imports=fmt
type Weekday int
const (
	Sunday Weekday = iota
	Monday
	Tuesday
)
const (
	_ = iota // skip 0
	One
	Two
)
fmt.Println(Sunday, Monday, Tuesday, One, Two)
// Output:
// 0 1 2 1 2
```

**Watch out:** `iota` restarts at 0 in each `const` group. Lines without a name still count, so `_` moves it forward.

<DocLink href="https://go.dev/ref/spec#Iota" />

## Iota patterns: bit flags and size units {#iota-patterns}

`iota` in a shift or a multiplication makes bit flags, size units, and enumerations that start at 1.

| Form | Meaning |
|---|---|
| `F = 1 << iota` | Bit flags: 1, 2, 4, 8 |
| `_ = iota; KB = 1 << (10 * iota)` | Size units: 1024, 1048576, ... |
| `A = iota + 1` | Start at 1, so the zero value means "not set" |
| `a, b = iota, -iota` | Two sequences on the same lines |

```go body imports=fmt
const (
	Read = 1 << iota
	Write
	Exec
)
perm := Read | Exec
fmt.Println(Read, Write, Exec, perm&Write != 0)
// Output:
// 1 2 4 false
```

```go body imports=fmt
const (
	_  = iota
	KB = 1 << (10 * iota)
	MB
	GB
)
fmt.Println(KB, MB, GB)
// Output:
// 1024 1048576 1073741824
```

<DocLink href="https://go.dev/ref/spec#Iota" />

## Implicit repetition in a group {#implicit-repetition}

In a `const` group, a line with only names repeats the type and expression of the line above.

| Form | Meaning |
|---|---|
| `A = "x"` then `B` | `B` is also `"x"` |
| `A int8 = 1` then `B` | `B` is also `int8` and 1 |
| `A = iota * 2` then `B` | `B` is `iota * 2` with the next `iota`: 2 |
| `a, b = 1, 2` then `c, d` | The number of names must match |

```go body imports=fmt
const (
	A int8 = 7
	B
	C = "x"
	D
)
fmt.Printf("%v %T %v %v\n", A, B, C, D)
// Output:
// 7 int8 x x
```

**Watch out:** Repetition works only in `const` groups, not in `var` groups. The first line of a group must have a value.

<DocLink href="https://go.dev/ref/spec#Constant_declarations" />

## Constant overflow {#constant-overflow}

An untyped constant never overflows. A typed constant must fit its type, or the program does not compile.

| Form | Meaning |
|---|---|
| `const big = 1 << 100` | Allowed: untyped constants are exact |
| `const b byte = 256` | Error: 256 does not fit in `byte` |
| `var i int = big` | Error: the value does not fit in `int` |
| `float64(big)` | Allowed: the value fits the range of `float64` (it can round) |
| `uint(-1)` | Error: a negative constant does not fit an unsigned type |

```go body imports=fmt
const big = 1 << 100
fmt.Println(float64(big), big>>90)
// Output:
// 1.2676506002282294e+30 1024
```

```go norun
// norun: does not compile
// error: overflows
const b byte = 256
```

**Watch out:** Variables wrap around on overflow at run time. Constants report the error at compile time.

<DocLink href="https://go.dev/ref/spec#Representability" />
