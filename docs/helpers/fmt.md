---
title: fmt verbs and printing
---

# fmt verbs and printing

Package `fmt` formats values with verbs such as `%d` and `%s`, and reads values back from text.

## General verbs (`%v`, `%+v`, `%#v`, `%T`, `%%`) {#general}

These verbs work on a value of any type.

| Form | Meaning |
|---|---|
| `%v` | Default format for the value |
| `%+v` | Like `%v`; struct fields also show their names |
| `%#v` | Go syntax that could recreate the value |
| `%T` | Go syntax of the type of the value |
| `%%` | A literal percent sign; it uses no argument |

```go body imports=fmt
type P struct {
	Name string
	Age  int
}
p := P{"Ann", 31}
fmt.Printf("%v\n%+v\n%#v\n", p, p, p)
fmt.Printf("%T %T %T\n", p.Age, []string{}, map[string]bool{})
fmt.Printf("%d%%\n", 50)
// Output:
// {Ann 31}
// {Name:Ann Age:31}
// snippet.P{Name:"Ann", Age:31}
// int []string map[string]bool
// 50%
```

**Watch out:** `%#v` and `%T` print the package name of a named type, for example `main.P` in a program.

<DocLink href="https://pkg.go.dev/fmt#hdr-Printing" />

## Boolean (`%t`) {#boolean}

The `%t` verb prints `true` or `false`.

| Form | Meaning |
|---|---|
| `%t` | The word `true` or the word `false` |
| `%v` | Same output for a `bool` |

```go body imports=fmt
fmt.Printf("%t %t %v\n", true, 1 > 2, false)
// Output:
// true false false
```

<DocLink href="https://pkg.go.dev/fmt#hdr-Printing" />

## Integer (`%d`, `%b`, `%o`, `%O`, `%x`, `%X`, `%c`, `%q`, `%U`) {#integer}

Integer verbs choose the base or show the integer as a character.

| Form | Meaning |
|---|---|
| `%d` | Base 10 |
| `%b` | Base 2 |
| `%o` | Base 8 |
| `%O` | Base 8 with a `0o` prefix |
| `%x` | Base 16 with lower-case letters |
| `%X` | Base 16 with upper-case letters |
| `%c` | The character for the Unicode code point |
| `%q` | A single-quoted character literal, escaped when needed |
| `%U` | Unicode format, for example `U+0041`; `%#U` also adds the character |

```go body imports=fmt
n := 65
fmt.Printf("%d %b %o %O %x %X\n", n, n, n, n, n, n)
r := rune(n)
fmt.Printf("%c %q %U %#U\n", r, r, r, r)
fmt.Printf("%x %#x\n", -255, 255)
// Output:
// 65 1000001 101 0o101 41 41
// A 'A' U+0041 U+0041 'A'
// -ff 0xff
```

**Watch out:** With an integer, `%c` and `%q` print the character for that code point. `%c` with `0x1F600` prints an emoji, but `%d` prints the number.

<DocLink href="https://pkg.go.dev/fmt#hdr-Printing" />

## Float and complex (`%e`, `%E`, `%f`, `%F`, `%g`, `%G`) {#float}

Float verbs print in exponent form, in decimal form, or in the shorter of the two.

| Form | Meaning |
|---|---|
| `%e` | Exponent form, lower-case `e`: `1.234560e+03` |
| `%E` | Exponent form, upper-case `E` |
| `%f` | Decimal form with no exponent; the default precision is 6 |
| `%F` | Synonym for `%f` |
| `%g` | Shortest form that keeps the value: exponent for large or small values |
| `%G` | Like `%g` with upper-case `E` |
| `%v` | Same as `%g` for floats and complex numbers |

```go body imports=fmt
x := 1234.5678
fmt.Printf("%e|%E|%f|%F\n", x, x, x, x)
fmt.Printf("%g|%G|%v|%g\n", x, 1e21, 1e-7, 100000.0)
fmt.Printf("%.2f|%8.3f|%v\n", x, x, complex(1, -2))
// Output:
// 1.234568e+03|1.234568E+03|1234.567800|1234.567800
// 1234.5678|1E+21|1e-07|100000
// 1234.57|1234.568|(1-2i)
```

