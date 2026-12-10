---
title: Predeclared constants and nil
---

# Predeclared constants and nil

The universe block defines `true`, `false`, `iota`, and `nil`.

## Boolean constants (`true`, `false`) {#true-false}

`true` and `false` are untyped boolean constants. They take type `bool` unless the context needs another boolean type.

| Form | Meaning |
|---|---|
| `true`, `false` | The two untyped boolean constants |
| `x := true` | `x` has type `bool` |
| `type Flag bool; var f Flag = true` | Untyped constant converts to a defined boolean type |
| `a < b` | Comparison gives an untyped boolean value |

```go body imports=fmt
type Flag bool
var f Flag = true
x := false
fmt.Printf("%v %v %T\n", f, x, x)
// Output:
// true false bool
```

**Watch out:** `true` and `false` are not keywords. A local name can hide them, but you should not do it.

<DocLink href="https://go.dev/ref/spec#Constants" />

## Constant generator (`iota`) {#iota}

`iota` is an untyped integer constant. In a `const` group it counts specs from 0.

| Form | Meaning |
|---|---|
| `iota` | Index of the current `ConstSpec`, starting at 0 |
| `A = iota` | `A` is 0; next lines repeat the expression |
| `_ = iota` | Skip a value |
| `KB = 1 << (10 * (iota + 1))` | Use `iota` in an expression |

```go body imports=fmt
const (
	A = iota
	B
	_
	D
)
const E = iota
fmt.Println(A, B, D, E)
// Output:
// 0 1 3 0
```

**Watch out:** `iota` is valid only inside a constant declaration. It restarts at 0 in each `const` group. See [Constants](../syntax/constants#iota) for patterns.

<DocLink href="https://go.dev/ref/spec#Iota" />

## Nil (`nil`) {#nil}

`nil` is the zero value of pointers, slices, maps, channels, functions, interfaces, and `unsafe.Pointer`. It has no type.

| Form | Meaning |
|---|---|
| `*T`, `[]T`, `map[K]V`, `chan T`, `func()`, `unsafe.Pointer` | Types that can be `nil` |
| `error`, `any`, other interfaces | Interface types can be `nil` |
| `p == nil` | Compare a value with `nil`; no other comparison is allowed |
| `var x = nil` | Not valid: `nil` has no type to infer |
| `string`, `int`, `struct`, array | Cannot be `nil` |

```go body imports=fmt
var p *int
var s []int
var m map[string]int
var c chan int
var f func()
var e error
fmt.Println(p == nil, s == nil, m == nil, c == nil, f == nil, e == nil)
fmt.Println(len(s), len(m), m["a"])
// Output:
// true true true true true true
// 0 0 0
```

```go norun
// norun: does not compile
x := nil
_ = x
// error: use of untyped nil in assignment
```

**Watch out:** An interface that holds a nil pointer is not nil. See [Nil interface](../syntax/interfaces#nil-interface). Writing to a nil map, or closing a nil channel, panics.

<DocLink href="https://go.dev/ref/spec#Predeclared_identifiers" />
