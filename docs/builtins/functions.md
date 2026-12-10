---
title: Built-in functions
---

# Built-in functions

Built-in functions are predeclared. They need no import, and some of them work on more than one type.

## Allocate a variable (`new`) {#new}

`new` allocates a zeroed variable of a type, or a variable set to a value, and returns a pointer to it.

| Form | Meaning |
|---|---|
| `new(T)` | Pointer `*T` to a new variable of type `T` set to its zero value |
| `new(expr)` (Go 1.26+) | Pointer to a new variable of the type of `expr`, set to the value of `expr` |
| `new(42)` | `*int`; an untyped constant gets its default type |

```go body imports=fmt
p := new(int)
*p += 5
q := new(42)
s := new([]string)
fmt.Println(*p, *q, *s == nil)
// Output:
// 5 42 true
```

**Watch out:** `new(nil)` is not valid. For slices, maps, and channels, `new` gives a pointer to a nil value. Use `make` instead (make vs new, see below).

<DocLink href="https://go.dev/ref/spec#Allocation" />

## Make a slice, map, or channel (`make`) {#make}

`make` creates a slice, map, or channel that is ready to use. Make or new: `make` returns the value, not a pointer.

| Form | Meaning |
|---|---|
| `make([]T, n)` | Slice with length and capacity `n`, all elements zero |
| `make([]T, n, c)` | Slice with length `n` and capacity `c` |
| `make(map[K]V)`, `make(map[K]V, n)` | Empty map; `n` is a size hint |
| `make(chan T)`, `make(chan T, n)` | Unbuffered channel; channel with `n` buffer slots |
| make vs new | `make` works only for slice, map, and channel and returns `T`; `new` works for any type and returns `*T` |

```go body imports=fmt
s := make([]int, 2, 5)
m := make(map[string]int, 10)
ch := make(chan int, 3)
fmt.Println(len(s), cap(s), len(m), cap(ch))
// Output:
// 2 5 0 3
```

**Watch out:** A negative or too large size panics at run time. A negative constant size, or a constant `n` larger than a constant `c`, does not compile.

<DocLink href="https://go.dev/ref/spec#Making_slices_maps_and_channels" />

## Add to a slice (`append`) {#append}

`append` adds values to the end of a slice and returns the resulting slice.

| Form | Meaning |
|---|---|
| `append(s, x, y)` | Add elements `x` and `y` to `s` |
| `append(s, t...)` | Add all elements of slice `t` |
| `append([]byte, str...)` | Add the bytes of a string |
| `append(s)` | Return `s` unchanged |

```go body imports=fmt
var s []int
s = append(s, 1, 2)
s = append(s, []int{3, 4}...)
b := append([]byte("go"), "lang"...)
fmt.Println(s, string(b))
// Output:
// [1 2 3 4] golang
```

**Watch out:** Always use the result. If the capacity is too small, `append` allocates a new array; otherwise it writes into the old one. It does not panic for a nil slice. See [Slices](../syntax/slices).

<DocLink href="https://go.dev/ref/spec#Appending_and_copying_slices" />

## Copy a slice (`copy`) {#copy}

`copy` copies elements from a source into a destination slice and returns the number of elements copied.

| Form | Meaning |
|---|---|
| `copy(dst, src)` | Copy `min(len(dst), len(src))` elements; `src` can be a slice |
| `copy(dstBytes, str)` | Copy the bytes of a string into a `[]byte` |

```go body imports=fmt
dst := make([]int, 2)
n := copy(dst, []int{7, 8, 9})
b := make([]byte, 3)
m := copy(b, "hello")
fmt.Println(n, dst, m, string(b))
// Output:
// 2 [7 8] 3 hel
```

**Watch out:** `copy` does not grow `dst`. The slices can overlap, and the result is correct. It never panics.

<DocLink href="https://go.dev/ref/spec#Appending_and_copying_slices" />

## Delete a map key (`delete`) {#delete}

`delete` removes the entry for a key from a map.

| Form | Meaning |
|---|---|
| `delete(m, k)` | Remove key `k` from map `m` |
| `delete(nilMap, k)` | No effect; does not panic |
| `delete(m, missing)` | No effect when the key is not in the map |

