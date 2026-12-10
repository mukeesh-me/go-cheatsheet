---
title: go command
---

# go command

The `go` command builds, tests, and manages Go code and modules. This page covers each subcommand, the common flags, and package patterns. For variables, see [Environment variables](../toolchain/environment).

## Run a program (`go run`) {#run}

Compile a main package into a temporary binary and run it. Arguments after the package go to the program.

| Form | Meaning |
|---|---|
| `go run .` | Run the main package in the current directory |
| `go run main.go` | Run the named files as one package |
| `go run ./cmd/app arg1 arg2` | Run a package; `arg1 arg2` go to the program |
| `go run example.com/tool@latest` | Run a package at a version, outside the current module |
| `go run -race .` | Build with the race detector first |
| `go run -exec prog .` | Start the binary through `prog` instead of directly |

```sh
go run . -addr :8080
go run -tags dev ./cmd/app
go run golang.org/x/tools/cmd/stringer@latest -help
```

**Watch out:** Flags before the package belong to `go run`. Flags after the package belong to your program.

<DocLink href="https://pkg.go.dev/cmd/go#hdr-Compile_and_run_Go_program" />

## Build packages (`go build`) {#build}

Compile packages and their dependencies. A main package gives an executable. Other packages are compiled and discarded.

| Form | Meaning |
|---|---|
| `go build` | Build the package in the current directory |
| `go build ./...` | Build every package of the module; checks that all compile |
| `go build -o app ./cmd/app` | Write the executable to the file `app` |
| `go build -o bin/ ./cmd/...` | Write each main package into the directory `bin/` |
| `go build -v` | Print the names of packages as they compile |
| `go build -x` | Print each command that the build runs |
| `go build -n` | Print the commands without running them |
| `go build -a` | Rebuild all packages, ignore the cache |
| `go build -C dir` | Change to `dir` before the build |
| `go build -mod=vendor` | Use the `vendor` directory (also `readonly`, `mod`) |
| `go build -buildvcs=false` | Do not stamp version control data into the binary |
| `go build -cover` | Build with coverage instrumentation (Go 1.20+) |
| `go build -json` | Print build events as JSON (Go 1.24+) |

```sh
go build ./...
go build -o app ./cmd/app
GOOS=linux GOARCH=arm64 go build -o app-linux-arm64 ./cmd/app
```

**Watch out:** With several packages and `-o` naming a file, `go build` fails. Name a directory instead.

<DocLink href="https://pkg.go.dev/cmd/go#hdr-Compile_packages_and_dependencies" />

## Build flags (`-o`, `-tags`, `-trimpath`, `-race`, `-ldflags`) {#build-flags}

These flags work on `go build`, `go install`, `go run`, `go test`, `go vet`, and `go list`.

| Form | Meaning |
|---|---|
| `-o file` | Output file or directory (`go build`, `go test -c`) |
| `-tags a,b` | Build tags that are true; comma-separated list |
| `-trimpath` | Remove local file system paths from the binary |
| `-race` | Enable the race detector; needs cgo on most platforms |
| `-ldflags "-X main.version=1.0"` | Pass flags to the linker; `-X` sets a string variable |
| `-ldflags "-s -w"` | Linker flags that omit the symbol table and DWARF data |
| `-gcflags "-m"` | Pass flags to the compiler; `-m` prints escape analysis |
| `-gcflags "all=-N -l"` | Apply flags to all packages; turn off optimizations |
| `-asmflags` | Pass flags to the assembler |
| `-v` | Print package names as they compile |
| `-p n` | Run up to `n` build jobs in parallel |
| `-pgo=auto` | Use `default.pgo` for profile-guided optimization (Go 1.20+) |
| `-buildmode=pie` | Set the build mode: `exe`, `pie`, `c-shared`, `plugin`, ... |
| `-msan`, `-asan` | Enable the memory or address sanitizer |
| `-overlay file.json` | Replace file contents at build time from a JSON map |
| `-toolexec prog` | Run each tool (`vet`, `compile`) through `prog` |

```sh
go build -tags "integration debug" ./...
go build -trimpath -ldflags "-s -w" -o app ./cmd/app
go build -gcflags 'all=-N -l' ./cmd/app
```

