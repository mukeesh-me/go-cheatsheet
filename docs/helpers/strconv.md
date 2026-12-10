---
title: strconv
---

# strconv

The `strconv` package converts between strings and basic values: numbers, booleans, and quoted text.

## Parse integers (`strconv.ParseInt`) {#parse-int}

Parse a string as a decimal or prefixed integer. `strconv.Atoi` is the shortcut for base 10 and type `int`.

| Form | Meaning |
|---|---|
| `strconv.ParseInt(s, base, bitSize)` | Parses a signed integer; returns `int64` |
| `strconv.ParseUint(s, base, bitSize)` | Parses an unsigned integer; returns `uint64`; no sign allowed |
| `strconv.Atoi(s)` | Same as `ParseInt(s, 10, 0)`, but returns `int` |
| base `2` to `36` | Digits and letters a to z give the digit values |
| base `0` | Prefix sets the base: `0x` hex, `0b` binary, `0o` or `0` octal; else decimal |
| bitSize `0`, `8`, `16`, `32`, `64` | Result must fit this size; `0` means `int` (or `uint`) |

```go body imports=fmt,strconv
a, _ := strconv.Atoi("-42")
b, _ := strconv.ParseInt("ff", 16, 64)
c, _ := strconv.ParseInt("0x1F", 0, 64)
d, _ := strconv.ParseInt("1_000", 0, 64)
e, _ := strconv.ParseUint("0b101", 0, 8)
_, err := strconv.ParseInt("300", 10, 8)
fmt.Println(a, b, c, d, e)
fmt.Println(err)
// Output:
// -42 255 31 1000 5
// strconv.ParseInt: parsing "300": value out of range
```

**Watch out:** Underscores are legal only with base 0, and only between digits or after a prefix. `"1_000"` with base 10 fails. On error, the result is 0, or the nearest limit for a range error.

<DocLink href="https://pkg.go.dev/strconv#ParseInt" />

## Parse floats and complex numbers (`strconv.ParseFloat`) {#parse-float}

Parse a string as a floating-point or complex number.

| Form | Meaning |
|---|---|
| `strconv.ParseFloat(s, bitSize)` | Parses a float; `bitSize` is `32` or `64` |
| `strconv.ParseComplex(s, bitSize)` | Parses a complex number such as `"1+2i"`; `bitSize` is `64` or `128` |
| `"inf"`, `"-Infinity"`, `"nan"` | Accepted in any letter case |
| `"0x1p-2"` | Hexadecimal float with a `p` exponent |

```go body imports=fmt,strconv
f, _ := strconv.ParseFloat("3.25e2", 64)
g, _ := strconv.ParseFloat("0x1p-2", 64)
h, _ := strconv.ParseFloat("inf", 64)
c, _ := strconv.ParseComplex("1+2i", 128)
_, err := strconv.ParseFloat("1e999", 64)
fmt.Println(f, g, h, c)
fmt.Println(err)
// Output:
// 325 0.25 +Inf (1+2i)
// strconv.ParseFloat: parsing "1e999": value out of range
```

**Watch out:** With `bitSize` 32, the result is still a `float64`, but it holds a value that converts to `float32` without change. A range error returns `±Inf`.

<DocLink href="https://pkg.go.dev/strconv#ParseFloat" />

## Parse booleans (`strconv.ParseBool`) {#parse-bool}

Convert a string to a `bool`. Only a fixed set of strings is valid.

| Form | Meaning |
|---|---|
| `strconv.ParseBool(str)` | Returns the `bool` value, or a `*NumError` |
| `"1"`, `"t"`, `"T"`, `"TRUE"`, `"true"`, `"True"` | Give `true` |
| `"0"`, `"f"`, `"F"`, `"FALSE"`, `"false"`, `"False"` | Give `false` |

```go body imports=fmt,strconv
for _, s := range []string{"T", "true", "0", "yes", "tRuE"} {
	b, err := strconv.ParseBool(s)
	fmt.Println(s, b, err != nil)
}
// Output:
// T true false
// true true false
// 0 false false
// yes false true
// tRuE false true
```

