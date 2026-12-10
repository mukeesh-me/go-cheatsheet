---
title: Pointers
---

# Pointers

A pointer holds the address of a variable. Through the pointer, code reads and writes that variable.

## Pointer types (`*T`) {#pointer-types}

A pointer type `*T` describes pointers to variables of type `T`. The zero value is `nil`.

| Form | Meaning |
|---|---|
| `*T` | Pointer to a variable of type `T`; `T` is the base type |
| `var p *T` | Nil pointer: it points to nothing |
| `**T` | Pointer to a pointer to `T` |
| `[]*T`, `map[K]*T` | Slice or map of pointers |

```go body imports=fmt
var p *int
var pp **int
x := 5
p = &x
pp = &p
fmt.Printf("%T %T %v\n", p, pp, **pp)
// Output:
// *int **int 5
```

<DocLink href="https://go.dev/ref/spec#Pointer_types" />

## Address operator (`&x`) {#address}

The address operator `&` gives a pointer to its operand.

| Form | Meaning |
|---|---|
| `&x` | Pointer to variable `x` |
| `&s[i]`, `&a.f` | Pointer to a slice element or a struct field |
| `&T{...}` | Pointer to a new variable that holds the composite literal |
| `&m[k]`, `&f()`, `&42` | Not valid: the operand is not addressable |

```go body imports=fmt
type Point struct{ X, Y int }
x := 1
p := &x
pt := Point{1, 2}
py := &pt.Y
q := &Point{X: 3}
*py = 20
fmt.Println(*p, pt, q.X)
// Output:
// 1 {1 20} 3
```

**Watch out:** It is safe to return the address of a local variable. The variable stays alive while a pointer refers to it.
Implementation detail: the compiler decides if the variable goes on the stack or the heap.

<DocLink href="https://go.dev/ref/spec#Address_operators" />

## Dereference (`*p`) {#dereference}

The `*` operator before a pointer gives the variable that the pointer points to.

| Form | Meaning |
|---|---|
| `*p` | The variable that `p` points to |
| `*p = v` | Writes through the pointer |
| `*p++`, `*p += 2` | Changes the variable through the pointer |
| `**pp` | Two levels of indirection |

```go body imports=fmt
x := 10
p := &x
*p = 20
*p++
inc := func(n *int) { *n += 5 }
inc(&x)
fmt.Println(x, *p)
// Output:
// 26 26
```

**Watch out:** `*p` on a nil pointer causes a run-time panic. `*p++` increments `*p`, not `p`.

<DocLink href="https://go.dev/ref/spec#Address_operators" />

## Allocate with `new` (make vs new) {#new}

The built-in `new(T)` allocates a zeroed variable of type `T` and returns a pointer to it.

| Form | Meaning |
|---|---|
| `p := new(T)` | `p` has type `*T`; `*p` is the zero value of `T` |
| `p := &T{}` | Same result for a struct, array, slice, or map type |
| `make([]T, n)`, `make(map[K]V)`, `make(chan T)` | `make` initializes a slice, map, or channel and returns it, not a pointer |
| `new([]int)` | Pointer to a nil slice; seldom useful |

```go body imports=fmt
p := new(int)
*p = 3
type Point struct{ X, Y int }
q := new(Point)
q.X = 1
m := make(map[string]int)
m["a"] = 1
fmt.Println(*p, *q, m)
// Output:
// 3 {1 0} map[a:1]
```

**Watch out:** `new(map[string]int)` gives a pointer to a nil map; a write through it panics. Use `make` for maps, slices, and channels.

<DocLink href="https://go.dev/ref/spec#Allocation" />

## `new` with an expression (`new(expr)`) {#new-expression}

`new(x)` with an expression allocates a variable of the type of `x`, set to the value of `x`.

| Form | Meaning |
|---|---|
| `new(42)` | `*int` that points to 42; an untyped constant gets its default type |
| `new("hi")` | `*string` that points to `"hi"` |
| `new(f())` | Pointer to a new variable that holds the result of `f()` |
| `new(int64(5))` | Use a conversion to get another type |
| `new(nil)` | Not valid |

```go body imports=fmt
type Config struct {
	Name    *string
	Retries *int
}
c := Config{Name: new("api"), Retries: new(3)}
big := new(int64(1 << 40))
fmt.Println(*c.Name, *c.Retries, *big)
fmt.Printf("%T\n", new(true))
// Output:
// api 3 1099511627776
// *bool
```

**Watch out:** Older code uses a helper such as `func ptr[T any](v T) *T { return &v }` for the same result.

<SinceBadge v="1.26" />

<DocLink href="https://go.dev/ref/spec#Allocation" />

