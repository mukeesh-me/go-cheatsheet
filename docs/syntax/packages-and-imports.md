---
title: Packages and imports
---

# Packages and imports

An import declaration makes the exported names of another package usable in a file.

## Import declaration (`import`) {#import-declaration}

An import declaration names a package by its import path. The file then refers to it by its package name.

| Form | Meaning |
|---|---|
| `import "fmt"` | Imports one package. Use it as `fmt.Println`. |
| `import ( "fmt"; "os" )` | Grouped imports: one declaration for many packages |
| `import name "path"` | Alias import |
| `import . "path"` | Dot import |
| `import _ "path"` | Blank import, for initialization only |

```go
package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println(strings.ToUpper("go"))
}

// Output:
// GO
```

```go norun
// norun: does not compile
// error: "os" imported and not used
package main

import "os"

func main() {}
```

**Watch out:** An unused import does not compile. Imports apply to one file only, not to the whole package.
`gofmt` sorts the paths in each group. Put a blank line between the standard library group and other groups.

<DocLink href="https://go.dev/ref/spec#Import_declarations" />

## Alias import (`import name "path"`) {#alias-import}

An alias import gives the package a different name in this file.

| Form | Meaning |
|---|---|
| `import str "strings"` | Use the package as `str.ToUpper` |
| `import mrand "math/rand/v2"` | Avoids a conflict with another package named `rand` |
| `import fmt2 "fmt"` with `import "fmt"` | Two names for one package. Allowed, but not useful. |

```go
package main

import (
	"fmt"
	str "strings"
)

func main() {
	fmt.Println(str.Repeat("ab", 3))
}

// Output:
// ababab
```

**Watch out:** Use an alias only when two imports have the same package name, or when the name is unclear.

<DocLink href="https://go.dev/ref/spec#Import_declarations" />

## Dot import (`import . "path"`) {#dot-import}

A dot import puts the exported names of the package in the file block. You use them without a qualifier.

| Form | Meaning |
|---|---|
| `import . "math"` | Write `Sqrt(2)` instead of `math.Sqrt(2)` |

```go
package main

import (
	"fmt"
	. "math"
)

func main() {
	fmt.Println(Sqrt(16), Pi > 3)
}

// Output:
// 4 true
```

**Watch out:** A dot import hides where a name comes from, and it can cause name conflicts. Avoid it outside tests.

<DocLink href="https://go.dev/ref/spec#Import_declarations" />

## Blank import (`import _ "path"`) and side effects {#blank-import}

A blank import initializes a package without a name for it. Use it for the side effects of `init` functions.

| Form | Meaning |
|---|---|
| `import _ "image/png"` | Registers the PNG decoder with package `image` |
| `import _ "embed"` | Needed for `//go:embed` into a `string` or `[]byte` variable |
| `import _ "time/tzdata"` | Embeds a time zone database, for systems that have none |

```go
package main

import (
	"fmt"
	"image"
	_ "image/png" // init registers the PNG format with package image
	"strings"
)

func main() {
	_, format, _ := image.DecodeConfig(strings.NewReader("\x89PNG\r\n\x1a\n"))
	fmt.Println("format:", format)
}

// Output: format: png
```

**Watch out:** An imported package initializes before the package that imports it. Its `init` functions run each time the program starts.

<DocLink href="https://go.dev/ref/spec#Import_declarations" />

## Qualified identifiers (`pkg.Name`) {#qualified-identifiers}

A qualified identifier is a package name, a period, and an exported identifier of that package.

| Form | Meaning |
|---|---|
| `fmt.Println` | Function `Println` of package `fmt` |
| `time.Second` | Constant of package `time` |
| `http.Client{}` | Composite literal of type `Client` of package `net/http` |
| `strings.indexFunc` | Does not compile: `indexFunc` is not exported |

```go body imports=fmt,math,time
d := 2 * time.Second
fmt.Println(d, math.MaxInt8)
// Output:
// 2s 127
```

**Watch out:** The qualifier is the package name, not the path. For `math/rand/v2`, write `rand.IntN`.

<DocLink href="https://go.dev/ref/spec#Qualified_identifiers" />

## Import paths {#import-paths}

An import path is a string that identifies a package. The `go` command finds the package from the path.

| Form | Meaning |
|---|---|
| `"fmt"`, `"net/http"` | Standard library: no domain name in the path |
| `"example.com/mod"` | The root package of module `example.com/mod` |
| `"example.com/mod/sub/pkg"` | A package in a subdirectory of the module |
| `"example.com/mod/v2"` | Major version 2 or higher of a module |
| `"./pkg"` | Relative path: not allowed in module mode |

```go body imports=fmt,math/rand/v2
n := rand.IntN(1) // package name rand, import path math/rand/v2
fmt.Println(n)
// Output:
// 0
```

**Watch out:** By convention, the package name is the last element of the path. A `/vN` element is an exception.

<DocLink href="https://go.dev/ref/mod" />

## Internal packages (`internal/`) {#internal-packages}

A package in a directory named `internal` is importable only by code in the parent of that directory.

| Form | Meaning |
|---|---|
| `a/b/internal/c` | Code in `a/b` and its subdirectories can import it |
| `a/x` imports `a/b/internal/c` | Does not build: `a/x` is outside `a/b` |
| `mod/internal/...` | Importable only inside the module `mod` |

```text
example.com/app/
  go.mod
  cmd/server/main.go      can import example.com/app/internal/store
  internal/store/store.go
example.com/other/        cannot import example.com/app/internal/store
```

**Watch out:** The `go` command enforces this rule, not the language specification.

<DocLink href="https://pkg.go.dev/cmd/go#hdr-Internal_packages" />

## Package names {#package-names}

A package name is short, lowercase, and one word. It is the default qualifier for the exported names.

| Form | Meaning |
|---|---|
| `package strings` | Good: short, lowercase, a noun |
| `package string_utils`, `package stringUtils` | Avoid: no `_` and no mixed case |
| `package util`, `package common` | Avoid: the name says nothing about the content |
| `package main` | Reserved for executable programs |
| `bytes.Buffer`, not `bytes.ByteBuffer` | The package name is part of the name. Do not repeat it. |

```go
// Package wordcount counts words in text.
package wordcount

import "strings"

// Count returns the number of words in s.
func Count(s string) int {
	return len(strings.Fields(s))
}
```

**Watch out:** All files in one directory must use the same package name. A `_test` package is the only exception.

<DocLink href="https://go.dev/blog/package-names" />

## Import cycles {#import-cycles}

A package cannot import itself, directly or through other packages. The build fails on an import cycle.

| Form | Meaning |
|---|---|
| `a` imports `b`, `b` imports `a` | Not allowed: import cycle |
| Move shared code to a third package `c` | `a` and `b` both import `c` |
| Declare an interface in `a` | `b` implements it, and `a` does not import `b` |

```text
package example.com/app/a
	imports example.com/app/b
	imports example.com/app/a: import cycle not allowed
```

**Watch out:** A `_test.go` file in an external test package `a_test` can import packages that import `a`.

<DocLink href="https://go.dev/ref/spec#Import_declarations" />
