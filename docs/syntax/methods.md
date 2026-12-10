---
title: Methods
---

# Methods

A method is a function with a receiver. The method belongs to the receiver base type.

## Method declaration (`func (r T) M()`) {#method-declaration}

A method declaration has a receiver section before the method name. It binds the method to a defined type.

| Form | Meaning |
|---|---|
| `func (p Point) M() { ... }` | Value receiver `p` of type `Point` |
| `func (p *Point) M() { ... }` | Pointer receiver `p` of type `*Point` |
| `func (Point) M() { ... }` | No receiver name: the body does not use the receiver |
| `func (_ Point) M() { ... }` | Blank receiver name, the same effect |
| `func (s Stack[T]) M() { ... }` | Receiver of a generic type: list its type parameters |
| `x.M()` | Calls the method `M` on the value `x` |

```go
package main

import "fmt"

type Point struct{ X, Y float64 }

func (p Point) Sum() float64 { return p.X + p.Y }

func main() {
	p := Point{1, 2}
	fmt.Println(p.Sum())
	// Output:
	// 3
}
```

**Watch out:** A struct type cannot have a field and a method with the same name.
Method names of one type must be unique. Go has no method overloading.

<DocLink href="https://go.dev/ref/spec#Method_declarations" />

## Value receivers {#value-receivers}

A value receiver gets a copy of the value. Changes to the copy do not reach the caller.

| Form | Meaning |
|---|---|
| `func (c Counter) Get() int` | Reads the copy; the caller's value does not change |
| `v.Get()` | Calls with a copy of `v` |
| `p.Get()` with `p *Counter` | Also allowed: Go uses `(*p).Get()` |

```go
package main

import "fmt"

type Counter struct{ n int }

func (c Counter) Inc() { c.n++ } // changes the copy only

func main() {
	c := Counter{}
	c.Inc()
	fmt.Println(c.n)
	// Output:
	// 0
}
```

**Watch out:** A value receiver copies the whole value on each call. A large struct makes each call slower.

<DocLink href="https://go.dev/ref/spec#Method_declarations" />

## Pointer receivers {#pointer-receivers}

A method with a pointer receiver can change the value. Go takes the address for you on addressable values.

| Form | Meaning |
|---|---|
| `func (c *Counter) Inc()` | `c` points to the caller's value |
| `v.Inc()` with an addressable `v` | Go uses `(&v).Inc()` |
| `p.Inc()` with `p *Counter` | Calls with the pointer |
| `Counter{}.Inc()` | Not allowed: a composite literal value is not addressable |
| `m[k].Inc()` with a map of `Counter` | Not allowed: a map element is not addressable |

```go
package main

import "fmt"

type Counter struct{ n int }

func (c *Counter) Inc() { c.n++ }

func main() {
	c := Counter{}
	c.Inc() // the same as (&c).Inc()
	fmt.Println(c.n)
	// Output:
	// 1
}
```

```go norun
// norun: does not compile
package main

type Counter struct{ n int }

func (c *Counter) Inc() { c.n++ }

func main() {
	Counter{}.Inc()
}
// error: cannot call pointer method Inc on Counter
```

**Watch out:** Use a pointer receiver when the method changes the value, or when the value is large.
If one method of a type has a pointer receiver, use pointer receivers for all its methods.

<DocLink href="https://go.dev/ref/spec#Method_declarations" />

## Method sets {#method-sets}

The method set of a type lists the methods that the type has. It decides which interfaces the type implements.

| Form | Meaning |
|---|---|
| Method set of `T` | Methods with receiver `T` |
| Method set of `*T` | Methods with receiver `T` and methods with receiver `*T` |
| Method set of an interface | The methods of the interface |
| `var i I = T{}` | Allowed only if the method set of `T` has all methods of `I` |
| `var i I = &T{}` | Uses the method set of `*T`, which is larger |

