---
title: Program structure
---

# Program structure

A Go program is a set of packages. A package is one or more source files in one directory.

## Source files and UTF-8 {#source-files}

A source file is Unicode text in UTF-8: a package clause, then imports, then declarations.

| Form | Meaning |
|---|---|
| `package p` | First: the package clause |
| `import "fmt"` | Next: zero or more import declarations |
| `func`, `var`, `const`, `type` | Last: top-level declarations, in any order |
| `name.go` | The `go` command compiles the files with the `.go` suffix |
| `π`, `café` | Unicode letters are valid in identifiers and strings |

```go
package main

import "fmt"

func main() {
	π := 3.14159
	café := "naïve ☕"
	fmt.Println(π, café, len(café))
}

// Output:
// 3.14159 naïve ☕ 10
```

**Watch out:** `len` of a string counts bytes, not characters. Go does not normalize Unicode text.
Implementation restriction: a compiler can reject the NUL character, and a byte order mark that is not first.

<DocLink href="https://go.dev/ref/spec#Source_code_representation" />

## Package clause (`package`) {#package-clause}

Every source file starts with `package name`. All files of one package use the same name.

| Form | Meaning |
|---|---|
| `package name` | The file belongs to package `name` |
| `package main` | The package of an executable program |
| `package name_test` | An external test package, only in `_test.go` files |

```go
// Package geometry has functions for shapes.
package geometry

import "math"

// CircleArea returns the area of a circle with radius r.
func CircleArea(r float64) float64 {
	return math.Pi * r * r
}
```

**Watch out:** The package name is not the import path. By convention, the name is the last element of the path.
The blank identifier `_` is not a valid package name.

<DocLink href="https://go.dev/ref/spec#Package_clause" />

## Package main and `func main()` {#package-main}

A program starts in function `main` of package `main`. The program ends when `main` returns.

| Form | Meaning |
|---|---|
| `package main` | The package of an executable program |
| `func main() { ... }` | The entry point: no parameters and no results |
| `os.Exit(code)` | Ends the program at once with a status code. Deferred calls do not run. |
| `os.Args` | The command-line arguments. `os.Args[0]` is the program name. |

```go
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("has program name:", len(os.Args) > 0)
}

// Output:
// has program name: true
```

**Watch out:** When `main` returns, the program does not wait for other goroutines.
To return a failure status, call `os.Exit(1)`.

<DocLink href="https://go.dev/ref/spec#Program_execution" />

## Init functions (`func init()`) {#init-functions}

An `init` function runs once, before `main`. A package and a file can have many of them.

| Form | Meaning |
|---|---|
| `func init() { ... }` | No parameters and no results |
| Many `init` functions in one file | Allowed. They run in the order of the source. |
| `init` functions in many files | Implementation detail: the `go` command gives the files to the compiler in file name order |
| `init()` | Not allowed: you cannot call or refer to `init` |

```go
package main

import "fmt"

func init() { fmt.Println("init 1") }

func init() { fmt.Println("init 2") }

func main() { fmt.Println("main") }

// Output:
// init 1
// init 2
// main
```

```go norun
// norun: does not compile
// error: undefined: init
package main

func init() {}

func main() {
	init()
}
```

**Watch out:** Do not put complex work in `init`. It runs at each program start, and it cannot return an error.

<DocLink href="https://go.dev/ref/spec#Package_initialization" />

## Package initialization order {#initialization-order}

Package-level variables initialize in dependency order. Then the `init` functions run. Imported packages go first.

| Form | Meaning |
|---|---|
| Imported packages | Fully initialized before the package that imports them |
| `var a = b + 1` | `a` waits for `b`, also when `b` comes later in the source |
| Independent variables | Initialized in declaration order |
| `func init()` | Runs after all package-level variables of its package |
| `func main()` | Runs last, after all packages are initialized |

```go
package main

import "fmt"

var a = b + 1 // depends on b, so b is initialized first
var b = two()

func two() int { fmt.Println("b"); return 2 }
func init()    { fmt.Println("init, a =", a) }
func main()    { fmt.Println("main") }

// Output:
// b
// init, a = 3
// main
```

**Watch out:** An initialization cycle does not compile. A package initializes only once, also when many packages import it.
Initialization runs in one goroutine, one package at a time.

<DocLink href="https://go.dev/ref/spec#Program_initialization" />

## Comments (`//`, `/* */`) {#comments}

A comment is a note for the reader. The compiler ignores it.

| Form | Meaning |
|---|---|
| `// text` | Line comment: it stops at the end of the line |
| `/* text */` | General comment: it can continue over many lines |
| `/* a /* b */` | General comments do not nest. The first `*/` closes the comment. |
| `"// text"` | Inside a string or rune literal, comment markers are text |

```go body imports=fmt
// A line comment.
x := 1 /* a general comment */ + 2
/*
	A general comment
	over many lines.
*/
fmt.Println(x, "// not a comment")
// Output:
// 3 // not a comment
```

