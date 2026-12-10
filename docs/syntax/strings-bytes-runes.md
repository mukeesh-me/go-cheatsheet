---
title: Strings, bytes, and runes
---

# Strings, bytes, and runes

A string is a read-only sequence of bytes. Text in Go source is UTF-8, so most strings hold UTF-8.

## String type (`string`) {#string-type}

A value of type `string` is an immutable sequence of bytes. Its zero value is `""`.

| Form | Meaning |
|---|---|
| `var s string` | The empty string `""`, not nil |
| `s := "text"` | String from a literal |
| `s[i] = 'x'` | Not allowed: you cannot change the bytes of a string |
| `s = "new"` | Allowed: the variable gets a different string |
| `byte`, `rune` | Aliases for `uint8` (one byte) and `int32` (one code point) |

```go body imports=fmt
var s string
fmt.Println(s == "", len(s))
s = "hello"
t := s // copies the string header, not the bytes
s = "world"
fmt.Println(t, s)
// Output:
// true 0
// hello world
```

```go norun
// norun: does not compile
// error: cannot assign to s[0]
s := "hello"
s[0] = 'H'
```

**Watch out:** A string can hold any bytes, including invalid UTF-8. Only string literals in source code are always UTF-8 (except byte escapes).

<DocLink href="https://go.dev/ref/spec#String_types" />

## UTF-8 encoding {#utf-8}

UTF-8 stores each code point in 1 to 4 bytes. ASCII characters use one byte.

| Form | Meaning |
|---|---|
| `"a"` | 1 byte: U+0061 |
| `"é"` | 2 bytes: U+00E9 |
| `"世"` | 3 bytes: U+4E16 |
| `"😀"` | 4 bytes: U+1F600 |
| `utf8.ValidString(s)` | Reports whether `s` is valid UTF-8 |

```go body imports=fmt,unicode/utf8
for _, s := range []string{"a", "é", "世", "😀"} {
	fmt.Printf("%s %d % x\n", s, len(s), s)
}
fmt.Println(utf8.ValidString("\xff"))
// Output:
// a 1 61
// é 2 c3 a9
// 世 3 e4 b8 96
// 😀 4 f0 9f 98 80
// false
```

<DocLink href="https://pkg.go.dev/unicode/utf8" />

## Index a string (`s[i]`) {#indexing}

`s[i]` returns the byte at index `i`, not the character. Its type is `byte`.

| Form | Meaning |
|---|---|
| `s[i]` | Byte `i`, of type `byte` (`uint8`) |
| `s[len(s)-1]` | The last byte |
| `string(s[i])` | Converts the byte value to a one-rune string. Correct only for ASCII. |
| `&s[i]` | Not allowed: string bytes are not addressable |

```go body imports=fmt
s := "héllo"
fmt.Println(s[0], s[1], s[2])
fmt.Printf("%c %T\n", s[0], s[0])
fmt.Println(string(s[1]) == "é")
// Output:
// 104 195 169
// h uint8
// false
```

**Watch out:** An index outside `0 <= i < len(s)` panics. To get characters, use `range` or `[]rune(s)`.

<DocLink href="https://go.dev/ref/spec#Index_expressions" />

## Range over a string (`for i, r := range s`) {#range}

`range` on a string decodes UTF-8. Each iteration gives the byte index and the rune.

| Form | Meaning |
|---|---|
| `for i, r := range s` | `i` is the byte index where the rune starts; `r` is a `rune` |
| `for i := range s` | Byte index of each rune |
| `for _, r := range s` | Runes only |
| Invalid byte | `r` is `utf8.RuneError` (U+FFFD) and the index moves by one byte |

```go body imports=fmt
for i, r := range "aé世" {
	fmt.Println(i, string(r), r)
}
for _, r := range "a\xffb" {
	fmt.Printf("%U ", r)
}
fmt.Println()
// Output:
// 0 a 97
// 1 é 233
// 3 世 19990
// U+0061 U+FFFD U+0062
```

**Watch out:** A three-clause loop `for i := 0; i < len(s); i++` reads bytes, not runes.

<DocLink href="https://go.dev/ref/spec#For_range" />

## Length and rune count (`len`, `utf8.RuneCountInString`) {#length}

`len(s)` gives the number of bytes. Count the runes with `utf8.RuneCountInString`.

| Form | Meaning |
|---|---|
| `len(s)` | Number of bytes. A constant when `s` is a constant. |
| `utf8.RuneCountInString(s)` | Number of runes (code points) |
| `len([]rune(s))` | Number of runes, but allocates a new slice |
| `len(s) == 0` | Same test as `s == ""` |

```go body imports=fmt,unicode/utf8
s := "héllo, 世界"
fmt.Println(len(s), utf8.RuneCountInString(s), len([]rune(s)))
// Output:
// 14 9 9
```

**Watch out:** A rune is a code point, not always one visible character. `"e\u0301"` shows as "é" but has two runes.

<DocLink href="https://pkg.go.dev/unicode/utf8#RuneCountInString" />

## Conversions (`string(b)`, `[]byte(s)`, `[]rune(s)`) {#conversions}

Conversions between strings, byte slices, and rune slices copy the data.

