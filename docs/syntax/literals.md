---
title: Literals
---

# Literals

A literal writes a value in the source code: a number, rune, string, composite value, or function.

## Basic literals {#basic-literals}

A basic literal is a number, rune, or string constant written in the source code.

| Form | Meaning |
|---|---|
| `42`, `0x2A` | Integer literal. Default type `int`. |
| `3.14`, `1e3` | Floating-point literal. Default type `float64`. |
| `2i`, `1.5i` | Imaginary literal. Default type `complex128`. |
| `'a'`, `'\n'` | Rune literal. Default type `rune` (`int32`). |
| `"hi"`, `` `hi` `` | String literal. Default type `string`. |

```go body imports=fmt
a, b, c, d, e := 42, 3.14, 2i, 'a', "hi"
fmt.Printf("%T %T %T %T %T\n", a, b, c, d, e)
// Output:
// int float64 complex128 int32 string
```

**Watch out:** A literal is an untyped constant. It gets its default type only when the context gives no other type.

<DocLink href="https://go.dev/ref/spec#Operands" />

## Integer literals (`0b`, `0o`, `0x`) {#integer-literals}

An integer literal writes a whole number in decimal, binary, octal, or hexadecimal.

| Form | Meaning |
|---|---|
| `1234` | Decimal. It cannot start with `0`, except the literal `0`. |
| `0b1010`, `0B1010` | Binary |
| `0o17`, `0O17` | Octal |
| `017` | Legacy octal: a leading `0` alone also means octal |
| `0xFF`, `0Xff` | Hexadecimal. Letters `a` to `f` can be upper or lower case. |
| `1_000_000`, `0b_1010` | An underscore separates digits, or follows a prefix |

```go body imports=fmt
fmt.Println(1234, 0b1010, 0o17, 017, 0xFF)
fmt.Println(1_000_000, 0x_FF_FF, 0b_1111_0000)
// Output:
// 1234 10 15 15 255
// 1000000 65535 240
```

```go norun
// norun: does not compile
// error: '_' must separate successive digits
x := 1__000
```

**Watch out:** `010` is 8, not 10. Use `0o10` to make octal clear. An underscore cannot start, end, or repeat inside a literal.

<DocLink href="https://go.dev/ref/spec#Integer_literals" />

## Floating-point literals (`1e3`, `0x1p-2`) {#floating-point-literals}

A floating-point literal writes a decimal or hexadecimal number with a fraction or an exponent.

| Form | Meaning |
|---|---|
| `3.14`, `1.`, `.5` | Decimal with a point. A part before or after the point can be missing. |
| `1e3`, `2.5E-4` | Decimal with exponent: `e` gives a power of 10 |
| `6.02_214e23` | Underscores separate digits |
| `0x1p-2` | Hexadecimal: `p` gives a power of 2, so this is 0.25 |
| `0x1.8p1` | Hexadecimal mantissa with a fraction: 1.5 × 2 = 3 |

```go body imports=fmt
fmt.Println(3.14, 1., .5, 1e3, 2.5e-4)
fmt.Println(0x1p-2, 0x1.8p1, 0xAp0)
// Output:
// 3.14 1 0.5 1000 0.00025
// 0.25 3 10
```

**Watch out:** A hexadecimal float must have a `p` exponent. `0x1.8` alone does not compile.

<DocLink href="https://go.dev/ref/spec#Floating-point_literals" />

## Imaginary literals (`i`) {#imaginary-literals}

An imaginary literal is an integer or floating-point literal with the suffix `i`.

| Form | Meaning |
|---|---|
| `3i` | Imaginary part 3 |
| `1.5i`, `2e3i` | Floating-point form with the suffix `i` |
| `0x10i`, `0b11i` | Any integer prefix is allowed: these are 16i and 3i |
| `1 + 2i` | A complex constant: real part plus imaginary part |

