---
title: Arrays
---

# Arrays

An array is a fixed number of elements of one type. The length is part of the type.

## Array types (`[N]T`) {#array-types}

An array type `[N]T` has `N` elements of type `T`. `N` is a constant that is part of the type.

| Form | Meaning |
|---|---|
| `[N]T` | Array of `N` elements of type `T` |
| `var a [N]T` | Declares an array; each element is the zero value of `T` |
| `[N * 2]T` | The length can be any constant expression of an integer value |
| `[N][M]T` | Array of `N` arrays of `M` elements |
| `[0]T` | Array with no elements; its size is 0 bytes |

```go body imports=fmt
const n = 2
var a [3]int
var b [n * 2]string
var c [2][3]bool
fmt.Printf("%T %T %T\n", a, b, c)
fmt.Println(a, len(b), c[1])
// Output:
// [3]int [4]string [2][3]bool
// [0 0 0] 4 [false false false]
```

```go norun
// norun: does not compile
n := 3
var a [n]int
_ = a
// error: invalid array length n
```

**Watch out:** `[3]int` and `[4]int` are different types. You cannot assign one to the other.
The length must be a constant. Use a slice when the length is known only at run time.

<DocLink href="https://go.dev/ref/spec#Array_types" />

## Array literals (`[N]T{...}`, `[...]T{...}`) {#array-literals}

An array literal gives the values of the elements. `[...]` makes the compiler count the length.

| Form | Meaning |
|---|---|
| `[3]int{1, 2, 3}` | Positional elements, indices 0, 1, 2 |
| `[5]int{1, 2}` | Missing elements get the zero value |
| `[...]int{1, 2, 3}` | Length from the number of elements: `[3]int` |
| `[5]int{1: 10, 3: 30}` | Index keys; other elements are zero |
| `[...]string{4: "e"}` | Length is the largest index plus one: `[5]string` |
| `[2]Point{{1, 2}, {3, 4}}` | Inner type `Point` is elided |

```go body imports=fmt
a := [3]int{1, 2, 3}
b := [5]int{1, 2}
c := [...]int{1, 2, 3, 4}
d := [5]int{1: 10, 3: 30}
e := [...]string{2: "c", 0: "a"}
fmt.Println(a, b, c, d)
fmt.Printf("%T %q\n", e, e)
// Output:
// [1 2 3] [1 2 0 0 0] [1 2 3 4] [0 10 0 30 0]
// [3]string ["a" "" "c"]
```

**Watch out:** `[...]` works only in a composite literal. `var a [...]int` does not compile.
A literal with more elements than the length does not compile.

<DocLink href="https://go.dev/ref/spec#Composite_literals" />

## Index expression (`a[i]`) {#index}

An index expression reads or writes one element of an array.

| Form | Meaning |
|---|---|
| `a[i]` | Element at index `i`, from 0 to `len(a) - 1` |
| `a[i] = v` | Writes the element (the array must be addressable) |
| `&a[i]` | Address of the element |
| `p[i]` | For a pointer to an array, the same as `(*p)[i]` |

```go body imports=fmt
a := [3]string{"x", "y", "z"}
a[0] = "X"
p := &a[2]
*p = "Z"
i := 1
fmt.Println(a[0], a[i], a[len(a)-1])
// Output:
// X y Z
```

```go norun
// norun: does not compile
a := [3]int{1, 2, 3}
a[5] = 1
// error: invalid argument: index 5 out of bounds [0:3]
```

**Watch out:** A constant index outside the range does not compile. A variable index outside the range causes a run-time panic.

<DocLink href="https://go.dev/ref/spec#Index_expressions" />

## Value semantics (copy on assignment) {#value-semantics}

An array is a value. Assignment, a function argument, and `range` copy all the elements.

