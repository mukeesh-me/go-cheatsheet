# Go Core Reference Website: Project Specification

| Field | Value |
|---|---|
| Document status | Built (Phases 0 to 3 complete) |
| Specification version | 1.1 (see the change log at the end) |
| Date | 10 December 2026 |
| Target Go version | 1.27 (released August 2026) |
| Hosting | GitHub Pages (static) |
| Owner | [OWNER: fill in] |
| Sibling document | SPEC-python-reference.md. This project uses the same structure and the same site design. |

---

## 0. How to Use This Document

This document is the build contract for coding agents and human contributors.

1. Read sections 1 to 6 before you write code.
2. Use section 14 for the build order.
3. If this document and a chat request do not agree, this document applies. Update this document first.

The word "must" gives a requirement. The word "should" gives a recommendation.

---

## 1. Objective

Build a static reference website for the Go 1.27 language and toolchain. The reader uses it when they are not sure about a syntax form. The reader must find the correct form in less than 30 seconds.

The website is a cheatsheet with a side navigation. It is not a course.

The website has five parts:

1. **Syntax pages.** Every syntax form of the Go language, grouped by topic. Each form has a short explanation and a code snippet.
2. **Built-ins.** Every predeclared function, type, constant, and the zero value `nil`. Also the functions of package `unsafe`, because the language specification defines them.
3. **Core helper packages.** A compact reference for `fmt` verbs and the exported functions of `strings`, `strconv`, `slices`, `maps`, `errors`, and `cmp`. Go has few built-in functions, so these packages do the work that methods do in other languages.
4. **Toolchain and modules.** The `go` command, `go.mod`, `go.work`, build constraints, directives, and test function forms.
5. **Standard library index.** One page that lists every standard library package, with a link to its page on pkg.go.dev.