```go body imports=fmt
c := 1 + 2i
fmt.Println(c, real(c), imag(c))
fmt.Println(3i, 1.5i, 0x10i)
// Output:
// (1+2i) 1 2
// (0+3i) (0+1.5i) (0+16i)
```

**Watch out:** `0123i` is decimal 123i, not octal. The legacy `0` octal form does not apply to imaginary literals.

<DocLink href="https://go.dev/ref/spec#Imaginary_literals" />

## Rune literals (`'a'`, `'\x41'`, `'\u00e9'`) {#rune-literals}

A rune literal is an integer constant that gives one Unicode code point.

| Form | Meaning |
|---|---|
| `'a'`, `'é'` | One character between single quotes |
| `'\n'` | A one-character escape (see the next entry) |
| `'\x41'` | `\x` and exactly two hexadecimal digits: one byte value |
| `'\101'` | `\` and exactly three octal digits: one byte value |
| `'\u00e9'` | `\u` and exactly four hexadecimal digits |
| `'\U0001F600'` | `\U` and exactly eight hexadecimal digits |

```go body imports=fmt
fmt.Println('a', 'é', '\x41', '\101', '\u00e9', '\U0001F600')
r := 'A' + 2
fmt.Printf("%c %T\n", r, r)
// Output:
// 97 233 65 65 233 128512
// C int32
```

**Watch out:** A rune literal holds exactly one code point. `'ab'` does not compile. `\u` and `\U` cannot give a surrogate half, such as `\uD800`.

<DocLink href="https://go.dev/ref/spec#Rune_literals" />

## Escape sequences (`\n`, `\t`, `\\`) {#escape-sequences}

A backslash escape writes a special character in a rune literal or an interpreted string literal.

| Form | Meaning |
|---|---|
| `\a` `\b` `\f` | Alert (U+0007), backspace (U+0008), form feed (U+000C) |
| `\n` `\r` | Line feed (U+000A), carriage return (U+000D) |
| `\t` `\v` | Horizontal tab (U+0009), vertical tab (U+000B) |
| `\\` | Backslash |
| `\'` | Single quote. Only in a rune literal. |
| `\"` | Double quote. Only in an interpreted string literal. |
| `\x41` `\101` `\u00e9` `\U0001F600` | Numeric escapes, as in rune literals |

```go body imports=fmt
fmt.Println('\a', '\b', '\f', '\n', '\r', '\t', '\v')
fmt.Println('\\', '\'', "say \"hi\"", "tab:\tend")
// Output:
// 7 8 12 10 13 9 11
// 92 39 say "hi" tab:	end
```

**Watch out:** Any other character after a backslash is an error. `'\q'` and `"\'"` do not compile.

<DocLink href="https://go.dev/ref/spec#Rune_literals" />

## Interpreted string literals (`"..."`) {#interpreted-string-literals}

An interpreted string literal is text between double quotes. Escape sequences in it are replaced.

| Form | Meaning |
|---|---|
| `"hello"` | A string of five bytes |
| `""` | The empty string |
| `"line\n"` | Escape sequences work, as in rune literals |
| `"\xff"` | A `\x` or octal escape gives one byte, which can be invalid UTF-8 |
| `"\u00e9"`, `"é"` | A Unicode escape gives the UTF-8 bytes of the code point |

```go body imports=fmt
s := "caf\u00e9"
fmt.Println(s, len(s), s == "café")
fmt.Println(len("\xff"), len("\u00ff"))
// Output:
// café 5 true
// 1 2
```

**Watch out:** An interpreted string literal cannot contain a raw newline. Use `\n`, or use a raw string literal.

<DocLink href="https://go.dev/ref/spec#String_literals" />

## Raw string literals (`` `...` ``) {#raw-string-literals}

A raw string literal is text between back quotes. The compiler does not interpret escapes in it.

