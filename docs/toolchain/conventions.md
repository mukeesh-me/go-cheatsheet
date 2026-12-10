---
title: Conventions
---

# Conventions

Common Go style rules. They are not part of the language. Each entry links to a style guide.

## Error handling style (`error`) {#error-style}

Write error strings in lowercase without final punctuation. Handle an error once. Wrap it with `%w`.

| Form | Meaning |
|---|---|
| `errors.New("open config")` | An error string. It starts in lowercase and has no final period. |
| `fmt.Errorf("read %s: %w", name, err)` | Adds context and keeps the cause for `errors.Is` and `errors.As` |
| `return err` | Passes the error up. Do not also log it here. |
| `if err != nil { ... }` | Handles the error first and keeps the normal path unindented |

```go body imports=errors,fmt
base := errors.New("file not found")
err := fmt.Errorf("load config: %w", base)
fmt.Println(err, errors.Is(err, base))
// Output:
// load config: file not found true
```

**Watch out:** A caller can add more text to your error. Capital letters and periods then look wrong in the middle of a message.

<DocLink href="https://go.dev/wiki/CodeReviewComments#error-strings" />

## Accept interfaces, return structs (`io.Reader`) {#accept-interfaces}

A function takes the smallest interface it needs. It returns a concrete type.

| Form | Meaning |
|---|---|
| `func Count(r io.Reader) int` | The parameter is an interface. Any reader works. |
| `func NewBuffer() *Buffer` | The result is a concrete type. The caller can use all its methods. |
| `type Store interface{ Get(k string) string }` | The consumer defines the interface, not the producer |

```go body imports=fmt,io,strings
count := func(r io.Reader) int {
	b, _ := io.ReadAll(r)
	return len(b)
}
fmt.Println(count(strings.NewReader("hello")))
// Output:
// 5
```

**Watch out:** Do not define an interface before a second user needs it. Define it in the package that uses it.

<DocLink href="https://go.dev/wiki/CodeReviewComments#interfaces" />

## Useful zero value (`var x T`) {#zero-value}

Design a type so that its zero value is ready to use. Callers then need no constructor.

| Form | Meaning |
|---|---|
| `var mu sync.Mutex` | An unlocked mutex. No setup is needed. |
| `var buf bytes.Buffer` | An empty buffer that is ready to write to |
| `var s []int` | A `nil` slice. `append` and `len` work on it. |
| `type T struct{ m map[string]int }` | A `nil` map field. Create it on first write. |

```go body imports=bytes,fmt
var buf bytes.Buffer // no constructor call
buf.WriteString("zero value")
fmt.Println(buf.String())
// Output:
// zero value
```

**Watch out:** A write to a `nil` map causes a run-time panic. Make the map inside a method before the first write.

<DocLink href="https://go.dev/doc/effective_go#allocation_new" />

## Comma-ok idiom (`v, ok := ...`) {#comma-ok}

An operation can return a second `bool` value. It tells you whether the first value is valid.

| Form | Meaning |
|---|---|
| `v, ok := m[k]` | `ok` is `true` when the key is in the map |
| `v, ok := x.(T)` | `ok` is `true` when `x` holds a value of type `T` |
| `v, ok := <-ch` | `ok` is `false` when `ch` is closed and empty |
| `if _, ok := m[k]; ok {...}` | Tests for a key and ignores the value |

```go body imports=fmt
m := map[string]int{"a": 0}
_, found := m["a"]
_, missing := m["b"]
fmt.Println(found, missing)
// Output:
// true false
```

<DocLink href="https://go.dev/doc/effective_go#maps" />

## Functional options (`...Option`) {#functional-options}

A constructor takes a variadic list of option functions. Each function changes one setting.

| Form | Meaning |
|---|---|
| `type Option func(*Server)` | An option is a function that changes the value |
| `func WithPort(p int) Option` | Returns an option. The name starts with `With`. |
| `func New(opts ...Option) *Server` | Sets the defaults, then applies each option in order |

```go body imports=fmt
type Server struct{ port int }
type Option func(*Server)

withPort := func(p int) Option { return func(s *Server) { s.port = p } }
newServer := func(opts ...Option) *Server {
	s := &Server{port: 80}
	for _, opt := range opts {
		opt(s)
	}
	return s
}
fmt.Println(newServer().port, newServer(withPort(8080)).port)
// Output:
// 80 8080
```

**Watch out:** Add an option without breaking callers. Do not use this pattern for one or two settings.

<DocLink href="https://go.dev/doc/effective_go#functions" />

## Package layout (`cmd/`, `internal/`) {#package-layout}

A directory holds one package. Put programs in `cmd/` and private code in `internal/`.

| Form | Meaning |
|---|---|
| `cmd/app/main.go` | One directory for each program. Keep `main` small. |
| `internal/store/` | A package that only code in the parent tree can import |
| `store/store.go` | One package for each directory. The directory name is the package name. |
| `util`, `common`, `helpers` | Avoid these names. Name a package for what it provides. |

```text
module.go             package root: the public API
cmd/app/main.go       program entry point
internal/store/       private packages
internal/store/store.go
```

**Watch out:** Package names are short and lowercase. They have no underscores. The caller reads them as `store.Open`.

<DocLink href="https://go.dev/doc/modules/layout" />

## Context as the first parameter (`ctx context.Context`) {#context-parameter}

A function that needs a context takes it as the first parameter. Name it `ctx`.

| Form | Meaning |
|---|---|
| `func Fetch(ctx context.Context, id string) error` | The standard signature |
| `ctx := context.Background()` | A root context for `main`, tests, and top-level code |
| `type T struct{ ctx context.Context }` | Avoid this. Pass the context to each call. |
| `func F(ctx context.Context)` | Do not pass a `nil` context. Use `context.TODO()` if unsure. |

```go body imports=context,fmt
fetch := func(ctx context.Context, id string) error {
	return ctx.Err()
}
ctx, cancel := context.WithCancel(context.Background())
cancel()
fmt.Println(fetch(ctx, "42"))
// Output:
// context canceled
```

<DocLink href="https://go.dev/wiki/CodeReviewComments#contexts" />