## Nil pointer (`nil`) {#nil}

The zero value of a pointer type is `nil`. A nil pointer points to no variable.

| Form | Meaning |
|---|---|
| `var p *T` | `p == nil` is true |
| `p == nil`, `p != nil` | Tests a pointer before use |
| `*p`, `p.f` on a nil `p` | Run-time panic: nil pointer dereference |
| `p.M()` on a nil `p` | Allowed for a pointer receiver; the method gets `nil` |

```go body imports=fmt
var p *int
fmt.Println(p == nil)
defer func() {
	fmt.Println(recover())
}()
fmt.Println(*p)
// Output:
// true
// runtime error: invalid memory address or nil pointer dereference
```

**Watch out:** An interface that holds a nil pointer is not equal to `nil`. See [Interfaces](./interfaces).

<DocLink href="https://go.dev/ref/spec#Pointer_types" />

## No pointer arithmetic {#no-arithmetic}

Go does not allow arithmetic on pointers. Use slice indices instead.

| Form | Meaning |
|---|---|
| `p + 1`, `p++` | Not valid on a pointer |
| `&s[i+1]` | Pointer to the next element of a slice |
| `unsafe.Add(ptr, n)` | Arithmetic on `unsafe.Pointer` only; see [Reflection and unsafe](./reflection-and-unsafe) |

```go norun
// norun: does not compile
x := [2]int{1, 2}
p := &x[0]
p++
// error: invalid operation: p++ (non-numeric type *int)
```

```go body imports=fmt
s := []int{10, 20, 30}
p := &s[0]
next := &s[1]
fmt.Println(*p, *next)
// Output:
// 10 20
```

<DocLink href="https://go.dev/ref/spec#Arithmetic_operators" />

## Pointer to struct (`&T{}`, `p.f`) {#pointer-to-struct}

A pointer to a struct gives access to its fields with `p.f`. Go dereferences the pointer for you.

| Form | Meaning |
|---|---|
| `p := &T{A: 1}` | Pointer to a new struct value |
| `p.A` | The same as `(*p).A` |
| `p.A = 2` | Changes the struct that `p` points to |
| `[]*T{{A: 1}}` | Elided `&T{A: 1}` in a slice literal |

```go body imports=fmt
type Node struct {
	Val  int
	Next *Node
}
list := &Node{1, &Node{2, nil}}
for n := list; n != nil; n = n.Next {
	fmt.Print(n.Val, " ")
}
fmt.Println()
// Output:
// 1 2
```

<DocLink href="https://go.dev/ref/spec#Selectors" />

## Pointer receivers (`func (p *T) M()`) {#pointer-receivers}

A method with a pointer receiver can change the value. Go takes the address of an addressable value for you.

| Form | Meaning |
|---|---|
| `func (c *T) M()` | Pointer receiver: `M` can change `*c` |
| `func (c T) M()` | Value receiver: `M` gets a copy |
| `v.M()` with `v` of type `T` | The same as `(&v).M()` when `v` is addressable |
| `p.M()` with `p` of type `*T` | Calls a value method on `*p` |

```go
package main

import "fmt"

type Counter struct{ n int }

func (c *Counter) Inc()      { c.n++ }
func (c Counter) Value() int { return c.n }

func main() {
	var c Counter
	c.Inc() // (&c).Inc(): c is addressable
	fmt.Println(c.Value())
	// Output: 1
}
```

**Watch out:** A map element or a function result is not addressable. `m[k].Inc()` does not compile for a pointer method. See [Methods](./methods).

<DocLink href="https://go.dev/ref/spec#Method_declarations" />

## When to use a pointer {#when-to-use}

Use a pointer to share a variable, to change it in a function, or to avoid a large copy.

| Form | Meaning |
|---|---|
| `func f(p *T)` | `f` must change the caller's value |
| `func f(v T)` | `f` reads a small value; a copy is cheap and safe |
| `*T` field | Optional value: `nil` means "not set" |
| `[]T`, `map[K]V`, `chan T` | Already refer to shared data; a pointer is seldom needed |
| Type with a `sync.Mutex` | Always share it with a pointer, never copy it |

```go body imports=fmt
type Score struct{ Points int }
addValue := func(s Score) { s.Points += 10 }
addPointer := func(s *Score) { s.Points += 10 }
s := Score{}
addValue(s)
fmt.Println(s.Points)
addPointer(&s)
fmt.Println(s.Points)
// Output:
// 0
// 10
```

**Watch out:** Use one kind of receiver for all methods of a type. Mixed receivers make the method sets hard to predict.

<DocLink href="https://go.dev/doc/faq#methods_on_values_or_pointers" />
