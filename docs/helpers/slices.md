---
title: slices
---

# slices

The `slices` package has generic functions for slices of any element type. Import it as `"slices"`.

## Search (`slices.Index`, `slices.Contains`) {#search}

Linear search. Each function reads the slice from the start and stops at the first match.

| Form | Meaning |
|---|---|
| `slices.Index(s, v)` | Index of the first element equal to `v`, or -1 |
| `slices.IndexFunc(s, f)` | Index of the first element for which `f` returns true, or -1 |
| `slices.Contains(s, v)` | Reports whether `v` is in `s` |
| `slices.ContainsFunc(s, f)` | Reports whether `f` returns true for any element |

```go body imports=fmt,slices,strings
s := []string{"go", "rust", "zig"}
fmt.Println(slices.Index(s, "rust"), slices.Index(s, "c"))
fmt.Println(slices.Contains(s, "zig"))
long := func(x string) bool { return len(x) > 3 }
fmt.Println(slices.IndexFunc(s, long), slices.ContainsFunc(s, long))
fmt.Println(slices.ContainsFunc(s, func(x string) bool { return strings.HasPrefix(x, "g") }))
// Output:
// 1 -1
// true
// 1 true
// true
```

**Watch out:** `Index` and `Contains` need a `comparable` element type. For other types, use the `Func` forms.

<SinceBadge v="1.21" />

<DocLink href="https://pkg.go.dev/slices#Index" />

## Binary search (`slices.BinarySearch`) {#binary-search}

Binary search finds a value in a sorted slice. It returns an index and a found flag.

| Form | Meaning |
|---|---|
| `i, found := slices.BinarySearch(s, v)` | Position of `v` in sorted `s`, and whether `s[i] == v` |
| `slices.BinarySearchFunc(s, target, cmp)` | Same, with `cmp(element, target)` returning a negative, zero, or positive `int` |
| `i` when not found | The index where `v` would go to keep the order |
| `s` has equal elements | `i` is the first of them |

```go body imports=fmt,slices
s := []int{10, 20, 20, 30}
fmt.Println(slices.BinarySearch(s, 20))
fmt.Println(slices.BinarySearch(s, 25))
i, found := slices.BinarySearch(s, 5)
fmt.Println(i, found)
s = slices.Insert(s, 3, 25)
fmt.Println(s)
// Output:
// 1 true
// 3 false
// 0 false
// [10 20 20 25 30]
```

**Watch out:** The slice must be sorted in ascending order. On an unsorted slice the result is not defined.

<SinceBadge v="1.21" />

<DocLink href="https://pkg.go.dev/slices#BinarySearch" />

## Minimum and maximum (`slices.Min`, `slices.Max`) {#min-max}

Find the smallest or largest element of a slice.

| Form | Meaning |
|---|---|
| `slices.Min(s)`, `slices.Max(s)` | Smallest or largest element; `s` must be `cmp.Ordered` |
| `slices.MinFunc(s, cmp)`, `slices.MaxFunc(s, cmp)` | Same, with a comparison function |
| `slices.MinFunc` with ties | Returns the first of the equal elements |
| Empty slice | All four functions panic |
| Floating-point `NaN` | `Min` and `Max` return NaN if any element is NaN |

```go body imports=fmt,math,slices
fmt.Println(slices.Min([]int{3, 1, 2}), slices.Max([]int{3, 1, 2}))
type P struct {
	Name string
	Age  int
}
ps := []P{{"Ann", 30}, {"Bob", 25}}
old := slices.MaxFunc(ps, func(a, b P) int { return a.Age - b.Age })
fmt.Println(old.Name)
fmt.Println(slices.Max([]float64{1, math.NaN(), 3}))
// Output:
// 1 3
// Ann
// NaN
```

**Watch out:** Check `len(s) > 0` before you call these functions. An empty slice causes a panic.

<SinceBadge v="1.21" />

<DocLink href="https://pkg.go.dev/slices#Min" />

## Sort (`slices.Sort`, `slices.SortFunc`) {#sort}

Sort a slice in place. `Sort` uses the `<` order; `SortFunc` uses your comparison function.

| Form | Meaning |
|---|---|
| `slices.Sort(s)` | Ascending order; `s` must be `cmp.Ordered` |
| `slices.SortFunc(s, cmp)` | Order set by `cmp(a, b)`: negative if `a` is first, zero if equal, positive if `b` is first |
| `slices.SortStableFunc(s, cmp)` | Like `SortFunc`; equal elements keep their original order |
| `slices.IsSorted(s)`, `slices.IsSortedFunc(s, cmp)` | Report whether `s` is already sorted |
| `cmp.Compare(a, b)` | Ready-made `cmp` function for ordered types |

```go body imports=cmp,fmt,slices
n := []int{3, 1, 2}
slices.Sort(n)
fmt.Println(n, slices.IsSorted(n))
w := []string{"pear", "fig", "apple", "kiwi"}
slices.SortFunc(w, func(a, b string) int { return cmp.Compare(len(a), len(b)) })
fmt.Println(w)
slices.SortStableFunc(w, func(a, b string) int { return cmp.Compare(len(b), len(a)) })
fmt.Println(w)
// Output:
// [1 2 3] true
// [fig pear kiwi apple]
// [apple pear kiwi fig]
```

