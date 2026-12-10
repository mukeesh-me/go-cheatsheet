---
title: errors and cmp
---

# errors and cmp

Function reference for packages `errors` and `cmp`. For error patterns, see [Errors](../syntax/errors).

## Create an error (`errors.New`) {#errors-new}

`errors.New(text)` returns a new error value that has the message `text`.

| Form | Meaning |
|---|---|
| `errors.New(text)` | Returns an `error`. Each call returns a distinct value. |
| `errors.ErrUnsupported` | Standard error for an operation that the system does not support (Go 1.21+) |

```go body imports=errors,fmt
a := errors.New("boom")
b := errors.New("boom")
fmt.Println(a, a == a, a == b)
fmt.Println(errors.ErrUnsupported)
// Output:
// boom true false
// unsupported operation
```

**Watch out:** Two errors with the same text are not equal. Compare with a shared variable, or use `errors.Is`.

<DocLink href="https://pkg.go.dev/errors#New" />

## Match a value (`errors.Is`) {#errors-is}

`errors.Is(err, target)` reports whether any error in the chain of `err` matches `target`.

| Form | Meaning |
|---|---|
| `errors.Is(err, target)` | Walks the chain with `Unwrap`; compares each error with `==` |
| `Is(target error) bool` method | If an error has this method, `errors.Is` calls it too |
| `errors.Is(nil, nil)` | `true`: with a nil `err` or `target`, it returns `err == target` |
| `errors.Is(err, nil)` | `false` for a non-nil `err` |

```go body imports=errors,fmt
var ErrBase = errors.New("base")
err := fmt.Errorf("layer: %w", ErrBase)
fmt.Println(errors.Is(err, ErrBase), err == ErrBase)
fmt.Println(errors.Is(nil, nil), errors.Is(err, nil))
// Output:
// true false
// true false
```

**Watch out:** If the `target` type is not comparable, `errors.Is` does not use `==` on it. Only an `Is` method can match.

<DocLink href="https://pkg.go.dev/errors#Is" />

## Match a type (`errors.As`) {#errors-as}

`errors.As(err, target)` finds the first error in the chain that fits `target`, and stores it there.

| Form | Meaning |
|---|---|
| `errors.As(err, &t)` | `target` is a non-nil pointer to a type that implements `error`, or to any interface type |
| Return value | `true` and sets `t` on a match; `false` otherwise |
| `As(any) bool` method | If an error has this method, `errors.As` calls it too |

```go body imports=errors,fmt,io/fs
err := fmt.Errorf("open: %w", &fs.PathError{Op: "open", Path: "x", Err: fs.ErrNotExist})
var pe *fs.PathError
if errors.As(err, &pe) {
	fmt.Println(pe.Op, pe.Path)
}
// Output:
// open x
```

**Watch out:** `errors.As` panics if `target` is nil, is not a pointer, or does not point to an interface or an `error` type. `go vet` finds this.

<DocLink href="https://pkg.go.dev/errors#As" />

## Match a type, generic (`errors.AsType`) {#errors-astype}

`errors.AsType[T](err)` returns the first error in the chain that has type `T`, and a bool.

| Form | Meaning |
|---|---|
| `errors.AsType[T](err)` | Returns `(T, true)` on a match, or the zero value and `false` |
| `T` | Must implement `error`, or be an interface type |

```go body imports=errors,fmt,io/fs
err := fmt.Errorf("open: %w", &fs.PathError{Op: "open", Path: "x", Err: fs.ErrNotExist})
if pe, ok := errors.AsType[*fs.PathError](err); ok {
	fmt.Println(pe.Path)
}
_, ok := errors.AsType[*fs.PathError](errors.New("plain"))
fmt.Println(ok)
// Output:
// x
// false
```

**Watch out:** The compiler checks `T`, so a wrong target is a build error and not a panic. This is the safer form.

<SinceBadge v="1.26" />

<DocLink href="https://pkg.go.dev/errors#AsType" />

## Combine errors (`errors.Join`) {#errors-join}

`errors.Join(errs...)` returns one error that wraps all non-nil errors in `errs`.

| Form | Meaning |
|---|---|
| `errors.Join(e1, e2)` | The message is the messages of the errors, one per line |
| Nil arguments | Dropped |
| All arguments nil, or no arguments | Returns `nil` |
| Result | Has an `Unwrap() []error` method, so `errors.Is` and `errors.As` see each error |

```go body imports=errors,fmt
e1, e2 := errors.New("a"), errors.New("b")
err := errors.Join(e1, nil, e2)
fmt.Println(err)
fmt.Println(errors.Is(err, e2), errors.Join(nil, nil) == nil)
// Output:
// a
// b
// true true
```