**Watch out:** Mixed case such as `"tRuE"` is not valid, and neither are `"yes"` and `"on"`.

<DocLink href="https://pkg.go.dev/strconv#ParseBool" />

## Format integers (`strconv.FormatInt`) {#format-int}

Convert an integer to a string in a given base. `strconv.Itoa` is the base 10 shortcut.

| Form | Meaning |
|---|---|
| `strconv.FormatInt(i, base)` | Formats an `int64` in base 2 to 36 |
| `strconv.FormatUint(i, base)` | Formats a `uint64` in base 2 to 36 |
| `strconv.Itoa(i)` | Same as `FormatInt(int64(i), 10)` |

```go body imports=fmt,strconv
fmt.Println(strconv.Itoa(-45))
fmt.Println(strconv.FormatInt(255, 2))
fmt.Println(strconv.FormatInt(-255, 16))
fmt.Println(strconv.FormatUint(1<<63, 36))
// Output:
// -45
// 11111111
// -ff
// 1y2p0ij32e8e8
```

**Watch out:** `string(i)` with an integer `i` gives the character with that code point, not the digits. Use `strconv.Itoa(i)`. Digits above 9 are lower-case letters.

<DocLink href="https://pkg.go.dev/strconv#FormatInt" />

## Format floats and complex numbers (`strconv.FormatFloat`) {#format-float}

Convert a float to a string. The format byte and precision control the layout.

| Form | Meaning |
|---|---|
| `strconv.FormatFloat(f, fmt, prec, bitSize)` | Formats `f`; `bitSize` 32 or 64 sets the rounding |
| `strconv.FormatComplex(c, fmt, prec, bitSize)` | Formats as `(re+imi)`; `bitSize` is 64 or 128 |
| `'f'` | Decimal, no exponent: `-ddd.dddd` |
| `'e'`, `'E'` | Exponent: `-d.dddde±dd` |
| `'g'`, `'G'` | `'e'` for large exponents, `'f'` otherwise |
| `'b'` | Binary exponent: `-ddddp±ddd` |
| `'x'`, `'X'` | Hexadecimal mantissa and binary exponent: `-0xd.ddddp±dd` |
| `prec` `-1` | Uses the fewest digits that parse back to the same value |
| `prec` `>= 0` | `'f'`, `'e'`, `'x'`: digits after the point; `'g'`: total significant digits |

```go body imports=fmt,strconv
x := 1234.5678
fmt.Println(strconv.FormatFloat(x, 'f', 2, 64))
fmt.Println(strconv.FormatFloat(x, 'e', -1, 64))
fmt.Println(strconv.FormatFloat(x, 'g', 6, 64))
fmt.Println(strconv.FormatFloat(0.1, 'f', -1, 32))
fmt.Println(strconv.FormatFloat(0.1, 'x', -1, 64))
fmt.Println(strconv.FormatComplex(1+2i, 'f', 1, 128))
// Output:
// 1234.57
// 1.2345678e+03
// 1234.57
// 0.1
// 0x1.999999999999ap-04
// (1.0+2.0i)
```

**Watch out:** Use `-1` with a matching `bitSize`. A `float32` value formatted with `bitSize` 64 prints extra digits.

<DocLink href="https://pkg.go.dev/strconv#FormatFloat" />

## Format booleans (`strconv.FormatBool`) {#format-bool}

Convert a `bool` to the string `"true"` or `"false"`.

| Form | Meaning |
|---|---|
| `strconv.FormatBool(b)` | Returns `"true"` or `"false"` |

```go body imports=fmt,strconv
fmt.Println(strconv.FormatBool(true), strconv.FormatBool(3 > 4))
// Output:
// true false
```

<DocLink href="https://pkg.go.dev/strconv#FormatBool" />

## Append numbers and booleans (`strconv.AppendInt`) {#append-numbers}

Format a value and append the text to a byte slice. This avoids a temporary string.

| Form | Meaning |
|---|---|
| `strconv.AppendInt(dst, i, base)` | Appends `FormatInt(i, base)` |
| `strconv.AppendUint(dst, i, base)` | Appends `FormatUint(i, base)` |
| `strconv.AppendFloat(dst, f, fmt, prec, bitSize)` | Appends `FormatFloat(f, fmt, prec, bitSize)` |
| `strconv.AppendBool(dst, b)` | Appends `"true"` or `"false"` |