**Watch out:** A complex number uses the verb for both parts. `%.1f` on `1+2i` prints `(1.0+2.0i)`.

<DocLink href="https://pkg.go.dev/fmt#hdr-Printing" />

## String and byte slice (`%s`, `%q`, `%x`, `%X`) {#string}

These verbs work on strings and on `[]byte`. Both types print the same way.

| Form | Meaning |
|---|---|
| `%s` | The text, unchanged |
| `%q` | A double-quoted string, escaped as Go syntax; `%#q` prefers a raw string |
| `%x` | Each byte as two lower-case hex digits |
| `%X` | Each byte as two upper-case hex digits |
| `% x` | Hex digits with a space between bytes |
| `%v` | Same as `%s` for a string; `[104 105]` for a `[]byte` |

```go body imports=fmt
s := "héllo\n"
b := []byte("hi")
fmt.Printf("%s|%q|%#q\n", b, s, "raw")
fmt.Printf("%x|%X|% x|%v\n", b, b, b, b)
fmt.Printf("%x|%.3s|%5.2s|\n", "Go", "golang", "abc")
// Output:
// hi|"héllo\n"|`raw`
// 6869|6869|68 69|[104 105]
// 476f|gol|   ab|
```

**Watch out:** Precision on a string counts runes, not bytes. A slice of `string` with `%q` quotes each element.

<DocLink href="https://pkg.go.dev/fmt#hdr-Printing" />

## Pointer (`%p`) {#pointer}

The `%p` verb prints the address of a pointer, slice, map, channel, function, or unsafe pointer.

| Form | Meaning |
|---|---|
| `%p` | Address in base 16 with a leading `0x` |
| `%#p` | Address with no `0x` |
| `%v` | A pointer to a struct, array, slice, or map prints as `&` and the value |
| `%d` | The address in decimal |

```go body imports=fmt
type T struct{ N int }
t := &T{7}
s := fmt.Sprintf("%p", t)
fmt.Println(s[:2], len(s) > 2)
fmt.Printf("%v %+v\n", t, t)
var np *T
fmt.Printf("%v %p\n", np, np)
// Output:
// 0x true
// &{7} &{N:7}
// <nil> 0x0
```

**Watch out:** Addresses change from run to run. Do not compare printed addresses in tests.

<DocLink href="https://pkg.go.dev/fmt#hdr-Printing" />

## Flags (`+`, `-`, `#`, space, `0`) {#flags}

A flag goes between `%` and the width. It changes the output of the verb.

| Form | Meaning |
|---|---|
| `%+d` | Always print a sign. With `%+q`, escape non-ASCII. With `%+v`, show field names. |
| `%-5d` | Pad on the right; left-justify in the width |
| `%#x` | Alternate form: `0x` prefix, `0` for octal, Go syntax with `%#v` |
| `% d` | Leave a space for the sign of a positive number. With `% x` on strings, put spaces between bytes. |
| `%05d` | Pad with zeros on the left |

```go body imports=fmt
fmt.Printf("[%+d] [%-5d] [%05d] [% d]\n", 7, 7, 7, 7)
fmt.Printf("[%#x] [%#o] [%#b]\n", 255, 8, 5)
fmt.Printf("[%q] [%05s] [%-05d]\n", "é", "ab", 3)
// Output:
// [+7] [7    ] [00007] [ 7]
// [0xff] [010] [0b101]
// ["é"] [000ab] [3    ]
```

**Watch out:** The `-` flag overrides `0`. The `0` flag pads strings with zeros too.

<DocLink href="https://pkg.go.dev/fmt#hdr-Printing" />

## Width and precision (`%8.3f`, `%*d`) {#width-precision}

Width sets the minimum size of the output. Precision sets digits, or the maximum length of a string.

| Form | Meaning |
|---|---|
| `%6d` | Width 6, padded with spaces |
| `%.2f` | Precision 2: two digits after the decimal point |
| `%8.3f` | Width 8 and precision 3 |
| `%.3s` | Precision on a string: at most 3 runes |
| `%.3g` | Precision on `%g`: at most 3 significant digits |
| `%*d` | Take the width from an `int` argument before the value |
| `%.*f` | Take the precision from an `int` argument before the value |