```go body imports=fmt
m := map[string]int{"a": 1, "b": 2}
delete(m, "a")
delete(m, "zzz")
fmt.Println(m, len(m))
// Output:
// map[b:2] 1
```

**Watch out:** It is safe to delete keys while you range over the map. If `k` is an interface with a non-comparable dynamic type, `delete` panics. See [Maps](../syntax/maps).

<DocLink href="https://go.dev/ref/spec#Deletion_of_map_elements" />

## Clear a map or slice (`clear`) {#clear}

`clear` removes all entries of a map, or sets all elements of a slice to the zero value.

| Form | Meaning |
|---|---|
| `clear(m)` | Map: delete all entries; the map is empty and stays usable |
| `clear(s)` | Slice: set each element up to `len(s)` to its zero value; length stays the same |
| `clear(nil map or slice)` | No effect |

```go body imports=fmt
m := map[string]int{"a": 1, "b": 2}
s := []int{1, 2, 3}
clear(m)
clear(s[:2])
fmt.Println(len(m), s)
// Output:
// 0 [0 0 3]
```

**Watch out:** `clear` on a slice does not change its length. It does not accept arrays, strings, or channels.

<SinceBadge v="1.21" />

<DocLink href="https://go.dev/ref/spec#Clear" />

## Length (`len`) {#len}

`len` returns the length of a string, array, pointer to array, slice, map, or channel.

| Form | Meaning |
|---|---|
| `len(string)` | Number of bytes |
| `len(array)`, `len(ptr)` | Array length; a constant if `x` has no channel receive or function call |
| `len(slice)` | Number of elements; 0 for a nil slice |
| `len(map)` | Number of entries; 0 for a nil map |
| `len(ch)` | Number of queued elements; 0 for a nil channel |
| `len("text")` | A constant string gives a constant |

```go body imports=fmt
var arr [4]int
const n = len("héllo")
var m map[string]int
fmt.Println(len(arr), len(&arr), n, len(m), len([]int{1, 2}))
// Output:
// 4 4 6 0 2
```

**Watch out:** `len` of a string counts bytes, not characters. Use `utf8.RuneCountInString` to count runes.

<DocLink href="https://go.dev/ref/spec#Length_and_capacity" />

## Capacity (`cap`) {#cap}

`cap` returns the capacity of an array, pointer to array, slice, or channel.

| Form | Meaning |
|---|---|
| `cap(array)`, `cap(ptr)` | Array length; a constant if `x` has no channel receive or function call |
| `cap(slice)` | Size of the underlying array, counted from the first element of the slice |
| `cap(ch)` | Buffer size; 0 for an unbuffered or nil channel |
| `cap(string)`, `cap(map)` | Not accepted |

```go body imports=fmt
s := make([]int, 2, 10)
t := s[1:3]
ch := make(chan int, 4)
fmt.Println(cap(s), cap(t), cap(s[:0]), cap(ch))
// Output:
// 10 9 10 4
```

**Watch out:** `0 <= len(s) <= cap(s)` always holds. A full slice expression `s[a:b:c]` sets the capacity to `c-a`.

<DocLink href="https://go.dev/ref/spec#Length_and_capacity" />

## Close a channel (`close`) {#close}

`close` marks a channel as closed. No more values can be sent on it.

| Form | Meaning |
|---|---|
| `close(ch)` | Close `ch`; only a bidirectional or send-only channel is valid |
| `v, ok := <-ch` | After close and drain: `v` is the zero value and `ok` is `false` |
| `close(nilChan)` | Panics |
| `close(closedChan)` | Panics |

```go body imports=fmt
ch := make(chan int, 2)
ch <- 1
close(ch)
v, ok := <-ch
w, ok2 := <-ch
fmt.Println(v, ok, w, ok2)
// Output:
// 1 true 0 false
```

**Watch out:** Sending on a closed channel panics. The sender closes the channel, not the receiver. See [Goroutines and channels](../syntax/goroutines-and-channels).

<DocLink href="https://go.dev/ref/spec#Close" />

## Complex numbers (`complex`, `real`, `imag`) {#complex}

`complex` builds a complex number from two floats. `real` and `imag` return its parts.

