---
title: Structs
---

# Structs

A struct is a sequence of named fields. Each field has a name and a type.

## Struct types (`struct { ... }`) {#struct-types}

A struct type lists its fields. A type declaration gives the struct type a name.

| Form | Meaning |
|---|---|
| `type T struct { A int; B string }` | Named struct type with two fields |
| `X, Y float64` | Grouped fields: many names with one type |
| `struct{}` | Struct with no fields |
| `struct{ T }` | Embedded field: a type with no field name |
| `_ int` | Blank field: padding, not accessible |
| `` Name string `json:"name"` `` | Field with a tag |

```go body imports=fmt
type Point struct {
	X, Y int
}
type Person struct {
	Name string
	Age  int
	Home Point
}
var p Person
fmt.Printf("%+v\n", p)
// Output:
// {Name: Age:0 Home:{X:0 Y:0}}
```

**Watch out:** Field names must be unique in a struct. A field name that starts with a capital letter is exported.

<DocLink href="https://go.dev/ref/spec#Struct_types" />

## Struct literals (`T{...}`) {#struct-literals}

A struct literal makes a struct value with keyed or positional field values.

| Form | Meaning |
|---|---|
| `T{}` | Zero value of `T` |
| `T{A: 1, B: "x"}` | Keyed: any order; omitted fields get the zero value |
| `T{1, "x"}` | Positional: a value for every field, in declaration order |
| `&T{A: 1}` | Pointer to a new struct value |
| `[]T{{A: 1}, {A: 2}}` | Inner type `T` is elided in an outer literal |

```go body imports=fmt
type Point struct{ X, Y int }
a := Point{X: 1, Y: 2}
b := Point{Y: 5}
c := Point{3, 4}
d := &Point{X: 7}
fmt.Println(a, b, c, *d, Point{})
// Output:
// {1 2} {0 5} {3 4} {7 0} {0 0}
```

```go norun
// norun: does not compile
type Point struct{ X, Y int }
p := Point{1}
_ = p
// error: too few values in struct literal
```

**Watch out:** You cannot mix keyed and positional values. Positional literals break when a field is added, so prefer keys.

<DocLink href="https://go.dev/ref/spec#Composite_literals" />

## Promoted field keys in struct literals {#promoted-field-keys}

A key in a struct literal can name a promoted field of an embedded struct.

| Form | Meaning |
|---|---|
| `Outer{F: v}` | `F` is a field of an embedded struct of `Outer` |
| `Outer{Inner: Inner{F: v}}` | The form that works in all Go versions |
| `Outer{Inner: x, F: v}` | Not valid: `F` is inside `Inner`, which has its own key |

```go body imports=fmt
type Base struct{ ID int }
type User struct {
	Base
	Name string
}
u := User{ID: 7, Name: "ann"}
v := User{Base: Base{ID: 8}, Name: "bob"}
fmt.Println(u.ID, v.ID)
// Output:
// 7 8
```

**Watch out:** An embedded field on the path to the key must not be a pointer type.
A key that names the embedded field and a key inside it cannot appear together.

<SinceBadge v="1.27" />

<DocLink href="https://go.dev/ref/spec#Composite_literals" />

## Selectors (`x.f`) {#selectors}

A selector `x.f` gets a field or a method of `x`.

| Form | Meaning |
|---|---|
| `x.f` | Field `f` of struct value `x` |
| `x.f = v` | Writes the field (`x` must be addressable or a pointer) |
| `x.a.b` | Field `b` of the struct in field `a` |
| `x.M()` | Calls method `M` |
| `x.f` with `x` of type `*T` | Automatic dereference: the same as `(*x).f` |

```go body imports=fmt
type Point struct{ X, Y int }
type Line struct{ A, B Point }
var l Line
l.B.X = 4
l.A = Point{1, 2}
fmt.Println(l.A.Y, l.B)
// Output:
// 2 {4 0}
```