```go body imports=fmt
fmt.Printf("[%6d] [%-6d] [%.2f] [%8.3f]\n", 42, 42, 3.14159, 3.14159)
fmt.Printf("[%*d] [%-*d] [%.*f]\n", 5, 42, 5, 42, 1, 3.14159)
fmt.Printf("[%.3s] [%.3g] [%6.2f%%]\n", "abcdef", 1234.5678, 99.5)
// Output:
// [    42] [42    ] [3.14] [   3.142]
// [   42] [42   ] [3.1]
// [abc] [1.23e+03] [ 99.50%]
```

**Watch out:** A negative `*` width acts as the `-` flag. A `*` argument that is not an `int` gives `%!(BADWIDTH)`.

<DocLink href="https://pkg.go.dev/fmt#hdr-Printing" />

## Explicit argument index (`%[1]d`) {#arg-index}

`%[n]d` picks argument number `n`, counting from 1. Later verbs continue after it.

| Form | Meaning |
|---|---|
| `%[2]d` | Use argument 2 for this verb |
| `%[1]d %[1]x` | Use one argument for two verbs |
| `%[3]*.[2]*[1]f` | Use arguments 3 and 2 as width and precision, then argument 1 as the value |
| `%d %[1]v` | After an index, the next verb takes the next argument |

```go body imports=fmt
fmt.Printf("%[2]d %[1]d\n", 1, 2)
fmt.Printf("%[1]d %[1]x %[1]o %[1]q\n", 'A')
fmt.Printf("[%[3]*.[2]*[1]f]\n", 12.0, 2, 6)
fmt.Printf("%d %d %[1]d %d\n", 1, 2)
// Output:
// 2 1
// 65 41 101 'A'
// [ 12.00]
// 1 2 1 2
```

**Watch out:** An index outside the argument list prints `%!d(BADINDEX)`. Use the index form to avoid repeating an argument.

<DocLink href="https://pkg.go.dev/fmt#hdr-Explicit_argument_indexes" />

## Default format by type (`%v`) {#default-formats}

`%v` prints a value in a default format that depends on its type.

| Form | Meaning |
|---|---|
| struct | `{f1 f2}`; `%+v` adds names: `{A:1 B:2}` |
| pointer to struct, array, slice, or map | `&` followed by the value; other pointers print as an address |
| slice or array | `[e1 e2 e3]` |
| map | `map[k1:v1 k2:v2]`, sorted by key |
| `nil` pointer, slice, map, interface | `<nil>` for a pointer or interface; `[]` or `map[]` for a nil slice or map |
| `error` or `fmt.Stringer` value | The result of `Error()` or `String()` |

```go body imports=fmt,errors
type P struct{ A, B int }
m := map[string]int{"b": 2, "a": 1, "c": 3}
var s []int
var e error
fmt.Println(P{1, 2}, &P{1, 2}, []P{{1, 2}}, m)
fmt.Println(s, e, map[int]bool(nil), [2]string{"x", "y"})
fmt.Printf("%v %v %+v\n", errors.New("boom"), &m, []*int{nil})
// Output:
// {1 2} &{1 2} [{1 2}] map[a:1 b:2 c:3]
// [] <nil> map[] [x y]
// boom &map[a:1 b:2 c:3] [<nil>]
```

**Watch out:** Inside a slice or struct, a pointer prints as an address, not as `&{...}`. Only the top-level pointer gets `&`.

<DocLink href="https://pkg.go.dev/fmt#hdr-Printing" />

## Print, Println, Printf (`fmt.Print`, `fmt.Println`, `fmt.Printf`) {#print}

These functions write to standard output. They return the byte count and an error.

| Form | Meaning |
|---|---|
| `fmt.Print(a ...any)` | Default formats; adds a space only between two operands when neither is a string |
| `fmt.Println(a ...any)` | Default formats; always adds spaces between operands and a final newline |
| `fmt.Printf(format, a ...any)` | Formats by verbs; adds no newline unless the format has one |

```go body imports=fmt
fmt.Print("a", "b", 1, 2, "c", 3.5, "\n")
fmt.Print(1, 2, "\n")
fmt.Println("a", "b", 1, 2)
fmt.Printf("%s-%d\n", "x", 9)
// Output:
// ab1 2c3.5
// 1 2
// a b 1 2
// x-9
```