| Form | Meaning |
|---|---|
| `b := a` | `b` is a new array with a copy of each element |
| `f(a)` | The function gets a copy; changes do not reach the caller |
| `f(&a)` | Pass a pointer to let the function change the array |
| `for i, v := range a` | Ranges over a copy of `a` when `v` is used |

```go body imports=fmt
a := [3]int{1, 2, 3}
b := a
b[0] = 100
double := func(x [3]int) { x[1] *= 2 }
double(a)
fmt.Println(a, b)
// Output:
// [1 2 3] [100 2 3]
```

**Watch out:** A large array costs a full copy on each assignment or call. Use a slice or a pointer to share it.

<DocLink href="https://go.dev/ref/spec#Array_types" />

## Array comparison (`==`, `!=`) {#comparison}

Two arrays of the same type are equal when all their elements are equal.

| Form | Meaning |
|---|---|
| `a == b` | True when each `a[i] == b[i]`; the element type must be comparable |
| `a != b` | True when at least one element is different |
| `map[[2]int]string` | Arrays of comparable elements can be map keys |

```go body imports=fmt
a := [3]int{1, 2, 3}
b := [...]int{1, 2, 3}
fmt.Println(a == b, a != [3]int{})
grid := map[[2]int]string{{0, 1}: "wall"}
fmt.Println(grid[[2]int{0, 1}])
// Output:
// true true
// wall
```

**Watch out:** An array of slices, maps, or functions is not comparable. Arrays of different lengths cannot be compared.

<DocLink href="https://go.dev/ref/spec#Comparison_operators" />

## Length (`len`) {#len}

`len(a)` gives the number of elements of an array. `cap(a)` gives the same number.

| Form | Meaning |
|---|---|
| `len(a)` | The length `N` of type `[N]T` |
| `cap(a)` | Always equal to `len(a)` |
| `const n = len(a)` | A constant when `a` has no function calls or channel receives |

```go body imports=fmt
var a [4]float64
const n = len(a)
var b [n * 2]byte
fmt.Println(len(a), cap(a), len(b))
// Output:
// 4 4 8
```

<DocLink href="https://go.dev/ref/spec#Length_and_capacity" />

## Multi-dimensional arrays (`[N][M]T`) {#multi-dimensional}

An array of arrays holds a fixed grid. All rows have the same length.

| Form | Meaning |
|---|---|
| `var g [R][C]T` | `R` rows of `C` elements, all zero values |
| `[2][3]int{{1, 2, 3}, {4, 5, 6}}` | Literal; the inner type is elided |
| `g[r][c]` | Element in row `r`, column `c` |
| `len(g)`, `len(g[0])` | Number of rows, number of columns |

```go body imports=fmt
g := [2][3]int{{1, 2, 3}, {4, 5, 6}}
g[1][2] = 60
var board [3][3]rune
board[1][1] = 'X'
fmt.Println(g, len(g), len(g[0]))
fmt.Println(string(board[1][1]))
// Output:
// [[1 2 3] [4 5 60]] 2 3
// X
```

<DocLink href="https://go.dev/ref/spec#Array_types" />

## Pointer to array (`*[N]T`) {#pointer-to-array}

A pointer to an array shares the array. Index, slice, `len`, and `range` work through it.

| Form | Meaning |
|---|---|
| `p := &a` | Pointer of type `*[N]T` |
| `p[i]` | The same as `(*p)[i]` |
| `p[low:high]` | Slice of the array, the same as `(*p)[low:high]` |
| `len(p)` | The length of the array |
| `for i, v := range p` | Ranges over the array, not over a copy |

```go body imports=fmt
a := [3]int{1, 2, 3}
p := &a
p[0] = 10
s := p[1:]
s[0] = 20
fmt.Println(a, len(p), *p == a)
// Output:
// [10 20 3] 3 true
```

**Watch out:** `len(p)` and `cap(p)` on a nil array pointer do not panic: the length is a constant. `p[i]` on a nil pointer panics.

<DocLink href="https://go.dev/ref/spec#Index_expressions" />
