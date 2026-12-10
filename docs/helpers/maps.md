---
title: maps
---

# maps

The `maps` package holds generic helpers for maps. For map syntax, see [Maps](../syntax/maps).

## Clone a map (`maps.Clone`) {#clone}

Return a shallow copy of a map. The copy has the same keys and values.

| Form | Meaning |
|---|---|
| `maps.Clone(m)` | New map with the same entries; `nil` in gives `nil` out |

```go body imports=fmt,maps
a := map[string][]int{"x": {1, 2}}
b := maps.Clone(a)
b["x"][0] = 99
b["y"] = nil
fmt.Println(a, len(b))
var n map[string]int
fmt.Println(maps.Clone(n) == nil)
// Output:
// map[x:[99 2]] 2
// true
```

**Watch out:** The copy is shallow. Values that are slices, maps, or pointers still share their data with the original.

<SinceBadge v="1.21" />

<DocLink href="https://pkg.go.dev/maps#Clone" />

## Copy entries into a map (`maps.Copy`) {#copy}

Add every entry of a source map to a destination map. Existing keys get the new value.

| Form | Meaning |
|---|---|
| `maps.Copy(dst, src)` | Sets `dst[k] = v` for each entry in `src` |

```go body imports=fmt,maps
dst := map[string]int{"a": 1, "b": 2}
src := map[string]int{"b": 20, "c": 30}
maps.Copy(dst, src)
fmt.Println(dst)
// Output:
// map[a:1 b:20 c:30]
```

**Watch out:** `dst` must not be `nil` when `src` has entries. A write to a nil map panics.

<SinceBadge v="1.21" />

<DocLink href="https://pkg.go.dev/maps#Copy" />

## Delete entries by test (`maps.DeleteFunc`) {#delete-func}

Remove each entry for which a function returns true.

| Form | Meaning |
|---|---|
| `maps.DeleteFunc(m, del)` | Calls `del(k, v)` for each entry; deletes it on `true` |

```go body imports=fmt,maps
m := map[string]int{"a": 1, "b": 2, "c": 3, "d": 4}
maps.DeleteFunc(m, func(k string, v int) bool {
	return v%2 == 0
})
fmt.Println(m)
// Output:
// map[a:1 c:3]
```

<SinceBadge v="1.21" />

<DocLink href="https://pkg.go.dev/maps#DeleteFunc" />

## Compare maps (`maps.Equal`) {#equal}

Report whether two maps have the same keys with equal values.

| Form | Meaning |
|---|---|
| `maps.Equal(m1, m2)` | Compares values with `==`; value type must be comparable |
| `maps.EqualFunc(m1, m2, eq)` | Compares values with `eq(v1, v2)`; the value types can differ |

```go body imports=fmt,maps,strings
a := map[string]int{"x": 1, "y": 2}
b := map[string]int{"y": 2, "x": 1}
fmt.Println(maps.Equal(a, b), maps.Equal(a, map[string]int{"x": 1}))
u := map[string]string{"k": "GO"}
l := map[string]string{"k": "go"}
fmt.Println(maps.EqualFunc(u, l, strings.EqualFold))
// Output:
// true false
// true
```

**Watch out:** A nil map and an empty map are equal. Maps cannot be compared with `==`, except to `nil`.

<SinceBadge v="1.21" />

<DocLink href="https://pkg.go.dev/maps#Equal" />

## Iterate over a map (`maps.All`) {#all}

Return an iterator over the key-value pairs of a map. Use it with `for range`.

| Form | Meaning |
|---|---|
| `maps.All(m)` | An `iter.Seq2[K, V]` of all pairs, in random order |

```go body imports=fmt,maps
m := map[string]int{"a": 1, "b": 2, "c": 3}
sum := 0
for k, v := range maps.All(m) {
	sum += v
	_ = k
}
fmt.Println(sum)
// Output:
// 6
```

**Watch out:** The order is random, as for `range m`. Sort before printing.

<SinceBadge v="1.23" />

<DocLink href="https://pkg.go.dev/maps#All" />

## Get keys and values (`maps.Keys`) {#keys-values}

Return an iterator over the keys, or over the values, of a map.

| Form | Meaning |
|---|---|
| `maps.Keys(m)` | An `iter.Seq[K]` of the keys, in random order |
| `maps.Values(m)` | An `iter.Seq[V]` of the values, in random order |
| `slices.Sorted(maps.Keys(m))` | Sorted slice of the keys |
| `slices.Collect(maps.Values(m))` | Slice of the values, in random order |

```go body imports=fmt,maps,slices
m := map[string]int{"b": 2, "c": 3, "a": 1}
fmt.Println(slices.Sorted(maps.Keys(m)))
vals := slices.Sorted(maps.Values(m))
fmt.Println(vals)
// Output:
// [a b c]
// [1 2 3]
```

**Watch out:** Both functions return iterators, not slices. Pass the result to `slices.Sorted` or `slices.Collect` to get a slice.

<SinceBadge v="1.23" />

<DocLink href="https://pkg.go.dev/maps#Keys" />

## Build a map from an iterator (`maps.Collect`) {#collect}

Read key-value pairs from an iterator into a new map.

| Form | Meaning |
|---|---|
| `maps.Collect(seq)` | New map from an `iter.Seq2[K, V]`; a later pair replaces an earlier key |

```go body imports=fmt,maps,slices
keys := []string{"a", "b", "c"}
m := maps.Collect(slices.All(keys))
fmt.Println(m)
sq := maps.Collect(maps.All(map[int]int{1: 1, 2: 4}))
fmt.Println(sq)
// Output:
// map[0:a 1:b 2:c]
// map[1:1 2:4]
```

<SinceBadge v="1.23" />

<DocLink href="https://pkg.go.dev/maps#Collect" />

## Insert from an iterator (`maps.Insert`) {#insert}

Add the pairs of an iterator to an existing map. Existing keys get the new value.

| Form | Meaning |
|---|---|
| `maps.Insert(m, seq)` | Sets `m[k] = v` for each pair in the `iter.Seq2[K, V]` |

```go body imports=fmt,maps,slices
m := map[int]string{0: "zero"}
maps.Insert(m, slices.All([]string{"a", "b"}))
fmt.Println(m)
// Output:
// map[0:a 1:b]
```

**Watch out:** `m` must not be `nil` when the iterator yields a pair. A write to a nil map panics.

<SinceBadge v="1.23" />

<DocLink href="https://pkg.go.dev/maps#Insert" />
