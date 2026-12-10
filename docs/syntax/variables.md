---
title: Variables and declarations
---

# Variables and declarations

A variable stores a value of one type. Declare it with `var`, or with `:=` inside a function.

## Variable declaration (`var`) {#var}

Declares one or more variables with a type, an initial value, or both.

| Form | Meaning |
|---|---|
| `var x T` | Variable of type `T`. Its value is the zero value of `T`. |
| `var x T = v` | Type `T` and initial value `v` |
| `var x = v` | The type comes from `v`. An untyped constant gives its default type. |
| `var a, b T` | Two variables of type `T` |
| `var a, b = 1, "s"` | One value for each name, in order. The types can differ. |
| `var _ = f()` | Calls `f` and discards the result |

```go body imports=fmt
var n int
var s string = "go"
var f = 1.5
var a, b int = 1, 2
var c, d = true, 'x'
fmt.Println(n, s, f, a, b, c, d)
fmt.Printf("%T %T\n", f, d)
// Output:
// 0 go 1.5 1 2 true 120
// float64 int32
```

**Watch out:** A local variable that you declare but do not use is a compile error. An unused package-level variable is allowed.

<DocLink href="https://go.dev/ref/spec#Variable_declarations" />

## Grouped declaration (`var ( ... )`) {#grouped-var}

Puts many variable specifications in one `var` block with parentheses.

| Form | Meaning |
|---|---|
| `var ( a int; b = 2 )` | Each line in the parentheses is one specification |
| `var ( x, y = 1, 2 )` | A specification can declare more than one name |
| `const ( ... )`, `type ( ... )`, `import ( ... )` | The same grouped form for other declarations |

```go
package main

import "fmt"

var (
	name  = "gopher"
	count int
	x, y  = 1, 2
)

func main() {
	fmt.Println(name, count, x+y)
	// Output:
	// gopher 0 3
}
```

<DocLink href="https://go.dev/ref/spec#Variable_declarations" />

## Short variable declaration (`:=`) {#short-variable-declaration}

Declares and initializes variables inside a function. The types come from the values.

| Form | Meaning |
|---|---|
| `x := v` | The same as `var x = v` |
| `a, b := 1, "s"` | Many names, one value for each |
| `v, ok := m[k]` | Comma-ok form: also works with type assertions and receives |
| `n, err := f()` | Names for the results of a function call |
| `_, err := f()` | Discards the first result |

```go body imports=fmt,strconv
x := 10
name, age := "Ana", 30
n, err := strconv.Atoi("42")
fmt.Println(x, name, age, n, err)
// Output:
// 10 Ana 30 42 <nil>
```

```go norun
// norun: does not compile
// error: syntax error: non-declaration statement outside function body
package main

x := 1

func main() {}
```

**Watch out:** `:=` works only inside a function. At package level, use `var`.
At least one name on the left side must be new in the current block.

<DocLink href="https://go.dev/ref/spec#Short_variable_declarations" />

## Redeclaration with `:=` {#redeclaration}

A short variable declaration can reuse a name from the same block if at least one name is new.

| Form | Meaning |
|---|---|
| `a, err := f()` then `b, err := g()` | `b` is new. `err` is assigned, not declared again. |
| `x := 1` then `x := 2` | Compile error: no new variables on the left side |
| `x := 1` then `x = 2` | Assignment: use `=` when all names exist |

```go body imports=fmt,strconv
a, err := strconv.Atoi("1")
b, err := strconv.Atoi("x") // b is new, err is reused
fmt.Println(a, b, err != nil)
// Output:
// 1 0 true
```

```go norun
// norun: does not compile
// error: no new variables on left side of :=
package main

func main() {
	x := 1
	x := 2
	_ = x
}
```

**Watch out:** Redeclaration happens only in the same block. In an inner block, `:=` declares a new variable that shadows the outer one.

<DocLink href="https://go.dev/ref/spec#Short_variable_declarations" />

## Assignment (`=`) {#assignment}

Stores new values in variables, pointer targets, slice elements, map entries, or struct fields.

| Form | Meaning |
|---|---|
| `x = v` | Assigns `v` to `x`. The types must be assignable. |
| `a, b = 1, 2` | Multiple assignment: one value for each operand |
| `a, b = f()` | Assigns the results of a call with many results |
| `_ = v` | Evaluates `v` and discards it |
| `p.f, s[i], m[k], *ptr = ...` | Any addressable operand, a map index, or the blank identifier |
| `x op= v` | Assignment operator, see [Operators](./operators) |

```go body imports=fmt
var x int
x = 5
s := []int{0, 0}
m := map[string]int{}
s[1], m["k"] = 7, 8
var a, b int
a, b = x, x*2
fmt.Println(x, s, m, a, b)
// Output:
// 5 [0 7] map[k:8] 5 10
```