**Watch out:** `Sort` and `SortFunc` do not keep the order of equal elements. Use `SortStableFunc` when that order matters. `Sort` puts NaN before other floats.

<SinceBadge v="1.21" />

<DocLink href="https://pkg.go.dev/slices#Sort" />

## Sort by many keys (`cmp.Or`) {#multi-key-sort}

Compare the first key. If it is equal, `cmp.Or` returns the result for the next key.

| Form | Meaning |
|---|---|
| `cmp.Or(c1, c2, ...)` | Returns the first argument that is not zero (Go 1.22+) |
| `cmp.Compare(a.K, b.K)` | One key; returns -1, 0, or +1 |
| `cmp.Compare(b.K, a.K)` | Swap the arguments for descending order |

```go body imports=cmp,fmt,slices
type P struct {
	Name string
	Age  int
}
ps := []P{{"Bob", 30}, {"Ann", 30}, {"Cy", 25}}
slices.SortFunc(ps, func(a, b P) int {
	return cmp.Or(
		cmp.Compare(b.Age, a.Age),
		cmp.Compare(a.Name, b.Name),
	)
})
fmt.Println(ps)
// Output:
// [{Ann 30} {Bob 30} {Cy 25}]
```

**Watch out:** `cmp.Or` evaluates all its arguments. Each `cmp.Compare` call runs even when an earlier key already differs.

<SinceBadge v="1.22" />

<DocLink href="https://pkg.go.dev/cmp#Or" />

## Compare slices (`slices.Equal`, `slices.Compare`) {#compare}

Test slices for equality, or order them element by element.

| Form | Meaning |
|---|---|
| `slices.Equal(a, b)` | True if the lengths match and all elements are equal |
| `slices.EqualFunc(a, b, eq)` | Same, with `eq(x, y)`; the two element types may differ |
| `slices.Compare(a, b)` | -1, 0, or +1; first unequal pair decides; shorter is less |
| `slices.CompareFunc(a, b, cmp)` | Same, with `cmp(x, y)` returning an `int` |

```go body imports=fmt,math,slices
var nilS []int
fmt.Println(slices.Equal(nilS, []int{}))
fmt.Println(slices.Equal([]float64{math.NaN()}, []float64{math.NaN()}))
fmt.Println(slices.Compare([]int{1, 2}, []int{1, 3}))
fmt.Println(slices.Compare([]int{1, 2}, []int{1, 2, 0}))
fmt.Println(slices.Compare([]int{2}, []int{1, 9}))
// Output:
// true
// false
// -1
// -1
// 1
```

**Watch out:** A nil slice and an empty slice are equal. A NaN is not equal to itself, so slices with NaN are not equal.

<SinceBadge v="1.21" />

<DocLink href="https://pkg.go.dev/slices#Equal" />

## Insert, delete, and replace (`slices.Insert`, `slices.Delete`) {#insert-delete-replace}

Change a slice by index. Each function returns the changed slice: assign the result back.

| Form | Meaning |
|---|---|
| `slices.Insert(s, i, v...)` | Insert `v` before index `i`; panics if `i > len(s)` |
| `slices.Delete(s, i, j)` | Remove `s[i:j]`; panics if `j > len(s)` or `s[i:j]` is not valid |
| `slices.DeleteFunc(s, f)` | Remove every element for which `f` returns true |
| `slices.Replace(s, i, j, v...)` | Replace `s[i:j]` with `v`; same panics as `Delete` |

```go body imports=fmt,slices
s := []int{0, 1, 2, 3, 4}
s = slices.Replace(s, 1, 3, 9)
fmt.Println(s)
s = slices.DeleteFunc(s, func(x int) bool { return x%2 == 0 })
fmt.Println(s)
t := []int{1, 2, 3}
u := slices.Delete(t, 0, 2)
fmt.Println(u, t)
// Output:
// [0 9 3 4]
// [9 3]
// [3] [3 0 0]
```