**Watch out:** `-ldflags` and `-gcflags` apply only to packages named on the command line. Use `all=` for dependencies.

<DocLink href="https://pkg.go.dev/cmd/go#hdr-Compile_packages_and_dependencies" />

## Set a variable at link time (`-ldflags "-X"`) {#ldflags-x}

The linker flag `-X importpath.name=value` sets a string variable. Use it to embed a version.

| Form | Meaning |
|---|---|
| `-X main.version=1.0` | Set `var version string` in package `main` |
| `-X example.com/m/build.Commit=abc123` | Set a variable in another package; use the full import path |
| `-ldflags "-X main.version=1.0 -X main.commit=abc"` | Set several variables; separate with spaces |

```go
package main

import "fmt"

var version string

func main() {
	if version == "" {
		version = "dev"
	}
	fmt.Println("version:", version)
}

// Output:
// version: dev
```

```sh
go build -ldflags "-X main.version=1.0" -o app .
go build -ldflags "-X 'main.name=my app'" -o app .
```

**Watch out:** `-X` sets only a `string` variable. For another type, the link fails. For a constant, nothing changes and no error shows.

<DocLink href="https://pkg.go.dev/cmd/link" />

## Install commands (`go install`) {#install}

Compile and install packages. Commands go to `GOBIN`, or to `$GOPATH/bin` when `GOBIN` is not set.

| Form | Meaning |
|---|---|
| `go install ./cmd/app` | Install a command from the current module |
| `go install ./...` | Install every main package of the module |
| `go install example.com/cmd/tool@latest` | Install a command at a version; ignores the current `go.mod` |
| `go install example.com/cmd/tool@v1.2.3` | Install an exact version |
| `go install tool` | Install every tool of the `tool` directives (Go 1.24+) |
| `GOBIN=$PWD/bin go install ./cmd/app` | Install into the directory `bin` for one command |

```sh
go install ./cmd/app
go install golang.org/x/tools/cmd/goimports@latest
go env GOBIN GOPATH
```

**Watch out:** A command that you install by version must have no `replace` or `exclude` directives in its own `go.mod`.

<DocLink href="https://go.dev/ref/mod#go-install" />

## Run tests (`go test`) {#test}

Build and run the tests, examples, benchmarks, and fuzz tests of packages. Results print per package.

| Form | Meaning |
|---|---|
| `go test` | Test the package in the current directory |
| `go test ./...` | Test every package of the module |
| `go test -run Name ./pkg` | Run only tests that match the pattern `Name` |
| `go test -v` | Print each test name and its log output |
| `go test -count=1` | Run once and skip the test result cache |
| `go test -race ./...` | Run with the race detector |
| `go test -cover ./...` | Report statement coverage per package |
| `go test -bench . -run '^$'` | Run all benchmarks and no tests |
| `go test -c` | Compile the test binary and do not run it |
| `go test -json` | Print test events as JSON |
| `go test -args -flag=1` | Pass flags after `-args` to the test binary unchanged |
| `go test -vet=off` | Turn off the `go vet` checks that `go test` runs |

```sh
go test ./...
go test -race -count=1 ./internal/...
go test -run 'TestParse' -v ./pkg/parser
```

**Watch out:** Successful results of tests in package list mode are cached. Use `-count=1` to force a run.

<DocLink href="https://pkg.go.dev/cmd/go#hdr-Test_packages" />

## Test flags (`-run`, `-bench`, `-count`, `-cover`, `-v`) {#test-flags}

Flags of `go test`. The `-test.` prefix is optional on the command line.

