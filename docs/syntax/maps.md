---
title: Maps
---

# Maps

A map is an unordered group of key-value pairs. Each key is unique and must be comparable.

## Map types (`map[K]V`) {#map-types}

A map type `map[K]V` maps keys of type `K` to values of type `V`.

| Form | Meaning |
|---|---|
| `map[K]V` | Map from keys of type `K` to values of type `V` |
| `var m map[K]V` | Declares a nil map: reads work, writes panic |
| `map[string][]int` | The value type can be any type |
| `map[K]map[K2]V` | Map of maps; each inner map must be made separately |

```go body imports=fmt
var a map[string]int
b := map[string][]int{"even": {2, 4}}
c := map[[2]int]bool{}
fmt.Printf("%T %T %T\n", a, b, c)
fmt.Println(a == nil, len(a), b["even"])
// Output:
// map[string]int map[string][]int map[[2]int]bool
// true 0 [2 4]
```

**Watch out:** A map variable holds a reference to the map data. Assignment and function calls share the same map; they do not copy it.

<DocLink href="https://go.dev/ref/spec#Map_types" />

## Map key types (comparable keys) {#key-types}

The key type must be comparable: `==` and `!=` must be defined for it.

| Form | Meaning |
|---|---|
| `map[string]V`, `map[int]V` | Basic types are valid keys |
| `map[[2]int]V` | Arrays of comparable elements are valid keys |
| `map[Point]V` | Structs with comparable fields are valid keys |
| `map[any]V` | Interface keys are valid; a key of a non-comparable dynamic type panics |
| `map[[]int]V` | Not valid: slices, maps, and functions are not comparable |

```go body imports=fmt
type Point struct{ X, Y int }
seen := map[Point]bool{{1, 2}: true}
fmt.Println(seen[Point{1, 2}], seen[Point{2, 1}])
// Output:
// true false
```

```go norun
// norun: does not compile
var m map[[]int]string
_ = m
// error: invalid map key type []int
```

**Watch out:** Floating-point keys work, but `NaN` is never equal to itself. Each insert with a `NaN` key adds a new entry.

<DocLink href="https://go.dev/ref/spec#Map_types" />

## Map literal (`map[K]V{...}`) {#map-literal}

A map literal makes a new map with the given key-value pairs.

| Form | Meaning |
|---|---|
| `map[K]V{}` | Empty map, not nil, ready for writes |
| `map[K]V{k1: v1, k2: v2}` | Map with two entries |
| `map[string]Point{"a": {1, 2}}` | Inner value type is elided |
| `map[Point]string{{1, 2}: "a"}` | Inner key type is elided |

```go body imports=fmt
type Point struct{ X, Y int }
ages := map[string]int{
	"ann": 31,
	"bob": 27,
}
pts := map[string]Point{"origin": {0, 0}, "unit": {1, 1}}
fmt.Println(ages, len(ages), pts["unit"])
// Output:
// map[ann:31 bob:27] 2 {1 1}
```

**Watch out:** A literal with the same constant key twice does not compile. A multi-line literal needs a comma after the last element.

<DocLink href="https://go.dev/ref/spec#Composite_literals" />

## Make a map (`make(map[K]V, hint)`) {#make}

The built-in `make` returns a new, empty map. An optional hint gives the expected number of entries.

| Form | Meaning |
|---|---|
| `make(map[K]V)` | New empty map |
| `make(map[K]V, n)` | New empty map with initial space for `n` entries |

```go body imports=fmt
m := make(map[string]int)
m["a"] = 1
big := make(map[int]bool, 1000)
fmt.Println(m, len(big))
// Output:
// map[a:1] 0
```

**Watch out:** The hint does not limit the size. `len` is 0 after `make`, whatever the hint. A map has no `cap`.

<DocLink href="https://go.dev/ref/spec#Making_slices_maps_and_channels" />

## Read and write (`m[k]`) {#read-write}

