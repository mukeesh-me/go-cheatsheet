---
title: Functions
---

# Functions

A function declaration binds a name to a body of code. Functions are also values that you can store and pass.

## Function declaration (`func`) {#function-declaration}

The `func` keyword declares a function at package level, with parameters, results, and a body.

| Form | Meaning |
|---|---|
| `func f() { ... }` | No parameters, no results |
| `func f(x int) int { ... }` | One parameter, one result |
| `func f(x int) (int, error) { ... }` | Two results: put them in parentheses |
| `func f[T any](x T) T { ... }` | Generic function with a type parameter list (see [Generics](./generics)) |
| `func f(x int) int` | Declaration with no body: the body is in assembly or another language |
| `func main()` | The entry point of package `main`: no parameters, no results |

```go
package main

import "fmt"

func greet(name string) string {
	return "hello, " + name
}

func main() {
	fmt.Println(greet("gopher"))
	// Output:
	// hello, gopher
}
```

**Watch out:** You can declare a function only at package level. Inside a function, use a function literal.
The opening brace must be on the same line as the signature, because of semicolon insertion.

<DocLink href="https://go.dev/ref/spec#Function_declarations" />

## Parameters and grouped parameter types {#parameters}

Each parameter has a name and a type. Adjacent parameters with the same type can share one type.

| Form | Meaning |
|---|---|
| `func f(a int, b int)` | Each parameter with its own type |
| `func f(a, b int)` | Grouped: `a` and `b` are both `int` |
| `func f(a, b int, s string)` | Two groups |
| `func f(int, string)` | No names: all parameters are unnamed |
| `func f(_ int, s string)` | Blank name: the parameter is not used |
| `func f(a int, string)` | Not allowed: use all names or no names |

```go
package main

import "fmt"

func area(w, h float64) float64 { return w * h }

func label(_ int, s string) string { return "[" + s + "]" }

func main() {
	fmt.Println(area(2, 3.5), label(7, "x"))
	// Output:
	// 7 [x]
}
```

**Watch out:** Go passes every argument by value. The function gets a copy of the argument.
To change a variable of the caller, pass a pointer to it.

<DocLink href="https://go.dev/ref/spec#Function_types" />

## Multiple results {#multiple-results}

A function can return more than one value. Put the result types in parentheses.

| Form | Meaning |
|---|---|
| `func f() (int, string)` | Two unnamed results |
| `a, b := f()` | Assigns both results |
| `a, _ := f()` | Discards a result with the blank identifier `_` |
| `g(f())` | Passes all results of `f` as the arguments of `g` |
| `func f() (int, error)` | The usual form: the last result is an `error` |

```go
package main

import "fmt"

func divmod(a, b int) (int, int) { return a / b, a % b }

func main() {
	q, r := divmod(17, 5)
	_, r2 := divmod(9, 4)
	fmt.Println(q, r, r2)
	fmt.Println(divmod(7, 2))
	// Output:
	// 3 2 1
	// 3 1
}
```

**Watch out:** You must use all results or none. `x := divmod(1, 2)` does not compile.
`g(f())` works only when `f()` is the only argument of `g`.

<DocLink href="https://go.dev/ref/spec#Function_types" />

## Named results and bare return {#named-results}

Named results are variables that start at the zero value. A `return` with no operands returns them.

| Form | Meaning |
|---|---|
| `func f() (n int, err error)` | Named results: `n` and `err` are local variables |
| `return` | Bare return: returns the current values of the named results |
| `return 1, nil` | Explicit values: they are assigned to the named results first |
| `func f() (x, y int)` | Grouped named results |

```go
package main

import "fmt"

func split(sum int) (x, y int) {
	x = sum * 4 / 9
	y = sum - x
	return
}

func main() {
	fmt.Println(split(17))
	// Output:
	// 7 10
}
```

**Watch out:** A bare return in a long function hides what it returns. Use it only in short functions.
A deferred function can read and change named results after `return` sets them.

<DocLink href="https://go.dev/ref/spec#Return_statements" />

## Return statement (`return`) {#return}

The `return` statement ends the function and gives the result values to the caller.

| Form | Meaning |
|---|---|
| `return` | In a function with no results, or with named results |
| `return x` | One result |
| `return x, y` | One expression for each result, in order |
| `return f()` | `f` returns the same number and types of results |

```go body imports=fmt
sign := func(n int) string {
	if n < 0 {
		return "negative"
	}
	return "not negative"
}
fmt.Println(sign(-3), sign(2))
// Output:
// negative not negative
```

```go norun
// norun: does not compile
package main

func g(x int) int {
	if x > 0 {
		return 1
	}
}

func main() {}
// error: missing return
```

