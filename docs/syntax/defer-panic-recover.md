---
title: defer, panic, and recover
---

# defer, panic, and recover

`defer` runs a call when the function returns. `panic` stops normal execution. `recover` stops a panic.

## Defer statement (`defer`) {#defer}

Schedules a function call to run when the surrounding function returns. Deferred calls run in last-in, first-out order.

| Form | Meaning |
|---|---|
| `defer f(x)` | Calls `f(x)` when the surrounding function returns |
| `defer func() { ... }()` | Defers a function literal. Note the call parentheses at the end. |
| `defer mu.Unlock()` | Defers a method call. Common after `mu.Lock()`. |
| `defer f.Close()` | Releases a resource on every return path |
| Many `defer` statements | They run in reverse order: last in, first out (LIFO) |

```go body imports=fmt
defer fmt.Println("deferred 1")
defer fmt.Println("deferred 2")
defer fmt.Println("deferred 3")
fmt.Println("body")
// Output:
// body
// deferred 3
// deferred 2
// deferred 1
```

**Watch out:** Deferred calls also run when the function panics. The result values of the deferred call are discarded.
The expression must be a function or method call. Some built-ins, such as `len`, are not allowed.

<DocLink href="https://go.dev/ref/spec#Defer_statements" />

## Deferred arguments are evaluated at once {#defer-arguments}

The function value and the arguments of a deferred call are evaluated when `defer` runs, not when the call runs.

| Form | Meaning |
|---|---|
| `defer fmt.Println(x)` | Uses the value of `x` at the `defer` statement |
| `defer func() { fmt.Println(x) }()` | The closure reads `x` when it runs: the final value |
| `defer obj.M()` | The receiver `obj` is also evaluated at once |

```go body imports=fmt
x := 1
defer fmt.Println("argument:", x)
defer func() { fmt.Println("closure:", x) }()
x = 2
fmt.Println("body:", x)
// Output:
// body: 2
// closure: 2
// argument: 1
```

<DocLink href="https://go.dev/ref/spec#Defer_statements" />

## Defer changes named results {#defer-named-results}

A deferred function literal can read and change the named results after `return` sets them.

| Form | Meaning |
|---|---|
| `func f() (n int) { defer func() { n++ }(); ... }` | Changes the result after `return` |
| `defer func() { if err != nil { err = wrap(err) } }()` | Adds context to every error that the function returns |
| Unnamed results | A deferred call cannot change them |

```go
package main

import "fmt"

func double(n int) (result int) {
	defer func() { result *= 2 }()
	return n + 1 // sets result to n+1, then the deferred call runs
}

func main() {
	fmt.Println(double(4))
	// Output:
	// 10
}
```

<DocLink href="https://go.dev/ref/spec#Defer_statements" />

## Defer in loops {#defer-in-loops}

A `defer` in a loop runs when the function returns, not at the end of each iteration.

| Form | Meaning |
|---|---|
| `for ... { defer f() }` | All calls wait until the function returns |
| `for ... { func() { defer f(); ... }() }` | A function literal per iteration: the call runs at the end of each iteration |
| `for i := range n { defer g(i) }` | Each deferred call gets the `i` of its iteration |

```go body imports=fmt
for i := range 2 {
	func() {
		defer fmt.Println("close", i)
		fmt.Println("open", i)
	}()
}
// Output:
// open 0
// close 0
// open 1
// close 1
```

**Watch out:** A `defer f.Close()` in a long loop keeps every file open until the function returns. Move the body into a function.

<DocLink href="https://go.dev/ref/spec#Defer_statements" />

## Panic (`panic`) {#panic}

Stops the normal execution of the goroutine. Deferred calls run, then the program stops unless a `recover` stops the panic.

| Form | Meaning |
|---|---|
| `panic(v)` | Starts a panic with a value `v` of any type |
| `panic(err)` | A common value: an `error` |
| `panic(fmt.Sprintf("bad state %d", n))` | A message with values |
| `panic(nil)` | Causes a run-time panic with a `*runtime.PanicNilError` |

