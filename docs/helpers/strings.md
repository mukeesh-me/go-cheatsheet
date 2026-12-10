---
title: strings
---

# strings

The `strings` package searches, splits, trims, and builds strings. All indexes are byte offsets, not rune counts.

## Search (`strings.Index`) {#search}

`strings.Index(s, substr)` returns the byte index of the first match, or -1.

| Form | Meaning |
|---|---|
| `strings.Index(s, sub)` | Byte index of the first `sub`, or -1 |
| `strings.LastIndex(s, sub)` | Byte index of the last `sub`, or -1 |
| `strings.IndexByte(s, c)` / `strings.LastIndexByte(s, c)` | First or last byte `c` |
| `strings.IndexRune(s, r)` | First rune `r`; the index is a byte offset |
| `strings.IndexAny(s, chars)` / `strings.LastIndexAny(s, chars)` | First or last rune that is in `chars` |
| `strings.IndexFunc(s, f)` / `strings.LastIndexFunc(s, f)` | First or last rune for which `f` returns true |

```go body imports=fmt,strings,unicode
s := "héllo, héllo"
fmt.Println(strings.Index(s, "llo"), strings.LastIndex(s, "llo"))
fmt.Println(strings.IndexRune(s, 'l'), strings.IndexByte(s, ','))
fmt.Println(strings.IndexAny(s, "xyz,"), strings.Index(s, "z"))
fmt.Println(strings.IndexFunc(s, unicode.IsPunct))
fmt.Println(strings.LastIndexByte(s, 'h'), strings.LastIndexAny(s, "eé"))
fmt.Println(strings.LastIndexFunc(s, unicode.IsSpace))
// Output:
// 3 11
// 3 6
// 6 -1
// 6
// 8 9
// 7
```

**Watch out:** `é` uses 2 bytes, so the second `h` is at byte 8, not rune 7. An empty `sub` gives index 0 (or `len(s)` for `LastIndex`).

<DocLink href="https://pkg.go.dev/strings#Index" />

## Test (`strings.Contains`) {#test}

These functions answer a yes-or-no question about the content of a string.

| Form | Meaning |
|---|---|
| `strings.Contains(s, sub)` | `sub` is in `s` |
| `strings.ContainsAny(s, chars)` | Any rune of `chars` is in `s` |
| `strings.ContainsRune(s, r)` | Rune `r` is in `s` |
| `strings.ContainsFunc(s, f)` (Go 1.21+) | `f` returns true for any rune of `s` |
| `strings.HasPrefix(s, p)` / `strings.HasSuffix(s, p)` | `s` starts or ends with `p` |
| `strings.Count(s, sub)` | Number of non-overlapping matches. An empty `sub` gives runes plus 1. |

```go body imports=fmt,strings,unicode
fmt.Println(strings.Contains("seafood", "foo"), strings.Contains("a", ""))
fmt.Println(strings.ContainsAny("seafood", "xyz"), strings.ContainsRune("seafood", 'd'))
fmt.Println(strings.ContainsFunc("go1", unicode.IsDigit))
fmt.Println(strings.HasPrefix("gopher", "go"), strings.HasSuffix("gopher", "go"))
fmt.Println(strings.Count("cheese", "e"), strings.Count("héé", ""))
// Output:
// true true
// false true
// true
// true false
// 3 4
```

<DocLink href="https://pkg.go.dev/strings#Contains" />

## Cut around a separator (`strings.Cut`) {#cut}

`strings.Cut(s, sep)` splits a string at the first `sep` into two parts and reports if it found `sep`.

| Form | Meaning |
|---|---|
| `strings.Cut(s, sep)` | `before, after, found` around the first `sep`. No match gives `s, "", false`. |
| `strings.CutLast(s, sep)` (Go 1.27+) | The same, around the last `sep` |
| `strings.CutPrefix(s, p)` (Go 1.20+) | `after, found`: `s` without the prefix `p` |
| `strings.CutSuffix(s, p)` (Go 1.20+) | `before, found`: `s` without the suffix `p` |