| Form | Meaning |
|---|---|
| `-run regexp` | Run tests and examples whose names match the regular expression |
| `-skip regexp` | Skip tests that match; same syntax as `-run` (Go 1.20+) |
| `-bench regexp` | Run benchmarks that match; `-bench .` runs all |
| `-benchmem` | Print allocation statistics for benchmarks |
| `-benchtime 2s` | Run each benchmark for this time; `-benchtime 100x` for a fixed count |
| `-count n` | Run each test and benchmark `n` times |
| `-cover` | Enable coverage analysis |
| `-coverprofile c.out` | Write a coverage profile; view it with `go tool cover -html=c.out` |
| `-coverpkg ./...` | Count coverage for these packages, not only the tested one |
| `-covermode atomic` | Coverage mode: `set`, `count`, or `atomic` |
| `-v` | Verbose output |
| `-race` | Race detector |
| `-short` | Set `testing.Short()` to true |
| `-timeout 30s` | Fail the test binary after this time; default 10 minutes |
| `-failfast` | Stop after the first failing test |
| `-parallel n` | Maximum number of tests that call `t.Parallel` at the same time |
| `-cpu 1,2,4` | Run tests with each `GOMAXPROCS` value in the list |
| `-shuffle on` | Run tests and benchmarks in random order; `-shuffle 42` fixes the seed |
| `-list regexp` | List the tests that match and exit |
| `-fuzz regexp` | Run the fuzz test that matches, for example `-fuzz FuzzParse` |
| `-fuzztime 30s` | Fuzzing time or count such as `1000x` |
| `-json` | JSON event stream |
| `-cpuprofile`, `-memprofile`, `-trace` | Write a profile or execution trace file |
| `-artifacts` | Keep files from `T.ArtifactDir` in `-outputdir` (Go 1.26+) |

```sh
go test -bench=. -benchmem -run='^$' ./...
go test -cover -coverprofile=c.out ./... && go tool cover -html=c.out
go test -fuzz=FuzzParse -fuzztime=30s ./parser
```

**Watch out:** Only one package may use `-fuzz` at a time. Fuzzing needs a single matching fuzz test.

<DocLink href="https://pkg.go.dev/cmd/go#hdr-Testing_flags" />

## Select tests (`-run` pattern syntax) {#run-pattern}

`-run` takes a regular expression. A slash splits it into one pattern per subtest level.

| Form | Meaning |
|---|---|
| `-run TestX` | Any top-level test whose name contains `TestX` |
| `-run '^TestX$'` | Exactly `TestX`; anchors stop a match inside a longer name |
| `-run 'TestX/sub'` | Subtests of `TestX` whose name contains `sub` |
| `-run 'TestX/^sub$'` | Only the subtest named `sub` |
| `-run '/sub'` | Subtests named `sub` under any top-level test |
| `-run 'TestA\|TestB'` | Tests that match `TestA` or `TestB` |
| `-run 'TestX/a b'` | A subtest name with a space; write `a_b` in the pattern |
| `-run '^$'` | No tests; use with `-bench` |

```go
package snippet

import "testing"

func TestX(t *testing.T) {
	for _, name := range []string{"sub", "other"} {
		t.Run(name, func(t *testing.T) {
			if len(name) == 0 {
				t.Fatal("empty name")
			}
		})
	}
}
```

```sh
go test -run 'TestX/sub' -v
go test -run '^TestX$/^sub$' -v
```

**Watch out:** The runner replaces spaces in subtest names with `_`. The pattern must use the `_` form.

<DocLink href="https://pkg.go.dev/testing#hdr-Subtests_and_Sub_benchmarks" />

## Check code (`go vet`) {#vet}

Run static analyzers that report likely mistakes, such as wrong `Printf` verbs and unreachable code.

| Form | Meaning |
|---|---|
| `go vet ./...` | Check every package of the module |
| `go vet -json ./...` | Print diagnostics as JSON |
| `go vet -vettool=$(which shadow) ./...` | Run an alternative analysis program |
| `go vet -c=2 ./...` | Show 2 lines of context around each diagnostic |
| `go vet -fix ./...` | Apply the first suggested fix of each diagnostic |
| `go vet -diff ./...` | Print the fixes as a unified diff |
| `go tool vet help` | List the analyzers and their flags |

```sh
go vet ./...
go tool vet help printf
```

**Watch out:** `go test` runs a small set of vet checks on its own. `go vet` runs the full set.

<DocLink href="https://pkg.go.dev/cmd/go#hdr-Report_likely_mistakes_in_packages" />

## Format code (`go fmt`) {#fmt}