```go body imports=fmt
defer func() {
	fmt.Println("recovered:", recover())
}()
defer fmt.Println("deferred calls still run")
fmt.Println("before")
panic("something bad")
// Output:
// before
// deferred calls still run
// recovered: something bad
```

```go norun
// norun: the program stops with exit status 2
panic("boom")
// panic: boom
//
// goroutine 1 [running]:
// main.main()
```

**Watch out:** Use `panic` for programming errors only. Return an `error` for conditions that callers can expect.
`panic(nil)` is a run-time panic since Go 1.21. The [GODEBUG](https://go.dev/doc/godebug) setting `panicnil=1` restores the old behavior.

<DocLink href="https://go.dev/ref/spec#Handling_panics" />

## Recover (`recover`) {#recover}

Stops a panic and returns its value. It works only when a deferred function calls it directly.

| Form | Meaning |
|---|---|
| `if r := recover(); r != nil { ... }` | Stops the panic. `r` is the value given to `panic`. |
| `recover()` when not panicking | Returns `nil` |
| `recover()` in a helper that a deferred function calls | Returns `nil`. The panic continues. |
| `defer func() { if r := recover(); r != nil { err = ... } }()` | Converts a panic into an error result |

```go body imports=fmt
safeDiv := func(a, b int) (q int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("recovered: %v", r)
		}
	}()
	return a / b, nil
}
fmt.Println(safeDiv(7, 2))
fmt.Println(safeDiv(1, 0))
// Output:
// 3 <nil>
// 0 recovered: runtime error: integer divide by zero
```

```go norun
// norun: the panic is not recovered, and the program stops
helper := func() { recover() } // not called directly by the deferred function
defer func() { helper() }()
panic("lost")
```

**Watch out:** A recovered function returns normally to its caller, with its current result values.
`recover` stops only a panic in the same goroutine. A panic in another goroutine stops the program.

<DocLink href="https://go.dev/ref/spec#Handling_panics" />

## Re-panic {#re-panic}

A deferred function can recover, look at the value, and call `panic` again for values it does not handle.

| Form | Meaning |
|---|---|
| `panic(r)` after `r := recover()` | Starts the panic again with the same value |
| `panic(fmt.Errorf("context: %v", r))` | Starts a new panic with more context |
| `if _, ok := r.(myError); !ok { panic(r) }` | Handles only one type of value |

```go body imports=fmt
defer func() {
	fmt.Println("outer:", recover())
}()
func() {
	defer func() {
		r := recover()
		if r != "expected" {
			panic(r) // not a panic that this function handles
		}
	}()
	panic("other")
}()
// Output:
// outer: other
```

<DocLink href="https://go.dev/ref/spec#Handling_panics" />

## Run-time panics {#runtime-panics}

Some errors at run time cause a panic. The panic value implements the interface `runtime.Error`.

| Form | Meaning |
|---|---|
| `s[i]` with `i` out of range | Index out of range |
| `s[a:b]` with bad bounds | Slice bounds out of range |
| `m[k] = v` on a nil map | Assignment to an entry in a nil map |
| `*p` or `p.f` with `p == nil` | Nil pointer dereference |
| `x.(T)` with the wrong dynamic type | Failed type assertion (the one-result form) |
| `a / b` or `a % b` with integer `b == 0` | Integer division by zero |
| `close(ch)` twice, or a send on a closed channel | Channel errors |

```go body imports=fmt
try := func(f func()) {
	defer func() { fmt.Println(recover()) }()
	f()
}
var m map[string]int
var p *int
s, i := []int{1}, 5
try(func() { m["a"] = 1 })
try(func() { _ = *p })
try(func() { _ = s[i] })
// Output:
// assignment to entry in nil map
// runtime error: invalid memory address or nil pointer dereference
// runtime error: index out of range [5] with length 1
```

```go body imports=fmt,runtime
defer func() {
	r := recover()
	_, ok := r.(runtime.Error)
	fmt.Println(ok, r)
}()
var x any = "text"
_ = x.(int)
// Output:
// true interface conversion: interface {} is string, not int
```

**Watch out:** Implementation detail: the text of the panic messages comes from the `gc` runtime and can change between versions.

<DocLink href="https://go.dev/ref/spec#Run_time_panics" />
