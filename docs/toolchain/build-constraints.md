---
title: Build constraints and directives
---

# Build constraints and directives

Special comments and file names control which files the go command builds. Other comments give instructions to the go command and the compiler.

## Build constraint (`//go:build`, `&&`, `||`, `!`) {#go-build}

A `//go:build` line limits a file to builds where the expression is true. Put it before the `package` clause.

| Form | Meaning |
|---|---|
| `//go:build linux` | Build only for the tag `linux` |
| `&&` | Both sides must be true |
| `\|\|` | One side must be true |
| `!` | Negation: the tag must be false |
| `(` `)` | Group terms. `//go:build (linux && amd64) \|\| darwin` |

```go
//go:build linux || darwin

package main

import "fmt"

func main() {
	fmt.Println("linux or darwin")
}

// Output:
// linux or darwin
```

**Watch out:** Follow the line with a blank line. Without it, the go command reads the line as package documentation. A file may have only one `//go:build` line.

<DocLink href="https://pkg.go.dev/cmd/go#hdr-Build_constraints" />

## Build tags (`-tags`) {#tags}

A build tag is a name in a `//go:build` expression. The go command decides which tags are true for each build.

| Form | Meaning |
|---|---|
| `unix` | True on Unix-like systems (Go 1.19+) |
| `cgo` | True when cgo is available |
| `gc` | True with the standard compiler |
| `gccgo` | True with the gccgo compiler |
| `go1.N` | True with Go 1.N or newer, for example `go1.21` |
| `ignore` | A custom name that is never set. Use it to keep a file out of the build. |
| `-tags name` | Set a custom tag. Separate several tags with commas. |

```go norun
// norun: the tag integration is not set by default
//go:build integration

package app

func init() {}
```

```sh
go test -tags integration ./...
go build -tags "netgo,osusergo" ./...
```

**Watch out:** The tag `linux` also matches `android`. The tag `darwin` also matches `ios`.

<DocLink href="https://pkg.go.dev/cmd/go#hdr-Build_constraints" />

## File name suffixes (`_linux.go`) {#file-names}

A file name that ends in a system or architecture name gets an implicit build constraint.

| Form | Meaning |
|---|---|
| `_linux.go` | Build only for GOOS `linux` |
| `_amd64.go` | Build only for GOARCH `amd64` |
| `_linux_amd64.go` | Build only for both |
| `_test.go` | Test file. Only `go test` builds it. |

```text
file_linux.go
file_windows.go
file_arm64.go
file_test.go
```

**Watch out:** The go command removes `_test` first, then checks the last parts. A name such as `file_linux_test.go` is a Linux test file.

<DocLink href="https://pkg.go.dev/cmd/go#hdr-Build_constraints" />

## Operating systems (GOOS) {#goos}

GOOS names the target operating system. Use these values as tags and file name suffixes.

| Form | Meaning |
|---|---|
| `aix` | IBM AIX |
| `android` | Android. It also matches `linux`. |
| `darwin` | macOS |
| `dragonfly` | DragonFly BSD |
| `freebsd` | FreeBSD |
| `illumos` | illumos. It also matches `solaris`. |
| `ios` | iOS. It also matches `darwin`. |
| `js` | JavaScript host, with `wasm` |
| `linux` | Linux |
| `netbsd` | NetBSD |
| `openbsd` | OpenBSD |
| `plan9` | Plan 9 |
| `solaris` | Solaris |
| `wasip1` | WebAssembly System Interface, with `wasm` |
| `windows` | Windows |

```sh
go tool dist list
GOOS=linux GOARCH=arm64 go build ./...
```

**Watch out:** Not every GOOS and GOARCH pair is supported. `go tool dist list` prints the pairs of your toolchain.

<DocLink href="https://pkg.go.dev/runtime#GOOS" />

## Architectures (GOARCH) {#goarch}

GOARCH names the processor architecture. Use these values as tags and file name suffixes.

| Form | Meaning |
|---|---|
| `386` | 32-bit x86 |
| `amd64` | 64-bit x86 |
| `arm` | 32-bit ARM |
| `arm64` | 64-bit ARM |
| `loong64` | 64-bit LoongArch |
| `mips` | 32-bit MIPS, big endian |
| `mipsle` | 32-bit MIPS, little endian |
| `mips64` | 64-bit MIPS, big endian |
| `mips64le` | 64-bit MIPS, little endian |
| `ppc64` | 64-bit PowerPC, big endian |
| `ppc64le` | 64-bit PowerPC, little endian |
| `riscv64` | 64-bit RISC-V |
| `s390x` | IBM z Systems |
| `wasm` | WebAssembly |

```go
package main

import (
	"fmt"
	"runtime"
)

func main() {
	fmt.Println(runtime.GOOS != "", runtime.GOARCH != "")
}

// Output:
// true true
```

