---
title: Zero values
---

# Zero values

Go sets every new variable to the zero value of its type when you give no value.

## Zero value of every type {#table}

The zero value depends on the kind of type. A declaration with no initial value uses it.

| Form | Meaning |
|---|---|
| `bool` | `false` |
| `int`, `uint`, `float64`, `byte`, `rune`, and other numeric types | `0` |
| `complex64`, `complex128` | `(0+0i)` |
| `string` | `""` (empty string) |
| `*T` (pointer) | `nil` |
| `[]T` (slice) | `nil`, length 0 |
| `map[K]V` | `nil`, length 0 |
| `chan T` | `nil` |
| `func(...)` | `nil` |
| `interface` (`error`, `any`, ...) | `nil` |
| `[N]T` (array) | `N` elements, each the zero value of `T` |
| `struct` | Each field set to the zero value of its type |
| Type parameter `T` | The zero value of the type argument |

```go body imports=fmt
type P struct {
	N int
	S string
	L []int
}
var (
	a [2]bool
	p P
	e error
)
fmt.Println(a, e == nil)
fmt.Printf("%+v\n", p)
// Output:
// [false false] true
// {N:0 S: L:[]}
```

**Watch out:** Zero values apply to `var` and `new`, to missing struct fields, and to new slice elements from `make`. See [Variables](../syntax/variables).

<DocLink href="https://go.dev/ref/spec#The_zero_value" />

## Nil versus empty (`nil` slice, `nil` map) {#nil-vs-empty}

A nil slice and an empty slice both have length 0. A nil map allows reads; writes panic.

| Form | Meaning |
|---|---|
| `var s []int` | Nil slice; `append`, `len`, and `range` work |
| `s := []int{}` | Empty slice, not nil |
| `var m map[string]int` | Nil map; reads give the zero value |
| `m["a"] = 1` on a nil map | Panics |

```go body imports=fmt
var s []int
e := []int{}
fmt.Println(s == nil, e == nil, len(s), len(e))
s = append(s, 1)
var m map[string]int
fmt.Println(s, m["a"], len(m))
// Output:
// true false 0 0
// [1] 0 0
```

**Watch out:** `encoding/json` writes `null` for a nil slice and `[]` for an empty one.

<DocLink href="https://go.dev/ref/spec#The_zero_value" />

## Useful zero values (`sync.Mutex`, `bytes.Buffer`) {#useful-zero-values}

Many standard types work with no setup. A declared variable is ready to use.

| Form | Meaning |
|---|---|
| `var mu sync.Mutex` | Unlocked mutex |
| `var buf bytes.Buffer` | Empty buffer |
| `var sb strings.Builder` | Empty builder |
| `var wg sync.WaitGroup` | Counter at 0 |

```go body imports=bytes,fmt,strings,sync
var mu sync.Mutex
var buf bytes.Buffer
var sb strings.Builder
mu.Lock()
buf.WriteString("a")
sb.WriteString("b")
mu.Unlock()
fmt.Println(buf.String(), sb.String())
// Output:
// a b
```

**Watch out:** Do not copy a `sync.Mutex` or `strings.Builder` after first use. Pass a pointer instead. `go vet` reports mutex copies.

<DocLink href="https://go.dev/ref/spec#The_zero_value" />

## Zero value of a type parameter (`var zero T`) {#zero-of-type-parameter}

Go has no `zero` keyword. In generic code, declare a variable of type `T` to get its zero value.

| Form | Meaning |
|---|---|
| `var zero T` | Zero value of `T` |
| `*new(T)` | Same value, in one expression |
| `return zero, false` | Common use: return nothing found |
| `v == zero` | Valid only when `T` is `comparable` |

```go body imports=fmt
first := func(s []string) (string, bool) {
	if len(s) == 0 {
		var zero string
		return zero, false
	}
	return s[0], true
}
fmt.Println(first(nil))
fmt.Println(first([]string{"x"}))
// Output:
//  false
// x true
```

**Watch out:** For a type parameter `T`, the zero value can be `nil`, `0`, or a struct. You cannot write the literal `nil` or `0`.

<DocLink href="https://go.dev/ref/spec#The_zero_value" />
