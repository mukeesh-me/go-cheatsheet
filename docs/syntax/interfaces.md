---
title: Interfaces
---

# Interfaces

An interface type lists methods. Each type that has these methods implements the interface.

## Interface declaration (`interface`) {#interface-declaration}

Declares a set of methods. A variable of the interface type holds any value that has them.

| Form | Meaning |
|---|---|
| `type I interface { M(x int) string }` | Named interface type with one method |
| `interface { M1(); M2() int }` | Interface type literal, without a name |
| `interface { io.Reader; Close() error }` | An embedded interface and a method |
| `interface{}` | Empty interface. Every type implements it. |
| `interface { ~int \| ~string }` | General interface. Use it only as a type constraint. |

```go body imports=fmt
type Shape interface {
	Area() float64
	Perimeter() float64
}
var s Shape // zero value of an interface is nil
fmt.Println(s == nil)
// Output:
// true
```

**Watch out:** Method names in one interface must be unique and must not be `_`.

<DocLink href="https://go.dev/ref/spec#Interface_types" />

## Implicit implementation {#implicit-implementation}

A type implements an interface when it has all the methods. Go has no `implements` keyword.

| Form | Meaning |
|---|---|
| `T` has every method of `I` | `T` implements `I`. You do not declare it. |
| `var i I = T{}` | Assignment works because `T` implements `I` |
| `i.M()` | Calls the method of the dynamic type of `i` |
| Type `I` is an interface | `I` implements itself and each interface with a subset of its methods |

```go
package main

import "fmt"

type Shape interface{ Area() float64 }
type Rect struct{ W, H float64 }

func (r Rect) Area() float64 { return r.W * r.H }

func main() {
	var s Shape = Rect{W: 2, H: 3} // Rect has Area, so it is a Shape
	fmt.Println(s.Area())
	// Output:
	// 6
}
```

**Watch out:** The method names, parameter types, and result types must match exactly.

<DocLink href="https://go.dev/ref/spec#Implementing_an_interface" />

## Method sets and pointer receivers {#method-sets}

The receiver type of each method decides which of `T` and `*T` implements an interface.

| Form | Meaning |
|---|---|
| `func (t T) M()` | Value receiver. `M` is in the method sets of `T` and `*T`. |
| `func (t *T) M()` | Pointer receiver. `M` is in the method set of `*T` only. |
| `var i I = &T{}` | Works for both receiver kinds |
| `var i I = T{}` | Works only when every method of `I` has a value receiver |

```go
package main

import "fmt"

type Counter struct{ n int }

func (c *Counter) Inc() { c.n++ }

func main() {
	var i interface{ Inc() } = &Counter{} // *Counter has Inc
	i.Inc()
	fmt.Println(i.(*Counter).n)
	// Output:
	// 1
}
```

```go norun
// norun: does not compile
package main

type Counter struct{ n int }

func (c *Counter) Inc() { c.n++ }

var _ interface{ Inc() } = Counter{}

func main() {}
// error: method Inc has pointer receiver
```

**Watch out:** A value in an interface is not addressable. Go cannot take its address to call a pointer method.

<DocLink href="https://go.dev/ref/spec#Method_sets" />

## Generic methods and interfaces {#generic-methods-and-interfaces}

Interface methods cannot declare type parameters. A generic method cannot implement an interface method.

| Form | Meaning |
|---|---|
| `type G[T any] interface { Get() T }` | Allowed: the method uses a type parameter of the interface |
| `interface { M[X any](x X) }` | Not allowed: an interface method with its own type parameters |
| `func (T) M[X any](x X)` | Generic method. It does not implement an interface method `M`. |

```go
package main

import "fmt"

type Getter[T any] interface{ Get() T }
type Box struct{ v int }

func (b Box) Get() int { return b.v }

func main() {
	var g Getter[int] = Box{7} // Box implements Getter[int]
	fmt.Println(g.Get())
	// Output:
	// 7
}
```

```go norun
// norun: does not compile
package main

type Shower interface{ Show(x int) string }
type T struct{}

func (T) Show[X any](x X) string { return "" }

var _ Shower = T{}

func main() {}
// error: wrong type for method Show
```

**Watch out:** Go 1.27 added generic methods. They cannot satisfy an interface, even when the shapes look the same.

<SinceBadge v="1.27" />

<DocLink href="https://go.dev/ref/spec#Basic_interfaces" />

## Embedded interfaces (embedding) {#embedded-interfaces}

Puts the methods of one interface into another interface. The method set is the union.

| Form | Meaning |
|---|---|
| `interface { io.Reader; io.Writer }` | Has `Read` and `Write` |
| `interface { io.Reader; Close() error }` | An embedded interface and an explicit method |
| Same method in two embedded interfaces | Allowed when the signatures are identical |

