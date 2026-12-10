---
title: Generics
---

# Generics

Type parameters let one function, method, or type work with many types. A constraint limits the allowed types.

## Generic functions (`func F[T any]`) {#generic-functions}

A type parameter list in square brackets after the function name makes a generic function.

| Form | Meaning |
|---|---|
| `func F[T any](x T) T` | One type parameter `T` with the constraint `any` |
| `func F[K comparable, V any](m map[K]V)` | Two type parameters, each with its own constraint |
| `func F[A, B any](a A, b B)` | Grouped names share one constraint |
| `func F[S ~[]E, E any](s S) E` | A constraint can use another type parameter of the list |
| `func F[_ any]()` | A blank type parameter name is allowed |

```go
package main

import "fmt"

func Map[T, U any](s []T, f func(T) U) (r []U) {
	for _, v := range s {
		r = append(r, f(v))
	}
	return r
}

func main() { fmt.Println(Map([]int{1, 2, 3}, func(i int) bool { return i > 1 })) }

// Output: [false true true]
```

**Watch out:** A function literal cannot declare type parameters. Declare a named generic function at package level.

<SinceBadge v="1.18" />

<DocLink href="https://go.dev/ref/spec#Type_parameter_declarations" />

## Generic types (`type T[P any]`) {#generic-types}

A type parameter list after the type name makes a generic type. Each use gives type arguments.

| Form | Meaning |
|---|---|
| `type Stack[T any] []T` | Generic slice type |
| `type Pair[K comparable, V any] struct { Key K; Val V }` | Generic struct type |
| `type Tree[T any] struct { Left, Right *Tree[T] }` | The type can refer to itself in its fields |
| `Stack[int]{}` | Instantiation: all type arguments must be explicit |
| `type T[P *C,] ...` | Trailing comma: stops the compiler from reading `P *C` as an expression |

```go
package main

import "fmt"

type Pair[K comparable, V any] struct {
	Key K
	Val V
}

func main() {
	p := Pair[string, int]{"age", 42}
	ps := []Pair[string, bool]{{"ok", true}}
	fmt.Println(p, ps)
	// Output: {age 42} [{ok true}]
}
```

**Watch out:** The compiler does not infer type arguments of a generic type. `Pair{"age", 42}` does not compile.

<SinceBadge v="1.18" />

<DocLink href="https://go.dev/ref/spec#Type_definitions" />

## Methods on generic types (`func (s *Stack[T]) M()`) {#methods-on-generic-types}

A method of a generic type repeats the type parameters in its receiver. The constraints come from the type.

| Form | Meaning |
|---|---|
| `func (s *Stack[T]) Push(v T)` | Receiver declares `T`; its constraint comes from `Stack` |
| `func (p Pair[K, V]) Swap() Pair[V, K]` | Many receiver type parameters |
| `func (p Pair[A, _]) First() A` | Names can differ from the type declaration; `_` skips one |

```go
package main

import "fmt"

type Stack[T any] []T

func (s *Stack[T]) Push(v T) { *s = append(*s, v) }
func (s Stack[T]) Top() T    { return s[len(s)-1] }

func main() {
	s := Stack[string]{"a"}
	s.Push("b")
	fmt.Println(s.Top(), len(s))
	// Output: b 2
}
```

**Watch out:** The receiver must list one name for each type parameter of the type. `func (s Stack) Len()` does not compile.

<SinceBadge v="1.18" />

<DocLink href="https://go.dev/ref/spec#Method_declarations" />

## Generic methods (`func (x T) M[P any]()`) {#generic-methods}

A generic method declares its own type parameters after the method name. Call it like a generic function.

| Form | Meaning |
|---|---|
| `func (b Box[T]) Apply[U any](f func(T) U) Box[U]` | Generic method on a generic type: `T` from the receiver, `U` from the method |
| `func (r *Rand) N[T ~int](n T) T` | Generic method on a non-generic type |
| `b.Apply(f)` | Call; the compiler infers `U` from the argument |
| `b.Apply[bool]` | Method value with an explicit type argument |
| `Box[int].Apply[string]` | Method expression: the receiver is the first argument |

```go
package main

import "fmt"

type Box[T any] struct{ V T }

func (b Box[T]) Apply[U any](f func(T) U) Box[U] { return Box[U]{f(b.V)} }

func main() {
	b := Box[int]{21}
	s := b.Apply(func(n int) string { return fmt.Sprint(n * 2) })
	isBig := b.Apply[bool]
	fmt.Printf("%q %v\n", s.V, isBig(func(n int) bool { return n > 9 }).V)
	// Output: "42" true
}
```