**Watch out:** A function with results must end in a terminating statement, for example `return` or `panic`.

<DocLink href="https://go.dev/ref/spec#Return_statements" />

## Function call (`f(args)`) {#calls}

A call evaluates the function value and the arguments, then runs the function with copies of the arguments.

| Form | Meaning |
|---|---|
| `f()` | Call with no arguments |
| `f(a, b)` | Arguments match the parameters in order and type |
| `f(a, b,)` | A trailing comma is allowed, for example before a new line |
| `pkg.F(x)` | Call of an exported function of an imported package |
| `f(g())` | The results of `g` become the arguments of `f` |
| `f(x)` with `var f func(int)` nil | Run-time panic |

```go body imports=fmt,strings
s := strings.Repeat("ab", 3)
n := max(
	len(s),
	4,
)
fmt.Println(s, n)
// Output:
// ababab 6
```

**Watch out:** The function value and the arguments are evaluated in the usual order. Then the call runs.
A call to a nil function value causes a run-time panic.

<DocLink href="https://go.dev/ref/spec#Calls" />

## Variadic parameters (`...T`) {#variadic}

A variadic function takes zero or more arguments for its last parameter. Inside, the parameter is a slice.

| Form | Meaning |
|---|---|
| `func f(nums ...int)` | `nums` has type `[]int` |
| `func f(format string, args ...any)` | Fixed parameters first, the variadic parameter last |
| `f()` | `nums` is `nil`, length 0 |
| `f(1, 2, 3)` | `nums` is a new slice `[]int{1, 2, 3}` |

```go body imports=fmt
sum := func(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}
fmt.Println(sum(), sum(1), sum(1, 2, 3))
// Output:
// 0 1 6
```

**Watch out:** Only the last parameter can be variadic. A function has at most one variadic parameter.

<DocLink href="https://go.dev/ref/spec#Passing_arguments_to_..._parameters" />

## Call with a slice (`s...`) {#variadic-call}

The suffix `...` passes an existing slice as the variadic parameter. Go does not make a new slice.

| Form | Meaning |
|---|---|
| `f(s...)` | `s` is a `[]T`; the parameter refers to the same backing array |
| `f(a, s...)` | Fixed arguments first, then the slice |
| `append(b, s...)` | The same form for the built-in `append` |
| `f(1, s...)` for `f(nums ...int)` | Not allowed: you cannot mix single values and `s...` for one variadic parameter |

```go body imports=fmt
double := func(nums ...int) {
	for i := range nums {
		nums[i] *= 2
	}
}
s := []int{1, 2, 3}
double(s...)
fmt.Println(s)
// Output:
// [2 4 6]
```

**Watch out:** The function can change the elements of the caller's slice. Pass `slices.Clone(s)...` to prevent this.
A `[]string` does not convert to `...any`. Copy the elements into a `[]any` first.

<DocLink href="https://go.dev/ref/spec#Passing_arguments_to_..._parameters" />

## Function types (`func(T) R`) {#function-types}

A function type describes the parameter and result types of a function. Parameter names do not matter.

| Form | Meaning |
|---|---|
| `func()` | No parameters, no results |
| `func(int, string) bool` | Two parameters, one result |
| `func(x int) (int, error)` | Names are allowed but are not part of the type |
| `func(...string)` | Variadic function type |
| `type Handler func(string) error` | A named function type |
| `var f func(int) int` | Zero value is `nil` |

```go body imports=fmt
type Op func(int, int) int
var add Op = func(a, b int) int { return a + b }
var f func(int) int
fmt.Printf("%T\n", f)
fmt.Println(add(2, 3), f == nil)
// Output:
// func(int) int
// 5 true
```

<DocLink href="https://go.dev/ref/spec#Function_types" />

## Function values {#function-values}

A function is a value. You can assign it, pass it as an argument, and return it from a function.

| Form | Meaning |
|---|---|
| `g := strings.ToUpper` | Assigns a function to a variable |
| `apply(f, x)` | Passes a function as an argument |
| `func mul(n int) func(int) int` | Returns a function |
| `f == nil` | The only allowed comparison of a function value |

```go body imports=fmt,strings
apply := func(f func(string) string, s string) string {
	return f(s)
}
g := strings.ToUpper
fmt.Println(apply(g, "go"), apply(strings.TrimSpace, "  x  "))
// Output:
// GO x
```

**Watch out:** Function values are not comparable, except to `nil`. They cannot be map keys.

<DocLink href="https://go.dev/ref/spec#Function_types" />

## Function literal (`func(...) {...}`) {#function-literals}