**Watch out:** `fmt.Print` puts a space between two operands only when neither is a string. `fmt.Println` always does.

<DocLink href="https://pkg.go.dev/fmt#Println" />

## Sprint, Sprintf, Sprintln (`fmt.Sprint`) {#sprint}

The `S` functions return the formatted text as a `string`. They write nothing.

| Form | Meaning |
|---|---|
| `fmt.Sprint(a ...any)` | Same spacing rules as `fmt.Print` |
| `fmt.Sprintf(format, a ...any)` | Same formatting as `fmt.Printf` |
| `fmt.Sprintln(a ...any)` | Same spacing as `fmt.Println`, including the final newline |

```go body imports=fmt
a := fmt.Sprint("n=", 5, 6)
b := fmt.Sprintf("%05.1f", 3.14159)
c := fmt.Sprintln("x", 1)
fmt.Printf("%q %q %q\n", a, b, c)
// Output:
// "n=5 6" "003.1" "x 1\n"
```

<DocLink href="https://pkg.go.dev/fmt#Sprintf" />

## Fprint, Fprintf, Fprintln (`fmt.Fprint`) {#fprint}

The `F` functions write to an `io.Writer`, such as a file, a buffer, or `os.Stderr`.

| Form | Meaning |
|---|---|
| `fmt.Fprint(w, a ...any)` | Like `fmt.Print`, to `w` |
| `fmt.Fprintf(w, format, a ...any)` | Like `fmt.Printf`, to `w` |
| `fmt.Fprintln(w, a ...any)` | Like `fmt.Println`, to `w` |

```go body imports=fmt,os,strings
var sb strings.Builder
n, err := fmt.Fprintf(&sb, "%d-%s", 7, "x")
fmt.Fprintln(&sb, "!", 1)
fmt.Fprintln(os.Stdout, sb.String(), n, err)
// Output:
// 7-x! 1
//  3 <nil>
```

**Watch out:** Use `fmt.Fprintln(os.Stderr, ...)` for error messages. `fmt.Println` always writes to standard output.

<DocLink href="https://pkg.go.dev/fmt#Fprintf" />

## Errorf and `%w` (`fmt.Errorf`) {#errorf}

`fmt.Errorf` formats a message and returns an `error`. The `%w` verb wraps an error operand.

| Form | Meaning |
|---|---|
| `fmt.Errorf("x: %v", err)` | New error with text only; the cause is lost |
| `fmt.Errorf("x: %w", err)` | New error that wraps `err`; `errors.Is` and `errors.As` see it |
| `fmt.Errorf("%w, %w", e1, e2)` (Go 1.20+) | Wraps several errors; `Unwrap() []error` returns them |
| `%w` with a non-error operand | Gives `%!w(...)` and wraps nothing |

```go body imports=fmt,errors,io
err := fmt.Errorf("read config: %w", io.EOF)
fmt.Println(err, errors.Is(err, io.EOF), errors.Unwrap(err) == io.EOF)
both := fmt.Errorf("%w and %w", io.EOF, io.ErrUnexpectedEOF)
fmt.Println(both, errors.Is(both, io.ErrUnexpectedEOF))
fmt.Println(fmt.Errorf("n=%d", 3))
// Output:
// read config: EOF true true
// EOF and unexpected EOF true
// n=3
```

**Watch out:** `%w` works only in `fmt.Errorf`. Other print functions format it as `%!w(...)`.

<DocLink href="https://pkg.go.dev/fmt#Errorf" />

## Append family (`fmt.Append`, `fmt.Appendf`, `fmt.Appendln`) {#append}

These functions add formatted text to the end of a `[]byte` and return the longer slice.

| Form | Meaning |
|---|---|
| `fmt.Append(b, a ...any)` | Like `fmt.Sprint`, appended to `b` |
| `fmt.Appendf(b, format, a ...any)` | Like `fmt.Sprintf`, appended to `b` |
| `fmt.Appendln(b, a ...any)` | Like `fmt.Sprintln`, appended to `b` |

```go body imports=fmt
b := []byte("id=")
b = fmt.Appendf(b, "%04d", 42)
b = fmt.Append(b, ";", "ok")
b = fmt.Appendln(b, " done", 1)
fmt.Printf("%q\n", b)
// Output:
// "id=0042;ok done 1\n"
```