```go body imports=fmt,strconv
b := []byte("n=")
b = strconv.AppendInt(b, -7, 10)
b = append(b, ' ')
b = strconv.AppendFloat(b, 2.5, 'f', 1, 64)
b = append(b, ' ')
b = strconv.AppendBool(b, true)
fmt.Println(string(b))
// Output:
// n=-7 2.5 true
```

**Watch out:** Each function returns the extended slice, as `append` does. Assign the result.

<DocLink href="https://pkg.go.dev/strconv#AppendInt" />

## Quote strings (`strconv.Quote`) {#quote}

Return a double-quoted Go string literal for a string, with escapes.

| Form | Meaning |
|---|---|
| `strconv.Quote(s)` | Escapes non-printable characters (per `IsPrint`) |
| `strconv.QuoteToASCII(s)` | Also escapes every non-ASCII character |
| `strconv.QuoteToGraphic(s)` | Keeps Unicode graphic characters, such as spaces from other scripts |

```go body imports=fmt,strconv
s := "héllo\t世界\n"
fmt.Println(strconv.Quote(s))
fmt.Println(strconv.QuoteToASCII(s))
wide := "a\u3000b" // U+3000 is an ideographic space
fmt.Println(strconv.Quote(wide))
fmt.Println(strconv.QuoteToGraphic(wide))
// Output:
// "héllo\t世界\n"
// "h\u00e9llo\t\u4e16\u754c\n"
// "a\u3000b"
// "a　b"
```

**Watch out:** Invalid UTF-8 bytes become `\x` escapes.

<DocLink href="https://pkg.go.dev/strconv#Quote" />

## Quote runes (`strconv.QuoteRune`) {#quote-rune}

Return a single-quoted Go character literal for a rune.

| Form | Meaning |
|---|---|
| `strconv.QuoteRune(r)` | Escapes non-printable characters |
| `strconv.QuoteRuneToASCII(r)` | Also escapes every non-ASCII character |
| `strconv.QuoteRuneToGraphic(r)` | Keeps Unicode graphic characters |

```go body imports=fmt,strconv
fmt.Println(strconv.QuoteRune('☺'))
fmt.Println(strconv.QuoteRuneToASCII('☺'))
fmt.Println(strconv.QuoteRune('\u3000'), strconv.QuoteRuneToGraphic('\u3000'))
fmt.Println(strconv.QuoteRune('\n'))
// Output:
// '☺'
// '\u263a'
// '\u3000' '　'
// '\n'
```

<DocLink href="https://pkg.go.dev/strconv#QuoteRune" />

## Append quoted text (`strconv.AppendQuote`) {#append-quote}

Append the quoted form of a string or rune to a byte slice.

| Form | Meaning |
|---|---|
| `strconv.AppendQuote(dst, s)` | Appends `Quote(s)` |
| `strconv.AppendQuoteToASCII(dst, s)` | Appends `QuoteToASCII(s)` |
| `strconv.AppendQuoteToGraphic(dst, s)` | Appends `QuoteToGraphic(s)` |
| `strconv.AppendQuoteRune(dst, r)` | Appends `QuoteRune(r)` |
| `strconv.AppendQuoteRuneToASCII(dst, r)` | Appends `QuoteRuneToASCII(r)` |
| `strconv.AppendQuoteRuneToGraphic(dst, r)` | Appends `QuoteRuneToGraphic(r)` |

```go body imports=fmt,strconv
b := []byte("s=")
b = strconv.AppendQuote(b, "a\tb")
b = append(b, " r="...)
b = strconv.AppendQuoteRune(b, 'é')
fmt.Println(string(b))
// Output:
// s="a\tb" r='é'
```

<DocLink href="https://pkg.go.dev/strconv#AppendQuote" />

## Unquote text (`strconv.Unquote`) {#unquote}

Reverse a quote: read a Go string or character literal and return its value.

