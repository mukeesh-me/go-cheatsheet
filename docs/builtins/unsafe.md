---
title: Package unsafe
---

# Package unsafe

Package `unsafe` bypasses the Go type system. Use it only when no safe option exists. See also [Reflection and unsafe](../syntax/reflection-and-unsafe#unsafe-pointer).

## Pointer (`unsafe.Pointer`) {#pointer}

`unsafe.Pointer` is a pointer type that can hold the address of any variable, of any type.

| Form | Meaning |
|---|---|
| `unsafe.Pointer(&x)` | Convert any pointer type to `unsafe.Pointer` and back |
| `(*T2)(unsafe.Pointer(p1))` | Pattern 1: read memory of type `*T1` as `*T2`. `T2` must not be larger than `T1`. |
| `uintptr(p)` | Pattern 2: get the address as an integer. Use it for printing, not for storing. |
| `unsafe.Pointer(uintptr(p) + off)` | Pattern 3: arithmetic in a single expression. Prefer `unsafe.Add`. |
| `syscall.Syscall(..., uintptr(p))` | Pattern 4: the conversion is in the call expression of a low-level call |

```go body imports=fmt,unsafe
f := 1.5
bits := *(*uint64)(unsafe.Pointer(&f))
fmt.Printf("%#x\n", bits)
*(*uint64)(unsafe.Pointer(&f)) = 0x4000000000000000
fmt.Println(f)
// Output:
// 0x3ff8000000000000
// 2
```

**Watch out:** A `uintptr` is an integer. It does not keep an object alive, and a moved or freed object makes it invalid.
`go vet` finds some bad patterns. The package documentation lists six valid patterns; the other two are for `reflect`.

<DocLink href="https://pkg.go.dev/unsafe#Pointer" />

## Size of a value (`unsafe.Sizeof`) {#sizeof}

`unsafe.Sizeof(x)` returns the size in bytes of the variable `x`, as a `uintptr`.

| Form | Meaning |
|---|---|
| `unsafe.Sizeof(x)` | Size of the value itself. It does not count memory that `x` points to. |
| `const n = unsafe.Sizeof(x)` | A constant when the type of `x` has a constant size |
| `unsafe.Sizeof(z)` with `z` of type `T` | Not a constant when `T` is a type parameter |

```go body imports=fmt,unsafe
type Pair struct {
	A bool
	B int32
}
const n = unsafe.Sizeof(Pair{})
var s []int
fmt.Println(n, unsafe.Sizeof(int64(0)), unsafe.Sizeof(s) == unsafe.Sizeof(&s)*3)
// Output:
// 8 8 true
```

**Watch out:** Padding changes the size. Sizes of `int`, `uint`, and pointers depend on the platform. Only the sizes of numeric types of fixed width are guaranteed.

<DocLink href="https://pkg.go.dev/unsafe#Sizeof" />

## Alignment (`unsafe.Alignof`) {#alignof}

`unsafe.Alignof(x)` returns the alignment in bytes of the variable `x`, as a `uintptr`.

| Form | Meaning |
|---|---|
| `unsafe.Alignof(x)` | The address of `x` is a multiple of this value. It is at least 1. |
| `unsafe.Alignof(s.f)` | The alignment of a field `f`. A struct has the largest alignment of its fields. |
| Constant | A constant expression when the type has a constant size; not for a type parameter |

```go body imports=fmt,unsafe
type Pair struct {
	A bool
	B int32
}
var p Pair
fmt.Println(unsafe.Alignof(p.A), unsafe.Alignof(p.B), unsafe.Alignof(p))
// Output:
// 1 4 4
```

**Watch out:** Alignment depends on the platform. For example, `int64` can have alignment 4 on a 32-bit system. Do not hard-code it.

<DocLink href="https://pkg.go.dev/unsafe#Alignof" />

## Field offset (`unsafe.Offsetof`) {#offsetof}

`unsafe.Offsetof(s.f)` returns the offset in bytes of the field `f` from the start of the struct `s`.

| Form | Meaning |
|---|---|
| `unsafe.Offsetof(s.f)` | Offset of field `f`, as a `uintptr` |
| Embedded field | Must be reachable without a pointer indirection |
| Constant | A constant expression when the struct has a constant size; not for a type parameter |

```go body imports=fmt,unsafe
type Pair struct {
	A bool
	B int32
}
var p Pair
fmt.Println(unsafe.Offsetof(p.A), unsafe.Offsetof(p.B))
// Output:
// 0 4
```

**Watch out:** The argument must be a selector, not a bare field name or a pointer value. The offset depends on the platform.

<DocLink href="https://pkg.go.dev/unsafe#Offsetof" />

## Pointer arithmetic (`unsafe.Add`) {#add}

`unsafe.Add(ptr, len)` returns `ptr` moved forward by `len` bytes, as an `unsafe.Pointer`.

| Form | Meaning |
|---|---|
| `unsafe.Add(ptr, n)` | Same as `unsafe.Pointer(uintptr(ptr) + uintptr(n))` |
| `n` | Any integer type, or an untyped constant. A negative value moves backward. |

```go body imports=fmt,unsafe
a := [3]int32{10, 20, 30}
p := unsafe.Pointer(&a[0])
second := (*int32)(unsafe.Add(p, 4))
fmt.Println(*second)
// Output:
// 20
```

**Watch out:** The result must still point inside the same allocated object. A pointer past the end of an object can corrupt memory.

<DocLink href="https://pkg.go.dev/unsafe#Add" />

## Slice from pointer (`unsafe.Slice`) {#slice}

`unsafe.Slice(ptr, len)` returns a slice that starts at `ptr`. Its length and capacity are `len`.

| Form | Meaning |
|---|---|
| `unsafe.Slice(&a[0], n)` | A slice of `n` elements that shares memory with `a` |
| `unsafe.Slice(nil, 0)` | Returns a nil slice |
| `unsafe.Slice(nil, n)` or negative `n` | Run-time panic, for `n` not zero |

```go body imports=fmt,unsafe
a := [4]int32{1, 2, 3, 4}
s := unsafe.Slice(&a[0], 3)
s[0] = 9
fmt.Println(s, len(s), cap(s), a[0])
// Output:
// [9 2 3] 3 3 9
```

**Watch out:** Go does not check `len` against the real size of the memory. A value that is too large reads or writes past the object.

<DocLink href="https://pkg.go.dev/unsafe#Slice" />

## Slice to pointer (`unsafe.SliceData`) {#slicedata}

`unsafe.SliceData(s)` returns a pointer to the first element of the underlying array of the slice `s`.

| Form | Meaning |
|---|---|
| `unsafe.SliceData(s)` | `&s[:1][0]` when `cap(s)` is not zero |
| `unsafe.SliceData(nil slice)` | Returns `nil` |
| Other cases | A non-nil pointer to an unspecified address (empty slice, zero capacity) |

```go body imports=fmt,unsafe
s := []int{5, 6, 7}
p := unsafe.SliceData(s)
*p = 50
fmt.Println(s, unsafe.SliceData([]int(nil)) == nil)
// Output:
// [50 6 7] true
```

**Watch out:** The pointer is valid only for `cap(s)` elements. After `append` reallocates, the pointer refers to the old array.

<SinceBadge v="1.20" />

<DocLink href="https://pkg.go.dev/unsafe#SliceData" />

## String from bytes (`unsafe.String`) {#string}

`unsafe.String(ptr, len)` returns a string whose bytes start at `ptr` and whose length is `len`.

| Form | Meaning |
|---|---|
| `unsafe.String(&b[0], len(b))` | A string that shares the memory of `b`. It does not copy. |
| `len` is zero | The result is `""` |
| `ptr` is nil and `len` is not zero, or `len` is negative | Run-time panic |

```go body imports=fmt,unsafe
b := []byte("hello")
s := unsafe.String(&b[0], len(b))
fmt.Println(s, len(s))
// Output:
// hello 5
```

**Watch out:** A string is immutable. If you change `b` while `s` is in use, the string changes too, and the program breaks.

<SinceBadge v="1.20" />

<DocLink href="https://pkg.go.dev/unsafe#String" />

## Bytes of a string (`unsafe.StringData`) {#stringdata}

`unsafe.StringData(str)` returns a pointer to the underlying bytes of the string `str`.

| Form | Meaning |
|---|---|
| `unsafe.StringData(s)` | A `*byte` to the first byte of `s` |
| Empty string | The result is unspecified and can be `nil` |
| `unsafe.Slice(unsafe.StringData(s), len(s))` | Read-only view of the bytes of `s` as `[]byte` |

```go body imports=fmt,unsafe
s := "go"
p := unsafe.StringData(s)
b := unsafe.Slice(p, len(s))
fmt.Println(*p, b)
// Output:
// 103 [103 111]
```

**Watch out:** Never write through the pointer or the slice. String data can be in read-only memory, and a write can crash the program.

<SinceBadge v="1.20" />

<DocLink href="https://pkg.go.dev/unsafe#StringData" />