Run `gofmt -l -w` on packages. It prints the names of the files that it changes.

| Form | Meaning |
|---|---|
| `go fmt ./...` | Reformat every package of the module |
| `go fmt -n ./...` | Print the `gofmt` commands without running them |
| `go fmt -x ./...` | Print the `gofmt` commands as they run |
| `gofmt -d .` | Show a diff and change nothing |
| `gofmt -s -w .` | Also simplify code, and write the result |

```sh
go fmt ./...
gofmt -l .
gofmt -s -w .
```

**Watch out:** `go fmt` has no `-s` or `-d` flag. Run `gofmt` itself for those flags.

<DocLink href="https://pkg.go.dev/cmd/go#hdr-Gofmt__reformat__package_sources" />

## Apply fixes (`go fix`) {#fix}

Run the modernizers of the fix tool. They rewrite code to newer language and library idioms.

| Form | Meaning |
|---|---|
| `go fix ./...` | Apply all suggested fixes to the packages |
| `go fix -diff ./...` | Print the changes as a diff; exit non-zero when there are any |
| `go fix -fixtool=prog ./...` | Use another fix program |
| `go tool fix help` | List the fixers |
| `go tool fix help hostport` | Show help for one fixer |

```sh
go fix -diff ./...
go fix ./...
go tool fix help
```

**Watch out:** Review the diff, then commit. Run `go fix` on a clean working tree so you can undo it.

<SinceBadge v="1.26" />

<DocLink href="https://pkg.go.dev/cmd/go#hdr-Apply_fixes_suggested_by_static_checkers" />

## Add dependencies (`go get`) {#get}

Change the dependencies in `go.mod` and download them. `go get` does not build or install commands.

| Form | Meaning |
|---|---|
| `go get example.com/pkg` | Add the module, or upgrade it to the latest version |
| `go get example.com/pkg@v1.2.3` | Use an exact version |
| `go get example.com/pkg@latest` | Use the latest release |
| `go get example.com/pkg@master` | Use a branch, tag, or commit |
| `go get example.com/pkg@none` | Remove the dependency |
| `go get -u ./...` | Upgrade the dependencies of the packages |
| `go get -u=patch ./...` | Upgrade to newer patch releases only |
| `go get -t ./...` | Also get the dependencies of tests |
| `go get -tool example.com/cmd/x` | Add a `tool` directive (Go 1.24+) |
| `go get go@latest` | Raise the `go` line to the latest release |
| `go get toolchain@patch` | Move the `toolchain` line to the latest patch release |

```sh
go get example.com/pkg@v1.2.3
go get -u ./...
go mod tidy
```

**Watch out:** Run `go mod tidy` after `go get` to remove unused requirements and to fix `go.sum`.

<DocLink href="https://go.dev/ref/mod#go-get" />

## Module setup (`go mod init`, `go mod tidy`) {#mod-setup}

Create a module, then keep `go.mod` and `go.sum` in line with the imports of the code.

| Form | Meaning |
|---|---|
| `go mod init example.com/m` | Create `go.mod` with this module path |
| `go mod init` | Create `go.mod`; the tool guesses the path or fails |
| `go mod tidy` | Add missing modules, remove unused ones, update `go.sum` |
| `go mod tidy -diff` | Print the changes as a diff, do not write (Go 1.23+) |
| `go mod tidy -e` | Continue after errors from packages that cannot load |
| `go mod tidy -go=1.24` | Tidy as for this `go` version |
| `go mod tidy -v` | Print the names of removed modules |

```sh
go mod init example.com/m
go mod tidy
go mod tidy -diff
```

**Watch out:** A new `go.mod` gets a `go` line one release behind the toolchain (since Go 1.26). Check it.

<DocLink href="https://pkg.go.dev/cmd/go#hdr-Add_missing_and_remove_unused_modules" />

## Module inspection (`go mod why`, `go mod graph`, `go mod download`, `go mod verify`) {#mod-inspect}

Find out why a module is needed, print the requirement graph, fetch modules, and check their hashes.