**Watch out:** A selector on a nil pointer to a struct causes a run-time panic.

<DocLink href="https://go.dev/ref/spec#Selectors" />

## Automatic dereference through a pointer (`p.f`) {#pointer-dereference}

When `p` is a pointer to a struct, `p.f` is shorthand for `(*p).f`.

| Form | Meaning |
|---|---|
| `p.f` | The same as `(*p).f` |
| `p.f = v` | Writes the field of the struct that `p` points to |
| `pp.f` with `pp` of type `**T` | Not valid: only one level of dereference |

```go body imports=fmt
type Counter struct{ N int }
c := Counter{}
p := &c
p.N++
(*p).N++
fmt.Println(c.N, p.N)
// Output:
// 2 2
```

<DocLink href="https://go.dev/ref/spec#Selectors" />

## Embedded fields {#embedded-fields}

An embedded field is a field with a type but no name. The type name is the field name.

| Form | Meaning |
|---|---|
| `struct{ T }` | Embeds `T`; the field name is `T` |
| `struct{ *T }` | Embeds a pointer to `T`; the field name is `T` |
| `struct{ pkg.T }` | Embeds a type from another package; the field name is `T` |
| `struct{ G[int] }` | Embeds an instantiated generic type; the field name is `G` |
| `struct{ io.Reader }` | Embeds an interface |

```go body imports=fmt,strings
type Base struct{ ID int }
type Doc struct {
	Base
	*strings.Builder
	Title string
}
d := Doc{Base: Base{1}, Builder: &strings.Builder{}, Title: "t"}
d.WriteString("hi")
fmt.Println(d.Base.ID, d.ID, d.String())
// Output:
// 1 1 hi
```

**Watch out:** Embedding is not inheritance. A `Doc` value is not a `Base` value, and you cannot assign one to the other.
You cannot embed a pointer to an interface, or `*T` when `T` is a pointer type.

<DocLink href="https://go.dev/ref/spec#Struct_types" />

## Promoted fields and methods {#promoted}

Fields and methods of an embedded field are promoted. You can select them on the outer struct.

| Form | Meaning |
|---|---|
| `s.F` | Promoted field: the same as `s.T.F` |
| `s.M()` | Promoted method: the same as `s.T.M()` |
| Outer field `F` and inner field `F` | The outer one wins (smaller depth) |
| Two embedded fields with `F` at the same depth | `s.F` does not compile: ambiguous selector |

```go body imports=fmt,strings
type Animal struct{ Name string }
type Dog struct {
	Animal
	Name string
}
type Log struct{ strings.Builder }
d := Dog{Animal: Animal{"animal"}, Name: "dog"}
var l Log
l.WriteString("promoted method")
fmt.Println(d.Name, d.Animal.Name, l.String())
// Output:
// dog animal promoted method
```

**Watch out:** A promoted method gets the embedded value as its receiver, not the outer struct. It cannot see the outer fields.

<DocLink href="https://go.dev/ref/spec#Struct_types" />

## Anonymous structs (`struct{...}{...}`) {#anonymous-structs}

A struct type with no name can be used directly in a declaration or a literal.

| Form | Meaning |
|---|---|
| `var v struct{ A int }` | Variable of an unnamed struct type |
| `p := struct{ X, Y int }{1, 2}` | Literal of an unnamed struct type |
| `[]struct{ in, want int }{...}` | Slice of unnamed structs, common in table-driven tests |

```go body imports=fmt
tests := []struct {
	in   string
	want int
}{
	{"a", 1},
	{"bc", 2},
}
for _, tt := range tests {
	fmt.Println(tt.in, len(tt.in) == tt.want)
}
// Output:
// a true
// bc true
```

**Watch out:** Two unnamed struct types are identical only with the same field names, types, tags, and order.

<DocLink href="https://go.dev/ref/spec#Struct_types" />

## Struct tags (field tags) {#field-tags}