**Watch out:** Use the returned slice. Like `append`, the function may allocate a new backing array.

<SinceBadge v="1.19" />

<DocLink href="https://pkg.go.dev/fmt#Appendf" />

## Scan from a string (`fmt.Sscan`, `fmt.Sscanf`, `fmt.Sscanln`) {#sscan}

The `Sscan` functions read space-separated values from a string into pointers.

| Form | Meaning |
|---|---|
| `fmt.Sscan(s, ptrs ...any)` | Treats newlines as spaces |
| `fmt.Sscanln(s, ptrs ...any)` | Stops at a newline; the input must end there |
| `fmt.Sscanf(s, format, ptrs ...any)` | Reads by a format; the input must match the format text |
| return values | The count of items read, and an error |

```go body imports=fmt
var name string
var age int
n, err := fmt.Sscan("ann 31", &name, &age)
fmt.Println(n, err, name, age)
var x, y int
n, err = fmt.Sscanf("10,20", "%d,%d", &x, &y)
fmt.Println(n, err, x, y)
n, err = fmt.Sscan("7 abc", &x, &y)
fmt.Println(n, err, x)
// Output:
// 2 <nil> ann 31
// 2 <nil> 10 20
// 1 expected integer 7
```

**Watch out:** Check the count and the error. A pointer to the wrong type gives an error, not a conversion.

<DocLink href="https://pkg.go.dev/fmt#hdr-Scanning" />

## Scan from input (`fmt.Scan`, `fmt.Scanf`, `fmt.Scanln`, `fmt.Fscan`) {#scan}

`fmt.Scan`, `fmt.Scanf`, and `fmt.Scanln` read standard input. `fmt.Fscan`, `fmt.Fscanf`, and `fmt.Fscanln` read an `io.Reader`.

| Form | Meaning |
|---|---|
| `fmt.Scan(ptrs ...any)` | Reads space-separated items; newlines count as spaces |
| `fmt.Scanln(ptrs ...any)` | Stops at a newline |
| `fmt.Scanf(format, ptrs ...any)` | Reads by a format |
| `fmt.Fscan(r, ptrs ...any)`, `fmt.Fscanf`, `fmt.Fscanln` | Same, from reader `r` |

```go norun
// norun: reads standard input
var a, b int
n, err := fmt.Scan(&a, &b)
if err != nil {
	fmt.Println("read", n, "items:", err)
	return
}
fmt.Println(a + b)
```

**Watch out:** `fmt.Fscan` on an unbuffered reader may read one byte too far. Wrap the reader with `bufio.NewReader` and reuse it.

<DocLink href="https://pkg.go.dev/fmt#Scan" />

## Stringer (`fmt.Stringer`) {#stringer}

`fmt.Stringer` has one method, `String() string`. Printing a value of this type calls the method.

| Form | Meaning |
|---|---|
| `String() string` | Text used by `%v`, `%s`, `%q`, `%x`, `%X`, `fmt.Print`, and `fmt.Println` |
| value receiver | Works for values and for pointers |
| pointer receiver | Works only when you print a pointer |
| `%d` | Ignores `String`; prints the underlying value |

```go
package main

import "fmt"

type Color int

func (c Color) String() string { return [...]string{"Red", "Green"}[c] }

func main() {
	fmt.Println(Color(1))
	fmt.Printf("%v %s %q %d\n", Color(0), Color(0), Color(1), Color(1))
	// Output:
	// Green
	// Red Red "Green" 1
}
```

**Watch out:** Do not call `fmt.Sprintf("%v", c)` inside `c.String()`. It calls `String` again and never ends.

<DocLink href="https://pkg.go.dev/fmt#Stringer" />

## GoStringer (`fmt.GoStringer`) {#gostringer}

`fmt.GoStringer` has one method, `GoString() string`. The `%#v` verb calls it.

| Form | Meaning |
|---|---|
| `GoString() string` | Text that `%#v` prints for the value |
| no `GoString` method | `%#v` prints Go syntax made by `fmt` |

```go
package main

import "fmt"

type ID int

func (i ID) GoString() string { return fmt.Sprintf("ID(%d)", int(i)) }

func main() {
	fmt.Printf("%#v %v\n", ID(7), ID(7))
	// Output:
	// ID(7) 7
}
```