| Form | Meaning |
|---|---|
| `` `C:\dir\file` `` | Backslashes stay as they are |
| `` `a\nb` `` | Four characters: `a`, `\`, `n`, `b` |
| `` `line 1` `` over many lines | Newlines in the source are part of the string |
| `` `"quoted"` `` | Double quotes need no escape |

```go body imports=fmt
path := `C:\dir\new`
re := `^\d+$`
fmt.Println(path, re, len(`a\nb`))
// Output:
// C:\dir\new ^\d+$ 4
```

**Watch out:** A raw string cannot contain a back quote. The compiler removes carriage returns (`\r`) from raw strings.

<DocLink href="https://go.dev/ref/spec#String_literals" />

## Composite literals (`T{...}`) {#composite-literals}

A composite literal makes a new struct, array, slice, or map value from a type and elements in braces.

| Form | Meaning |
|---|---|
| `T{}` | The zero value of `T`, or an empty slice or map |
| `T{a, b}` | Positional elements |
| `T{k1: a, k2: b}` | Keyed elements: a field name, an index, or a map key |
| `T{a, b,}` | A trailing comma is allowed. It is required before a newline. |
| `[N]T{...}`, `[...]T{...}`, `[]T{...}`, `map[K]V{...}` | Literal types without a name |
| `G[int]{...}` | A generic type, with type arguments |

```go body imports=fmt
type Point struct{ X, Y int }
p := Point{1, 2}
q := Point{Y: 5}
nums := []int{
	1,
	2, // trailing comma before a newline
}
fmt.Println(p, q, nums, Point{})
// Output:
// {1 2} {0 5} [1 2] {0 0}
```

```go norun
// norun: does not compile
// error: syntax error
type T struct{ A int }
if t := (T{1}); t == T{1} { // the literal needs parentheses here
}
```

**Watch out:** Before the brace of an `if`, `for`, or `switch` block, put a named composite literal in parentheses.

<DocLink href="https://go.dev/ref/spec#Composite_literals" />

## Array and slice literals (`[...]T{2: x}`) {#array-and-slice-literals}

An array or slice literal lists elements in order. A key gives an explicit index.

| Form | Meaning |
|---|---|
| `[3]int{1, 2}` | Array of length 3; the missing element is 0 |
| `[...]int{1, 2}` | The compiler counts the length: 2 |
| `[]int{1, 2}` | Slice literal; length and capacity are 2 |
| `[5]int{2: 1}` | Index key: element 2 is 1, the others are 0 |
| `[]int{1, 4: 5, 6}` | An element without a key takes the previous index plus one |
| `[...]bool{'a': true}` | A key can be any constant integer expression, such as a rune |

```go body imports=fmt
a := [5]int{2: 1}
b := [...]string{"x", "y"}
c := []int{1, 4: 5, 6}
fmt.Println(a, len(b), c, len(c))
// Output:
// [0 0 1 0 0] 2 [1 0 0 0 5 6] 6
```

**Watch out:** A key must be a constant that is not negative. The same index twice does not compile.

<DocLink href="https://go.dev/ref/spec#Composite_literals" />

## Map literals (`map[K]V{k: v}`) {#map-literals}

A map literal makes a new map. Each element must have a key.

| Form | Meaning |
|---|---|
| `map[K]V{}` | An empty map that is not nil. You can write to it. |
| `map[K]V{k1: v1, k2: v2}` | Map with two entries |
| `map[string]Point{"o": {0, 0}}` | Element type elided |
| `map[Point]string{{0, 0}: "o"}` | Key type elided |

```go body imports=fmt
ages := map[string]int{
	"ann": 31,
	"bob": 27,
}
type Point struct{ X, Y int }
names := map[Point]string{{0, 0}: "origin"}
fmt.Println(ages["bob"], len(ages), names[Point{}])
// Output:
// 27 2 origin
```

**Watch out:** Two equal constant keys do not compile. Equal keys that are not constants overwrite each other.

<DocLink href="https://go.dev/ref/spec#Composite_literals" />

## Struct literals (`T{Field: v}`) {#struct-literals}

A struct literal gives values to fields by position, or by field name.

| Form | Meaning |
|---|---|
| `Point{1, 2}` | Positional: one value for each field, in declaration order |
| `Point{X: 1}` | Keyed: omitted fields get the zero value |
| `Point{}` | All fields get the zero value |
| `Outer{Inner: Inner{...}}` | An embedded field uses its type name as key |
| `Outer{Field: v}` | Key for a promoted field of an embedded struct (Go 1.27) |

```go body imports=fmt
type Object struct{ Name, Color string }
type Point struct {
	Object
	X, Y int
}
a := Point{Object{"a", "red"}, 1, 2}
b := Point{X: 3, Object: Object{Name: "b"}}
c := Point{Name: "c", Y: 4} // promoted field key
fmt.Println(a, b, c)
// Output:
// {{a red} 1 2} {{b } 3 0} {{c } 0 4}
```

**Watch out:** Do not mix keyed and positional elements. A promoted key cannot go through an embedded pointer field.
Do not give both `Object` and its promoted field `Name` as keys.

<SinceBadge v="1.27" />

<DocLink href="https://go.dev/ref/spec#Composite_literals" />

## Elided element types {#elided-types}

Inside an array, slice, or map literal, an element or key that is a composite literal can omit its type.

| Form | Meaning |
|---|---|
| `[]Point{{1, 2}}` | Same as `[]Point{Point{1, 2}}` |
| `[][]int{{1}, {2, 3}}` | Same as `[][]int{[]int{1}, []int{2, 3}}` |
| `[]*Point{{1, 2}}` | Same as `[]*Point{&Point{1, 2}}` |
| `map[string][]int{"a": {1}}` | Element type of a map elided |

```go body imports=fmt
type Point struct{ X, Y int }
pts := []Point{{1, 2}, {X: 3}}
ptrs := []*Point{{5, 6}, {}}
grid := [][]int{{1}, {2, 3}}
fmt.Println(pts, *ptrs[0], *ptrs[1], grid)
// Output:
// [{1 2} {3 0}] {5 6} {0 0} [[1] [2 3]]
```

**Watch out:** A struct literal cannot elide the types of its fields. Write `Line{P: Point{1, 2}}`, not `Line{P: {1, 2}}`.

<DocLink href="https://go.dev/ref/spec#Composite_literals" />

## Address of a composite literal (`&T{...}`) {#address-of-composite-literal}

The `&` operator on a composite literal makes a new variable and returns a pointer to it.

| Form | Meaning |
|---|---|
| `&T{...}` | Pointer to a new, initialized variable of type `T` |
| `&[]int{}` | Pointer to an empty slice that is not nil |
| `new([]int)` | Pointer to a nil slice. Not the same as `&[]int{}`. |

```go body imports=fmt
type Point struct{ X, Y int }
p := &Point{1, 2}
p.X = 10
q := &Point{1, 2}
fmt.Println(*p, p == q)
fmt.Println(*(&[]int{}) == nil, *new([]int) == nil)
// Output:
// {10 2} false
// false true
```

**Watch out:** Each evaluation makes a new variable. Two equal literals give two different pointers.

<DocLink href="https://go.dev/ref/spec#Composite_literals" />

## Function literals (`func(...) {...}`) {#function-literals}

A function literal is an anonymous function. It can use the variables of the function around it.

| Form | Meaning |
|---|---|
| `func(x int) int { return x * 2 }` | Function value of type `func(int) int` |
| `f := func() { ... }` | Assigns the function to a variable |
| `func() { ... }()` | Calls the literal at once |
| `go func() { ... }()`, `defer func() { ... }()` | Starts or defers a literal |

```go body imports=fmt
double := func(x int) int { return x * 2 }
n := 0
inc := func() { n++ } // closure: uses n
inc()
inc()
fmt.Println(double(4), n, func(s string) string { return s + "!" }("hi"))
// Output:
// 8 2 hi!
```

**Watch out:** A closure shares the variable, not a copy of its value. See the [Functions](./functions) page for closures.

<DocLink href="https://go.dev/ref/spec#Function_literals" />