A function literal is a function with no name. You can write it anywhere that an expression is allowed.

| Form | Meaning |
|---|---|
| `f := func(x int) int { return x * x }` | Assigns a function literal to a variable |
| `sort.Slice(s, func(i, j int) bool { ... })` | Passes a function literal as an argument |
| `go func() { ... }()` | Starts a function literal in a new goroutine |
| `defer func() { ... }()` | Defers a function literal |

```go body imports=fmt,slices
square := func(x int) int { return x * x }
s := []string{"ccc", "a", "bb"}
slices.SortFunc(s, func(a, b string) int { return len(a) - len(b) })
fmt.Println(square(4), s)
// Output:
// 16 [a bb ccc]
```

<DocLink href="https://go.dev/ref/spec#Function_literals" />

## Closures {#closures}

A function literal can use variables of the function around it. The variables stay alive as long as the closure.

| Form | Meaning |
|---|---|
| `func() { n++ }` | Uses the variable `n` itself, not a copy |
| `return func() int { ... }` | Returns a closure; its variables survive the outer call |
| `for i := range n { go func() { use(i) }() }` | Each iteration has a new `i` (`go 1.22` or later in `go.mod`) |

```go body imports=fmt
counter := func() func() int {
	n := 0
	return func() int {
		n++
		return n
	}
}
next := counter()
next()
next()
fmt.Println(next(), counter()())
// Output:
// 3 1
```

**Watch out:** With `go 1.21` or earlier in `go.mod`, all iterations of a `for` loop share one variable.
Closures made in such a loop all see the last value.

<SinceBadge v="1.22" mod />

<DocLink href="https://go.dev/ref/spec#Function_literals" />

## Anonymous function called at once {#immediately-invoked}

Add an argument list after a function literal to call it at the same place. This makes a new scope.

| Form | Meaning |
|---|---|
| `func() { ... }()` | Calls the literal with no arguments |
| `v := func() int { ... }()` | Uses the result to set a variable |
| `func(s string) { ... }(msg)` | Passes `msg`, evaluated at once |

```go body imports=fmt
limit := func() int {
	n := 0
	for i := range 5 {
		n += i
	}
	return n
}()
func(msg string) {
	fmt.Println(msg, limit)
}("limit:")
// Output:
// limit: 10
```

**Watch out:** Without the final `()`, the expression is only a function value. A statement with an unused value does not compile.

<DocLink href="https://go.dev/ref/spec#Function_literals" />

## Recursion {#recursion}

A function can call itself. A function literal must first be declared as a variable to call itself.

| Form | Meaning |
|---|---|
| `func fact(n int) int { ... fact(n-1) ... }` | A declared function calls itself by name |
| `var fib func(int) int` then `fib = func(n int) int { ... fib(n-1) ... }` | A recursive function literal |
| `func isEven(n int) bool` and `func isOdd(n int) bool` | Mutual recursion: the order of declarations does not matter |

```go
package main

import "fmt"

func fact(n int) int {
	if n <= 1 {
		return 1
	}
	return n * fact(n-1)
}
func main() {
	fmt.Println(fact(5))
	// Output:
	// 120
}
```

```go body imports=fmt
var fib func(int) int // declare first, so the literal can refer to fib
fib = func(n int) int {
	if n < 2 {
		return n
	}
	return fib(n-1) + fib(n-2)
}
fmt.Println(fib(10))
// Output:
// 55
```

**Watch out:** Implementation detail: Go does not remove tail calls. Goroutine stacks grow, but deep recursion can still fail with a stack overflow.

<DocLink href="https://go.dev/ref/spec#Function_declarations" />

## No default values and no overloading {#no-defaults-no-overloading}

Go has no default parameter values and no function overloading. Each function name in a package is unique.

| Form | Meaning |
|---|---|
| `func f(a int, b int = 2)` | Not allowed: no default values |
| `func f(int)` and `func f(string)` in one package | Not allowed: the name `f` is declared twice |
| `func f(opts ...Option)` | A common replacement: variadic options |
| `func f(cfg Config)` | A common replacement: a struct with useful zero values |
| `func ParseInt`, `func ParseUint` | A common replacement: different names |

```go norun
// norun: does not compile
package main

func f(a int) {}
func f(s string) {}

func main() {}
// error: f redeclared in this block
```

```go norun
// norun: does not compile
package main

func f(a int, b int = 2) {}

func main() {}
// error: syntax error: unexpected =
```

**Watch out:** Methods of different types can have the same name. That is not overloading: each type has its own method set.

<DocLink href="https://go.dev/ref/spec#Declarations_and_scope" />