| Form | Meaning |
|---|---|
| `go mod why example.com/pkg` | Show the shortest import chain from the main module to the package |
| `go mod why -m example.com/m` | Treat arguments as modules |
| `go mod why -vendor pkg` | Ignore imports from tests of dependencies |
| `go mod graph` | Print each requirement as `module requirement` per line |
| `go mod graph -go=1.20` | Print the graph as the given `go` version would see it |
| `go mod download` | Download all modules of the build list into the cache |
| `go mod download example.com/m@v1.2.3` | Download one module version |
| `go mod download -json` | Print download results as JSON, including hashes |
| `go mod verify` | Check that cached modules match `go.sum` |

```sh
go mod why -m golang.org/x/text
go mod graph | grep example.com
go mod download -json example.com/m@v1.2.3
go mod verify
```

**Watch out:** `go mod why` prints "(main module does not need ...)" when no import chain exists.

<DocLink href="https://pkg.go.dev/cmd/go#hdr-Explain_why_packages_or_modules_are_needed" />

## Module edits and vendoring (`go mod edit`, `go mod vendor`) {#mod-edit}

Change `go.mod` from scripts, or copy dependencies into a `vendor` directory.

| Form | Meaning |
|---|---|
| `go mod edit -json` | Print `go.mod` as JSON |
| `go mod edit -require=example.com/m@v1.2.3` | Add or change a requirement |
| `go mod edit -droprequire=example.com/m` | Remove a requirement |
| `go mod edit -replace=old=new@v1.0.0` | Add a `replace` directive |
| `go mod edit -dropreplace=old` | Remove a `replace` directive |
| `go mod edit -go=1.24` | Set the `go` line |
| `go mod edit -toolchain=go1.24.1` | Set the `toolchain` line |
| `go mod edit -fmt` | Reformat `go.mod` |
| `go mod vendor` | Write all packages needed for the build into `vendor/` |
| `go mod vendor -o dir` | Write the vendor tree to `dir` |

```sh
go mod edit -replace=example.com/m=../m
go mod edit -json
go mod vendor
go build -mod=vendor ./...
```

**Watch out:** `go mod edit` does not check that a module exists. Run `go mod tidy` afterward.

<DocLink href="https://pkg.go.dev/cmd/go#hdr-Edit_go_mod_from_tools_or_scripts" />

## List packages and modules (`go list`) {#list}

Print information about packages or modules. Use `-f` with a template or `-json` to select fields.

| Form | Meaning |
|---|---|
| `go list ./...` | Print the import path of each package in the module |
| `go list -f '{{.Dir}}' pkg` | Print a field with a `text/template` template |
| `go list -json ./...` | Print full package data as JSON |
| `go list -deps ./cmd/app` | Include all dependencies, in dependency order |
| `go list -test ./...` | Include the test variants of packages |
| `go list -m` | Print the main module path |
| `go list -m all` | Print the build list: all modules in the build |
| `go list -m -u all` | Show available upgrades |
| `go list -m -versions example.com/m` | List all known versions of a module |
| `go list -m -json example.com/m@latest` | Query a version; print module data as JSON |
| `go list -e` | Do not fail on packages with errors; report them in the output |
| `go list -find` | Find packages without resolving imports |

```sh
go list -f '{{.ImportPath}} {{.Dir}}' ./...
go list -m -u all
go list -deps -f '{{if not .Standard}}{{.ImportPath}}{{end}}' ./cmd/app
```

**Watch out:** `-m` changes the meaning of arguments from packages to modules. Do not mix them.

<DocLink href="https://pkg.go.dev/cmd/go#hdr-List_packages_or_modules" />

## Show documentation (`go doc`) {#doc}

Print documentation comments for a package, symbol, method, or field, from the terminal.

| Form | Meaning |
|---|---|
| `go doc` | Document the package in the current directory |
| `go doc fmt` | Document a package |
| `go doc fmt.Println` | Document a symbol |
| `go doc strings.Builder.WriteString` | Document a method |
| `go doc -all fmt` | Show all documentation of the package |
| `go doc -src fmt.Println` | Show the source code of the symbol |
| `go doc -short fmt` | Print one line per symbol |
| `go doc -u pkg` | Include unexported symbols |
| `go doc -c pkg.Sym` | Match case-sensitively |
| `go doc -cmd pkg` | Show exported symbols of a `main` package |
| `go doc -http fmt` | Start a local documentation server (Go 1.25+) |
| `go doc pkg@v1.2.3` | Document a package at a version (Go 1.27+) |
| `go doc -ex bytes` | Print the source of examples (Go 1.27+) |

