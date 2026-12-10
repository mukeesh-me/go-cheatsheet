---
title: Errors
---

# Errors

Go reports failure with values of the `error` interface type. A function returns the error as its last result.

## The `error` interface {#error-interface}

`error` is a predeclared interface with one method, `Error() string`. A nil `error` means success.

| Form | Meaning |
|---|---|
| `type error interface { Error() string }` | The predeclared interface |
| `func F() (T, error)` | Convention: the error is the last result |
| `err == nil` | No error |
| `err.Error()` | The error message as a string |
| `fmt.Println(err)` | Prints `err.Error()` |

```go body imports=fmt,strconv
_, err := strconv.Atoi("x1")
if err != nil {
	fmt.Println("failed:", err)
}
var e error
fmt.Println(e == nil)
// Output:
// failed: strconv.Atoi: parsing "x1": invalid syntax
// true
```

**Watch out:** When a function returns an error, do not use its other results unless the documentation says so.

<DocLink href="https://go.dev/ref/spec#Errors" />

## Make an error (`errors.New`) {#errors-new}

`errors.New` returns a new error with a fixed message. Each call returns a distinct value.

| Form | Meaning |
|---|---|
| `errors.New("msg")` | A new error with the message `msg` |
| `fmt.Errorf("bad id %d", id)` | A new error with a formatted message, no wrapping |
| `errors.New("a") == errors.New("a")` | `false`: two calls give two different errors |

```go body imports=errors,fmt
err := errors.New("disk full")
fmt.Println(err)
fmt.Println(errors.New("x") == errors.New("x"))
err2 := fmt.Errorf("user %d not found", 42)
fmt.Println(err2)
// Output:
// disk full
// false
// user 42 not found
```

**Watch out:** By convention, error messages start with a lowercase letter and do not end with punctuation.

<DocLink href="https://pkg.go.dev/errors#New" />

## Wrap an error (`fmt.Errorf` with `%w`) {#wrapping}

The `%w` verb of `fmt.Errorf` adds context to an error and keeps the original error inside it.

| Form | Meaning |
|---|---|
| `fmt.Errorf("open config: %w", err)` | Wraps `err`; `errors.Is` and `errors.As` can find it |
| `fmt.Errorf("open config: %v", err)` | Same message, but no wrapping: the chain ends here |
| `errors.Unwrap(wrapped)` | Returns `err` |
| `%w` with an operand that is not an `error` | Invalid: the message shows `%!w(...)` |

```go body imports=errors,fmt,io/fs
base := fs.ErrNotExist
w := fmt.Errorf("load %q: %w", "app.toml", base)
v := fmt.Errorf("load %q: %v", "app.toml", base)
fmt.Println(w)
fmt.Println(errors.Is(w, fs.ErrNotExist), errors.Is(v, fs.ErrNotExist))
// Output:
// load "app.toml": file does not exist
// true false
```

**Watch out:** Wrapping makes the inner error part of your API. Use `%v` to hide an error that callers must not depend on.

<DocLink href="https://pkg.go.dev/fmt#Errorf" />

## Wrap many errors (many `%w`) {#wrap-many}

A format string with more than one `%w` wraps all of those errors in one error.

| Form | Meaning |
|---|---|
| `fmt.Errorf("%w; %w", e1, e2)` | Wraps `e1` and `e2` |
| `Unwrap() []error` | The method of the result: it returns all wrapped errors |
| `errors.Is(err, e2)` | `true`: `errors.Is` checks every branch |
| `errors.Unwrap(err)` | `nil`: `errors.Unwrap` does not call `Unwrap() []error` |

```go body imports=errors,fmt
errA := errors.New("a failed")
errB := errors.New("b failed")
err := fmt.Errorf("sync: %w, %w", errA, errB)
fmt.Println(err)
fmt.Println(errors.Is(err, errA), errors.Is(err, errB), errors.Unwrap(err))
// Output:
// sync: a failed, b failed
// true true <nil>
```

<SinceBadge v="1.20" />

<DocLink href="https://pkg.go.dev/fmt#Errorf" />

## Match an error value (`errors.Is`) {#errors-is}

`errors.Is` reports whether an error, or any error that it wraps, matches a target value.

| Form | Meaning |
|---|---|
| `errors.Is(err, target)` | `true` if `err` or an error in its tree equals `target` |
| `err == target` | Compares only the outer error; misses wrapped errors |
| `func (e T) Is(target error) bool` | Optional method: a custom match rule for type `T` |
| `errors.Is(nil, nil)` | `true` |