```go body imports=fmt,strings
k, v, ok := strings.Cut("key=a=b", "=")
fmt.Println(k, v, ok)
dir, file, ok := strings.CutLast("a/b/c.txt", "/")
fmt.Println(dir, file, ok)
rest, ok := strings.CutPrefix("v1.2", "v")
fmt.Println(rest, ok)
name, ok := strings.CutSuffix("main.go", ".txt")
fmt.Println(name, ok)
// Output:
// key a=b true
// a/b c.txt true
// 1.2 true
// main.go false
```

<SinceBadge v="1.18" />

<DocLink href="https://pkg.go.dev/strings#Cut" />

## Split a string (`strings.Split`) {#split}

`strings.Split(s, sep)` returns the parts of `s` between each `sep` as a slice.

| Form | Meaning |
|---|---|
| `strings.Split(s, sep)` | All parts. An empty `s` gives one empty part. |
| `strings.SplitN(s, sep, n)` | At most `n` parts. `n < 0`: all. `n == 0`: nil. `n > 0`: the last part holds the rest. |
| `strings.SplitAfter(s, sep)` | Like `Split`, but each part keeps its `sep` |
| `strings.SplitAfterN(s, sep, n)` | Like `SplitN`, but each part keeps its `sep` |

```go body imports=fmt,strings
fmt.Printf("%q\n", strings.Split("a,b,c", ","))
fmt.Printf("%q\n", strings.Split("héy", ""))
fmt.Printf("%q\n", strings.SplitN("a,b,c,d", ",", 2))
fmt.Println(strings.SplitN("a,b", ",", 0) == nil)
fmt.Printf("%q\n", strings.SplitAfter("a,b,c", ","))
fmt.Printf("%q\n", strings.SplitAfterN("a,b,c", ",", 2))
fmt.Printf("%q\n", strings.Split("", ","))
// Output:
// ["a" "b" "c"]
// ["h" "é" "y"]
// ["a" "b,c,d"]
// true
// ["a," "b," "c"]
// ["a," "b,c"]
// [""]
```