| Form | Meaning |
|---|---|
| `[]byte(s)` | The bytes of `s`, in a new slice |
| `string(b)` | A new string from the bytes of `b` |
| `[]rune(s)` | Decodes `s` into code points |
| `string(runes)` | Encodes code points as UTF-8 |
| `string(r)` | A string with one rune, when `r` is a `rune` |
| `strconv.Itoa(n)` | Number to decimal text. `string(65)` gives `"A"`, not `"65"`. |

```go body imports=fmt,strconv
s := "héllo"
b := []byte(s)
b[0] = 'H'
r := []rune(s)
r[1] = 'e'
fmt.Println(s, string(b), string(r))
fmt.Println(string('世'), strconv.Itoa(65), len(b), len(r))
// Output:
// héllo Héllo hello
// 世 65 6 5
```

**Watch out:** `go vet` reports `string(i)` when `i` is an integer type other than `rune` or `byte`. Use `strconv.Itoa` or `string(rune(i))`.

<DocLink href="https://go.dev/ref/spec#Conversions_to_and_from_a_string_type" />

## Concatenation (`+`, `+=`) {#concatenation}

The `+` operator joins two strings into a new string.

| Form | Meaning |
|---|---|
| `a + b` | A new string with the bytes of `a`, then of `b` |
| `s += t` | Same as `s = s + t` |
| `"a" + "b"` | Constant: the compiler joins it |
| `strings.Join(parts, sep)` | Joins many strings with a separator |

```go body imports=fmt,strings
name := "Go"
s := "Hello, " + name
s += "!"
fmt.Println(s)
fmt.Println(strings.Join([]string{"a", "b", "c"}, "-"))
// Output:
// Hello, Go!
// a-b-c
```

**Watch out:** `+=` in a loop copies the string each time. Use `strings.Builder` for many parts.
A number does not convert to a string automatically: `"n=" + 5` does not compile.

<DocLink href="https://go.dev/ref/spec#String_concatenation" />

## Substrings (`s[i:j]`) {#substrings}

A slice expression on a string gives a substring. The indices count bytes.

| Form | Meaning |
|---|---|
| `s[i:j]` | Bytes from `i` to `j - 1`, as a string |
| `s[i:]`, `s[:j]` | To the end, or from the start |
| `s[i:j:k]` | Not allowed: strings have no capacity |
| `strings.Cut(s, sep)` | Splits around the first `sep` |

```go body imports=fmt,strings
s := "hello, world"
fmt.Println(s[:5], s[7:])
before, after, found := strings.Cut(s, ", ")
fmt.Println(before, after, found)
fmt.Println("héllo"[0:2] == "h\xc3")
// Output:
// hello world
// hello world true
// true
```

**Watch out:** A byte index can cut a multi-byte rune in two. Find indices with `range` or `strings.Index`.

<DocLink href="https://go.dev/ref/spec#Slice_expressions" />

## Multi-line strings {#multi-line}

A raw string literal can span many lines. The newlines in the source become part of the string.

| Form | Meaning |
|---|---|
| `` `line 1`` + newline + `` line 2` `` | Raw string over two lines |
| `"line 1\nline 2"` | The same text in an interpreted string |
| `"a" +` newline `"b"` | Concatenation over lines: `+` ends the first line |

```go body imports=fmt,strings
query := `SELECT name
FROM users`
lines := strings.Split(query, "\n")
fmt.Println(len(lines), lines[0])
long := "first part, " +
	"second part"
fmt.Println(long)
// Output:
// 2 SELECT name
// first part, second part
```

**Watch out:** Indentation inside a raw string is part of the string. The leading spaces of each line stay.

<DocLink href="https://go.dev/ref/spec#String_literals" />

## Compare strings (`==`, `<`) {#comparison}

Strings compare byte by byte, in lexical order of the bytes.

| Form | Meaning |
|---|---|
| `a == b`, `a != b` | Same bytes, or not |
| `a < b`, `a >= b` | Byte-wise lexical order |
| `strings.EqualFold(a, b)` | Equal when you ignore Unicode case |
| `strings.Compare(a, b)` | -1, 0, or +1 |

```go body imports=fmt,strings
fmt.Println("apple" < "banana", "Zoo" < "apple", "a" < "ab")
fmt.Println("Go" == "go", strings.EqualFold("Go", "GO"))
// Output:
// true true true
// false true
```

**Watch out:** The order uses byte values, not language rules. Upper-case ASCII letters come before lower-case letters.

<DocLink href="https://go.dev/ref/spec#Comparison_operators" />

## Build strings (`strings.Builder`) {#builder}

A `strings.Builder` adds parts to one buffer, with less copying than repeated `+=`.

| Form | Meaning |
|---|---|
| `var sb strings.Builder` | Ready to use: the zero value is an empty builder |
| `sb.WriteString(s)` | Adds a string |
| `sb.WriteByte(c)`, `sb.WriteRune(r)` | Adds a byte or a rune |
| `fmt.Fprintf(&sb, ...)` | Formats into the builder |
| `sb.String()` | The result |
| `sb.Grow(n)` | Reserves room for `n` more bytes |

```go body imports=fmt,strings
var sb strings.Builder
for i := range 3 {
	fmt.Fprintf(&sb, "%d,", i)
}
sb.WriteString("end")
sb.WriteRune('!')
fmt.Println(sb.String(), sb.Len())
// Output:
// 0,1,2,end! 10
```

**Watch out:** Do not copy a `Builder` that is not empty. Pass a pointer to it.

<DocLink href="https://pkg.go.dev/strings#Builder" />