| Form | Meaning |
|---|---|
| `strconv.Unquote(s)` | Accepts `"..."`, `` `...` ``, and `'c'`; returns the string value |
| `strconv.UnquoteChar(s, quote)` | Decodes the first character; returns `value, multibyte, tail, err` |
| `strconv.QuotedPrefix(s)` | Returns the quoted literal at the start of `s`, with its quotes |

```go body imports=fmt,strconv
v, err := strconv.Unquote(`"a\tb\u00e9"`)
fmt.Printf("%q %v\n", v, err)
_, err = strconv.Unquote("no quotes")
fmt.Println(err)
r, multi, tail, _ := strconv.UnquoteChar(`\u00e9bc`, '"')
fmt.Println(string(r), multi, tail)
p, _ := strconv.QuotedPrefix(`"abc" rest`)
fmt.Println(p)
// Output:
// "a\tbé" <nil>
// invalid syntax
// é true bc
// "abc"
```

**Watch out:** `strconv.Unquote` needs the whole input to be one literal. Leftover text is a syntax error. Use `strconv.QuotedPrefix` to split off the first literal.

<DocLink href="https://pkg.go.dev/strconv#Unquote" />

## Test characters and strings (`strconv.IsPrint`) {#predicates}

Report whether a rune is printable, or a string fits in a raw string literal.

| Form | Meaning |
|---|---|
| `strconv.IsPrint(r)` | True for letters, marks, numbers, punctuation, symbols, and the ASCII space |
| `strconv.IsGraphic(r)` | Like `IsPrint`, and also true for other Unicode spaces |
| `strconv.CanBackquote(s)` | True if `s` can be a raw string literal without change |

```go body imports=fmt,strconv
fmt.Println(strconv.IsPrint('a'), strconv.IsPrint('\n'))
fmt.Println(strconv.IsPrint('\u3000'), strconv.IsGraphic('\u3000'))
fmt.Println(strconv.CanBackquote("a b"), strconv.CanBackquote("a`b"))
// Output:
// true false
// false true
// true false
```

**Watch out:** `strconv.CanBackquote` is false for a string with a backquote or a control character other than a tab.

<DocLink href="https://pkg.go.dev/strconv#IsPrint" />

## Conversion errors (`strconv.NumError`) {#numerror}

Parse functions return a `*strconv.NumError`. Use `errors.Is` for the cause and `errors.As` for details.

| Form | Meaning |
|---|---|
| `strconv.NumError` | Struct with fields `Func`, `Num`, and `Err` |
| `NumError.Error` | Returns text like `strconv.Atoi: parsing "x": invalid syntax` |
| `NumError.Unwrap` | Returns the `Err` field, so `errors.Is` sees the cause |
| `strconv.ErrSyntax` | Value `Err` holds when the text is not valid for the type |
| `strconv.ErrRange` | Value `Err` holds when the value does not fit the type |
| `errors.Is(err, strconv.ErrRange)` | Tests for the cause |
| `errors.As(err, &numErr)` | Gets the `*strconv.NumError`, with `Func` and `Num` |

```go body imports=errors,fmt,strconv
_, err := strconv.Atoi("99999999999999999999")
fmt.Println(errors.Is(err, strconv.ErrRange), errors.Is(err, strconv.ErrSyntax))
_, err = strconv.Atoi("12x")
var ne *strconv.NumError
if errors.As(err, &ne) {
	fmt.Println(ne.Func, ne.Num, ne.Err)
}
// Output:
// true false
// Atoi 12x invalid syntax
```

**Watch out:** Do not compare `err == strconv.ErrSyntax`. The error is a `*NumError` that wraps it. The Atoi error text shows `Atoi`, not `ParseInt`.

<DocLink href="https://pkg.go.dev/strconv#NumError" />

## Int size (`strconv.IntSize`) {#int-size}

The constant `strconv.IntSize` gives the number of bits in `int` and `uint` on the target platform.

| Form | Meaning |
|---|---|
| `strconv.IntSize` | `32` or `64` |

```go body imports=fmt,strconv
fmt.Println(strconv.IntSize == 32 || strconv.IntSize == 64)
// Output:
// true
```

<DocLink href="https://pkg.go.dev/strconv#IntSize" />