```go body imports=errors,fmt,io
err := fmt.Errorf("read header: %w", io.EOF)
fmt.Println(err == io.EOF)
fmt.Println(errors.Is(err, io.EOF))
fmt.Println(errors.Is(err, io.ErrUnexpectedEOF))
// Output:
// false
// true
// false
```

**Watch out:** Use `errors.Is` instead of `==` for every error that a function can wrap.

<DocLink href="https://pkg.go.dev/errors#Is" />

## Match an error type (`errors.As`) {#errors-as}

`errors.As` finds the first error in the tree that a target pointer can hold, and sets the target.

| Form | Meaning |
|---|---|
| `var pe *fs.PathError; errors.As(err, &pe)` | Finds a `*fs.PathError` and stores it in `pe` |
| `var t interface{ Timeout() bool }; errors.As(err, &t)` | The target can point to an interface type |
| `errors.As(err, pe)` | Panics: the target must be a non-nil pointer |

```go body imports=errors,fmt,os,io/fs
_, err := os.Open("/no/such/file")
var pe *fs.PathError
if errors.As(err, &pe) {
	fmt.Println(pe.Op, pe.Path)
}
// Output:
// open /no/such/file
```

**Watch out:** Pass a pointer to a variable of the error type. For a pointer error type, that is a pointer to a pointer.

<DocLink href="https://pkg.go.dev/errors#As" />

## Match an error type, generic form (`errors.AsType`) {#errors-astype}

`errors.AsType[E]` finds the first error of type `E` in the tree and returns it with `true`.

| Form | Meaning |
|---|---|
| `pe, ok := errors.AsType[*fs.PathError](err)` | `pe` has type `*fs.PathError`; `ok` reports success |
| `if pe, ok := errors.AsType[*fs.PathError](err); ok { ... }` | Typical use: `pe` exists only in the `if` |
| `errors.AsType[T](nil)` | Zero value of `T` and `false` |

```go body imports=errors,fmt,os,io/fs
_, err := os.Open("/no/such/file")
if pe, ok := errors.AsType[*fs.PathError](err); ok {
	fmt.Println(pe.Op, pe.Path)
}
// Output:
// open /no/such/file
```

**Watch out:** The type argument must be an error type. There is no target variable, so it cannot panic like `errors.As`.

<SinceBadge v="1.26" />

<DocLink href="https://pkg.go.dev/errors#AsType" />

## Combine errors (`errors.Join`) {#errors-join}

`errors.Join` returns one error that wraps all non-nil arguments. Each message goes on its own line.

| Form | Meaning |
|---|---|
| `errors.Join(e1, e2)` | Wraps `e1` and `e2`; the message is `e1.Error() + "\n" + e2.Error()` |
| `errors.Join(nil, nil)` | `nil`: nil arguments are dropped |
| `err = errors.Join(err, next)` | Collects errors in a loop |

```go body imports=errors,fmt
errA := errors.New("bad name")
errB := errors.New("bad age")
var err error
for _, e := range []error{errA, nil, errB} {
	err = errors.Join(err, e)
}
fmt.Println(err)
fmt.Println(errors.Is(err, errB), errors.Join(nil, nil) == nil)
// Output:
// bad name
// bad age
// true true
```

<SinceBadge v="1.20" />

<DocLink href="https://pkg.go.dev/errors#Join" />

## Unwrap one level (`errors.Unwrap`) {#errors-unwrap}

`errors.Unwrap` calls the `Unwrap() error` method of an error and returns the result.

| Form | Meaning |
|---|---|
| `errors.Unwrap(err)` | The wrapped error, or `nil` |
| `func (e *T) Unwrap() error` | Method that makes `*T` wrap one error |
| `func (e *T) Unwrap() []error` | Method that makes `*T` wrap many errors; `errors.Unwrap` ignores it |

```go body imports=errors,fmt
inner := errors.New("timeout")
outer := fmt.Errorf("call api: %w", inner)
fmt.Println(errors.Unwrap(outer) == inner)
fmt.Println(errors.Unwrap(inner))
// Output:
// true
// <nil>
```

**Watch out:** Prefer `errors.Is` and `errors.As`. They walk the whole tree; `errors.Unwrap` removes only one level.

<DocLink href="https://pkg.go.dev/errors#Unwrap" />

## Sentinel errors (`var ErrX = errors.New(...)`) {#sentinel-errors}

