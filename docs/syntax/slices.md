---
title: Slices
---

# Slices

A slice is a view of a part of an array: a pointer, a length, and a capacity.

## Slice types (`[]T`) {#slice-types}

A slice type `[]T` describes a sequence of elements of type `T` with a variable length.

| Form | Meaning |
|---|---|
| `[]T` | Slice of elements of type `T` |
| `[][]T` | Slice of slices: each inner slice has its own length |
| `[]*T` | Slice of pointers to `T` |
| `var s []T` | Declares a nil slice: length 0, capacity 0 |

```go body imports=fmt
var a []int
var b [][]string
var c []func() error
fmt.Printf("%T %T %T\n", a, b, c)
fmt.Println(a == nil, len(a), cap(a))
// Output:
// []int [][]string []func() error
// true 0 0
```

**Watch out:** Slices are not comparable. You can compare a slice only to `nil`. Use `slices.Equal` to compare elements.

<DocLink href="https://go.dev/ref/spec#Slice_types" />

## Slice literal (`[]T{...}`) {#slice-literal}

A slice literal makes a new array and returns a slice that refers to all of it.

| Form | Meaning |
|---|---|
| `[]T{}` | Empty slice, not nil, length 0 |
| `[]T{a, b, c}` | Positional elements, indices 0, 1, 2 |
| `[]T{2: x, 0: y}` | Index keys; missing indices get the zero value |
| `[]Point{{1, 2}}` | Inner type `Point` is elided |
| `[]*Point{{1, 2}}` | Elided `&Point{1, 2}` |

```go body imports=fmt
type Point struct{ X, Y int }
a := []int{1, 2, 3}
b := []string{2: "c", 0: "a"}
c := []Point{{1, 2}, {X: 3}}
d := []*Point{{5, 6}}
fmt.Println(a, len(b), b[2], c, *d[0])
// Output:
// [1 2 3] 3 c [{1 2} {3 0}] {5 6}
```

**Watch out:** The length is the largest index plus one. `[]int{5: 0}` has six elements.

<DocLink href="https://go.dev/ref/spec#Composite_literals" />

## Make a slice (`make([]T, len, cap)`) {#make}

The built-in `make` allocates a zeroed array and returns a slice of it.

| Form | Meaning |
|---|---|
| `make([]T, n)` | Length `n`, capacity `n`, all elements are zero values |
| `make([]T, n, c)` | Length `n`, capacity `c`; `c` must be at least `n` |
| `make([]T, 0, c)` | Empty slice with room for `c` elements |

```go body imports=fmt
a := make([]int, 3)
b := make([]int, 0, 10)
fmt.Println(a, len(a), cap(a))
fmt.Println(b, len(b), cap(b))
// Output:
// [0 0 0] 3 3
// [] 0 10
```

**Watch out:** `append(make([]int, 3), 1)` gives four elements, not one. Use `make([]T, 0, n)` before a loop of `append` calls.

<DocLink href="https://go.dev/ref/spec#Making_slices_maps_and_channels" />

## Index expression (`s[i]`) {#index}

An index expression reads or writes one element of a slice.

| Form | Meaning |
|---|---|
| `s[i]` | Element at index `i`, from 0 to `len(s) - 1` |
| `s[i] = v` | Writes the element; the slice shares the write with other slices of the same array |
| `s[len(s)-1]` | The last element |
| `&s[i]` | Address of the element. A slice element is addressable. |

```go body imports=fmt
s := []string{"a", "b", "c"}
s[1] = "B"
p := &s[2]
*p = "C"
fmt.Println(s[0], s[1], s[len(s)-1])
// Output:
// a B C
```

**Watch out:** An index outside `0 <= i < len(s)` causes a run-time panic. A constant index that is negative does not compile.

<DocLink href="https://go.dev/ref/spec#Index_expressions" />

## Slice expressions (`a[low:high]`) {#slice-expressions}

A slice expression gets a part of an array, slice, or string. The result shares the same backing array.

| Form | Meaning |
|---|---|
| `a[low:high]` | Elements from `low` to `high - 1`. Capacity is `cap(a) - low`. |
| `a[low:]` | Elements from `low` to the end |
| `a[:high]` | Elements from index 0 to `high - 1` |
| `a[:]` | All elements, with the same backing array |
| `arr[:]` | Slice of a whole array (the array must be addressable) |
| `str[low:high]` | A substring of bytes. The result is a string. |

```go body imports=fmt
s := []int{0, 1, 2, 3, 4, 5}
t := s[1:3]
fmt.Println(t, len(t), cap(t))
fmt.Println(s[4:], s[:2], "hello"[1:3])
arr := [3]int{7, 8, 9}
fmt.Println(arr[:])
// Output:
// [1 2] 2 5
// [4 5] [0 1] el
// [7 8 9]
```

**Watch out:** For a slice, `high` can go past `len(a)` up to `cap(a)`. For a string or array, `high` is at most `len(a)`.