```go body imports=fmt,io,strings
type ReadCloser interface {
	io.Reader // adds Read
	io.Closer // adds Close
}
var rc ReadCloser = io.NopCloser(strings.NewReader("hi"))
b, _ := io.ReadAll(rc)
fmt.Println(string(b), rc.Close())
// Output:
// hi <nil>
```

**Watch out:** Two embedded methods with the same name and different signatures cause a compile error.

<DocLink href="https://go.dev/ref/spec#Embedded_interfaces" />

## Empty interface (`any`, `interface{}`) {#any}

Holds a value of any type. `any` is an alias for `interface{}`.

| Form | Meaning |
|---|---|
| `any` | Predeclared alias for `interface{}` |
| `interface{}` | The empty interface. It has no methods. |
| `var x any = 42` | `x` holds an `int` value |
| `[]any{1, "a", nil}` | A slice with elements of different types |
| `map[string]any` | A map with values of any type |

```go body imports=fmt
var x any = 42
fmt.Printf("%v %T\n", x, x)
x = "now a string"
fmt.Printf("%v %T\n", x, x)
vals := []any{1, "a", nil, 2.5}
fmt.Println(len(vals))
// Output:
// 42 int
// now a string string
// 4
```

**Watch out:** A `[]string` is not a `[]any`. Copy the elements one by one to convert.

<SinceBadge v="1.18" />

<DocLink href="https://go.dev/ref/spec#Basic_interfaces" />

## Type assertion (`x.(T)`) {#type-assertion}

Gets the dynamic value of an interface as type `T`. It panics if the type does not match.

| Form | Meaning |
|---|---|
| `x.(T)` with a non-interface `T` | The dynamic type of `x` must be identical to `T`. The result has type `T`. |
| `x.(I)` with an interface `I` | The dynamic type of `x` must implement `I`. The result has type `I`. |
| `x.(T)` when `x` is nil | Panics |

```go body imports=fmt
var x any = "hello"
s := x.(string) // s has type string
fmt.Println(len(s))
// Output:
// 5
```

```go body imports=fmt
defer func() { fmt.Println("recovered:", recover()) }()
var x any = 42
_ = x.(string) // panics: the dynamic type is int
// Output:
// recovered: interface conversion: interface {} is int, not string
```

**Watch out:** `x` must have an interface type. `n.(int)` with `n` of type `int` does not compile.

<DocLink href="https://go.dev/ref/spec#Type_assertions" />

## Comma-ok type assertion (`v, ok := x.(T)`) {#comma-ok-assertion}

Tests the dynamic type without a panic. `ok` is false when the type does not match.

| Form | Meaning |
|---|---|
| `v, ok := x.(T)` | `ok` is true and `v` is the value, or `ok` is false and `v` is the zero value of `T` |
| `if v, ok := x.(T); ok { ... }` | Use `v` only when the assertion succeeds |
| `_, ok := x.(I)` | Tests if the dynamic type implements `I` |

```go body imports=fmt,io,os
var x any = os.Stdout
if w, ok := x.(io.Writer); ok {
	fmt.Fprintln(w, "x is an io.Writer")
}
n, ok := x.(int)
fmt.Println(n, ok)
// Output:
// x is an io.Writer
// 0 false
```

<DocLink href="https://go.dev/ref/spec#Type_assertions" />

## Type switch (`switch x.(type)`) {#type-switch}

Selects a case by the dynamic type of an interface value.

| Form | Meaning |
|---|---|
| `switch x.(type) { case T: ... }` | Compares types. No new variable. |
| `switch v := x.(type) { ... }` | Binds `v` in each case |
| `case T:` | One type: `v` has type `T` |
| `case A, B:` | Many types in one case: `v` has the type of `x` |
| `case nil:` | Matches when `x` is a nil interface |
| `default:` | No other case matches: `v` has the type of `x` |
| `switch y := f(); v := y.(type) { ... }` | With a short statement |

```go body imports=fmt
for _, x := range []any{1, "go", 2.5} {
	switch v := x.(type) {
	case int:
		fmt.Println("int:", v+1) // v is an int
	case string, float64:
		fmt.Printf("%T: %v\n", v, v) // v is an any
	}
}
// Output:
// int: 2
// string: go
// float64: 2.5
```

```go body imports=fmt
var x any // nil interface
switch x.(type) {
case nil:
	fmt.Println("nil")
default:
	fmt.Println("something else")
}
// Output:
// nil
```

**Watch out:** `fallthrough` is not allowed in a type switch.