A sentinel error is an exported package-level error value. Callers compare against it with `errors.Is`.

| Form | Meaning |
|---|---|
| `var ErrNotFound = errors.New("not found")` | Declares a sentinel; the name starts with `Err` |
| `return ErrNotFound` | Returns the sentinel |
| `return fmt.Errorf("user %d: %w", id, ErrNotFound)` | Returns the sentinel with context |
| `io.EOF`, `fs.ErrNotExist`, `sql.ErrNoRows` | Sentinels of the standard library |

```go
package main

import (
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("not found")

func find(id int) error { return fmt.Errorf("user %d: %w", id, ErrNotFound) }

func main() {
	fmt.Println(find(7), errors.Is(find(7), ErrNotFound))
	// Output: user 7: not found true
}
```

**Watch out:** A sentinel is a variable, so other code can assign to it. Do not change sentinels of other packages.

<DocLink href="https://pkg.go.dev/errors#Is" />

## Custom error types {#custom-error-types}

Any type with an `Error() string` method is an error. Use a struct to carry details for the caller.

| Form | Meaning |
|---|---|
| `type MyErr struct{ ... }` with `func (e *MyErr) Error() string` | A custom error type, usually with a pointer receiver |
| `func (e *MyErr) Unwrap() error` | Optional: makes `MyErr` wrap a cause |
| `return &MyErr{...}` | Returns the error as a pointer |
| `type ErrCode int` with `func (c ErrCode) Error() string` | A non-struct error type |

```go
package main

import "fmt"

type ParseError struct{ Line int }

func (e *ParseError) Error() string { return fmt.Sprintf("syntax error on line %d", e.Line) }

func main() {
	var err error = &ParseError{Line: 3}
	fmt.Println(err)
	// Output: syntax error on line 3
}
```

```go
package main

import "fmt"

type MyErr struct{}

func (*MyErr) Error() string { return "my error" }

func run() error { return (*MyErr)(nil) } // a non-nil error that holds a nil pointer

func main() { fmt.Println(run() != nil) }

// Output: true
```

**Watch out:** Return a literal `nil` for "no error". A nil pointer in an `error` is not equal to `nil`.

<DocLink href="https://go.dev/ref/spec#Errors" />

## Check every error (`if err != nil`) {#if-err-not-nil}

Test the error right after each call that returns one. Handle it or return it, then continue.

| Form | Meaning |
|---|---|
| `if err != nil { return err }` | Pass the error to the caller |
| `if err != nil { return fmt.Errorf("step: %w", err) }` | Pass it on with context |
| `if v, err := f(); err != nil { ... }` | `v` and `err` exist only in the `if` and `else` blocks |
| `x, err := f()` then `y, err := g()` | `:=` reuses `err` when `y` is new |
| `_ = f()` | Ignores the error on purpose; make it visible |

```go body imports=fmt,strconv
double := func(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("double %q: %w", s, err)
	}
	return n * 2, nil
}
fmt.Println(double("21"))
fmt.Println(double("x"))
// Output:
// 42 <nil>
// 0 double "x": strconv.Atoi: parsing "x": invalid syntax
```

**Watch out:** Handle the error case first and keep the normal path at the left margin. Avoid a long `else` after `return`.

<DocLink href="https://go.dev/doc/effective_go#errors" />

## Wrapping conventions {#wrapping-conventions}

Add context that the caller does not have. Wrap with `%w` only when callers may inspect the cause.

| Form | Meaning |
|---|---|
| `fmt.Errorf("open %s: %w", name, err)` | Context first, then the cause: messages read as a chain |
| `"read config: open app.toml: permission denied"` | A typical message after two wraps |
| `fmt.Errorf("...: %v", err)` | Hides the cause from `errors.Is` and `errors.As` |
| `log` or return, not both | Handle an error once, so it is not reported twice |

```go body imports=errors,fmt,io/fs
open := func(name string) error {
	return fmt.Errorf("open %s: %w", name, fs.ErrPermission)
}
load := func() error {
	if err := open("app.toml"); err != nil {
		return fmt.Errorf("read config: %w", err)
	}
	return nil
}
err := load()
fmt.Println(err)
fmt.Println(errors.Is(err, fs.ErrPermission))
// Output:
// read config: open app.toml: permission denied
// true
```

**Watch out:** Do not start the context with "failed to" or "error". Each level adds it again.

<DocLink href="https://go.dev/blog/go1.13-errors" />