```go
package main

import "fmt"

type T struct{}

func (T) A() string  { return "A" }
func (*T) B() string { return "B" }

func main() {
	var a interface{ A() string } = T{}  // T has A
	var b interface{ B() string } = &T{} // *T has A and B
	fmt.Println(a.A(), b.B())
	// Output: A B
}
```

```go norun
// norun: does not compile
package main

type T struct{}

func (*T) B() {}

var _ interface{ B() } = T{}

func main() {}
// error: method B has pointer receiver
```

**Watch out:** The call `v.B()` works on an addressable `T`, but `T` still does not implement `interface{ B() }`.
Embedded fields add promoted methods to the method set. See [Structs](./structs).

<DocLink href="https://go.dev/ref/spec#Method_sets" />

## Method values (`x.M`) {#method-values}

A method value `x.M` is a function value bound to the receiver `x`. Go evaluates and saves `x` at once.

| Form | Meaning |
|---|---|
| `f := x.M` | `f()` calls `x.M()` with the saved receiver |
| `f := v.M` with a value receiver | Saves a copy of `v`; later changes to `v` do not show |
| `f := v.M` with a pointer receiver | Saves `&v`; later changes to `v` show |
| `go x.M()`, `defer x.M()` | Method values in call statements |
| `f := i.M` with an interface `i` | Saves the dynamic value of `i` |

```go
package main

import "fmt"

type Greeter struct{ name string }

func (g Greeter) Hello() string { return "hi " + g.name }

func main() {
	g := Greeter{"ann"}
	f := g.Hello // receiver g is copied now
	g.name = "bob"
	fmt.Println(f(), "|", g.Hello())
	// Output: hi ann | hi bob
}
```

**Watch out:** `f := i.M` panics at once if `i` is a nil interface value. The panic does not wait for the call.

<DocLink href="https://go.dev/ref/spec#Method_values" />

## Method expressions (`T.M`, `(*T).M`) {#method-expressions}

A method expression `T.M` is a function. Its first parameter is the receiver, and the method parameters follow.

| Form | Meaning |
|---|---|
| `T.M` | Function with type `func(T, params) results` |
| `(*T).M` | Function with type `func(*T, params) results`; works for value and pointer receivers |
| `T.M` for a pointer method `M` | Not allowed: `M` is not in the method set of `T` |
| `I.M` with an interface type `I` | Function with type `func(I, params) results` |

```go
package main

import "fmt"

type Num int

func (n Num) Double() Num { return n * 2 }
func (n *Num) Inc()       { *n++ }

func main() {
	n := Num(4)
	(*Num).Inc(&n)
	fmt.Println(Num.Double(n))
	// Output: 10
}
```

**Watch out:** The parentheses in `(*T).M` are required. `*T.M` means `*(T.M)`.

<DocLink href="https://go.dev/ref/spec#Method_expressions" />

## Methods on non-struct types {#non-struct-methods}

Any defined type can have methods, not only structs. Slices, maps, functions, and numbers can have them.

| Form | Meaning |
|---|---|
| `type Celsius float64` | A method on a numeric type |
| `type IntList []int` | A method on a slice type |
| `type Set map[string]bool` | A method on a map type |
| `type Op func(int) int` | A method on a function type |

```go
package main

import "fmt"

type Celsius float64

func (c Celsius) String() string { return fmt.Sprintf("%.1f C", float64(c)) }

func main() {
	fmt.Println(Celsius(21.5)) // fmt calls the String method
	// Output:
	// 21.5 C
}
```

```go
package main

import "fmt"

type Op func(int) int

func (f Op) Twice(x int) int { return f(f(x)) }

func main() {
	inc := Op(func(x int) int { return x + 1 })
	fmt.Println(inc.Twice(5))
	// Output:
	// 7
}
```

**Watch out:** A type definition `type T U` does not copy the methods of `U`. An alias `type T = U` keeps them.

<DocLink href="https://go.dev/ref/spec#Method_declarations" />

## Receiver base type rules {#receiver-rules}

The receiver base type is a defined type of the same package. It cannot be a pointer or interface.