<DocLink href="https://go.dev/ref/spec#Type_switches" />

## Nil interface and interface that holds a nil pointer {#nil-interface}

An interface is nil only when its dynamic type and value are both nil.

| Form | Meaning |
|---|---|
| `var err error` | Nil interface: no type, no value. `err == nil` is true. |
| `var p *T; var err error = p` | Holds type `*T` and a nil pointer. `err == nil` is false. |
| `return nil` | Returns a nil interface |
| `return p` with a nil `p *T` | Returns a non-nil interface |

```go body imports=fmt,strconv
var p *strconv.NumError // nil pointer
var err error = p       // holds type *strconv.NumError and a nil value
fmt.Println(p == nil, err == nil)
fmt.Printf("%T\n", err)
var e2 error // nil interface
fmt.Println(e2 == nil)
fmt.Printf("%T\n", e2)
// Output:
// true false
// *strconv.NumError
// true
// <nil>
```

**Watch out:** In a function that returns `error`, write `return nil`. Do not return a nil pointer of a concrete error type.

<DocLink href="https://go.dev/ref/spec#Comparison_operators" />

## Compile-time implementation check (`var _ I = (*T)(nil)`) {#compile-time-check}

Makes the build fail when a type stops implementing an interface.

| Form | Meaning |
|---|---|
| `var _ I = (*T)(nil)` | `*T` must implement `I`. No value is allocated. |
| `var _ I = T{}` | `T` must implement `I` |
| `var ( _ I = ...; _ J = ... )` | Many checks in one group |

```go
package main

import (
	"bytes"
	"io"
)

// The build fails if a type loses a method.
var (
	_ io.Writer     = (*bytes.Buffer)(nil)
	_ io.ByteReader = (*bytes.Reader)(nil)
)

func main() {}
```

```go norun
// norun: does not compile
package main

import "io"

var _ io.Writer = (*io.SectionReader)(nil)

func main() {}
// error: missing method Write
```

<DocLink href="https://go.dev/ref/spec#Assignability" />

## Comparable constraint (`comparable`) {#comparable}

Permits type arguments that support `==` and `!=`. Use it only as a type constraint.

| Form | Meaning |
|---|---|
| `func F[T comparable](a, b T) bool` | `a == b` is allowed in `F` |
| `type Set[K comparable] map[K]bool` | A type parameter used as a map key needs `comparable` |
| `F[any](x, y)` | `any` satisfies `comparable`. `==` can panic at run time. |
| `a == b` with interface values | True when the dynamic types are identical and the values are equal |

```go
package main

import "fmt"

func Equal[T comparable](a, b T) bool { return a == b }

func main() {
	fmt.Println(Equal(1, 1), Equal("a", "b"))
	fmt.Println(Equal[any](1, "1")) // different dynamic types
	// Output:
	// true false
	// false
}
```

```go body imports=fmt
defer func() { fmt.Println("panic:", recover()) }()
var a, b any = []int{1}, []int{1}
fmt.Println(a == b) // slices are not comparable
// Output:
// panic: runtime error: comparing uncomparable type []int
```

**Watch out:** Since Go 1.20, `any` and other interfaces satisfy `comparable`. A comparison can then panic.

<SinceBadge v="1.18" />

<DocLink href="https://go.dev/ref/spec#Type_constraints" />

## Common interfaces (`error`, `fmt.Stringer`, `io.Reader`, `io.Writer`) {#common-interfaces}

Small interfaces from the language and the standard library. Implement them to work with many packages.

| Form | Meaning |
|---|---|
| `error` | `Error() string`. Predeclared. |
| `fmt.Stringer` | `String() string`. The `fmt` print functions call it. |
| `io.Reader` | `Read(p []byte) (n int, err error)` |
| `io.Writer` | `Write(p []byte) (n int, err error)` |
| `io.Closer` | `Close() error` |
| `io.ReadWriter`, `io.ReadCloser` | Combinations made with embedded interfaces |

```go
package main

import "fmt"

type Celsius float64

func (c Celsius) String() string { return fmt.Sprintf("%.1f°C", float64(c)) }

func main() {
	var err error = fmt.Errorf("disk %d full", 2)
	fmt.Println(Celsius(21.5), err.Error()) // fmt calls String
	// Output:
	// 21.5°C disk 2 full
}
```

```go body imports=io,os,strings
var r io.Reader = strings.NewReader("copy me\n")
var w io.Writer = os.Stdout
io.Copy(w, r)
// Output:
// copy me
```

**Watch out:** Inside a `String` method, do not print the receiver with `%v`. This calls `String` again without end.

<DocLink href="https://pkg.go.dev/io#Reader" />