**Watch out:** You cannot assign to a field of a struct that is stored in a map: `m[k].f = v` does not compile.

<DocLink href="https://go.dev/ref/spec#Assignment_statements" />

## Multiple assignment and swap (`a, b = b, a`) {#swap}

Evaluates all right-side values first, then assigns them. This makes a swap without a temporary variable.

| Form | Meaning |
|---|---|
| `a, b = b, a` | Swaps `a` and `b` |
| `s[i], s[j] = s[j], s[i]` | Swaps two elements |
| `a, b, c = b, c, a` | Rotates three values |
| `i, s[i] = 1, 9` | Index operands are evaluated before any assignment |

```go body imports=fmt
a, b := 1, 2
a, b = b, a
s := []string{"x", "y", "z"}
s[0], s[2] = s[2], s[0]
i := 0
i, s[i] = 1, "w" // s[0] gets "w": the index uses the old i
fmt.Println(a, b, s, i)
// Output:
// 2 1 [w y x] 1
```

<DocLink href="https://go.dev/ref/spec#Assignment_statements" />

## Zero values {#zero-values}

A variable without an initial value holds the zero value of its type.

| Form | Meaning |
|---|---|
| `bool` | `false` |
| integer types, `byte`, `rune`, `uintptr` | `0` |
| `float32`, `float64` | `0` (prints as `0`) |
| `complex64`, `complex128` | `(0+0i)` |
| `string` | `""` (empty string) |
| pointer, slice, map, channel, function, interface | `nil` |
| array `[N]T` | `N` zero values of `T` |
| struct | Each field holds its zero value |

```go body imports=fmt
var (
	b  bool
	i  int
	f  float64
	c  complex128
	s  string
	p  *int
	sl []int
	m  map[string]int
	a  [2]int
	st struct{ X int }
)
fmt.Println(b, i, f, c, s == "", p, sl == nil, m == nil, a, st)
// Output:
// false 0 0 (0+0i) true <nil> true true [0 0] {0}
```

**Watch out:** You can read a nil map, and you can append to a nil slice. A write to a nil map causes a run-time panic.

<DocLink href="https://go.dev/ref/spec#The_zero_value" />

## Declarations in a source file {#declarations}

Constant, type, and variable declarations can occur at package level or in a function.

| Form | Meaning |
|---|---|
| `const`, `type`, `var` | Allowed at package level and inside a function body |
| `func f() { ... }` | Function declaration: package level only |
| `func (r T) m() { ... }` | Method declaration: package level only |
| `x := v` | Short variable declaration: inside a function only |

```go
package main

import "fmt"

const limit = 3 // package level

type pair struct{ a, b int }

func main() {
	type local struct{ n int } // a type declared in a function
	var v = local{n: limit * 2}
	fmt.Println(pair{}, v)
	// Output:
	// {0 0} {6}
}
```

**Watch out:** A function literal can occur inside a function. A named function declaration cannot.

<DocLink href="https://go.dev/ref/spec#Declarations_and_scope" />

## Package-level variables {#package-level}

A variable declared outside any function is visible in the whole package. It exists for the whole program.

| Form | Meaning |
|---|---|
| `var x = v` | Package-level variable. `:=` is not allowed here. |
| `var X = v` | Exported: other packages can use it as `pkg.X` |
| Initialization order | Dependencies first, then the order of declaration |
| `func init() { ... }` | Runs after all package-level variables are initialized |

```go
package main

import "fmt"

var total = a + b // initialized after a and b
var a = 1
var b = twice(a)

func twice(n int) int { return n * 2 }

func main() {
	fmt.Println(a, b, total)
	// Output:
	// 1 2 3
}
```

**Watch out:** Every goroutine can read and write a package-level variable. Protect shared writes with a lock or a channel.

<DocLink href="https://go.dev/ref/spec#Package_initialization" />

## Shadowing with `:=` in `if` and `for` {#shadowing}

A `:=` in an inner block or a statement header declares a new variable that hides the outer one.

| Form | Meaning |
|---|---|
| `if x := f(); x > 0 { ... }` | `x` exists only in the `if`, `else if`, and `else` blocks |
| `for i := 0; i < n; i++ { ... }` | `i` exists only in the loop |
| `x := 1` then `{ x := 2 }` | The inner `x` is a different variable |
| `err = f()` instead of `err := f()` | Use `=` to change the outer variable |

```go body imports=fmt
x := 1
if x := 2; x > 1 {
	fmt.Println("inner", x)
}
for x := 0; x < 1; x++ {
	fmt.Println("loop", x)
}
fmt.Println("outer", x)
// Output:
// inner 2
// loop 0
// outer 1
```

**Watch out:** A common bug: `if v, err := f(); ...` declares a new `err`. The outer `err` keeps its old value.

<DocLink href="https://go.dev/ref/spec#Declarations_and_scope" />