**Watch out:** A tag such as `amd64.v3` also exists. It follows the `GOAMD64` setting.

<DocLink href="https://pkg.go.dev/runtime#GOARCH" />

## Embed files (`//go:embed`) {#embed}

A `//go:embed` line puts files into the program at build time. It goes directly above a package-level `var`.

| Form | Meaning |
|---|---|
| `var s string` | Content of one file as text |
| `var b []byte` | Content of one file as bytes |
| `var f embed.FS` | Read-only file tree. It accepts several patterns. |
| `//go:embed dir *.txt` | Patterns are paths or globs relative to the package directory |
| `//go:embed all:dir` | The `all:` prefix keeps files that start with `.` or `_` (Go 1.18+) |

```go norun
// norun: needs the files hello.txt and static/
package main

import "embed"

//go:embed hello.txt
var greeting string

//go:embed static
var static embed.FS

func main() {
	data, _ := static.ReadFile("static/a.txt")
	println(greeting, len(data))
}
```

**Watch out:** The file must be in the package directory or below it. For `string` and `[]byte`, the pattern must match exactly one file.

<DocLink href="https://pkg.go.dev/embed" />

## Run generators (`//go:generate`) {#generate}

A `//go:generate` line names a command. `go generate` runs it. The go command never runs it during a build.

| Form | Meaning |
|---|---|
| `//go:generate command args` | Run the command in the directory of the file |
| `$GOFILE`, `$GOPACKAGE` | Variables that the go command sets for the command |
| `go generate ./...` | Run all generators of the listed packages |

```go
package main

import "fmt"

//go:generate go run gen.go -out table.go

func main() {
	fmt.Println("generate lines do not run at build time")
}

// Output:
// generate lines do not run at build time
```

```sh
go generate ./...
go generate -run stringer ./...
```

**Watch out:** Commit the generated files. Users of your module do not run `go generate`.

<DocLink href="https://pkg.go.dev/cmd/go#hdr-Generate_Go_files_by_processing_source" />

## GODEBUG defaults (`//go:debug`) {#debug}

A `//go:debug` line sets one GODEBUG default for a main package. Put it above the `package` clause.

| Form | Meaning |
|---|---|
| `//go:debug name=value` | Set one setting |
| `//go:debug default=go1.21` | Take all defaults of an older Go version |

```go
//go:debug panicnil=1

package main

import "fmt"

func main() {
	defer func() { fmt.Println(recover()) }()
	panic(nil)
}

// Output:
// <nil>
```

**Watch out:** Use it only in package `main` and in test files. An unknown setting or a repeated setting is a build error.

<SinceBadge v="1.21" />

<DocLink href="https://go.dev/doc/godebug" />

## Position directive (`//line`) {#line}

A `//line` comment changes the file name and line number that the compiler reports. Code generators use it.

| Form | Meaning |
|---|---|
| `//line file.go:10` | The next line is line 10 of `file.go` |
| `//line :10` | Change only the line number |
| `/*line file.go:10:5*/` | Change the file, line, and column in the middle of a line |

```go
package main

import (
	"fmt"
	"runtime"
)

func main() {
//line custom.go:100
	_, _, line, _ := runtime.Caller(0)
	fmt.Println(line)
}

// Output:
// 100
```

**Watch out:** A `//line` directive must start in column 1 and applies to the line after it.

<DocLink href="https://pkg.go.dev/cmd/compile#hdr-Line_Directives" />

## Compiler directives (`//go:noinline`) {#compiler-directives}

A `//go:` comment above a function or declaration gives an instruction to the compiler.

| Form | Meaning |
|---|---|
| `//go:noinline` | Do not inline the next function |
| `//go:nosplit` | Skip the stack-growth check in the next function |
| `//go:linkname local remote` | Name a symbol of another package. The linker restricts its use. |

```go
package main

import "fmt"

//go:noinline
func add(a, b int) int { return a + b }

func main() {
	fmt.Println(add(1, 2))
}

// Output:
// 3
```

**Watch out:** Implementation detail: the gc compiler defines these directives. Other compilers can ignore them.

<DocLink href="https://pkg.go.dev/cmd/compile#hdr-Compiler_Directives" />

## C code (`import "C"`) {#cgo}

A file that imports the pseudo-package `"C"` uses cgo. The comment right above the import holds C code.

| Form | Meaning |
|---|---|
| `import "C"` | Use cgo. The preceding comment is C source. |
| `C.name` | Access a C function, type, or variable |
| `CGO_ENABLED=0` | Turn cgo off. Files that need cgo then drop out of the build. |

```go norun
// norun: needs cgo and a C compiler
package main

/*
#include <stdlib.h>
*/
import "C"

func main() {
	C.free(nil)
}
```

**Watch out:** The comment must touch the `import "C"` line. A blank line between them breaks the link.

<DocLink href="https://pkg.go.dev/cmd/cgo" />