```sh
go doc strings.Builder
go doc -all sort | less
go doc -src errors.Is
```

**Watch out:** With a name that starts with a capital letter, `go doc` looks in the current package first.

<DocLink href="https://pkg.go.dev/cmd/go#hdr-Show_documentation_for_package_or_symbol" />

## Environment (`go env`) {#env}

Print or change the settings of the go command. The page [Environment variables](../toolchain/environment#read-set) has details.

| Form | Meaning |
|---|---|
| `go env` | Print all settings as shell assignments |
| `go env GOPATH GOOS` | Print the value of each named variable on its own line |
| `go env -json` | Print the settings as JSON |
| `go env -w GOFLAGS=-mod=mod` | Save a default in the user config file |
| `go env -u GOFLAGS` | Remove a saved default |
| `go env -changed` | Print only settings that differ from the default (Go 1.23+) |

```sh
go env GOROOT GOMOD GOVERSION
go env -w GOPROXY=https://proxy.golang.org,direct
go env -u GOPROXY
```

**Watch out:** `go env -w` cannot set `GODEBUG`, `GOENV`, or `GOROOT`. The process environment wins over saved values.

<DocLink href="https://pkg.go.dev/cmd/go#hdr-Print_Go_environment_information" />

## Generate code (`go generate`) {#generate}

Run the commands that `//go:generate` comments name. The tool runs them by hand; `go build` never does.

| Form | Meaning |
|---|---|
| `go generate ./...` | Run the directives in all packages |
| `go generate -n` | Print the commands, do not run them |
| `go generate -x` | Print the commands as they run |
| `go generate -v` | Print the names of files as they are processed |
| `go generate -run regexp` | Run only directives whose text matches |
| `go generate -skip regexp` | Skip directives whose text matches (Go 1.20+) |
| `//go:generate cmd args` | Directive: a line comment at the start of a line in a `.go` file |

```go
package main

//go:generate stringer -type=Color

type Color int

const (
	Red Color = iota
	Green
)

func main() {}
```

```sh
go generate ./...
go generate -run stringer ./...
```

**Watch out:** The command runs in the package directory. The variables `$GOFILE`, `$GOPACKAGE`, and `$GOLINE` are available.

<DocLink href="https://pkg.go.dev/cmd/go#hdr-Generate_Go_files_by_processing_source" />

## Run tools (`go tool`) {#tool}

Run a tool of the Go distribution, or a tool that a `tool` directive in `go.mod` declares.

| Form | Meaning |
|---|---|
| `go tool` | List the known tools |
| `go tool pprof cpu.out` | Run a distribution tool |
| `go tool cover -html=c.out` | View a coverage profile |
| `go tool trace trace.out` | View an execution trace |
| `go tool compile -S file.go` | Run the compiler directly |
| `go tool nm app` | List the symbols of a binary |
| `go tool objdump app` | Disassemble a binary |
| `go tool dist list` | List all `GOOS/GOARCH` pairs |
| `go tool stringer` | Run a tool that `go.mod` declares (Go 1.24+) |
| `go tool -n pprof` | Print the command, do not run it |

```sh
go tool dist list
go tool cover -func=c.out
go tool pprof -http=:8080 cpu.out
```

**Watch out:** Name a `go.mod` tool by its full package path. The last path element works when it is unique.

<DocLink href="https://pkg.go.dev/cmd/go#hdr-Run_specified_go_tool" />

## Clean files (`go clean`) {#clean}

Remove object files and cached data. Use it to free disk space or to rule out a stale cache.

| Form | Meaning |
|---|---|
| `go clean` | Remove object files in the package directories |
| `go clean -cache` | Remove the whole build cache |
| `go clean -testcache` | Expire all cached test results |
| `go clean -modcache` | Remove the module download cache |
| `go clean -fuzzcache` | Remove the fuzz cache files |
| `go clean -i` | Also remove installed binaries |
| `go clean -r` | Apply to dependencies too |
| `go clean -n` | Print what would be removed |
| `go clean -x` | Print each remove command |

```sh
go clean -testcache
go clean -cache
go clean -modcache
```

**Watch out:** After `go clean -modcache`, the next build downloads every module again.

<DocLink href="https://pkg.go.dev/cmd/go#hdr-Remove_object_files_and_cached_files" />

## Print versions (`go version`) {#version}

Print the version of the go command, or the Go version and module data of compiled binaries.

| Form | Meaning |
|---|---|
| `go version` | Print the version of this toolchain |
| `go version app` | Print the Go version that built the binary `app` |
| `go version -m app` | Also print the embedded module versions and build settings |
| `go version -m -json app` | Print the build information as JSON |
| `go version -v dir` | Scan a directory; report files that are not Go binaries |

```sh
go version
go version -m ./app
go version -m $(which gopls)
```

**Watch out:** `go version -json` without `-m` gives an error.

<DocLink href="https://pkg.go.dev/cmd/go#hdr-Print_Go_version" />

## Workspaces (`go work`) {#work}

Manage a `go.work` file that joins several modules into one build. The page [go.work](../toolchain/go-work) has the file format.

| Form | Meaning |
|---|---|
| `go work init ./a ./b` | Create `go.work` with these module directories |
| `go work use ./c` | Add a module directory to `go.work` |
| `go work use -r .` | Add all modules below a directory |
| `go work edit -json` | Print `go.work` as JSON, or edit it from scripts |
| `go work sync` | Push the workspace build list back into each module |
| `go work vendor` | Write a `vendor` directory for the workspace |
| `GOWORK=off go build` | Ignore `go.work` for one command |

```sh
go work init ./api ./worker
go work use ./shared
go work sync
```

**Watch out:** Do not commit a `go.work` file that points outside the repository. It changes how others build.

<SinceBadge v="1.18" />

<DocLink href="https://pkg.go.dev/cmd/go#hdr-Workspace_maintenance" />

## Less common commands (`go bug`, `go telemetry`) {#other}

`go bug` opens a bug report. `go telemetry` shows or sets the telemetry mode of the Go tools.

| Form | Meaning |
|---|---|
| `go bug` | Open a bug report in the browser with system information filled in |
| `go telemetry` | Print the current telemetry mode |
| `go telemetry on` | Collect counters and upload them |
| `go telemetry local` | Collect counters on this machine; no upload |
| `go telemetry off` | Do not collect or upload |
| `go help topic` | Print help for a subcommand or topic such as `testflag`, `packages`, `modules` |

```sh
go telemetry local
go env GOTELEMETRY GOTELEMETRYDIR
go help testflag
```

**Watch out:** The default mode is `local`. Nothing leaves your machine until you run `go telemetry on`.

<SinceBadge v="1.23" />

<DocLink href="https://pkg.go.dev/cmd/go#hdr-Manage_telemetry_data_and_settings" />

## Package patterns (`./...`, `std`, `all`) {#patterns}

Most commands take a package list. A pattern selects packages by import path or by directory.

| Form | Meaning |
|---|---|
| `.` | The package in the current directory |
| `./...` | The current directory and all directories below it |
| `./cmd/...` | Packages below `cmd` |
| `example.com/m/...` | Every package of the module path prefix |
| `std` | The standard library packages |
| `cmd` | The commands of the Go distribution |
| `all` | All packages that the main module and its tests need |
| `work` | All packages of the main modules (Go 1.25+) |
| `tool` | All tools that `tool` directives declare (Go 1.24+) |
| `./pkg` | One package by relative directory |
| `net/http` | One package by import path |

```sh
go build ./...
go list std | head
go test ./internal/... ./cmd/...
```

**Watch out:** `./...` skips directories that start with `.` or `_`, and `testdata`. It also skips nested modules.

<DocLink href="https://pkg.go.dev/cmd/go#hdr-Package_lists_and_patterns" />
