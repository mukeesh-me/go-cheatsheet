---
title: Reflection and unsafe
---

# Reflection and unsafe

Advanced topics. Most programs do not need them. Each entry is short and links to the full documentation.

## Type of a value (`reflect.TypeOf`) {#reflect-typeof}

Advanced: `reflect.TypeOf` returns the dynamic type of a value as a `reflect.Type`.

| Form | Meaning |
|---|---|
| `t := reflect.TypeOf(x)` | The dynamic type of `x`; `nil` if `x` is a nil interface |
| `reflect.TypeFor[T]()` | The type `T` without a value; works for interface types (Go 1.22+) |
| `t.Kind()` | The kind: `reflect.Struct`, `reflect.Pointer`, `reflect.Slice`, and others |
| `t.Name()`, `t.String()` | The type name, and the type as text |
| `t.Elem()` | The element type of a pointer, slice, array, map, or channel |
| `t.NumField()`, `t.Field(i)` | The fields of a struct type |

```go body imports=fmt,reflect
type User struct{ Name string }
t := reflect.TypeOf(User{})
fmt.Println(t.Name(), t.Kind(), t.NumField())
p := reflect.TypeOf(&User{})
fmt.Println(p.Kind(), p.Elem().Name())
fmt.Println(reflect.TypeOf([]int{}), reflect.TypeFor[error]())
// Output:
// User struct 1
// ptr User
// []int error
```

**Watch out:** `reflect.TypeOf` of an interface value gives the dynamic type, not the interface type. Use `reflect.TypeFor` for the interface type.

<DocLink href="https://pkg.go.dev/reflect#TypeOf" />

## Value of a value (`reflect.ValueOf`) {#reflect-valueof}

Advanced: `reflect.ValueOf` returns a `reflect.Value` that reads, and sometimes changes, the value.

| Form | Meaning |
|---|---|
| `v := reflect.ValueOf(x)` | A copy of `x` wrapped in a `reflect.Value` |
| `v.Kind()`, `v.Type()` | The kind and the type of the value |
| `v.Int()`, `v.Float()`, `v.String()` | The value as a basic type |
| `v.Interface()` | The value back as `any` |
| `reflect.ValueOf(&x).Elem()` | A settable value: it refers to the variable `x` |
| `v.CanSet()`, `v.SetInt(n)` | Tests if `v` is settable, and sets it |

```go body imports=fmt,reflect
x := 3.5
v := reflect.ValueOf(x)
fmt.Println(v.Kind(), v.Float(), v.CanSet())
e := reflect.ValueOf(&x).Elem()
e.SetFloat(7)
fmt.Println(x, e.CanSet(), e.Interface().(float64))
// Output:
// float64 3.5 false
// 7 true 7
```

**Watch out:** A setter call on a value that is not settable causes a panic. Pass a pointer and call `Elem`.
Unexported struct fields are not settable, and `Interface` on them panics.

<DocLink href="https://pkg.go.dev/reflect#ValueOf" />

## Struct tags with reflect (`StructTag.Get`) {#reflect-struct-tags}

Advanced: `reflect` reads the tag string of a struct field. Packages such as `encoding/json` use it.

| Form | Meaning |
|---|---|
| `` Name string `json:"name"` `` | A field with a tag: a raw string after the type |
| `` `key:"value" other:"v2"` `` | Convention: space-separated `key:"value"` pairs |
| `f := t.Field(i)` | A `reflect.StructField`; `f.Tag` is a `reflect.StructTag` |
| `f.Tag.Get("json")` | The value for a key, or `""` |
| `v, ok := f.Tag.Lookup("db")` | The value, and whether the key is present |

```go body imports=fmt,reflect
type User struct {
	Name  string `json:"name" db:"user_name"`
	Email string `json:"email,omitempty"`
}
t := reflect.TypeOf(User{})
for i := range t.NumField() {
	f := t.Field(i)
	fmt.Println(f.Name, f.Tag.Get("json"))
}
db, ok := t.Field(0).Tag.Lookup("db")
fmt.Println(db, ok)
// Output:
// Name name
// Email email,omitempty
// user_name true
```

**Watch out:** A malformed tag is not a compile error. `go vet` reports tags that do not follow the convention.

<DocLink href="https://pkg.go.dev/reflect#StructTag" />

## Unsafe pointer rules (`unsafe.Pointer`) {#unsafe-pointer}

Advanced: `unsafe.Pointer` converts between pointer types and skips type safety. Only some patterns are valid.

| Form | Meaning |
|---|---|
| `unsafe.Pointer(&x)` | Any pointer to `unsafe.Pointer` |
| `(*T)(p)` | `unsafe.Pointer` to any pointer type. The memory must be valid for `T`. |
| `uintptr(p)` | The address as an integer. It does not keep the object alive. |
| `unsafe.Pointer(uintptr(p) + off)` | Pointer arithmetic, valid only in one expression |
| `unsafe.Add(p, off)` | Pointer arithmetic without `uintptr` |
| `unsafe.Sizeof`, `Offsetof`, `Alignof` | Sizes and offsets; see the built-ins page |

```go body imports=fmt,unsafe
f := 1.0
bits := *(*uint64)(unsafe.Pointer(&f)) // same size, so the conversion is valid
fmt.Printf("%#x\n", bits)
type Pair struct{ A, B int32 }
pr := Pair{1, 2}
pb := (*int32)(unsafe.Add(unsafe.Pointer(&pr), unsafe.Offsetof(pr.B)))
fmt.Println(*pb)
// Output:
// 0x3ff0000000000000
// 2
```

```go norun
// norun: compiles, but the pattern is not valid
u := uintptr(unsafe.Pointer(&x)) // u is an integer, not a reference
p := (*int)(unsafe.Pointer(u))   // x can move or be freed before this line
```

**Watch out:** Code that uses `unsafe` can break between Go versions and is not portable. `go vet` reports some invalid conversions.
Use `math.Float64bits` and similar functions when they exist.

<DocLink href="https://pkg.go.dev/unsafe#Pointer" />