**Watch out:** A generic method does not implement an interface method. Interface methods cannot declare type parameters.
Older sources say that methods cannot have type parameters. That rule ended in Go 1.27.

<SinceBadge v="1.27" />

<DocLink href="https://go.dev/ref/spec#Method_declarations" />

## Constraints (`[T Constraint]`) {#constraints}

A type constraint is an interface. It gives the set of allowed type arguments and the operations on `T`.

| Form | Meaning |
|---|---|
| `[T any]` | Any type; allows only operations that all types have |
| `[T fmt.Stringer]` | Types with a method `String() string` |
| `[T interface{ ~int \| ~string }]` | Types with underlying type `int` or `string` |
| `[T ~int \| ~string]` | Short form: the `interface{ }` can be left out for one type element |
| `[T interface{ ~int; String() string }]` | Type terms and methods together: both must match |
| `type Number interface{ ~int \| ~float64 }` | A named constraint for reuse |

```go
package main

import "fmt"

type Number interface{ ~int | ~int64 | ~float64 }

func Double[T Number](x T) T { return x * 2 }

func Mid[T Number](a, b T) T { return (a + b) / 2 }

func main() {
	fmt.Println(Double(21), Mid(1.0, 2.0), Mid(int64(4), 8))
	// Output: 42 1.5 6
}
```

**Watch out:** An interface with type terms or `comparable` is a constraint only. `var x Number` does not compile.

<SinceBadge v="1.18" />

<DocLink href="https://go.dev/ref/spec#Type_constraints" />

## Type sets and unions (`A | B`) {#type-sets}

Each interface defines a type set. A union `A | B` allows the types of `A` and the types of `B`.

| Form | Meaning |
|---|---|
| `interface{ int }` | Type set with one type: `int` |
| `interface{ int \| string }` | Union: `int` or `string` |
| `interface{ ~int \| ~int8 \| ~int16 }` | Union of underlying type terms |
| `interface{ M() }` | All types with method `M` |
| `interface{ A; B }` | Intersection: types in both `A` and `B` |
| `interface{ int; string }` | Empty type set: no type can satisfy it |

```go
package main

import "fmt"

type Text interface{ string | []byte }

func Len[T Text](t T) int { return len(t) }

func main() {
	fmt.Println(Len("héllo"), Len([]byte{1, 2}))
	// Output: 6 2
}
```

```go norun
// norun: does not compile
package main

type C interface{ int | ~int }

func main() {}
// error: overlapping terms ~int and int
```

**Watch out:** The terms of a union must not overlap. A union with more than one term cannot contain an interface with methods.

<SinceBadge v="1.18" />

<DocLink href="https://go.dev/ref/spec#General_interfaces" />

## Underlying type terms (`~T`, tilde) {#underlying-type-terms}

The tilde term `~T` allows every type whose underlying type is `T`, including defined types.

| Form | Meaning |
|---|---|
| `int` | Only the type `int` |
| `~int` | `int` and every defined type such as `type Celsius int` |
| `~[]E` | Any slice type with element type `E`, named or not |
| `~string \| ~[]byte` | Strings and byte slices, including defined types |

```go
package main

import "fmt"

type Celsius int

func Double[T ~int](x T) T { return x * 2 }

func main() {
	fmt.Printf("%v %T\n", Double(Celsius(20)), Double(Celsius(20)))
	// Output: 40 main.Celsius
}
```

```go norun
// norun: does not compile
package main

type MyInt int

type C interface{ ~MyInt }

func main() {}
// error: invalid use of ~
```

**Watch out:** In `~T`, the underlying type of `T` must be `T` itself, and `T` cannot be an interface.

<SinceBadge v="1.18" />

<DocLink href="https://go.dev/ref/spec#General_interfaces" />

## `any` and `comparable` {#any-and-comparable}

`any` allows every type. `comparable` allows types that support `==` and `!=`.

| Form | Meaning |
|---|---|
| `any` | Alias for `interface{}`; usable as a type or a constraint |
| `[K comparable]` | Map keys and `==`: numbers, strings, pointers, channels, arrays and structs of comparable types |
| `[T comparable]` with an interface argument | Allowed, but `==` can panic at run time on dynamic types that are not comparable |
| `interface{ comparable; String() string }` | Comparable types with a `String` method |

```go
package main

import "fmt"

func Eq[T comparable](a, b T) bool { return a == b }

func main() {
	fmt.Println(Eq("go", "go"), Eq[any](1, "1"), Eq[[2]int]([2]int{1}, [2]int{1}))
	// Output: true false true
}
```

**Watch out:** Slices, maps, and functions do not satisfy `comparable`. `comparable` is a constraint only, not a value type.
Interface type arguments satisfy `comparable` since Go 1.20.

