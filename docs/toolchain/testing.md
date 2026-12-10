---
title: Testing
---

# Testing

Test files, test functions, subtests, benchmarks, examples, and fuzz tests. The `go test` command builds and runs them.

## Test files and functions (`TestXxx`) {#test-functions}

A file that ends in `_test.go` holds tests. `go test` runs each `TestXxx` function.

| Form | Meaning |
|---|---|
| `foo_test.go` | A test file. The `go` tool does not put it in a normal build. |
| `func TestXxx(t *testing.T)` | A test. `Xxx` must not start with a lowercase letter. |
| `package p` | An internal test file. It sees the unexported names of `p`. |
| `package p_test` | An external test file. See [External test package](#external-tests). |
| `t.Error`, `t.Errorf` | Log a failure and continue the test |
| `t.Fatal`, `t.Fatalf` | Log a failure and stop the test with `t.FailNow` |
| `t.Fail`, `t.FailNow` | Mark the test as failed. `FailNow` also stops it. |
| `t.Log`, `t.Logf` | Log text. `go test` shows it for a failed test or with `-v`. |

```go
package snippet

import "testing"

func Sum(a, b int) int { return a + b }

func TestSum(t *testing.T) {
	if got := Sum(1, 2); got != 3 {
		t.Errorf("Sum(1, 2) = %d, want 3", got)
	}
}
```

**Watch out:** `t.Fatal` and `t.FailNow` must run in the test goroutine. Do not call them from a goroutine that the test starts.

<DocLink href="https://pkg.go.dev/testing#T" />

## Log structured data (`t.Output`, `t.Attr`) {#output-attr}

`t.Attr` records a key and value for the test. `t.Output` returns a writer for test output.

| Form | Meaning |
|---|---|
| `t.Attr("key", "value")` | Emits an attribute in the test log (Go 1.25+) |
| `t.Output()` | Returns an `io.Writer` that writes to the test log (Go 1.25+) |
| `t.Name()` | Returns the full name of the test, with subtest path |
| `t.Failed()` | Reports whether the test has failed |

```go
package snippet

import (
	"fmt"
	"testing"
)

func TestAttr(t *testing.T) {
	t.Attr("ticket", "1234")
	fmt.Fprintln(t.Output(), "checking the ticket")
}
```

<DocLink href="https://pkg.go.dev/testing#T.Attr" />

## Subtests (`t.Run`) {#subtests}

`t.Run` starts a named subtest. Each subtest passes or fails on its own.

| Form | Meaning |
|---|---|
| `t.Run(name, func(t *testing.T) {...})` | Runs a subtest and waits for it. Returns `true` if it passed. |
| `go test -run 'TestA/name'` | Runs only the subtests that match the name after `/` |
| `t.Name()` | Returns `TestA/name`. Spaces in `name` become `_`. |

```go
package snippet

import "testing"

func TestMath(t *testing.T) {
	t.Run("add", func(t *testing.T) {
		if 1+2 != 3 {
			t.Error("1+2 != 3")
		}
	})
	t.Run("mul", func(t *testing.T) {
		t.Log("2*3 is", 2*3)
	})
}
```

<DocLink href="https://pkg.go.dev/testing#T.Run" />

## Table-driven tests {#table-driven}

A table-driven test keeps cases in a slice of structs. One loop runs each case as a subtest.

| Form | Meaning |
|---|---|
| `[]struct{ in, want string }{...}` | The table. Each element is one case. |
| `for _, tc := range table` | Loops over the cases. Each iteration has its own `tc` (Go 1.22+). |
| `t.Run(tc.name, func(t *testing.T) {...})` | Runs one case as a subtest |

```go
package snippet

import "testing"

func TestExclaim(t *testing.T) {
	for _, tc := range []struct{ in, want string }{{"go", "go!"}, {"", "!"}} {
		t.Run(tc.in, func(t *testing.T) {
			if got := tc.in + "!"; got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}
```

**Watch out:** Before Go 1.22, the closure shares one `tc` variable. This matters with `t.Parallel`. See [per-iteration loop variables](../syntax/loops#loop-variables).

<DocLink href="https://go.dev/wiki/TableDrivenTests" />

## Test helpers (`t.Helper`) {#helpers}

`t.Helper` marks the calling function as a helper. Failure lines then show the caller's file and line.

| Form | Meaning |
|---|---|
| `t.Helper()` | Marks the current function as a helper. Call it first. |
| `func assertEqual(t *testing.T, got, want int)` | A typical helper. It takes `t` as the first parameter. |
| `testing.TB` | An interface that `*testing.T` and `*testing.B` both satisfy |

```go
package snippet

import "testing"

func assertEqual(t testing.TB, got, want int) {
	t.Helper()
	if got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}

func TestHelper(t *testing.T) {
	assertEqual(t, 1+1, 2) // a failure reports this line
}
```

<DocLink href="https://pkg.go.dev/testing#T.Helper" />

## Cleanup (`t.Cleanup`) {#cleanup}

`t.Cleanup` registers a function. The test calls it when the test and its subtests end.

| Form | Meaning |
|---|---|
| `t.Cleanup(f)` | Registers `f`. Cleanup functions run in last-in, first-out order. |
| `t.Setenv(key, value)` | Sets an environment variable and restores it at the end. It cannot run in a parallel test. |
| `t.Chdir(dir)` | Changes the working directory and restores it at the end (Go 1.24+) |

```go
package snippet

import (
	"os"
	"testing"
)

func TestCleanup(t *testing.T) {
	t.Setenv("MODE", "test")
	t.Cleanup(func() { t.Log("cleanup runs after the test") })
	if os.Getenv("MODE") != "test" {
		t.Fatal("MODE not set")
	}
}
```

**Watch out:** `t.Cleanup` runs after `defer` calls of the test function. It also runs when the test calls `t.Fatal`.

<DocLink href="https://pkg.go.dev/testing#T.Cleanup" />

## Temporary files (`t.TempDir`) {#tempdir}

`t.TempDir` returns a new empty directory. The test removes it at the end.

| Form | Meaning |
|---|---|
| `t.TempDir()` | Returns a unique directory. Each call returns a new one. |
| `filepath.Join(dir, "x.txt")` | Builds a path inside the directory |
| `t.ArtifactDir()` | Returns a directory for files that you keep. Use it with `-artifacts` (Go 1.26+). |

```go
package snippet

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTempDir(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.txt")
	if err := os.WriteFile(path, []byte("hi"), 0o600); err != nil {
		t.Fatal(err)
	}
}
```

<DocLink href="https://pkg.go.dev/testing#T.TempDir" />

## Parallel tests (`t.Parallel`) {#parallel}

`t.Parallel` pauses a test until its serial parent finishes. Then it runs with other parallel tests.

| Form | Meaning |
|---|---|
| `t.Parallel()` | Marks the test as parallel. Call it before slow work. |
| `go test -parallel n` | Sets how many parallel tests run at once. The default is `GOMAXPROCS`. |
| `go test -race` | Finds data races in parallel tests |

```go
package snippet

import (
	"testing"
	"time"
)

func TestParallel(t *testing.T) {
	for _, name := range []string{"a", "b", "c"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			time.Sleep(10 * time.Millisecond)
		})
	}
}
```

**Watch out:** The parent test does not end until all parallel subtests end. Its `t.Cleanup` functions wait for them.

<DocLink href="https://pkg.go.dev/testing#T.Parallel" />

## Test context (`t.Context`) {#context}

`t.Context` returns a context. The test cancels it before cleanup functions run.

| Form | Meaning |
|---|---|
| `t.Context()` | Returns a `context.Context` that ends with the test |
| `t.Deadline()` | Returns the `-timeout` deadline and `true`, or `false` if none |
| `context.Cause(t.Context())` | Returns the reason for the cancellation |

```go
package snippet

import "testing"

func TestContext(t *testing.T) {
	ctx := t.Context()
	t.Cleanup(func() {
		if ctx.Err() == nil {
			t.Error("context is not canceled in cleanup")
		}
	})
}
```

<SinceBadge v="1.24" />

<DocLink href="https://pkg.go.dev/testing#T.Context" />

## Skip a test (`t.Skip`, `testing.Short`) {#skip}

`t.Skip` stops a test and marks it as skipped. `testing.Short` reports the `-short` flag.

| Form | Meaning |
|---|---|
| `t.Skip(args...)`, `t.Skipf(format, args...)` | Log a reason and skip the test |
| `t.SkipNow()` | Skips the test without a message |
| `testing.Short()` | Returns `true` when `go test -short` is set |
| `t.Skipped()` | Reports whether the test was skipped |

```go
package snippet

import "testing"

func TestSlow(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping in short mode")
	}
	t.Log("slow work runs here")
}
```

<DocLink href="https://pkg.go.dev/testing#Short" />

## Benchmarks (`BenchmarkXxx`, `b.Loop`) {#benchmarks}

A benchmark measures time per operation. `go test -bench` runs each `BenchmarkXxx` function.

| Form | Meaning |
|---|---|
| `func BenchmarkXxx(b *testing.B)` | A benchmark. `go test` runs it only with `-bench`. |
| `for b.Loop() {...}` | The benchmark loop. The setup code before it runs once (Go 1.24+). |
| `for range b.N` | The older loop. You must manage the timer and dead-code removal yourself. |
| `b.ResetTimer()` | Zeroes the elapsed time and allocation counters |
| `b.ReportAllocs()` | Reports allocations per operation, like `-benchmem` |
| `b.RunParallel(func(pb *testing.PB) {...})` | Runs the body in many goroutines. Loop with `pb.Next()`. |

```go
package snippet

import (
	"strings"
	"testing"
)

func BenchmarkRepeat(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		_ = strings.Repeat("go", 100)
	}
}
```

**Watch out:** `b.Loop` keeps the compiler from removing the call. A `for range b.N` loop may need a package-level sink.

<DocLink href="https://pkg.go.dev/testing#B.Loop" />

## Examples (`ExampleXxx`, `// Output:`) {#examples}

An example function shows how to use a name. `go test` runs it and compares the output.

| Form | Meaning |
|---|---|
| `func ExampleXxx()` | An example. `Xxx` names the function, type, or method that it shows. |
| `// Output:` | The last comment in the function. The output must match after trimming spaces. |
| `func ExampleT_Method()` | An example for the method `Method` of type `T` |
| `func Example_suffix()` | An example for the package. The suffix starts with a lowercase letter. |

```go
package snippet

import "fmt"

func Double(n int) int { return n * 2 }

func ExampleDouble() {
	fmt.Println(Double(4))
	// Output:
	// 8
}
```

**Watch out:** An example without an output comment compiles but does not run. It still shows in the documentation.

<DocLink href="https://pkg.go.dev/testing#hdr-Examples" />

## Unordered example output (`// Unordered output:`) {#unordered-output}

Use `// Unordered output:` when the lines have no fixed order. `go test` sorts both sides before it compares them.

| Form | Meaning |
|---|---|
| `// Unordered output:` | Compares the lines of the output as a set, ignoring order |
| `// Output:` | Compares the output in order |

```go
package snippet

import "fmt"

func ExampleMapKeys() {
	m := map[string]int{"a": 1, "b": 2, "c": 3}
	for k, v := range m {
		fmt.Println(k, v)
	}
	// Unordered output:
	// a 1
	// b 2
	// c 3
}
```

<DocLink href="https://pkg.go.dev/testing#hdr-Examples" />

## Fuzz tests (`FuzzXxx`) {#fuzz}

A fuzz test runs a function on seed inputs. With `-fuzz`, it also makes new inputs.

| Form | Meaning |
|---|---|
| `func FuzzXxx(f *testing.F)` | A fuzz test |
| `f.Add(args...)` | Adds a seed input. The types must match the fuzz function. |
| `f.Fuzz(func(t *testing.T, args...) {...})` | Sets the function that runs on each input |
| `go test -fuzz FuzzXxx` | Starts fuzzing. Failing inputs go to `testdata/fuzz/FuzzXxx`. |

```go
package snippet

import (
	"strings"
	"testing"
)

func FuzzUpper(f *testing.F) {
	f.Add("hello")
	f.Fuzz(func(t *testing.T, s string) {
		if got := strings.ToUpper(strings.ToUpper(s)); got != strings.ToUpper(s) {
			t.Errorf("ToUpper is not idempotent for %q", s)
		}
	})
}
```

**Watch out:** Without `-fuzz`, `go test` runs only the seeds and the files in `testdata/fuzz`. Fuzzing accepts these types: `string`, `[]byte`, integers, floats, `bool`, `rune`.

<SinceBadge v="1.18" />

<DocLink href="https://pkg.go.dev/testing#F" />

## Setup for the package (`TestMain`) {#testmain}

`TestMain` runs in place of the tests of a package. It calls `m.Run` to start them.

| Form | Meaning |
|---|---|
| `func TestMain(m *testing.M)` | One per package. It controls setup and teardown. |
| `m.Run()` | Runs all tests and returns an exit code |
| `os.Exit(m.Run())` | Passes the code to the process. Do not skip this call. |

```go
package snippet

import (
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	// set up shared state here
	code := m.Run()
	// tear down shared state here
	os.Exit(code)
}

func TestOne(t *testing.T) {}
```

**Watch out:** `defer` does not run after `os.Exit`. Call cleanup code before `os.Exit`.

<DocLink href="https://pkg.go.dev/testing#M" />

## External test package (`package p_test`) {#external-tests}

A test file can use the package name with a `_test` suffix. It then imports the package like a client.

| Form | Meaning |
|---|---|
| `package p_test` | An external test package in the directory of `p`. It sees exported names only. |
| `import "example.com/p"` | The external test imports the package under test |
| `export_test.go` | An internal test file that exports unexported names for external tests |

```go norun
// norun: external test package needs the package under test
package sum_test

import (
	"testing"

	"example.com/sum"
)

func TestSum(t *testing.T) {
	if got := sum.Sum(1, 2); got != 3 {
		t.Errorf("Sum = %d, want 3", got)
	}
}
```

**Watch out:** Use an external package to test the public API and to break import cycles. Both kinds of file can live in one directory.

<DocLink href="https://pkg.go.dev/cmd/go#hdr-Test_packages" />

## Test data and golden files (`testdata`) {#testdata}

The `go` tool ignores a directory named `testdata`. Tests keep input files and golden files there.

| Form | Meaning |
|---|---|
| `testdata/` | A directory next to the test file. No package is built from it. |
| `os.ReadFile("testdata/x.golden")` | Reads a file. Tests run in the package directory. |
| `flag.Bool("update", false, "...")` | A custom flag. A test that sets it rewrites the golden files. |

```go norun
// norun: needs the file testdata/greeting.golden
package snippet

import (
	"os"
	"testing"
)

func TestGolden(t *testing.T) {
	want, _ := os.ReadFile("testdata/greeting.golden")
	if got := "hello\n"; got != string(want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
```

<DocLink href="https://pkg.go.dev/cmd/go#hdr-Test_packages" />

## Fake time (`testing/synctest`) {#synctest}

`synctest.Test` runs a test in a bubble. The bubble has a fake clock that moves when all goroutines block.

| Form | Meaning |
|---|---|
| `synctest.Test(t, func(t *testing.T) {...})` | Runs the function in a bubble (Go 1.25+) |
| `synctest.Wait()` | Blocks until every other goroutine in the bubble is blocked |
| `time.Sleep(d)` | Inside a bubble, it returns at once and moves the fake clock by `d` |

```go
package snippet

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestFakeClock(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		time.Sleep(time.Hour)
		t.Log(time.Since(start)) // always 1h0m0s
	})
}
```

<SinceBadge v="1.25" />

<DocLink href="https://pkg.go.dev/testing/synctest" />

## Run tests (`go test`) {#run}

`go test` builds the test binary and runs it. Flags select tests and change how they run.

| Form | Meaning |
|---|---|
| `go test ./...` | Tests every package in the module |
| `go test -run regexp` | Runs the tests that match. Use `/` to match subtests. |
| `go test -bench regexp` | Runs the benchmarks that match. Use `-bench .` for all. |
| `go test -fuzz regexp` | Fuzzes one fuzz test. Use `-fuzztime` to set the duration. |
| `go test -cover` | Prints statement coverage |
| `go test -count n` | Runs each test `n` times. `-count 1` skips the test cache. |

```sh
go test -run 'TestAbs/neg' -v ./...
go test -bench . -benchmem -run '^$'
go test -fuzz FuzzUpper -fuzztime 10s
go test -short -count 1 -race ./...
go test -cover ./...
```

<DocLink href="https://pkg.go.dev/cmd/go#hdr-Testing_flags" />