**Watch out:** An empty `sep` splits after each UTF-8 sequence, so you get one part per rune. To split on white space, use [Fields](#fields).

<DocLink href="https://pkg.go.dev/strings#Split" />

## Iterate over parts (`strings.SplitSeq`) {#iterate}

These functions return an iterator of parts. You can use them with `range` and they do not allocate a slice.

| Form | Meaning |
|---|---|
| `strings.SplitSeq(s, sep)` | Iterator over the parts of `Split` |
| `strings.SplitAfterSeq(s, sep)` | Iterator over the parts of `SplitAfter` |
| `strings.FieldsSeq(s)` | Iterator over the parts of `Fields` |
| `strings.FieldsFuncSeq(s, f)` | Iterator over the parts of `FieldsFunc` |
| `strings.Lines(s)` | Iterator over lines. Each line keeps its newline. |

```go body imports=fmt,strings
for p := range strings.SplitSeq("a,b,c", ",") {
	fmt.Print(p, ";")
}
fmt.Println()
for l := range strings.Lines("one\ntwo\nthree") {
	fmt.Printf("%q;", l)
}
fmt.Println()
// Output:
// a;b;c;
// "one\n";"two\n";"three";
```

**Watch out:** `strings.Lines` keeps the `\n` at the end of each line. The last line has none if the input does not end with a newline.

<SinceBadge v="1.24" />

<DocLink href="https://pkg.go.dev/strings#Lines" />

## Join and repeat (`strings.Join`) {#join}

`strings.Join(elems, sep)` concatenates the strings of a slice, with `sep` between them.

| Form | Meaning |
|---|---|
| `strings.Join(elems, sep)` | One string. An empty slice gives `""`. |
| `strings.Repeat(s, n)` | `s` repeated `n` times. A negative `n` causes a panic. |

```go body imports=fmt,strings
fmt.Println(strings.Join([]string{"a", "b", "c"}, "-"))
fmt.Printf("%q\n", strings.Join(nil, "-"))
fmt.Println(strings.Repeat("ab", 3))
fmt.Printf("%q\n", strings.Repeat("x", 0))
// Output:
// a-b-c
// ""
// ababab
// ""
```

**Watch out:** `Join` takes only `[]string`. To join other types, convert the elements first.

<DocLink href="https://pkg.go.dev/strings#Join" />

## Split on white space (`strings.Fields`) {#fields}

`strings.Fields(s)` splits `s` around runs of white space and drops empty parts.

| Form | Meaning |
|---|---|
| `strings.Fields(s)` | Parts between runs of Unicode white space. Empty or blank `s` gives an empty slice. |
| `strings.FieldsFunc(s, f)` | Parts between runs of runes for which `f` returns true |
| `strings.FieldsSeq(s)` (Go 1.24+) | Iterator version of `Fields` |

```go body imports=fmt,strings,unicode
s := "  a  b\tc\n"
fmt.Printf("%q\n", strings.Fields(s))
fmt.Printf("%q\n", strings.Split(s, " "))
f := func(r rune) bool { return !unicode.IsLetter(r) }
fmt.Printf("%q\n", strings.FieldsFunc("ab12cd,ef", f))
// Output:
// ["a" "b" "c"]
// ["" "" "a" "" "b\tc\n"]
// ["ab" "cd" "ef"]
```

**Watch out:** `Split(s, " ")` makes an empty part for each extra space. It also does not split on tabs or newlines.

<DocLink href="https://pkg.go.dev/strings#Fields" />

## Trim (`strings.Trim`) {#trim}

Trim functions remove characters from the ends of a string. Some take a set of runes, some a whole string.

| Form | Meaning |
|---|---|
| `strings.Trim(s, cutset)` | Remove every leading and trailing rune that is in `cutset` |
| `strings.TrimLeft(s, cutset)` / `strings.TrimRight(s, cutset)` | The same, for one end |
| `strings.TrimSpace(s)` | Remove leading and trailing Unicode white space |
| `strings.TrimFunc(s, f)` | Remove runes for which `f` returns true, at both ends |
| `strings.TrimLeftFunc(s, f)` / `strings.TrimRightFunc(s, f)` | The same, for one end |
| `strings.TrimPrefix(s, p)` / `strings.TrimSuffix(s, p)` | Remove one exact prefix or suffix string |

```go body imports=fmt,strings,unicode
fmt.Println(strings.Trim("xxhixyx", "xy"))
fmt.Println(strings.TrimLeft("xxhix", "x"), strings.TrimRight("xxhix", "x"))
fmt.Printf("%q\n", strings.TrimSpace("\t hi \n"))
d := unicode.IsDigit
fmt.Println(strings.TrimFunc("12ab34", d), strings.TrimLeftFunc("12ab34", d))
fmt.Println(strings.TrimRightFunc("12ab34", d))
fmt.Println(strings.TrimPrefix("pre-body", "pre-"), strings.TrimSuffix("a.go.go", ".go"))
// Output:
// hi
// hix xxhi
// "hi"
// ab ab34
// 12ab
// body a.go
```

**Watch out:** `Trim`, `TrimLeft`, and `TrimRight` use a set of runes, not a prefix. `strings.TrimLeft("abcab", "ab")` gives `"cab"`. Use `TrimPrefix` to remove a string once.

<DocLink href="https://pkg.go.dev/strings#Trim" />

## Case conversion (`strings.ToUpper`) {#case}

Case functions return a new string with the letters mapped by Unicode rules.

| Form | Meaning |
|---|---|
| `strings.ToUpper(s)` / `strings.ToLower(s)` | Map all letters to upper or lower case |
| `strings.ToTitle(s)` | Map all letters to title case. It differs from upper case for a few letters. |
| `strings.ToUpperSpecial(c, s)` / `strings.ToLowerSpecial(c, s)` / `strings.ToTitleSpecial(c, s)` | Use the rules of a `unicode.SpecialCase`, for example `unicode.TurkishCase` |
| `strings.EqualFold(s, t)` | Compare with simple Unicode case folding |
| `strings.Title(s)` | Deprecated. Its word boundary rules are wrong for Unicode. Use `golang.org/x/text/cases`. |

```go body imports=fmt,strings,unicode
fmt.Println(strings.ToUpper("héllo"), strings.ToLower("HÉLLO"))
fmt.Println(strings.ToTitle("go"))
fmt.Println(strings.ToUpperSpecial(unicode.TurkishCase, "i"))
fmt.Println(strings.ToLowerSpecial(unicode.TurkishCase, "I"))
fmt.Println(strings.ToTitleSpecial(unicode.TurkishCase, "i"))
fmt.Println(strings.EqualFold("Go", "GO"), strings.EqualFold("ß", "SS"))
// Output:
// HÉLLO héllo
// GO
// İ
// ı
// İ
// true false
```

**Watch out:** `strings.ToLower(a) == strings.ToLower(b)` and `EqualFold(a, b)` can differ. Use `EqualFold` for a case-insensitive comparison.

<DocLink href="https://pkg.go.dev/strings#ToUpper" />

## Replace (`strings.Replace`) {#replace}

`strings.Replace(s, old, new, n)` returns a copy of `s` with the first `n` matches of `old` replaced.

| Form | Meaning |
|---|---|
| `strings.Replace(s, old, new, n)` | Replace the first `n` matches. `n < 0`: replace all. |
| `strings.ReplaceAll(s, old, new)` | Replace every match |

```go body imports=fmt,strings
fmt.Println(strings.Replace("oink oink oink", "k", "ky", 2))
fmt.Println(strings.ReplaceAll("oink oink", "oink", "moo"))
fmt.Println(strings.Replace("abc", "", "-", -1))
// Output:
// oinky oinky oink
// moo moo
// -a-b-c-
```

**Watch out:** An empty `old` matches before each rune and at the end of the string. See [Replacer](#replacer) for many replacements in one pass.

<DocLink href="https://pkg.go.dev/strings#Replace" />

## Replace many pairs (`strings.Replacer`) {#replacer}

A `strings.Replacer` applies a list of old and new string pairs in one pass over the input.

| Form | Meaning |
|---|---|
| `strings.NewReplacer(old1, new1, ...)` | Make a `*strings.Replacer`. An odd number of arguments causes a panic. |
| `Replacer.Replace(s)` | Return `s` with all replacements done |
| `Replacer.WriteString(w, s)` | Write the result to an `io.Writer`, and return bytes written and an error |

```go body imports=fmt,os,strings
r := strings.NewReplacer("<", "&lt;", ">", "&gt;")
fmt.Println(r.Replace("<b>hi</b>"))
r.WriteString(os.Stdout, "a<b\n")
swap := strings.NewReplacer("a", "b", "b", "a")
fmt.Println(swap.Replace("abba"))
// Output:
// &lt;b&gt;hi&lt;/b&gt;
// a&lt;b
// baab
```

**Watch out:** Replacements do not run again on the output, so `a` and `b` can swap. At one position, the earlier pair wins.

<DocLink href="https://pkg.go.dev/strings#Replacer" />

## Map and clean runes (`strings.Map`) {#map}

`strings.Map(f, s)` applies `f` to each rune and builds a new string. A negative result drops the rune.

| Form | Meaning |
|---|---|
| `strings.Map(f, s)` | New string of the runes `f` returns. A negative return value removes the rune. |
| `strings.ToValidUTF8(s, repl)` | Replace each run of invalid UTF-8 bytes with `repl` |

```go body imports=fmt,strings,unicode
rot := func(r rune) rune {
	if unicode.IsSpace(r) {
		return -1
	}
	return unicode.ToUpper(r)
}
fmt.Println(strings.Map(rot, "a b\tc"))
fmt.Println(strings.ToValidUTF8("a\xff\xfeb", "?"))
// Output:
// ABC
// a?b
```

<DocLink href="https://pkg.go.dev/strings#Map" />

## Compare and clone (`strings.Compare`) {#compare}

`strings.Compare(a, b)` returns -1, 0, or 1 by byte order. Operators are usually clearer.

| Form | Meaning |
|---|---|
| `strings.Compare(a, b)` | -1 if `a < b`, 0 if equal, 1 if `a > b` |
| `strings.Clone(s)` (Go 1.18+) | Copy of `s` with its own memory, so a small result does not keep a large string alive |
| `strings.EqualFold(a, b)` | Case-insensitive equality, see [Case conversion](#case) |

```go body imports=fmt,strings
fmt.Println(strings.Compare("a", "b"), strings.Compare("b", "a"), strings.Compare("a", "a"))
fmt.Println("a" < "b", "a" == "a")
big := strings.Repeat("x", 1000)
small := strings.Clone(big[:3])
fmt.Println(small, len(small))
// Output:
// -1 1 0
// true true
// xxx 3
```

**Watch out:** For sorting, use `cmp.Compare` or `slices.Sort`. The `<` and `==` operators on strings give the same order as `Compare`.

<DocLink href="https://pkg.go.dev/strings#Compare" />

## Build a string (`strings.Builder`) {#builder}

A `strings.Builder` collects text with few allocations. Its zero value is ready to use. See also [Build strings](../syntax/strings-bytes-runes#builder).

| Form | Meaning |
|---|---|
| `Builder.WriteString(s)` | Append `s`. Returns bytes written and a nil error. |
| `Builder.WriteByte(c)` / `Builder.WriteRune(r)` | Append one byte or one rune |
| `Builder.Write(p)` | Append a `[]byte`. Makes `*strings.Builder` an `io.Writer`. |
| `Builder.String()` | The text built so far |
| `Builder.Len()` / `Builder.Cap()` | Bytes written / bytes the buffer can hold |
| `Builder.Grow(n)` | Make room for `n` more bytes. A negative `n` causes a panic. |
| `Builder.Reset()` | Empty the builder and drop its buffer |

```go body imports=fmt,strings
var sb strings.Builder
sb.Grow(16)
sb.WriteString("go")
sb.WriteByte('-')
sb.WriteRune('é')
sb.Write([]byte("!"))
fmt.Println(sb.String(), sb.Len(), sb.Cap() >= 16)
sb.Reset()
fmt.Println(sb.Len())
// Output:
// go-é! 6 true
// 0
```

**Watch out:** Do not copy a non-zero `Builder` by value: the next write panics. Pass a pointer.

<DocLink href="https://pkg.go.dev/strings#Builder" />

## Read from a string (`strings.Reader`) {#reader}

`strings.NewReader(s)` returns a `*strings.Reader` that reads from `s`. It supports seeking and random access.

| Form | Meaning |
|---|---|
| `strings.NewReader(s)` | A new `*strings.Reader` positioned at the start of `s` |
| `Reader.Read(p)` / `Reader.ReadAt(p, off)` | Read into `p` from the current position / from offset `off` |
| `Reader.ReadByte()` / `Reader.UnreadByte()` | Read one byte / step back one byte |
| `Reader.ReadRune()` / `Reader.UnreadRune()` | Read one rune with its size / step back one rune |
| `Reader.Seek(off, whence)` | Set the read position |
| `Reader.Len()` / `Reader.Size()` | Unread bytes / total bytes of the string |
| `Reader.WriteTo(w)` | Write all unread bytes to `w` |
| `Reader.Reset(s)` | Switch to reading `s` from the start |

```go body imports=fmt,strings
r := strings.NewReader("héllo")
b, _ := r.ReadByte()
c, size, _ := r.ReadRune()
fmt.Println(b, string(c), size, r.Len(), r.Size())
r.UnreadRune()
r.UnreadByte()
buf := make([]byte, 2)
r.ReadAt(buf, 3)
fmt.Println(string(buf), r.Len())
// Output:
// 104 é 2 3 6
// ll 6
```

```go body imports=fmt,io,os,strings
r := strings.NewReader("héllo")
r.Seek(1, io.SeekStart)
r.WriteTo(os.Stdout)
fmt.Println()
r.Reset("new")
buf := make([]byte, 2)
n, _ := r.Read(buf)
fmt.Println(n, string(buf[:n]))
// Output:
// éllo
// 2 ne
```

**Watch out:** `Len` counts unread bytes, not runes. `ReadAt` does not move the read position.

<DocLink href="https://pkg.go.dev/strings#Reader" />