<SinceBadge v="1.18" />

<DocLink href="https://go.dev/ref/spec#Type_constraints" />

## Ordered types (`cmp.Ordered`) {#cmp-ordered}

`cmp.Ordered` allows all types that support `<`, `<=`, `>`, and `>=`: integers, floats, and strings.

| Form | Meaning |
|---|---|
| `[T cmp.Ordered]` | Allows `<` and the other order operators on `T` |
| `cmp.Compare(a, b)` | Returns -1, 0, or +1 |
| `cmp.Less(a, b)` | Reports whether `a < b`; NaN is less than all other values |
| `slices.Sort(s)`, `slices.Max(s)` | Standard functions that use `cmp.Ordered` |

```go
package main

import (
	"cmp"
	"fmt"
)

func Clamp[T cmp.Ordered](x, lo, hi T) T {
	return max(lo, min(x, hi))
}

func main() {
	fmt.Println(Clamp(15, 0, 10), Clamp("m", "a", "k"), cmp.Compare(2, 1))
	// Output: 10 k 1
}
```

<SinceBadge v="1.21" />

<DocLink href="https://pkg.go.dev/cmp#Ordered" />

## Type inference {#type-inference}

The compiler infers missing type arguments from the function arguments and the constraints.

| Form | Meaning |
|---|---|
| `Max(1, 2)` | `T` inferred from the arguments as `int` |
| `Max(1, 2.5)` | Untyped constants: `T` gets the default type `float64` |
| `F(mySlice)` with `[S ~[]E, E any]` | `S` from the argument, `E` from the constraint `~[]E` |
| `F[[]int](nil)` | Partial list: explicit arguments come first, the rest are inferred |
| `var f func(int) int = Double` | Inferred from the target function type |
| `Apply(s, strconv.Itoa)` | Inferred for a generic function passed as an argument |

```go
package main

import "fmt"

type IDs []int

func First[S ~[]E, E any](s S) (S, E) { return s[:1], s[0] }

func Max[T int | float64](a, b T) T { return max(a, b) }

func main() {
	s, e := First(IDs{7, 8})
	fmt.Printf("%T %T %v\n", s, e, Max(1, 2.5))
	// Output: main.IDs int 2.5
}
```

```go norun
// norun: does not compile
package main

func Zero[T any]() (z T) { return z }

func main() { _ = Zero() }
// error: cannot infer T
```

**Watch out:** Inference uses arguments, not the result type. A function with `T` only in its results needs `Zero[int]()`.

<SinceBadge v="1.18" />

<DocLink href="https://go.dev/ref/spec#Type_inference" />

## Function type inference in assignment contexts {#function-type-inference}

A generic function can stand where a matching function type is expected. The compiler infers the type arguments.

| Form | Meaning |
|---|---|
| `var f Op = Double` | Variable with a known function type (Go 1.21) |
| `apply(Double)` | Argument of a function parameter type (Go 1.21) |
| `[]Op{Double, Triple}` | Elements of a composite literal (Go 1.27) |
| `Op(Double)` | Conversion to a function type (Go 1.27) |
| `ch <- Double` | Send on a channel of function type (Go 1.27) |

```go
package main

import "fmt"

type Op func(int) int

func Double[T ~int | ~float64](x T) T { return x * 2 }
func Same[T any](x T) T               { return x }

func main() {
	ops := []Op{Double, Same}
	m := map[string]Op{"double": Double}
	fmt.Println(ops[0](4), ops[1](5), m["double"](3), Op(Double)(7))
	// Output: 8 5 6 14
}
```

<SinceBadge v="1.27" />

<DocLink href="https://go.dev/ref/spec#Instantiations" />

## Explicit instantiation (`F[int]`, `T[K, V]`) {#instantiation}

Instantiation replaces type parameters with type arguments. Each argument must satisfy its constraint.

| Form | Meaning |
|---|---|
| `F[int](x)` | Call with an explicit type argument |
| `f := F[int]` | A non-generic function value of type `func(int) int` |
| `F[[]int](s)` | Partial list: the remaining type arguments are inferred |
| `Map[string, int]` | Generic type: all type arguments are required |
| `x.M[int]` | Instantiates a generic method |

```go
package main

import "fmt"

func Zero[T any]() T {
	var z T
	return z
}

func main() {
	f := Zero[string]
	fmt.Printf("%T %q %v\n", f, f(), Zero[*int]() == nil)
	// Output: func() string "" true
}
```

```go norun
// norun: does not compile
package main

type List[T any] []T

var l List

func main() {}
// error: cannot use generic type List[T any] without instantiation
```

**Watch out:** `F[]` is not allowed. A partial list has at least the first type argument.