| Form | Meaning |
|---|---|
| `complex(r, i)` | `float32` arguments give `complex64`; `float64` arguments give `complex128` |
| `real(c)` | Real part, as `float32` or `float64` |
| `imag(c)` | Imaginary part, as `float32` or `float64` |
| `complex(1, 2)` | Untyped constant arguments give an untyped complex constant |

```go body imports=fmt
var r, i float32 = 3, 4
c := complex(r, i)
d := complex(1.5, -2)
fmt.Printf("%v %v %v\n", c, real(d), imag(d))
// Output:
// (3+4i) 1.5 -2
```

**Watch out:** Both arguments of `complex` must have the same float type. These functions never panic.

<DocLink href="https://go.dev/ref/spec#Complex_numbers" />

## Smallest and largest (`min`, `max`) {#min-max}

`min` and `max` return the smallest or largest of their arguments. All arguments must have the same ordered type.

| Form | Meaning |
|---|---|
| `min(x, y, ...)` | Smallest argument; needs at least one argument |
| `max(x, y, ...)` | Largest argument |
| integers, floats, strings | Ordered types; strings compare byte by byte |
| float with `NaN` | If any argument is `NaN`, the result is `NaN` |

```go body imports=fmt,math
fmt.Println(min(3, 1, 2), max(2.5, 1), min("b", "a"))
fmt.Println(max(1.0, math.NaN()), min(2, math.Inf(-1)))
// Output:
// 1 2.5 a
// NaN -Inf
```

**Watch out:** `min` and `max` do not accept booleans, complex numbers, or structs. If all arguments are constants, the result is a constant.

<SinceBadge v="1.21" />

<DocLink href="https://go.dev/ref/spec#Min_and_max" />

## Start a panic (`panic`) {#panic}

`panic` stops normal execution, runs deferred functions, and then ends the program if nothing recovers.

| Form | Meaning |
|---|---|
| `panic(v)` | Start a panic with the value `v` (any type) |
| `panic(err)` | Common: panic with an `error` value |
| `panic(nil)` | Run-time panic with a `*runtime.PanicNilError` (Go 1.21+) |

```go body imports=fmt
defer func() {
	fmt.Println("recovered:", recover())
}()
panic("boom")
// Output:
// recovered: boom
```

**Watch out:** An unrecovered panic prints the value and a stack trace to standard error and exits with status 2. See [Defer, panic, and recover](../syntax/defer-panic-recover).

<DocLink href="https://go.dev/ref/spec#Handling_panics" />

## Recover from a panic (`recover`) {#recover}

`recover` stops a panic and returns the panic value. Call it directly inside a deferred function.

| Form | Meaning |
|---|---|
| `recover()` | The value given to `panic`, and the panic stops |
| `recover()` with no panic | Returns `nil` |
| `recover()` not called directly by a deferred function | Returns `nil` |
| `panic(r)` in the deferred function | Re-panic: pass the panic on |

```go body imports=fmt
f := func() (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("caught: %v", r)
		}
	}()
	var m map[string]int
	m["a"] = 1
	return nil
}
fmt.Println(f())
// Output:
// caught: assignment to entry in nil map
```

**Watch out:** Since Go 1.21, `panic(nil)` makes `recover` return a `*runtime.PanicNilError`, so `r != nil` still works. [`GODEBUG=panicnil=1`](https://go.dev/doc/godebug) restores the old behavior. A `recover` inside a nested helper call does not stop the panic.

<DocLink href="https://go.dev/ref/spec#Handling_panics" />

## Print for bootstrapping (`print`, `println`) {#print}

`print` and `println` write to standard error. Use the `fmt` package in normal programs.

| Form | Meaning |
|---|---|
| `print(a, b)` | Write the arguments with no spaces and no newline |
| `println(a, b)` | Write the arguments with spaces between, and a newline |
| Accepted types | Booleans, numbers, strings; other types print an address or are not allowed |

```go norun
// norun: output goes to standard error, format is implementation specific
println("n =", 42, true)
print("done\n")
```

**Watch out:** Implementation detail: the spec does not fix the output format for floats, pointers, or complex values. The functions may be removed. Do not use them in real programs.

<DocLink href="https://go.dev/ref/spec#Bootstrapping" />