<DocLink href="https://pkg.go.dev/fmt#GoStringer" />

## Formatter, State, FormatString (`fmt.Formatter`) {#formatter}

A `fmt.Formatter` takes full control of formatting. It reads flags from a `fmt.State` and writes to it.

| Form | Meaning |
|---|---|
| `Format(f fmt.State, verb rune)` | Method of `fmt.Formatter`; it replaces all other formatting |
| `f.Write(b)` | `fmt.State` is an `io.Writer`; write the output here |
| `f.Width()`, `f.Precision()` | Width and precision, and `ok` is false when not set |
| `f.Flag(c)` | Reports whether flag `c` (`+`, `-`, `#`, space, `0`) is set |
| `fmt.FormatString(f, verb)` (Go 1.20+) | Rebuilds the directive, for example `%+8.2f` |

```go
package main

import "fmt"

type Temp float64

func (t Temp) Format(f fmt.State, verb rune) {
	fmt.Fprintf(f, "%s plus=%t", fmt.FormatString(f, verb), f.Flag('+'))
}

func main() {
	fmt.Printf("%+8.2f\n", Temp(1))
	// Output:
	// %+8.2f plus=true
}
```

**Watch out:** Do not call `fmt.Fprintf(f, "%v", t)` with the same value in `Format`. It calls `Format` again and never ends.

<SinceBadge v="1.20" />

<DocLink href="https://pkg.go.dev/fmt#Formatter" />

## Scanner and ScanState (`fmt.Scanner`) {#scanner}

A type with a `Scan` method is a `fmt.Scanner`. The `Sscan` family calls it, with the verb, to read the value.

| Form | Meaning |
|---|---|
| `Scan(state fmt.ScanState, verb rune) error` | Method of `fmt.Scanner`; it reads its own text |
| `state.ReadRune()` | Reads the next rune; `UnreadRune` puts it back |
| `state.Token(skipSpace, f)` | Reads a token; `f` decides which runes belong |
| `state.SkipSpace()` | Skips white space |
| `state.Width()` | Width of the verb, and `ok` is false when not set |

```go
package main

import "fmt"

type Word string

func (w *Word) Scan(s fmt.ScanState, verb rune) error {
	t, _ := s.Token(true, nil)
	return fmt.Errorf("verb %c, token %s", verb, t)
}
func main() {
	_, err := fmt.Sscan("hello world", new(Word))
	fmt.Println(err)
	// Output: verb v, token hello
}
```

<DocLink href="https://pkg.go.dev/fmt#Scanner" />

## Error strings for wrong arguments (`%!verb(...)`) {#errors}

`fmt` never panics on a bad format. It prints a marker such as `%!d(string=x)` in the output.

| Form | Meaning |
|---|---|
| `%!d(string=x)` | Wrong type: verb `d`, type `string`, value `x` |
| `%!d(MISSING)` | Not enough arguments for the verbs |
| `%!(EXTRA int=2)` | Extra arguments; the format uses fewer |
| `%!(BADWIDTH)` | A `*` width is not an `int` |
| `%!(BADPREC)` | A `*` precision is not an `int` |
| `%!d(BADINDEX)` | An argument index is out of range |
| `%!(NOVERB)` | The format ends after `%` |
| `%!v(PANIC=String method: boom)` | A `String` or `Error` method panicked |
| `%!z(int=5)` | Unknown verb `z` |

```go body imports=fmt
f := fmt.Sprintf
fmt.Println(f("%d", "x"), f("%d %d", 1), f("%d", 1, 2))
fmt.Println(f("%*d", "w", 1), f("%"), f("%z", 5), f("%[3]d", 1))
// Output:
// %!d(string=x) 1 %!d(MISSING) 1%!(EXTRA int=2)
// %!(BADWIDTH)1 %!(NOVERB) %!z(int=5) %!d(BADINDEX)
```

```go
package main

import "fmt"

type Bad struct{}

func (Bad) String() string { panic("boom") }

func main() {
	fmt.Println(Bad{})
	// Output:
	// %!v(PANIC=String method: boom)
}
```

**Watch out:** `go vet` finds most of these at build time, but only when the format is a constant.

<DocLink href="https://pkg.go.dev/fmt#hdr-Format_errors" />