A struct tag is a string after a field. Packages such as `encoding/json` read it through `reflect`.

| Form | Meaning |
|---|---|
| `` F T `key:"value"` `` | Tag with one key-value pair |
| `` F T `json:"f,omitempty" xml:"f"` `` | Many pairs, separated by spaces |
| `` F T `json:"-"` `` | Convention: the package skips the field |
| `reflect.StructTag.Get("key")` | Reads the value for a key |

```go body imports=encoding/json,fmt,reflect
type User struct {
	Name  string `json:"name"`
	Email string `json:"email,omitempty"`
	Pass  string `json:"-"`
}
b, _ := json.Marshal(User{Name: "ann", Pass: "x"})
fmt.Println(string(b))
f, _ := reflect.TypeFor[User]().FieldByName("Email")
fmt.Println(f.Tag.Get("json"))
// Output:
// {"name":"ann"}
// email,omitempty
```

**Watch out:** The compiler does not check the tag syntax. `go vet` reports malformed tags such as `json: "name"` with a space.
Tags are part of the struct type: types with different tags are different types.

<DocLink href="https://go.dev/ref/spec#Struct_types" />

## Struct comparison (`==`, `!=`) {#comparison}

Two struct values are equal when all their non-blank fields are equal.

| Form | Meaning |
|---|---|
| `a == b` | True when each field of `a` equals the same field of `b` |
| `a != b` | True when at least one field is different |
| `map[T]V` | A comparable struct can be a map key |

```go body imports=fmt
type Point struct{ X, Y int }
a := Point{1, 2}
b := Point{X: 1, Y: 2}
fmt.Println(a == b, a != Point{})
// Output:
// true true
```

```go norun
// norun: does not compile
type Bag struct{ Items []string }
a, b := Bag{}, Bag{}
_ = a == b
// error: invalid operation: a == b (struct containing []string cannot be compared)
```

**Watch out:** A struct with a slice, map, or function field is not comparable. Compare such fields yourself, or use `reflect.DeepEqual`.

<DocLink href="https://go.dev/ref/spec#Comparison_operators" />

## Empty struct (`struct{}`) {#empty-struct}

The empty struct has no fields and takes no memory. Use it when only presence matters.

| Form | Meaning |
|---|---|
| `struct{}{}` | The only value of type `struct{}` |
| `map[K]struct{}` | A set of keys |
| `chan struct{}` | A channel for signals with no data |
| `type T struct{}` | A type that has only methods |

```go body imports=fmt,unsafe
done := make(chan struct{})
go func() {
	close(done)
}()
<-done
set := map[string]struct{}{"a": {}}
fmt.Println(unsafe.Sizeof(struct{}{}), len(set))
// Output:
// 0 1
```

**Watch out:** Implementation detail: pointers to different zero-size variables can be equal or not. Do not compare them.

<DocLink href="https://go.dev/ref/spec#Size_and_alignment_guarantees" />

## Struct copy semantics {#copy-semantics}

A struct is a value. Assignment and function calls copy all its fields.

| Form | Meaning |
|---|---|
| `b := a` | `b` gets a copy of each field of `a` |
| `f(a)` | The function changes its own copy only |
| `f(&a)` | Pass a pointer to let the function change `a` |
| Field of slice, map, or pointer type | The copy shares the data that the field refers to |

```go body imports=fmt
type Team struct {
	Name    string
	Members []string
}
a := Team{"red", []string{"ann"}}
b := a
b.Name = "blue"
b.Members[0] = "bob"
fmt.Println(a.Name, a.Members, b.Name)
// Output:
// red [bob] blue
```

**Watch out:** A copy is shallow. Use `slices.Clone` or `maps.Clone` on the fields for a deep copy.
Do not copy a struct that holds a `sync.Mutex`; `go vet` reports it.

<DocLink href="https://go.dev/ref/spec#Assignment_statements" />