| Form | Meaning |
|---|---|
| `func (t T) M()` with `T` in this package | Allowed |
| `func (i int) M()` | Not allowed: `int` is not declared in this package |
| `func (t time.Time) M()` | Not allowed: `time.Time` belongs to package `time` |
| `type P *T`, then `func (p P) M()` | Not allowed: the base type is a pointer type |
| `type I interface{...}`, then `func (i I) M()` | Not allowed: the base type is an interface type |
| `type MyTime time.Time` | The usual fix: define a new type in your package |

```go
package main

import (
	"fmt"
	"strings"
)

type Upper string // a new defined type in this package

func (u Upper) Shout() string { return strings.ToUpper(string(u)) + "!" }

func main() {
	fmt.Println(Upper("go").Shout())
	// Output: GO!
}
```

```go norun
// norun: does not compile
package main

func (i int) Double() int { return i * 2 }

func main() {}
// error: cannot define new methods on non-local type int
```

<DocLink href="https://go.dev/ref/spec#Method_declarations" />

## Methods of generic types {#generic-type-methods}

A method of a generic type lists the type parameters of the type in its receiver, without constraints.

| Form | Meaning |
|---|---|
| `func (s *Stack[T]) Push(v T)` | Declares `T` for the method; the constraint comes from the type |
| `func (p Pair[K, V]) Key() K` | One name for each type parameter of the type |
| `func (p Pair[K, _]) Key() K` | Blank name for a type parameter that the method does not use |
| `func (p Pair[A, B]) Swap() Pair[B, A]` | The names do not need to match the type declaration |

```go
package main

import "fmt"

type Stack[T any] struct{ items []T }

func (s *Stack[T]) Push(v T) { s.items = append(s.items, v) }
func (s *Stack[T]) Len() int { return len(s.items) }

func main() {
	var s Stack[string]
	s.Push("a")
	fmt.Println(s.Len())
	// Output: 1
}
```

**Watch out:** `func (s Stack[int]) M()` does not declare a method for `Stack[int]` only.
It declares a type parameter with the name `int`, which shadows the predeclared type.

<SinceBadge v="1.18" />

<DocLink href="https://go.dev/ref/spec#Method_declarations" />

## Generic methods (`func (r T) M[P any]()`) {#generic-methods}

A generic method declares its own type parameters after the method name. Instantiate it before you call or use it.

| Form | Meaning |
|---|---|
| `func (b Box) As[T any]() T` | Generic method on a non-generic type |
| `func (p Pair[A]) Map[B any](f func(A) B) Pair[B]` | Receiver type parameters and method type parameters together |
| `x.Map(f)` | Call; type arguments are inferred from the arguments |
| `x.As[int]()` | Call with explicit type arguments |
| `f := x.As[int]` | Method value: instantiate first |
| `f := Box.As[int]` | Method expression with type arguments |

```go
package main

import "fmt"

type Pair[A any] struct{ a, b A }

func (p Pair[A]) Map[B any](f func(A) B) Pair[B] { return Pair[B]{f(p.a), f(p.b)} }

func main() {
	p := Pair[int]{1, 2}
	q := p.Map(func(x int) string { return fmt.Sprint(x * 10) })
	fmt.Printf("%q %q\n", q.a, q.b)
	// Output:
	// "10" "20"
}
```

```go
package main

import "fmt"

type Box struct{ v int }

func (b Box) As[T ~int | ~float64]() T { return T(b.v) }

func main() {
	b := Box{3}
	f := b.As[float64] // method value: instantiate first
	fmt.Println(b.As[int](), f()/2)
	// Output:
	// 3 1.5
}
```

```go norun
// norun: does not compile
package main

type Box struct{}

func (Box) Get[T any]() (t T) { return }

func main() {
	f := Box{}.Get
	_ = f
}
// error: without instantiation
```

**Watch out:** Interface methods cannot have type parameters. So a generic method never implements an interface method.
See [Generics](./generics) for constraints and type inference.

<SinceBadge v="1.27" />

<DocLink href="https://go.dev/ref/spec#Method_declarations" />