<DocLink href="https://go.dev/ref/spec#Slice_expressions" />

## Full slice expressions (`a[low:high:max]`) {#full-slice-expressions}

A full slice expression also sets the capacity of the result to `max - low`.

| Form | Meaning |
|---|---|
| `a[low:high:max]` | Like `a[low:high]`, with capacity `max - low` |
| `a[:high:max]` | `low` is 0. Only `low` can be left out. |
| `s[i:j:j]` | Capacity equals length: the next `append` copies to a new array |

```go body imports=fmt
s := []int{0, 1, 2, 3, 4, 5}
u := s[1:3:4]
fmt.Println(u, len(u), cap(u))
v := s[1:3:3]
v = append(v, 9)
fmt.Println(s, v)
// Output:
// [1 2] 2 3
// [0 1 2 3 4 5] [1 2 9]
```

**Watch out:** The full form is not allowed on a string. Indices must satisfy `0 <= low <= high <= max <= cap(a)`.

<DocLink href="https://go.dev/ref/spec#Slice_expressions" />

## Append (`append`) {#append}

The built-in `append` adds elements to the end of a slice and returns the new slice.

| Form | Meaning |
|---|---|
| `s = append(s, x)` | Adds one value |
| `s = append(s, x, y, z)` | Adds many values |
| `s = append(s, t...)` | Adds all elements of slice `t` |
| `b = append(b, str...)` | Adds the bytes of a string to a `[]byte` |
| `append([]T(nil), s...)` | Copies `s` into a new slice |

```go body imports=fmt
var s []int
s = append(s, 1)
s = append(s, 2, 3)
t := []int{4, 5}
s = append(s, t...)
b := append([]byte("go"), "pher"...)
fmt.Println(s, string(b))
// Output:
// [1 2 3 4 5] gopher
```

**Watch out:** Always assign the result. `append` can return a slice with a new backing array.

<DocLink href="https://go.dev/ref/spec#Appending_and_copying_slices" />

## Copy (`copy`) {#copy}

The built-in `copy` copies elements from a source slice to a destination slice.

| Form | Meaning |
|---|---|
| `n := copy(dst, src)` | Copies `min(len(dst), len(src))` elements and returns that number |
| `copy(b, str)` | Copies the bytes of a string into a `[]byte` |
| `copy(s[i+1:], s[i:])` | Moves elements; source and destination can overlap |

```go body imports=fmt
src := []int{1, 2, 3}
dst := make([]int, 2)
n := copy(dst, src)
b := make([]byte, 3)
copy(b, "hey")
fmt.Println(n, dst, string(b))
// Output:
// 2 [1 2] hey
```

**Watch out:** `copy` does not grow `dst`. A destination with length 0 receives nothing.

<DocLink href="https://go.dev/ref/spec#Appending_and_copying_slices" />

## Length and capacity (`len`, `cap`) {#len-and-cap}

`len` gives the number of elements. `cap` gives the room in the backing array from the first element.

| Form | Meaning |
|---|---|
| `len(s)` | Number of elements you can index |
| `cap(s)` | Length plus the free elements after the end, in the backing array |
| `s[:cap(s)]` | Extends the slice to its full capacity |
| `len(nilSlice)` | 0. `cap` of a nil slice is also 0. |

```go body imports=fmt
s := make([]int, 2, 5)
fmt.Println(len(s), cap(s))
s = s[:cap(s)]
fmt.Println(len(s), cap(s))
s = s[2:]
fmt.Println(len(s), cap(s))
// Output:
// 2 5
// 5 5
// 3 3
```

<DocLink href="https://go.dev/ref/spec#Length_and_capacity" />

## Nil slice and empty slice {#nil-and-empty}

A nil slice has no backing array. An empty slice has length 0 but is not nil.

| Form | Meaning |
|---|---|
| `var s []T` | Nil slice: `s == nil` is true |
| `s := []T{}` | Empty slice: `s == nil` is false |
| `make([]T, 0)` | Empty slice, not nil |
| `len(s) == 0` | The test for "no elements" that works for both |

```go body imports=fmt
var a []int
b := []int{}
fmt.Println(a == nil, b == nil, len(a), len(b))
a = append(a, 1)
fmt.Println(a)
// Output:
// true false 0 0
// [1]
```

**Watch out:** Some packages show the two forms differently. For example, `encoding/json` writes `null` for a nil slice and `[]` for an empty slice.

<DocLink href="https://go.dev/ref/spec#Slice_types" />

## Shared backing array {#shared-backing-array}

Slices made from the same array share its elements. A write through one slice changes the others.

| Form | Meaning |
|---|---|
| `b := a[i:j]` | `b` refers to elements of `a`; no copy |
| `b[0] = x` | Also changes `a[i]` |
| `b = append(b, x)` | Writes into `a[j]` when `b` has free capacity |
| `slices.Clone(a)` | A copy with its own backing array |