**Watch out:** A general comment with a newline acts like a newline. A general comment without a newline acts like a space.

<DocLink href="https://go.dev/ref/spec#Comments" />

## Doc comments {#doc-comments}

A doc comment comes directly before a top-level declaration. `go doc` and pkg.go.dev show it.

| Form | Meaning |
|---|---|
| `// Package p ...` before `package p` | The package comment: one for each package |
| `// Name ...` before a declaration | Starts with the name of the declared item |
| A `//` line with no text | Starts a new paragraph |
| An indented line | Preformatted text, for example code |
| `// Deprecated: ...` | A paragraph that marks the item as deprecated for tools |
| `[Name]`, `[pkg.Name]` | A link to another declaration |

```go
// Package stack has a generic stack.
package stack

// Stack is a last-in, first-out list. The zero value is an empty stack.
type Stack[T any] struct{ items []T }

// Push adds v to the top of s.
func (s *Stack[T]) Push(v T) { s.items = append(s.items, v) }

// PushAll adds all values of vs to the top of s.
//
// Deprecated: Call [Stack.Push] in a loop.
func (s *Stack[T]) PushAll(vs ...T) { s.items = append(s.items, vs...) }
```

**Watch out:** A blank line between the comment and the declaration stops the comment from being a doc comment.

<DocLink href="https://go.dev/doc/comment" />

## Semicolons (`;`) {#semicolons}

The grammar uses semicolons as terminators. The lexer inserts them at line ends, so source code seldom shows them.

| Form | Meaning |
|---|---|
| Line ends with an identifier or a literal | A `;` is inserted |
| Line ends with `break`, `continue`, `fallthrough`, or `return` | A `;` is inserted |
| Line ends with `++`, `--`, `)`, `]`, or `}` | A `;` is inserted |
| `for i := 0; i < n; i++` | Semicolons that you write: they separate the clauses |
| `f(); g()` | Two statements on one line. `gofmt` puts them on two lines. |
| `{ f() }` | A `;` before a closing `)` or `}` can be left out |

```go body imports=fmt
for i := 0; i < 2; i++ { // these semicolons are required
	fmt.Println(i)
}
s := []int{
	1,
	2, // the comma is required: a ; is inserted after the last token
}
fmt.Println(s)
// Output:
// 0
// 1
// [1 2]
```

```go norun
// norun: does not compile
// error: unexpected newline, expected { after if clause
x := 1
if x > 0 // a ; is inserted here
{
	x++
}
```

**Watch out:** Put the opening brace on the same line as `if`, `for`, `switch`, or `func`.
In a list over many lines, put a comma after the last element.

<DocLink href="https://go.dev/ref/spec#Semicolons" />

## Statements {#statements}

A statement does an action. Statements go in function bodies and are separated by semicolons.

| Form | Meaning |
|---|---|
| Declaration | `const`, `type`, or `var` inside a function |
| Simple statement | An expression, send, `++` or `--`, assignment, `:=`, or empty statement |
| Empty statement | No action, for example the missing post statement in `for i := 0; i < n; {` |
| Expression statement | A function call, method call, or receive used as a statement: `f(x)`, `<-ch` |
| Control statement | `if`, `switch`, `select`, `for`, `go`, `defer`, `return`, `break`, `continue`, `goto`, `fallthrough` |
| Labeled statement, block | `Outer: for { ... }`, `{ ... }` |

```go body imports=fmt
ch := make(chan int, 1)
ch <- 1        // send statement
x := 0         // short variable declaration
x++            // increment statement
x += <-ch      // assignment
fmt.Println(x) // expression statement
for x < 5 {    // empty init and post statements
	x++
}
fmt.Println(x)
// Output:
// 2
// 5
```

```go norun
// norun: does not compile
// error: is not used
s := "go"
len(s) // len cannot be an expression statement
```

**Watch out:** A function call can be a statement, but most other expressions cannot.
These built-in functions can be statements: `clear`, `close`, `copy`, `delete`, `panic`, `print`, `println`, `recover`.

<DocLink href="https://go.dev/ref/spec#Statements" />

## Standard format (`gofmt`) {#gofmt}

`gofmt` prints Go source code in the one standard layout. All Go code uses it.

| Form | Meaning |
|---|---|
| `gofmt -l .` | Lists the files whose layout is different |
| `gofmt -w file.go` | Writes the formatted source back to the file |
| `gofmt -d .` | Shows the changes as a diff |
| `gofmt -s -w .` | Also simplifies code, for example `[]T{T{1}}` to `[]T{{1}}` |
| `go fmt ./...` | Runs `gofmt -l -w` on the packages |

```sh
gofmt -l .        # prints the files that need formatting
gofmt -w main.go  # formats main.go in place
go fmt ./...      # formats all packages of the module
```

**Watch out:** `gofmt` uses tabs for indentation and spaces for alignment. It does not limit the line length.

<DocLink href="https://pkg.go.dev/go/format" />
