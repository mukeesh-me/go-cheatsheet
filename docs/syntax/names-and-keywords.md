---
title: Names and keywords
---

# Names and keywords

Identifiers name variables, types, functions, and other program entities. Keywords are reserved words.

## Identifiers {#identifiers}

An identifier is a letter followed by letters and digits. The underscore `_` counts as a letter.

| Form | Meaning |
|---|---|
| `x`, `userID`, `_tmp`, `π`, `x2` | Valid identifiers |
| Letter | A Unicode letter or `_` |
| Digit | A Unicode decimal digit, for example `0` to `9` |
| `count`, `Count` | Two different identifiers: case is significant |
| `2x`, `my-name`, `func` | Not valid: starts with a digit, contains `-`, or is a keyword |

```go body imports=fmt
userID := 7
_tmp := "a"
π := 3.14
größe := 2
x2 := userID * größe
fmt.Println(userID, _tmp, π, x2)
// Output:
// 7 a 3.14 14
```

```go norun
// norun: does not compile
// error: unexpected keyword func, expected name
var func int
```

**Watch out:** Uppercase Unicode letters also export a name. Lowercase letters and `_` do not.

<DocLink href="https://go.dev/ref/spec#Identifiers" />

## Exported names {#exported-names}

A name is exported when its first character is an uppercase letter. Other packages can use only exported names.

| Form | Meaning |
|---|---|
| `func Parse()` | Exported: other packages call it as `pkg.Parse()` |
| `func parse()` | Not exported: only visible in its own package |
| `type T struct{ Name string }` | Exported field |
| `type T struct{ name string }` | Unexported field: other packages cannot read or set it |
| `func (T) Close()` | Exported method |
| `_Name`, `ñame` | Not exported: the first character is not an uppercase letter |

```go body imports=encoding/json,fmt
type User struct {
	Name string // exported: encoding/json sees it
	age  int    // unexported: encoding/json skips it
}
b, _ := json.Marshal(User{Name: "Ann", age: 30})
fmt.Println(string(b))
// Output:
// {"Name":"Ann"}
```

```go norun imports=strings
// norun: does not compile
// error: name indexFunc not exported by package strings
_ = strings.indexFunc
```

**Watch out:** A local variable, constant, or type is never exported, whatever its first letter.

<DocLink href="https://go.dev/ref/spec#Exported_identifiers" />

## Blank identifier (`_`) {#blank-identifier}

The blank identifier `_` is a placeholder. A value assigned to it is discarded.

| Form | Meaning |
|---|---|
| `_ = x` | Discards a value |
| `_, err := f()` | Ignores the first result |
| `for _, v := range s` | Ignores the index |
| `import _ "image/png"` | Imports a package only for its initialization |
| `var _ io.Reader = (*T)(nil)` | Compile-time check that `*T` implements `io.Reader` |
| `func f(_ int)` | A parameter that the function does not use |
| `struct{ _ int }` | Padding field |

```go body imports=fmt,strconv
n, _ := strconv.Atoi("42")
sum := 0
for _, v := range []int{1, 2, 3} {
	sum += v
}
_ = sum
fmt.Println(n, sum)
// Output:
// 42 6
```

```go norun
// norun: does not compile
// error: cannot use _ as value or type
x := _
```

**Watch out:** `_` does not declare a name. You can use it many times, and you cannot read from it.

<DocLink href="https://go.dev/ref/spec#Blank_identifier" />

## Keywords {#keywords}

Go has 25 keywords. You cannot use a keyword as an identifier.

| Form | Meaning |
|---|---|
| `package`, `import` | Package clause and import declaration |
| `const`, `var`, `type`, `func` | Declarations |
| `struct`, `interface`, `map`, `chan` | Type literals |
| `if`, `else`, `switch`, `case`, `default`, `fallthrough` | Conditional statements |
| `for`, `range`, `break`, `continue`, `goto` | Loops and jumps |
| `select`, `go`, `defer`, `return` | Concurrency, deferred calls, and results |

```go norun
// norun: does not compile
// error: syntax error
type := "T" // type is a keyword
```

**Watch out:** Names such as `len`, `int`, `true`, and `nil` are not keywords. They are predeclared identifiers.
The [symbol index](../symbols) links each keyword to its entry.

<DocLink href="https://go.dev/ref/spec#Keywords" />

## Predeclared identifiers {#predeclared-identifiers}

The universe block declares these names. A declaration in an inner block can shadow them.