**Watch out:** `Delete`, `DeleteFunc`, and `Replace` (when the result is shorter) set the freed tail elements to zero values. The original slice shows this. See also [delete and insert](../syntax/slices#delete-and-insert).

<SinceBadge v="1.21" />

<DocLink href="https://pkg.go.dev/slices#Insert" />

## Remove duplicates (`slices.Compact`) {#compact}

Replace each run of equal neighbors with one element. Sort the slice first to remove all duplicates.

| Form | Meaning |
|---|---|
| `slices.Compact(s)` | Keep the first element of each run of equal elements |
| `slices.CompactFunc(s, eq)` | Same, with `eq(a, b)` to decide equality |
| Result | A shorter slice over the same array; the freed tail elements are set to zero values |

```go body imports=fmt,slices,strings
s := []int{3, 1, 3, 3, 2, 1}
slices.Sort(s)
s = slices.Compact(s)
fmt.Println(s)
w := []string{"a", "A", "b", "B", "b"}
w = slices.CompactFunc(w, strings.EqualFold)
fmt.Println(w)
// Output:
// [1 2 3]
// [a b]
```

**Watch out:** `Compact` removes only neighbors. The slice `[1 2 1]` stays the same.

<SinceBadge v="1.21" />

<DocLink href="https://pkg.go.dev/slices#Compact" />

## Clone, clip, and grow (`slices.Clone`, `slices.Clip`, `slices.Grow`) {#clone-clip-grow}

Copy a slice or change its capacity.

| Form | Meaning |
|---|---|
| `slices.Clone(s)` | New slice with the same elements; a shallow copy; a nil `s` gives nil |
| `slices.Clip(s)` | Returns `s[:len(s):len(s)]`: removes unused capacity |
| `slices.Grow(s, n)` | Makes room for `n` more elements without a new allocation; length is unchanged |
| `slices.Grow` with `n < 0` | Panics |

```go body imports=fmt,slices
var nilS []int
c := slices.Clone(nilS)
fmt.Println(c == nil, slices.Clone([]int{}) == nil)
s := make([]int, 2, 10)
fmt.Println(len(slices.Clip(s)), cap(slices.Clip(s)))
g := slices.Grow(s, 20)
fmt.Println(len(g), cap(g) >= 22)
// Output:
// true false
// 2 2
// 2 true
```

**Watch out:** `Clone` copies the elements by assignment. Pointers and nested slices still share their data.

<SinceBadge v="1.21" />

<DocLink href="https://pkg.go.dev/slices#Clone" />

## Concat, repeat, and reverse (`slices.Concat`, `slices.Repeat`, `slices.Reverse`) {#concat-repeat-reverse}

Build a new slice from other slices, or reverse a slice in place.

| Form | Meaning |
|---|---|
| `slices.Concat(s1, s2, ...)` | New slice with all elements in order (Go 1.22+); nil if the result is empty |
| `slices.Repeat(s, n)` | New slice with `s` repeated `n` times (Go 1.23+); panics if `n < 0` |
| `slices.Reverse(s)` | Reverses `s` in place; returns nothing |

```go body imports=fmt,slices
a := []int{1, 2}
b := []int{3}
fmt.Println(slices.Concat(a, b, a))
fmt.Println(slices.Repeat(a, 3))
slices.Reverse(a)
fmt.Println(a)
// Output:
// [1 2 3 1 2]
// [1 2 1 2 1 2]
// [2 1]
```

**Watch out:** `Concat` and `Repeat` return a new slice. They do not change their arguments. `Reverse` changes its argument.

<SinceBadge v="1.21" />

<DocLink href="https://pkg.go.dev/slices#Concat" />

## Iterators over a slice (`slices.All`, `slices.Values`) {#iterators}

These functions return iterators for use with `for range`. See [range over functions](../syntax/loops).

| Form | Meaning |
|---|---|
| `slices.All(s)` | Iterator of index and value pairs, in order |
| `slices.Values(s)` | Iterator of values only |
| `slices.Backward(s)` | Iterator of index and value pairs, from the last element to the first |
| `slices.Chunk(s, n)` | Iterator of sub-slices of up to `n` elements; panics if `n < 1` |

```go body imports=fmt,slices
s := []string{"a", "b", "c", "d", "e"}
for i, v := range slices.Backward(s) {
	fmt.Print(i, v, ";")
}
fmt.Println()
for c := range slices.Chunk(s, 2) {
	fmt.Println(c)
}
// Output:
// 4e;3d;2c;1b;0a;
// [a b]
// [c d]
// [e]
```

**Watch out:** Each chunk is a sub-slice of `s`, not a copy. Its capacity is clipped, so `append` to a chunk does not overwrite `s`.

<SinceBadge v="1.23" />

<DocLink href="https://pkg.go.dev/slices#All" />

## Collect from iterators (`slices.Collect`, `slices.Sorted`) {#collect}

Build a slice from an iterator. A common source is `maps.Keys`.

| Form | Meaning |
|---|---|
| `slices.Collect(seq)` | New slice of all values from `seq`; nil if `seq` is empty |
| `slices.AppendSeq(s, seq)` | Append all values from `seq` to `s` |
| `slices.Sorted(seq)` | Collect, then sort; the value type must be `cmp.Ordered` |
| `slices.SortedFunc(seq, cmp)` | Collect, then sort with `cmp` |
| `slices.SortedStableFunc(seq, cmp)` | Collect, then sort and keep the order of equal elements |

```go body imports=fmt,maps,slices
m := map[string]int{"b": 2, "a": 1, "c": 3}
fmt.Println(slices.Sorted(maps.Keys(m)))
vals := slices.Collect(maps.Values(m))
slices.Sort(vals)
fmt.Println(vals)
fmt.Println(slices.AppendSeq([]int{0}, slices.Values([]int{7, 8})))
// Output:
// [a b c]
// [1 2 3]
// [0 7 8]
```

**Watch out:** Map iteration order is random. `slices.Collect(maps.Keys(m))` gives a random order: use `Sorted` for a stable result.

<SinceBadge v="1.23" />

<DocLink href="https://pkg.go.dev/slices#Collect" />