<SinceBadge v="1.18" />

<DocLink href="https://go.dev/ref/spec#Instantiations" />

## Generic type aliases (`type A[P any] = T[P]`) {#generic-type-aliases}

An alias declaration can declare type parameters. Each use of the alias needs type arguments.

| Form | Meaning |
|---|---|
| `type Set[K comparable] = map[K]struct{}` | Generic alias for a type literal |
| `type Vec[T any] = List[T]` | Generic alias for a generic type |
| `type IntList = List[int]` | Non-generic alias for an instantiated type (Go 1.9 and later) |

```go
package main

import "fmt"

type Set[K comparable] = map[K]struct{}

func main() {
	s := Set[string]{"go": {}}
	var m map[string]struct{} = s // the same type, no conversion
	_, ok := m["go"]
	fmt.Println(ok, len(s))
	// Output: true 1
}
```

**Watch out:** You cannot declare methods with a generic alias as the receiver type.
In `type A[P any] = P`, the type cannot be a type parameter of the same declaration.

<SinceBadge v="1.24" />

<DocLink href="https://go.dev/ref/spec#Alias_declarations" />

## Operations on type parameters {#type-parameter-operations}

An operation on a type parameter value must be valid for every type in its type set.

| Form | Meaning |
|---|---|
| `a + b` with `[T ~int \| ~string]` | Allowed: `+` works on every type in the set |
| `a < b` | Needs a constraint such as `cmp.Ordered` |
| `a == b` | Needs `comparable` or a set of comparable types |
| `s[i]`, `len(s)`, `range s` | Needed: types in the set share one underlying type (strings and byte slices can mix for some operations) |
| `T(x)` | Conversion: valid only if `x` converts to every type in the set |
| `x.M()` | Needs `M` in the constraint; fields of a struct type set are not accessible |

```go
package main

import "fmt"

func Concat[T ~string | ~int](a, b T) T { return a + b }
func Sum[S ~[]E, E ~int | ~float64](s S) (t E) {
	for _, v := range s {
		t += v
	}
	return t
}

func main() { fmt.Println(Concat("go", "pher"), Concat(1, 2), Sum([]float64{1, 2.5})) }

// Output: gopher 3 3.5
```

```go norun
// norun: does not compile
package main

func Add[T any](a, b T) T { return a + b }

func main() {}
// error: operator + not defined on a (variable of type T constrained by any)
```

**Watch out:** Older sources describe "core types". Go 1.25 removed core types from the specification. The type set rules replace them.

<SinceBadge v="1.18" />

<DocLink href="https://go.dev/ref/spec#Type_constraints" />

## Zero value of a type parameter (`var zero T`) {#zero-value}

A variable of type `T` starts with the zero value of the type argument. Use it to return "nothing".

| Form | Meaning |
|---|---|
| `var zero T` | Zero value of the type argument: 0, `""`, `nil`, and so on |
| `return *new(T)` | The same value in one expression |
| `(t T, ok bool)` | Named results start as zero values |
| `x == zero` | Allowed only if `T` is comparable |

```go
package main

import "fmt"

func Last[T any](s []T) (T, bool) {
	if len(s) == 0 {
		var zero T
		return zero, false
	}
	return s[len(s)-1], true
}

func main() { fmt.Println(Last([]int{})) }

// Output: 0 false
```

**Watch out:** `nil` is not a valid value for every `T`. `return nil` compiles only if all types in the set can be nil.

<SinceBadge v="1.18" />

<DocLink href="https://go.dev/ref/spec#The_zero_value" />

## Self-referential generic types (`[T C[T]]`) {#self-referential}

A generic type can use itself in its own type parameter list, for example in a constraint.

| Form | Meaning |
|---|---|
| `type Adder[A Adder[A]] interface { Add(A) A }` | The constraint refers to the interface that it defines |
| `func Twice[A Adder[A]](a A) A` | `A` must have a method `Add(A) A` |
| `type Ordered[T interface{ Less(T) bool }] ...` | Without self-reference: the constraint is written in place |

```go
package main

import "fmt"

type Adder[A Adder[A]] interface{ Add(A) A }

type Vec struct{ X, Y int }

func (v Vec) Add(w Vec) Vec { return Vec{v.X + w.X, v.Y + w.Y} }

func Twice[A Adder[A]](a A) A { return a.Add(a) }

func main() { fmt.Println(Twice(Vec{1, 2})) }

// Output: {2 4}
```

**Watch out:** Before Go 1.26, `type Adder[A Adder[A]]` was an "invalid recursive type" error.

<SinceBadge v="1.26" />

<DocLink href="https://go.dev/ref/spec#Type_parameter_declarations" />