```go body imports=fmt
a := []int{1, 2, 3, 4}
b := a[1:3]
b[0] = 20
fmt.Println(a)
b = append(b, 30)
fmt.Println(a)
// Output:
// [1 20 3 4]
// [1 20 3 30]
```

**Watch out:** A small slice of a large array keeps the whole array in memory. Copy the part you need with `slices.Clone`.

<DocLink href="https://go.dev/ref/spec#Slice_types" />

## Growth of a slice {#growth}

When the capacity is too small, `append` allocates a new, larger array and copies the elements.

| Form | Meaning |
|---|---|
| `len(s) < cap(s)` | `append` writes into the same backing array |
| `len(s) == cap(s)` | `append` allocates a new array; the old slice does not change |
| `slices.Grow(s, n)` | Makes sure that `n` more elements fit without a new allocation |

```go body imports=fmt
s := make([]int, 2, 2)
t := append(s, 3)
t[0] = 9
fmt.Println(s[0], t[0], cap(t) >= 3)
// Output:
// 0 9 true
```

**Watch out:** Implementation detail: the new capacity follows a runtime formula that can change between versions. Do not depend on exact values.

<DocLink href="https://go.dev/ref/spec#Appending_and_copying_slices" />

## Two-dimensional slices (`[][]T`) {#two-dimensional}

A slice of slices holds rows. Each row is a separate slice with its own length.

| Form | Meaning |
|---|---|
| `[][]T{{1, 2}, {3}}` | Literal; rows can have different lengths |
| `make([][]T, rows)` | Outer slice only; each row is nil |
| `grid[r][c]` | Element in row `r`, column `c` |

```go body imports=fmt
grid := make([][]int, 2)
for i := range grid {
	grid[i] = make([]int, 3)
}
grid[1][2] = 5
jagged := [][]string{{"a", "b"}, {"c"}}
fmt.Println(grid, len(jagged[1]))
// Output:
// [[0 0 0] [0 0 5]] 1
```

**Watch out:** `make([][]T, n)` does not allocate the rows. Writing to `grid[0][0]` before `grid[0]` is made causes a panic.

<DocLink href="https://go.dev/ref/spec#Slice_types" />

## Clear (`clear`) {#clear}

The built-in `clear` sets every element of a slice to its zero value. The length does not change.

| Form | Meaning |
|---|---|
| `clear(s)` | Zeroes `s[0]` to `s[len(s)-1]` |
| `s = s[:0]` | Keeps the backing array but sets the length to 0 |
| `s = nil` | Drops the backing array |

```go body imports=fmt
s := []int{1, 2, 3}
clear(s)
fmt.Println(s, len(s))
s = s[:0]
fmt.Println(s, len(s), cap(s))
// Output:
// [0 0 0] 3
// [] 0 3
```

<SinceBadge v="1.21" />

<DocLink href="https://go.dev/ref/spec#Clear" />

## Delete and insert {#delete-and-insert}

Delete and insert move elements inside the backing array. The `slices` package has functions for both.

| Form | Meaning |
|---|---|
| `s = slices.Delete(s, i, j)` | Removes `s[i:j]` |
| `s = slices.Insert(s, i, v...)` | Puts values `v` before index `i` |
| `s = append(s[:i], s[i+1:]...)` | Idiom: removes element `i` and keeps the order |
| `s[i] = s[len(s)-1]; s = s[:len(s)-1]` | Idiom: removes element `i` fast; the order changes |

```go body imports=fmt,slices
s := []int{0, 1, 2, 3, 4}
s = slices.Delete(s, 1, 3)
fmt.Println(s)
s = slices.Insert(s, 1, 7, 8)
fmt.Println(s)
t := []int{5, 6, 7}
t = append(t[:0], t[1:]...)
fmt.Println(t)
// Output:
// [0 3 4]
// [0 7 8 3 4]
// [6 7]
```

**Watch out:** These functions change the backing array. Other slices of that array see the change. `slices.Delete` sets the freed elements to zero values (Go 1.22 and later).

<SinceBadge v="1.21" />

<DocLink href="https://pkg.go.dev/slices#Delete" />

## Conversion from slice to array (`[N]T(s)`) {#slice-to-array}

A slice converts to an array, which copies, or to an array pointer, which shares.

| Form | Meaning |
|---|---|
| `[N]T(s)` | New array with a copy of `s[:N]` |
| `(*[N]T)(s)` | Pointer to the backing array of `s`; no copy |
| `[0]T(s)` | Allowed for any slice, including nil |

```go body imports=fmt
s := []int{1, 2, 3, 4}
a := [3]int(s)
p := (*[2]int)(s)
a[0] = 10
p[1] = 20
fmt.Println(s, a)
// Output:
// [1 20 3 4] [10 2 3]
```

**Watch out:** If `len(s)` is less than `N`, the conversion causes a run-time panic. The pointer form has been in Go since 1.17.

<SinceBadge v="1.20" />

<DocLink href="https://go.dev/ref/spec#Conversions_from_slice_to_array_or_array_pointer" />