An index expression `m[k]` reads or writes the value for key `k`.

| Form | Meaning |
|---|---|
| `v := m[k]` | Value for `k`, or the zero value of `V` if `k` is not in the map |
| `m[k] = v` | Adds the entry, or replaces the value of an existing key |
| `m[k]++`, `m[k] += n` | Read, change, and write; a missing key starts at zero |
| `m[k] = append(m[k], x)` | Appends to a slice value; works for a missing key too |

```go body imports=fmt,strings
counts := map[string]int{}
for _, w := range strings.Fields("a b a c a") {
	counts[w]++
}
groups := map[bool][]int{}
for i := range 5 {
	groups[i%2 == 0] = append(groups[i%2 == 0], i)
}
fmt.Println(counts, counts["z"], groups[true])
// Output:
// map[a:3 b:1 c:1] 0 [0 2 4]
```

<DocLink href="https://go.dev/ref/spec#Index_expressions" />

## Comma-ok read (`v, ok := m[k]`) {#comma-ok}

The two-value form tells you if the key is in the map.

| Form | Meaning |
|---|---|
| `v, ok := m[k]` | `ok` is true if `k` is in the map; else `v` is the zero value |
| `_, ok := m[k]` | Tests only for presence |
| `if v, ok := m[k]; ok { ... }` | Uses `v` only when the key is present |

```go body imports=fmt
stock := map[string]int{"pen": 0}
v, ok := stock["pen"]
fmt.Println(v, ok)
v, ok = stock["ink"]
fmt.Println(v, ok)
if n, found := stock["pen"]; found {
	fmt.Println("pen in stock list:", n)
}
// Output:
// 0 true
// 0 false
// pen in stock list: 0
```

**Watch out:** A zero value does not mean the key is missing. Use the comma-ok form when the zero value is a valid value.

<DocLink href="https://go.dev/ref/spec#Index_expressions" />

## Delete (`delete`) {#delete}

The built-in `delete` removes the entry for a key from a map.

| Form | Meaning |
|---|---|
| `delete(m, k)` | Removes the entry for `k` |
| `delete(m, missing)` | No effect when the key is not in the map |
| `delete(nilMap, k)` | No effect on a nil map; no panic |

```go body imports=fmt
m := map[string]int{"a": 1, "b": 2}
delete(m, "a")
delete(m, "zzz")
var empty map[string]int
delete(empty, "a")
fmt.Println(m, len(m))
// Output:
// map[b:2] 1
```

**Watch out:** You can delete entries while you range over the map. A deleted entry that is not reached yet is not produced.

<DocLink href="https://go.dev/ref/spec#Deletion_of_map_elements" />

## Clear (`clear`) {#clear}

The built-in `clear` removes all entries from a map. The map stays usable.

| Form | Meaning |
|---|---|
| `clear(m)` | Deletes every entry; `len(m)` becomes 0 |
| `clear(nilMap)` | No effect on a nil map |
| `m = map[K]V{}` | Alternative: a new map; other references keep the old entries |

```go body imports=fmt
m := map[string]int{"a": 1, "b": 2}
alias := m
clear(m)
fmt.Println(len(m), len(alias))
m["c"] = 3
fmt.Println(alias)
// Output:
// 0 0
// map[c:3]
```

**Watch out:** `clear` also removes `NaN` keys, which `delete` cannot remove.

<SinceBadge v="1.21" />

<DocLink href="https://go.dev/ref/spec#Clear" />

## Length (`len`) {#len}

`len(m)` gives the number of entries in a map.

| Form | Meaning |
|---|---|
| `len(m)` | Number of keys in the map |
| `len(nilMap)` | 0 |
| `len(m) == 0` | The test for an empty map that works for nil maps too |

```go body imports=fmt
var m map[string]bool
fmt.Println(len(m))
m = map[string]bool{"x": true, "y": false}
fmt.Println(len(m))
// Output:
// 0
// 2
```