| Form | Meaning |
|---|---|
| `bool`, `byte`, `error`, `rune`, `string`, `uintptr` | Types |
| `any`, `comparable` | Types, since Go 1.18 |
| `int`, `int8` to `int64`, `uint`, `uint8` to `uint64` | Integer types |
| `float32`, `float64`, `complex64`, `complex128` | Floating-point and complex types |
| `true`, `false`, `iota` | Constants |
| `nil` | The zero value of pointer, slice, map, channel, function, and interface types |
| `append`, `cap`, `close`, `complex`, `copy`, `delete`, `imag`, `len` | Built-in functions |
| `make`, `new`, `panic`, `print`, `println`, `real`, `recover` | Built-in functions |
| `clear`, `max`, `min` | Built-in functions, since Go 1.21 |

```go body imports=fmt
len := 3 // allowed, but hides the built-in function len
fmt.Println(len)
true := false
fmt.Println(true)
// Output:
// 3
// false
```

**Watch out:** After `len := 3`, a call `len(s)` in the same scope does not compile. Do not reuse predeclared names.

<DocLink href="https://go.dev/ref/spec#Predeclared_identifiers" />

## Blocks and scope {#blocks-and-scope}

A block is a list of statements in braces. A name is visible until the end of its block.

| Form | Meaning |
|---|---|
| Universe block | All Go source. Holds the predeclared identifiers. |
| Package block | All files of a package. Holds the top-level declarations. |
| File block | One file. Holds the package names of its imports. |
| `{ ... }` | Explicit block, for example a function body |
| `if`, `for`, `switch` | Each statement is an implicit block. Its short statement declares names in it. |
| `case`, `default` | Each clause of a `switch` or `select` is an implicit block |

```go body imports=fmt
x := 1
{
	y := x + 1 // y is visible only in this block
	fmt.Println(y)
}
if z := x * 10; z > 5 {
	fmt.Println(z) // z is visible in the if, else if, and else blocks
}
// Output:
// 2
// 10
```

```go norun
// norun: does not compile
// error: undefined: y
{
	y := 1
	_ = y
}
_ = y
```

**Watch out:** A local variable that you declare but do not use does not compile. An unused import does not compile either.

<DocLink href="https://go.dev/ref/spec#Blocks" />

## Shadowing {#shadowing}

A declaration in an inner block hides a name of an outer block. The outer entity does not change.

| Form | Meaning |
|---|---|
| `x := 2` in an inner block | A new `x`. The outer `x` keeps its value. |
| `x = 2` in an inner block | Assigns to the outer `x`: no new variable |
| `if v, err := f(); err != nil` | `v` and `err` are new variables of the `if` block |
| `len := 3` | Shadows a predeclared identifier |

```go body imports=fmt,strconv
x := 1
{
	x := 2 // a new variable that hides the outer x
	fmt.Println("inner", x)
}
var err error
if _, err := strconv.Atoi("no"); err != nil { // a new err
	fmt.Println("inner err:", err != nil)
}
fmt.Println("outer", x, err)
// Output:
// inner 2
// inner err: true
// outer 1 <nil>
```

**Watch out:** `:=` in an inner block often hides an outer `err` by mistake. Use `=` to assign to the outer variable.

<DocLink href="https://go.dev/ref/spec#Declarations_and_scope" />

## Naming conventions {#naming-conventions}

Go code uses short names in MixedCaps. Initialisms keep one case.

| Form | Meaning |
|---|---|
| `maxLength`, `MaxLength` | MixedCaps or mixedCaps, not `max_length` |
| `userID`, `ServeHTTP`, `URL` | Initialisms keep one case, not `userId` or `Url` |
| `strings`, `bufio` | Package names: short, lowercase, one word, no `_` |
| `bytes.Buffer` | Not `bytes.BytesBuffer`: the package name is part of the qualified name |
| `Owner()`, `SetOwner(v)` | Getter without `Get`, setter with `Set` |
| `Reader`, `Stringer` | An interface with one method: method name plus `-er` |
| `i`, `r`, `buf` | Short names for small scopes. Longer names for wider scopes. |

```go
package account

// Account has an owner and an ID.
type Account struct {
	id    int
	owner string
}

func (a *Account) ID() int           { return a.id }
func (a *Account) Owner() string     { return a.owner }
func (a *Account) SetOwner(n string) { a.owner = n }
```

<DocLink href="https://go.dev/doc/effective_go#names" />