**Watch out:** `errors.Unwrap` returns `nil` for a joined error, because it has no single parent. Use `errors.Is` or `errors.As`.

<SinceBadge v="1.20" />

<DocLink href="https://pkg.go.dev/errors#Join" />

## Unwrap one level (`errors.Unwrap`) {#errors-unwrap}

`errors.Unwrap(err)` returns the result of the `Unwrap() error` method of `err`, or `nil`.

| Form | Meaning |
|---|---|
| `errors.Unwrap(err)` | Calls `err.Unwrap()` one time |
| No `Unwrap() error` method | Returns `nil` |
| Error with `Unwrap() []error` | Returns `nil`; the function does not unwrap lists |

```go body imports=errors,fmt
base := errors.New("base")
err := fmt.Errorf("a: %w", base)
fmt.Println(errors.Unwrap(err) == base, errors.Unwrap(base))
// Output:
// true <nil>
```

**Watch out:** It removes only one level. Use `errors.Is` or `errors.As` to search the whole chain.

<DocLink href="https://pkg.go.dev/errors#Unwrap" />

## Three-way compare (`cmp.Compare`) {#cmp-compare}

`cmp.Compare(x, y)` returns -1 if `x < y`, 0 if `x == y`, and +1 if `x > y`.

| Form | Meaning |
|---|---|
| `cmp.Compare(x, y)` | Works for every type in `cmp.Ordered`; the result is `int` |
| NaN | A NaN is less than any other number, and equal to another NaN |
| Zero | `-0.0` equals `0.0` |
| `slices.SortFunc(s, cmp.Compare)` | Use it as a comparison function |

```go body imports=cmp,fmt,math
nan := math.NaN()
fmt.Println(cmp.Compare(1, 2), cmp.Compare("b", "a"), cmp.Compare(3, 3))
fmt.Println(cmp.Compare(nan, 1), cmp.Compare(nan, nan), cmp.Compare(1, nan))
// Output:
// -1 1 0
// -1 0 1
```

**Watch out:** The operators `<` and `==` treat a NaN differently: every comparison with a NaN is false. `cmp.Compare` gives a total order.

<SinceBadge v="1.21" />

<DocLink href="https://pkg.go.dev/cmp#Compare" />

## Less than (`cmp.Less`) {#cmp-less}

`cmp.Less(x, y)` reports whether `x` is less than `y`, with a defined order for NaN.

| Form | Meaning |
|---|---|
| `cmp.Less(x, y)` | `true` if `x < y`, or if `x` is a NaN and `y` is not |
| `cmp.Less(nan, nan)` | `false`: two NaN values are equal |

```go body imports=cmp,fmt,math
nan := math.NaN()
fmt.Println(cmp.Less(1, 2), cmp.Less(nan, 1), cmp.Less(1, nan), cmp.Less(nan, nan))
fmt.Println(nan < 1)
// Output:
// true true false false
// false
```

**Watch out:** For floating-point numbers, `cmp.Less(x, y)` and `x < y` differ when a NaN is present.

<SinceBadge v="1.21" />

<DocLink href="https://pkg.go.dev/cmp#Less" />

## First non-zero value (`cmp.Or`) {#cmp-or}

`cmp.Or(vals...)` returns the first argument that is not the zero value, or the zero value.

| Form | Meaning |
|---|---|
| `cmp.Or(a, b, c)` | The first of `a`, `b`, `c` that is not equal to the zero value of its type |
| All zero, or no arguments | Returns the zero value of the type |
| Type | Any `comparable` type |

```go body imports=cmp,fmt
name := ""
fmt.Println(cmp.Or(name, "guest"), cmp.Or(0, 0, 7, 9), cmp.Or(0, 0))
// Output:
// guest 7 0
```

**Watch out:** It evaluates all arguments before the call. A zero value that is valid, such as `0` or `false`, counts as "not set".

<SinceBadge v="1.22" />

<DocLink href="https://pkg.go.dev/cmp#Or" />

## Ordered types (`cmp.Ordered`) {#cmp-ordered}

`cmp.Ordered` is a constraint for all types that support `<`, `<=`, `>=`, and `>`.

| Form | Meaning |
|---|---|
| `cmp.Ordered` | Integers, floating-point numbers, and strings, and types with these underlying types (`~int`, `~string`, ...) |
| `func Max[T cmp.Ordered](a, b T) T` | Use it as a type parameter constraint |

```go body imports=cmp,fmt
type Celsius float64
f := func(a, b Celsius) bool { return cmp.Less(a, b) }
fmt.Println(f(1.5, 2.5))
// Output:
// true
```

**Watch out:** Complex numbers, booleans, and structs are not ordered, so they do not satisfy `cmp.Ordered`.

<SinceBadge v="1.21" />

<DocLink href="https://pkg.go.dev/cmp#Ordered" />