<DocLink href="https://go.dev/ref/spec#Length_and_capacity" />

## Iteration order (`for k, v := range m`) {#iteration}

A `for range` loop over a map produces each entry once, in no specified order.

| Form | Meaning |
|---|---|
| `for k, v := range m` | Key and value of each entry |
| `for k := range m` | Keys only |
| `slices.Sorted(maps.Keys(m))` | Sorted keys, for a fixed order (Go 1.23 and later) |
| `fmt.Println(m)` | Prints the entries sorted by key |

```go body imports=fmt
m := map[string]int{"a": 1, "b": 2, "c": 3}
for k, v := range m {
	fmt.Println(k, v)
}
// Unordered output:
// a 1
// b 2
// c 3
```

```go body imports=fmt,maps,slices
m := map[string]int{"b": 2, "c": 3, "a": 1}
for _, k := range slices.Sorted(maps.Keys(m)) {
	fmt.Print(k, "=", m[k], " ")
}
fmt.Println()
// Output:
// a=1 b=2 c=3
```

**Watch out:** Implementation detail: the runtime changes the order on purpose from one loop to the next. Do not depend on any order.

<DocLink href="https://go.dev/ref/spec#For_range" />

## Nil map (write panics) {#nil-map}

A nil map behaves like an empty map for reads. A write to a nil map causes a run-time panic.

| Form | Meaning |
|---|---|
| `var m map[K]V` | Nil map |
| `m[k]`, `len(m)`, `range m` | Work; the map has no entries |
| `delete(m, k)`, `clear(m)` | No effect |
| `m[k] = v` | Run-time panic: assignment to entry in nil map |

```go body imports=fmt
var m map[string]int
fmt.Println(m["a"], len(m))
defer func() {
	fmt.Println("panic:", recover())
}()
m["a"] = 1
// Output:
// 0 0
// panic: assignment to entry in nil map
```

**Watch out:** A struct field of map type is nil until you make it. Make the map in a constructor or before the first write.

<DocLink href="https://go.dev/ref/spec#Map_types" />

## Map of structs (field not addressable) {#map-of-structs}

A map element is not addressable. You cannot assign to a field of a struct value in a map.

| Form | Meaning |
|---|---|
| `m[k].f = v` | Does not compile |
| `p := m[k]; p.f = v; m[k] = p` | Copy, change, write back |
| `map[K]*T` | Map of pointers: `m[k].f = v` works |
| `&m[k]` | Does not compile: you cannot take the address of a map element |

```go body imports=fmt
type User struct{ Name string }
m := map[int]User{1: {"ann"}}
u := m[1]
u.Name = "Ann"
m[1] = u
ptrs := map[int]*User{1: {"bob"}}
ptrs[1].Name = "Bob"
fmt.Println(m[1].Name, ptrs[1].Name)
// Output:
// Ann Bob
```

```go norun
// norun: does not compile
type User struct{ Name string }
m := map[int]User{1: {"ann"}}
m[1].Name = "Ann"
// error: cannot assign to struct field m[1].Name in map
```

<DocLink href="https://go.dev/ref/spec#Address_operators" />

## Sets (`map[K]struct{}`) {#sets}

Go has no set type. A map with empty struct values works as a set.

| Form | Meaning |
|---|---|
| `set := map[K]struct{}{}` | Empty set; the value takes no memory |
| `set[k] = struct{}{}` | Adds `k` |
| `_, ok := set[k]` | Tests membership |
| `map[K]bool` | Alternative: `set[k]` reads as true or false |

```go body imports=fmt
set := map[string]struct{}{}
for _, w := range []string{"go", "is", "go"} {
	set[w] = struct{}{}
}
_, ok := set["go"]
fmt.Println(len(set), ok)
seen := map[int]bool{3: true}
fmt.Println(seen[3], seen[4])
// Output:
// 2 true
// true false
```

<DocLink href="https://go.dev/ref/spec#Struct_types" />