The Go specification (https://go.dev/ref/spec) and the package documentation (https://pkg.go.dev/std) stay the technical authority. Each entry links to the matching official section.

---

## 2. Non-Goals

Do not include these items:

- Quizzes, exercises, or progress tracking.
- Live code execution in the page or links to the Go Playground.
- Tutorials or long explanations.
- Detailed documentation of standard library packages. The index page only links to them. Section 7.4 is the only exception.
- Packages from `golang.org/x/...` and other third-party modules. They are not part of the standard library.
- Accounts, a backend, a database, analytics, paid services, or API keys.

---

## 3. Principles

1. **Lookup speed first.** Each design decision must make lookup faster. Dense pages are better than many short pages.
2. **All variations, shown side by side.** For each construct, show every form that the specification allows, in one place.
3. **Scripts prove completeness.** A person or an agent cannot claim that coverage is complete. A validation script must confirm it.
4. **Snippets do not run in the page, but CI checks them.** A wrong snippet in a reference is worse than no snippet.
5. **Link to the authority.** Each entry links to the Go specification or to pkg.go.dev.

---

## 4. Design

### 4.1 Layout

1. **Left sidebar.** It lists all pages in groups. Each group can expand and collapse.
2. **Main area.** It shows the entries of one page.
3. **Right "On this page" table of contents.** It lists every entry heading on the page. This is the main tool for scanning a dense page.
4. **Top search bar.** It is always visible. The keyboard shortcut is `/` or `Ctrl+K`.
5. **Light and dark themes.** Both must have accessible color contrast (WCAG 2.2 AA).
6. **Responsive layout.** On a phone, the sidebar becomes a menu. Wide tables scroll inside their own container.

### 4.2 Visual Rules

1. Use compact spacing. Do not use large hero areas or decorative images.
2. Use monospace font for all syntax forms.
3. Use tables for form lists. Use code blocks for snippets.
4. Do not use animations or gradients.
5. The home page is a grid of links to all pages, grouped like the sidebar. It is not a marketing page.

### 4.3 Inspiration

Use https://python.datalumina.com/basics for the sidebar and page structure only. Do not copy its text, examples, brand, or images. Use the same theme as the Python reference site, so that the two sites look like one family.

---

## 5. Technology Stack

Use **VitePress** with the default theme and a small number of custom components.

| Need | VitePress feature |
|---|---|
| Side navigation and page table of contents | Built-in |
| Search without an external service | Built-in local search |
| Light and dark themes | Built-in |
| Copy button on code blocks | Built-in (custom handler in section 8.4) |
| Broken link detection | The build fails on dead internal links by default |
| GitHub Pages deployment | Official deployment guide |

Dependency rules:

1. Pin exact versions in `package.json`. Commit `package-lock.json`.
2. Select package releases that are at least 14 days old.
3. Pin each GitHub Action to a full commit SHA.
4. Write validation and generation tools in Go 1.27. Use the standard library only. Put them in a separate module in `tools/`. This removes Python from the toolchain.

---

## 6. Repository Structure

```text
go-core-reference/
  docs/
    .vitepress/
      config.ts                 # Sidebar, base path, search settings
      theme/
        index.ts
        components/
          SinceBadge.vue        # "Go 1.x+" badge
          DocLink.vue           # Link to the specification or pkg.go.dev
        copy-handler.ts         # "Copy" and "Copy as program" (section 8.4)
        styles/custom.css       # Compact spacing
    index.md                    # Home: grid of all pages
    syntax/                     # Section 7.1 pages
    builtins/                   # Section 7.2 pages
    helpers/                    # Section 7.3 pages
    toolchain/                  # Section 7.4 pages
    stdlib.md                   # Generated standard library index
    symbols.md                  # Generated symbol and keyword index
    coverage.md                 # Generated coverage report
  data/
    go-spec-1.27.html           # Vendored Go specification, with source and license note
    syntax-map.json             # Specification production to page anchor
    symbols.json                # Token and keyword to page anchor
    stdlib-categories.json      # Top-level path element to category
    builtins.json               # Predeclared name to page anchor
  tools/
    go.mod                      # Separate module for the tools
    cmd/
      checksnippets/
      checkbuiltins/
      checkhelpers/
      checksyntaxmap/
      checksymbols/
      checkentries/             # Entry contract, writing rules, official links
      checktoolchain/           # Section 7.4 coverage
      checklinks/               # External links, online (scheduled)
      genstdlib/
      gensymbols/
      genbuiltins/              # Built-ins A to Z page
      gencoverage/
      updatespec/               # Downloads a new copy of the specification
  .github/workflows/
    validate.yml
    deploy.yml
    links.yml                   # Weekly external link check
  package.json
  package-lock.json
  PROGRESS.md
  README.md
  LICENSE
```

Note: the Go standard library has no YAML parser, so the `data/` files are JSON (`syntax-map.json`, `symbols.json`, `builtins.json`, `stdlib-categories.json`). The repository root is the project folder itself.

---

## 7. Content Scope

### 7.1 Syntax Pages

Each page covers one topic. Each `##` heading on a page is one entry. The list of entries below is the minimum. `checksyntaxmap` finds any missing form.

| Page | Entries |
|---|---|
| **Program structure** | Source files and UTF-8, `package` clause, package `main` and `func main()`, `init()` functions (more than one per file, run order), package initialization order, comments (line, block), doc comments, semicolon insertion rules (why the opening brace stays on the same line), `gofmt` as the standard format |
| **Names and keywords** | Identifier rules, exported and unexported names (first letter case), blank identifier `_`, all 25 keywords, predeclared identifiers (they can be shadowed), blocks and scope, shadowing, naming conventions (MixedCaps, initialisms, package names, getter names) |
| **Literals** | Integers (decimal, `0b`, `0o`, legacy `0` octal, `0x`, underscores), floats (decimal, exponent, hexadecimal float `0x1p-2`), imaginary literals, rune literals (all escape sequences, `\x`, `\u`, `\U`, octal), interpreted string literals, raw string literals, composite literals (array, slice, map, struct, keyed and positional elements, index keys `[5]int{2: 1}`, elided inner types, `&T{...}`), function literals |
| **Constants** | `const` declaration, grouped constants, typed and untyped constants, default types, constant expressions, `iota` (start value, skip with `_`, expressions, bit flags, size units), implicit repetition in groups, overflow rules |
| **Variables and declarations** | `var` with type, with value, with both, grouped `var ( ... )`, short variable declaration `:=` (only in functions, at least one new name, redeclaration rules), multiple assignment, swap, zero values (full table), package-level variables, `:=` shadowing in `if` and `for` |
| **Types and conversions** | Numeric types (size and range table), `byte` and `rune` aliases, `uintptr`, explicit conversion `T(x)`, no implicit conversion, string, byte slice, and rune slice conversions, slice to array conversion, type definitions `type T U`, type aliases `type T = U`, generic type aliases, underlying types, assignability, comparable types |
| **Operators** | Arithmetic (`+ - * / %`), bitwise (`& \| ^ &^ << >>`), unary (`+ - ! ^ * & <-`), comparison, logical (short-circuit), string concatenation, increment and decrement (`++`, `--` are statements), assignment operators (all forms), address and dereference, receive, precedence table (five levels), integer overflow, division by zero, shift rules |
| **Strings, bytes, and runes** | String as immutable bytes, UTF-8 encoding, indexing returns a byte, `range` returns runes, `len` returns bytes, rune count, conversions, concatenation, multi-line raw strings, comparison, efficient building with `strings.Builder` (link to section 7.3) |
| **Arrays** | Declaration, literals, `[...]T{...}`, indexed elements, value semantics (copy on assignment), comparison, `len`, multi-dimensional arrays, pointer to array |
| **Slices** | Slice literal, `make([]T, len)`, `make([]T, len, cap)`, slice expressions `a[low:high]`, full slice expressions `a[low:high:max]`, `append` (one value, many values, `s...`), `copy`, `len` and `cap`, nil slice and empty slice, shared backing array, growth, 2-D slices, `clear`, delete and insert idioms (and the `slices` package), slice to array conversion |
| **Maps** | Map literal, `make(map[K]V)`, `make(map[K]V, hint)`, read, comma-ok read, write, `delete`, `clear`, `len`, iteration order is random, write to a nil map panics, key types must be comparable, map of structs (field not addressable), sets with `map[K]struct{}` |
| **Structs** | Type definition, fields, grouped fields, embedded fields, promoted fields and methods, anonymous structs, keyed and positional literals, field tags, comparison, empty struct `struct{}`, automatic dereference through a pointer, struct copy semantics, struct literal keys that name promoted fields (Go 1.27) |
| **Pointers** | `*T`, `&x`, `*p`, `new(T)`, `new` with an expression (Go 1.26), `nil`, no pointer arithmetic, pointer to struct, pointer receivers, when to use a pointer |
| **Conditionals and switch** | `if`, `if` with a short statement, `else if`, `else`, expression `switch`, `switch` with a short statement, `switch` with no condition, many values in one `case`, `fallthrough`, `default` |
| **Loops** | Three-clause `for`, condition-only `for`, infinite `for`, `for range` over slice, array, pointer to array, string, map, channel, integer, and iterator functions, `for range` with no variables, per-iteration loop variables (depends on the `go` version in `go.mod`), `break`, `continue`, labels, `goto` |
| **Functions** | Declaration, grouped parameter types, multiple results, named results and bare `return`, variadic parameters `...T`, call with `s...`, function types, function values, closures, anonymous function called at once, recursion, no default values and no overloading |
| **defer, panic, and recover** | `defer` (LIFO order, arguments evaluated at once, change of named results), `defer` in loops, `panic`, `recover` (only in a deferred function), re-panic, runtime panics (index, nil map, nil pointer, type assertion) |
| **Methods** | Value receivers, pointer receivers, method sets, method values `x.M`, method expressions `T.M` and `(*T).M`, methods on non-struct types, the rule that the type must be in the same package, generic methods (Go 1.27) |
| **Interfaces** | Declaration, implicit implementation, embedded interfaces, `any`, type assertion `x.(T)`, comma-ok assertion, type switch (with binding, many types in one case, `nil` case), nil interface and interface that holds a nil pointer, compile-time check `var _ I = (*T)(nil)`, `comparable`, common interfaces (`error`, `fmt.Stringer`, `io.Reader`, `io.Writer`) |
| **Generics** | Type parameters on functions, type parameters on types, type parameters on methods (Go 1.27), constraints as interfaces, type sets, `~T`, unions `A \| B`, `any` and `comparable`, `cmp.Ordered`, type inference (including the wider function type inference of Go 1.27), explicit instantiation, generic type aliases, operations allowed on type parameters (Go 1.25 removed core types from the specification), self-referential constraints (Go 1.26) |
| **Errors** | The `error` interface, `errors.New`, `fmt.Errorf` with `%w` (one and many `%w`), `errors.Is`, `errors.As`, `errors.Join`, `errors.Unwrap`, sentinel errors, custom error types, `if err != nil` pattern, wrapping conventions |
| **Goroutines and channels** | `go` statement, unbuffered and buffered channels, send, receive, comma-ok receive, `close`, `range` over a channel, directional types `chan<- T` and `<-chan T`, behavior table for nil and closed channels, `select` (with `default`, many cases, timeout), common patterns (worker pool, fan-out, fan-in, done channel) |
| **Synchronization** | `sync.WaitGroup` (including `WaitGroup.Go`, Go 1.25), `sync.Mutex`, `sync.RWMutex`, `sync.Once`, `sync.OnceFunc` and related, `sync/atomic` types, `context` cancellation and timeouts, deadlocks, goroutine leaks, data races and `-race`, a short summary of the memory model with a link |
| **Packages and imports** | `import "p"`, grouped imports, alias import, dot import, blank import `_`, import paths, `internal` packages, package name conventions, `init()` and import side effects, circular imports are not allowed |
| **Reflection and unsafe** | Short entries with links only: `reflect.TypeOf`, `reflect.ValueOf`, struct tags with `reflect`, `unsafe.Pointer` rules. Mark them as advanced. |

### 7.2 Built-in Pages

The universe block and package `unsafe` define a small set of names. Put each name in one `##` entry.

| Page | Entries |
|---|---|
| **Built-in functions** | Allocation: `new`, `make`. Collections: `append`, `copy`, `delete`, `clear`, `len`, `cap`. Channels: `close`. Complex numbers: `complex`, `real`, `imag`. Comparison: `min`, `max`. Errors: `panic`, `recover`. Bootstrap: `print`, `println`. For each entry: signature, what it does for each type it accepts, and panic conditions. |
| **Predeclared types** | `bool`, `string`, all integer types, `float32`, `float64`, `complex64`, `complex128`, `byte`, `rune`, `uintptr`, `error`, `any`, `comparable`. A table with size, zero value, and range. |
| **Predeclared constants and nil** | `true`, `false`, `iota`, `nil` (which types can be `nil`) |
| **Package unsafe** | `Pointer`, `Sizeof`, `Alignof`, `Offsetof`, `Add`, `Slice`, `SliceData`, `String`, `StringData`. Each with a safety warning. |
| **Zero values** | One table: the zero value of every kind of type |
| **A to Z** | A table of all predeclared identifiers in alphabetical order. Each row links to its entry. |

This table is a start. `checkbuiltins` is the authority. If it finds a name that is not in the table, add the name to the correct page.

### 7.3 Core Helper Packages

Scope note: These are standard library packages. They are included because Go has no methods on built-in types. Without them, the reference cannot answer "how do I split a string" or "how do I sort a slice".

| Page | Entries |
|---|---|
| **fmt verbs and printing** | General verbs (`%v`, `%+v`, `%#v`, `%T`, `%%`), boolean, integer, float and complex, string and byte slice, pointer, flags (`+`, `-`, `#`, space, `0`), width, precision, `*` for width and precision, explicit argument index `%[1]d`, `Print`, `Println`, `Printf`, `Sprint` family, `Fprint` family, `Errorf`, `fmt.Stringer`, `fmt.GoStringer`, `fmt.Formatter`, error verbs for wrong arguments (`%!d(string=x)`) |
| **strings** | Every exported function and method of `strings.Builder`, `strings.Reader`, and `strings.Replacer`, grouped (search, test, split and join, trim, case, replace, compare, iterate) |
| **strconv** | Every exported function, grouped (parse, format, append, quote) |
| **slices** | Every exported function, grouped (search, sort, compare, insert and delete, iterate) |
| **maps** | Every exported function |
| **errors and cmp** | Every exported function |

`checkhelpers` must confirm that each exported function and method in these packages has an entry.

### 7.4 Toolchain and Module Pages

Scope note: In Go, the toolchain defines part of the daily syntax: `go.mod` directives, build constraints, and test function forms.

| Page | Entries |
|---|---|
| **go command** | `go run`, `go build`, `go install`, `go test`, `go vet`, `go fmt`, `go mod` (`init`, `tidy`, `download`, `edit`, `why`, `graph`, `vendor`), `go get`, `go list`, `go doc`, `go env`, `go generate`, `go work`, `go tool`, `go fix`, `go clean`, `go version`. Common flags: `-race`, `-cover`, `-run`, `-bench`, `-count`, `-v`, `-tags`, `-ldflags "-X ..."`, `-trimpath`, `-o` |
| **go.mod** | `module`, `go`, `toolchain`, `require` (direct and `// indirect`), `replace`, `exclude`, `retract`, `tool`, `godebug`, `ignore` (Go 1.25). Version query forms for `go get` (`@latest`, `@v1.2.3`, `@commit`, `@none`). |
| **go.work** | `go`, `use`, `replace`, `go work init`, `go work use`, `go work sync` |
| **Build constraints and directives** | `//go:build` expressions (`&&`, `\|\|`, `!`, parentheses), file name suffixes (`_linux.go`, `_amd64.go`, `_test.go`), `//go:embed` (string, `[]byte`, `embed.FS`, patterns), `//go:generate`, `//go:debug`, `//line`, compiler directives (`//go:noinline` and others, link only), `import "C"` for cgo (link only) |
| **Testing** | `_test.go` files, `TestXxx(t *testing.T)`, `t.Run` subtests, table-driven tests, `t.Helper`, `t.Cleanup`, `t.Parallel`, `t.Context`, `t.TempDir`, `BenchmarkXxx` with `b.Loop`, `ExampleXxx` with `// Output:` and `// Unordered output:`, `FuzzXxx`, `TestMain`, external test packages (`package p_test`) |
| **Environment variables** | `GOOS`, `GOARCH`, `CGO_ENABLED`, `GOPATH`, `GOBIN`, `GOPROXY`, `GOPRIVATE`, `GOFLAGS`, `GOTOOLCHAIN`, `GODEBUG`, `GOEXPERIMENT`, `GOMAXPROCS`, `GOGC`, `GOMEMLIMIT` |
| **Conventions** | Short entries with links to "Effective Go" and "Go Code Review Comments": error handling style, accept interfaces and return structs, useful zero values, comma-ok, functional options, package layout, `context` as the first parameter |

### 7.5 Standard Library Index

One page: `docs/stdlib.md`. `genstdlib` generates it. Do not write it by hand.

1. Run `go list -json std` with the Go 1.27 toolchain.
2. Remove paths that contain `internal` or `vendor`, and paths that start with `cmd/`.
3. Group packages by the first element of the import path (for example `crypto`, `encoding`, `net`). `data/stdlib-categories.json` gives each group a category name. The tool fails if a group has no category.
4. Each row has: import path, one-line purpose (the first sentence of the package documentation), and a link to `https://pkg.go.dev/<import path>`.
5. Mark a package as "Deprecated" when its documentation has a `Deprecated:` paragraph.
6. Mark packages that work on only some platforms with the platform names.
7. Add a filter field at the top. It filters rows by path or purpose as the reader types. This works without a server.
8. Add one note at the top: packages from `golang.org/x/...` are not part of the standard library.

---

## 8. Entry Contract

### 8.1 Entry Structure

Each entry has these parts, in this order:

1. **Heading.** The construct name. Add the symbol or keyword in code format when there is one, for example `## Short variable declaration (:=)`.
2. **One line.** What the construct does. Maximum 20 words.
3. **Forms.** A table of every syntax form. Columns: Form, Meaning.
4. **Snippet.** One to three short code blocks. Maximum 15 lines each.
5. **Watch out.** One to three lines about common errors. Omit if there are none.
6. **Since badge.** Only for features added in Go 1.18 or later.
7. **Official link.** A link to the exact section of the specification or of pkg.go.dev.

### 8.2 Example Entry

````markdown
## Slice expressions (`a[low:high]`, `a[low:high:max]`)

Gets a part of an array, slice, or string. The result shares the same backing array.

| Form | Meaning |
|---|---|
| `a[low:high]` | Elements from `low` to `high - 1`. Capacity is `cap(a) - low`. |
| `a[low:]` | Elements from `low` to the end |
| `a[:high]` | Elements from index 0 to `high - 1` |
| `a[:]` | All elements, with the same backing array |
| `a[low:high:max]` | Like `a[low:high]`, with capacity `max - low` |
| `s[low:high]` on a string | A substring of bytes. The full form with `max` is not allowed. |

```go body imports=fmt
s := []int{0, 1, 2, 3, 4, 5}
t := s[1:3]
fmt.Println(t, len(t), cap(t))
u := s[1:3:4]
fmt.Println(u, len(u), cap(u))
// Output:
// [1 2] 2 5
// [1 2] 2 3
```

**Watch out:** `append(t, 9)` writes into `s[3]`, because `t` has free capacity. Use the full form to prevent this.

<DocLink href="https://go.dev/ref/spec#Slice_expressions" />
````

### 8.3 Snippet Formats

| Fence | Use | CI check |
|---|---|---|
| `go body imports=pkg1,pkg2` | Statements for the inside of a function. This is the default format. | The tool wraps the body in a function. If the body ends with `// Output:` or `// Unordered output:`, the tool makes an `Example` function and runs it with `go test`. The output must match. Otherwise, the tool builds it with `go vet`. |
| `go` | A complete file with a `package` clause. Use it for declarations at package level. | `gofmt -l`, `go vet`, and `go build`. If it has `func main` and an output comment, the tool runs it and compares the output. |
| `go norun` | A fragment that cannot compile alone, or code that must not run. | No check. The first line must be a comment that gives the reason. |
| `gomod` | A `go.mod` or `go.work` file. | Parse with `go mod edit -json` in a temporary directory. |
| `sh` | A `go` command line. | No check. |

Rules:

1. Snippets do not run in the page.
2. CI checks every `go body`, `go`, and `gomod` snippet with Go 1.27.
3. Every snippet must pass `gofmt` with no changes.
4. Every snippet must pass `go vet`.
5. Use `// Unordered output:` when the output order is not fixed, for example map iteration.
6. Run snippets from the "Goroutines and channels" and "Synchronization" pages with `-race`.
7. Run all examples with `-count=3`. If the result changes, the build fails.
8. Use a timeout of 10 seconds and a new temporary module for each snippet. Set the `go` directive of the temporary module to `1.27`.
9. Use `go norun` for snippets that use the network, read input, or write files.
10. Keep snippets independent. Do not depend on a snippet earlier on the page.
11. A snippet that shows a compile error uses `go norun` with the first line `// norun: does not compile` and the error text in a comment.

### 8.4 Copy Behavior

Each code block has two copy buttons:

1. **Copy.** Copies the snippet as shown.
2. **Copy as program.** Only on `go body` blocks. Copies a complete program: `package main`, the imports from the fence, and the body inside `func main()`. The reader can paste it into a `main.go` file and run it.

### 8.5 Writing Rules

1. Use ASD-STE100 rules: active voice, simple words, one idea in each sentence.
2. A sentence has a maximum of 20 words.
3. Do not use "simply", "just", "obviously", or "easy".
4. Use the terms of the Go specification. Use one term for one concept across the whole website.
5. Mark behavior of the `gc` compiler or the runtime that the specification does not define with the label "Implementation detail".

---

## 9. Search

Lookup speed depends on search. Default search tokenizers usually remove punctuation, so a search for `:=`, `<-`, `&^`, or `~` can return no results. Fix this with two rules:

1. **Symbol names in headings.** Each entry heading that has a symbol also has its name in words, for example "Short variable declaration (`:=`)", "Receive operator (`<-`)", and "Bit clear (`&^`)".
2. **Symbol index page.** `docs/symbols.md` lists every operator, punctuation token, and keyword. Each row has: the token, its name in words, and a link to its entry. `gensymbols` generates the page from `data/symbols.json`. `checksymbols` confirms that each token in package `go/token` for Go 1.27 has a row.

Test search with this list before Phase 1 ends. Each query must return the correct entry in the first three results:

`:=`, `<-`, `iota`, `defer`, `recover`, `select`, `type switch`, `type assertion`, `generic method`, `constraint`, `tilde`, `range over function`, `struct tag`, `embedding`, `goroutine`, `make vs new`, `slice capacity`, `variadic`, `method value`, `fallthrough`.

---

## 10. Completeness Checks

| Tool | Check | Source of truth |
|---|---|---|
| `checksyntaxmap` | Each EBNF production in the Go 1.27 specification maps to a page anchor, or is marked `internal` with a reason. Lexical helper productions (for example `decimal_digit`) can map to one shared entry. | `data/go-spec-1.27.html` |
| `checksymbols` | Each keyword, operator, and punctuation token has a row in `symbols.json` and a valid anchor. | `go/token` on Go 1.27 (`IsKeyword`, `IsOperator`) |
| `checkbuiltins` | Each name in the universe scope and each name in package `unsafe` has an entry. | `go/types` (`types.Universe`, `types.Unsafe`) |
| `checkhelpers` | Each exported function, type, and method of the packages in section 7.3 has an entry. Each `fmt` verb in the package documentation has a row. | `go/importer` in source mode, and `go doc` |
| `checktoolchain` | Each command of `go`, `go mod`, and `go work`, each `go.mod` and `go.work` directive, each GOOS and GOARCH, each variable of `go help environment`, and the fixed lists of section 7.4 appear on their toolchain page. | `go help`, the vendored `modfile` parser, `go tool dist list` |
| `checkentries` | The entry contract (section 8.1), the writing rules (section 8.5), the `<!-- VERIFY -->` count, and each official link (spec anchors and pkg.go.dev symbols offline). | `data/go-spec-1.27.html`, GOROOT |
| `checksnippets` | Section 8.3. `sh` blocks: each `go` and `gofmt` command and flag exists. | Go 1.27 |
| `checklinks` | Each external link answers, and its page has the `#fragment`. Needs the network: runs weekly in `links.yml`, not on pull requests. | The live pages |
| `genstdlib` | Builds the standard library page. Fails if a top-level path element has no category. | `go list -json std` |

About the specification file: the Go repository keeps the specification in `doc/go_spec.html`. Copy it from the `go1.27.0` tag. Keep the source URL and the license note at the top of the file. `updatespec` downloads a new copy. Commit the file so that the build does not need the network for this check.

`genbuiltins` builds the Built-ins "A to Z" page from `go/types` and `data/builtins.json`. `gencoverage` builds `docs/coverage.md`. It shows the result of each check as a percentage and the date of the last run.

---

## 11. Version Policy

1. All snippets compile and run on Go 1.27 in CI.
2. Add a Since badge to each feature added in Go 1.18 or later.
3. Some behavior depends on the `go` directive in `go.mod`, not on the toolchain version. Per-iteration loop variables are one example. Mark these entries with the badge "Go 1.x+ (go.mod)".
4. Verify each version statement against the release notes for that version at https://go.dev/doc/devel/release.
5. Mark `GODEBUG` settings that change behavior. Link to https://go.dev/doc/godebug.
6. When the next Go version (1.28) has a release candidate, add a CI job on it that does not block the build.

---

## 12. Sources and Licensing

1. The technical authorities are the Go specification, pkg.go.dev, and the Go release notes.
2. Write all snippets and explanations as original work. Do not copy text from the specification, Effective Go, books, or other websites.
3. Vendored files keep their original license notes.
4. License: [OWNER DECISION. Suggestion: MIT for code, CC BY 4.0 for content. Use the same license as the Python reference.]

---

## 13. Build and Deployment

`validate.yml` runs on each pull request:

1. Check out the repository.
2. Set up Node.js and Go 1.27.
3. Run `npm ci`.
4. Build the tools in `tools/`.
5. Run all tools in section 10.
6. Run `vitepress build`.

`deploy.yml` runs on each push to `main`:

1. Do all steps of `validate.yml`.
2. Upload the build output as a GitHub Pages artifact.
3. Deploy with the GitHub Pages deploy action.
4. Use these permissions: `contents: read`, `pages: write`, `id-token: write`.

Configuration:

1. Set `base` to `/<repository-name>/` for a project site. Set it to `/` for a user site or a custom domain.
2. Keep the default dead-link check on.
3. Add a custom 404 page with a search box.
4. Do not add analytics or third-party scripts.

The README must include: purpose, requirements, local setup, development server, validation commands, build, deployment, and how to update the vendored specification.

---

## 14. Build Phases

### Phase 0: Foundation

1. Create the VitePress project, theme, components, and copy handler. Reuse the theme from the Python reference.
2. Write all tools in section 10.
3. Configure both workflows. Deploy to GitHub Pages.
4. Write three pages completely: **Slices**, **Interfaces**, and **Goroutines and channels**.

Exit criteria:

1. The site is live.
2. All checks pass for the three pages, including `-race`.
3. The owner uses the three pages for real lookups for one week and confirms the entry format. If the format does not work, change this specification before Phase 1.

### Phase 1: Syntax

All pages in section 7.1 and the symbol index. Exit: `checksyntaxmap` and `checksymbols` show 100%. The search test in section 9 passes.

### Phase 2: Built-ins and Helpers

All pages in sections 7.2 and 7.3. Exit: `checkbuiltins` and `checkhelpers` show 100%.

### Phase 3: Toolchain and Standard Library Index

All pages in section 7.4 and the generated page in section 7.5. Exit: every standard library package appears with a working link.

---

## 15. Rules for Coding Agents

1. Do not report a part as complete if a tool does not confirm it.
2. Do not create an entry without a snippet and an official link.
3. At the end of each work session, update `PROGRESS.md` with: pages written, check results, failed checks, and known gaps.
4. Stop at the end of each phase. Report to the owner. Do not start the next phase without approval.
5. Make ordinary design and implementation decisions without approval. Record each decision in `PROGRESS.md`.
6. Mark each statement that you could not verify against the Go 1.27 specification, package documentation, or release notes with `<!-- VERIFY -->`. `gencoverage` counts these marks.
7. Do not use knowledge from memory for version numbers. Check the release notes. Generic methods (Go 1.27) are an example of a recent change that older sources describe as not allowed.

---

## 16. Definition of Done

The project is done when all these conditions are true:

1. The site builds locally and deploys to GitHub Pages.
2. Sidebar, page table of contents, search, light theme, dark theme, and mobile layout work.
3. `checksyntaxmap`, `checksymbols`, `checkbuiltins`, and `checkhelpers` show 100%.
4. All snippets pass `checksnippets` on Go 1.27.
5. The standard library index lists every public standard library package with a working link.
6. The search test in section 9 passes.
7. No `<!-- VERIFY -->` marks remain.
8. The README has complete setup, deployment, and specification update instructions.

---

## Change Log

| Version | Date | Change |
|---|---|---|
| 1.0 | 10 December 2026 | First version for build. |
| 1.1 | 10 December 2026 | After the build: JSON data files and the extra tools `checkentries`, `checktoolchain`, `checklinks`, and `genbuiltins` (sections 6 and 10); "core-type rules" replaced by "operations allowed on type parameters", because Go 1.25 removed core types; Go 1.27 language changes added to the Structs and Generics rows; "verify version" marks replaced by the verified versions (section 7). |
