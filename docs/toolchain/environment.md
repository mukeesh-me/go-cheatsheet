---
title: Environment variables
---

# Environment variables

Environment variables control the go command, the tools, and the runtime of compiled programs. For the commands that use them, see [go command](../toolchain/go-command).

## Read and set variables (`go env`) {#read-set}

Print the effective value of a variable, or save a default in the user config file.

| Form | Meaning |
|---|---|
| `go env` | Print all settings as shell assignments |
| `go env GOOS GOARCH` | Print the value of each named variable on its own line |
| `go env -json` | Print all settings as JSON |
| `go env -w NAME=value` | Save a default in the config file |
| `go env -u NAME` | Remove a saved default |
| `go env -changed` | Print only the settings that differ from the built-in default (Go 1.23+) |
| `GOENV` | Path of the config file; `off` ignores the file. `go env -w` cannot change it |
| `NAME=value go build` | Set a variable for one command; the process environment wins |

```sh
go env GOENV GOPATH
go env -w GOFLAGS=-mod=mod
go env -u GOFLAGS
go env -json GOROOT GOVERSION
```

```text
Default config file (os.UserConfigDir, then go/env):
Linux    $HOME/.config/go/env
macOS    $HOME/Library/Application Support/go/env
Windows  %AppData%\go\env
```

**Watch out:** Order of precedence: process environment, then the config file, then `$GOROOT/go.env`. `GODEBUG` cannot go in the file.

<DocLink href="https://pkg.go.dev/cmd/go#hdr-Print_Go_environment_information" />

## Target operating system (`GOOS`) {#goos}

Set the operating system that `go build` compiles for. The default is the host system.

| Form | Meaning |
|---|---|
| `GOOS=linux` | Linux |
| `GOOS=darwin` | macOS |
| `GOOS=windows` | Windows; the binary gets the `.exe` suffix |
| `GOOS=freebsd` | Also `netbsd`, `openbsd`, `dragonfly` |
| `GOOS=android`, `GOOS=ios` | Mobile targets; need cgo and a platform toolchain |
| `GOOS=js`, `GOOS=wasip1` | WebAssembly targets with `GOARCH=wasm` |
| `GOOS=aix`, `GOOS=illumos`, `GOOS=plan9`, `GOOS=solaris` | Other supported systems |
| `go tool dist list` | Print every valid `GOOS/GOARCH` pair |

```sh
GOOS=windows GOARCH=amd64 go build -o app.exe ./cmd/app
go tool dist list
go env GOHOSTOS
```

**Watch out:** `GOOS` also selects files with names such as `file_linux.go` and `//go:build linux` constraints.

<DocLink href="https://pkg.go.dev/cmd/go#hdr-Environment_variables" />

## Target architecture (`GOARCH`) {#goarch}

Set the processor architecture that `go build` compiles for. The default is the host architecture.

| Form | Meaning |
|---|---|
| `GOARCH=amd64` | 64-bit x86 |
| `GOARCH=arm64` | 64-bit ARM; Apple silicon and most ARM servers |
| `GOARCH=386` | 32-bit x86 |
| `GOARCH=arm` | 32-bit ARM; also set `GOARM` |
| `GOARCH=riscv64` | 64-bit RISC-V |
| `GOARCH=ppc64`, `GOARCH=ppc64le` | PowerPC 64-bit, big and little endian |
| `GOARCH=s390x` | IBM Z |
| `GOARCH=loong64` | LoongArch 64-bit |
| `GOARCH=mips`, `GOARCH=mipsle`, `GOARCH=mips64`, `GOARCH=mips64le` | MIPS variants |
| `GOARCH=wasm` | WebAssembly; use with `GOOS=js` or `GOOS=wasip1` |

```sh
GOOS=linux GOARCH=arm64 go build -o app-arm64 ./cmd/app
GOOS=wasip1 GOARCH=wasm go build -o app.wasm ./cmd/app
```

**Watch out:** Not every `GOOS/GOARCH` pair exists. Use `go tool dist list` to see the valid pairs.

<DocLink href="https://pkg.go.dev/cmd/go#hdr-Environment_variables" />

## Enable cgo (`CGO_ENABLED`) {#cgo-enabled}

Control whether the build may use cgo, which calls C code. Set it to `0` for a static pure Go binary.

| Form | Meaning |
|---|---|
| `CGO_ENABLED=1` | Allow cgo; packages with `import "C"` compile |
| `CGO_ENABLED=0` | Disable cgo; use pure Go code where it exists |
| `CGO_ENABLED` unset | Native build: `1` when a C compiler is found, otherwise `0` (Go 1.20+) |
| `CGO_ENABLED` unset, cross build | `0`, because no C toolchain for the target is known |
| `go env CGO_ENABLED` | Show the effective value |

```sh
CGO_ENABLED=0 go build -o app ./cmd/app
CGO_ENABLED=1 CC=clang go build ./cmd/app
go env CGO_ENABLED CC
```

**Watch out:** With `CGO_ENABLED=0`, files that import `"C"` are excluded. Packages such as `net` use their pure Go code.

<DocLink href="https://pkg.go.dev/cmd/cgo" />

## Workspace and install path (`GOPATH`) {#gopath}

`GOPATH` holds the module cache, installed commands, and the source tree of GOPATH mode.

| Form | Meaning |
|---|---|
| `GOPATH` | List of directories; default `$HOME/go` |
| `$GOPATH/pkg/mod` | Module download cache; default value of `GOMODCACHE` |
| `$GOPATH/bin` | Installed commands when `GOBIN` is not set |
| `$GOPATH/src` | Source tree of GOPATH mode; not used with modules |
| `GO111MODULE=on` | Always use module mode (the default) |
| `go env GOPATH` | Print the effective value |

```sh
go env GOPATH
export PATH="$PATH:$(go env GOPATH)/bin"
```

**Watch out:** Do not put module code in `$GOPATH/src`. Modules can live in any directory.

<DocLink href="https://pkg.go.dev/cmd/go#hdr-GOPATH_environment_variable" />

## Install directory (`GOBIN`) {#gobin}

Set the directory where `go install` writes executables.

| Form | Meaning |
|---|---|
| `GOBIN=/path` | Install commands into this directory; must be an absolute path |
| `GOBIN` unset | Use `$GOPATH/bin`, or `$HOME/go/bin` when `GOPATH` is also unset |
| `GOBIN=$PWD/bin go install ./cmd/app` | Install into a project directory for one command |
| `go env -w GOBIN=/path` | Save the setting |

```sh
go env GOBIN GOPATH
GOBIN=$HOME/bin go install ./cmd/app
```

**Watch out:** `GOBIN` must be an absolute path. Commands outside `GOBIN` and `PATH` do not run by name.

<DocLink href="https://pkg.go.dev/cmd/go#hdr-Compile_and_install_packages_and_dependencies" />

## Module proxy (`GOPROXY`) {#goproxy}

Set the list of module proxies that the go command asks for modules. Entries are separated by `,` or `|`.

| Form | Meaning |
|---|---|
| `GOPROXY=https://proxy.golang.org,direct` | The default: the Google proxy, then the version control system |
| `GOPROXY=direct` | Fetch from version control, never from a proxy |
| `GOPROXY=off` | Do not download; only the module cache is used |
| `GOPROXY=file:///path/to/cache` | Use a directory as a proxy; good for offline work |
| `GOPROXY=https://corp.example/go,https://proxy.golang.org` | A company proxy first, then the public one |
| `,` between entries | Try the next entry only after a 404 or 410 answer |
| `\|` between entries | Try the next entry after any error |

```sh
go env -w GOPROXY=https://proxy.golang.org,direct
GOPROXY=off go build ./...
GOFLAGS=-mod=mod GOPROXY=direct go get example.com/m@latest
```

**Watch out:** `GOPROXY=off` makes a missing module an error, not a download.

<DocLink href="https://go.dev/ref/mod#environment-variables" />

## Private modules (`GOPRIVATE`) {#goprivate}

List module path prefixes that are private. The go command skips the proxy and the checksum database for them.

| Form | Meaning |
|---|---|
| `GOPRIVATE=corp.example/*` | Glob patterns of module path prefixes, separated by commas |
| `GOPRIVATE=github.com/org/*,gitlab.example/team` | More than one pattern |
| `GONOPROXY` | Prefixes that never use a proxy; defaults to `GOPRIVATE` |
| `GONOSUMDB` | Prefixes that skip the checksum database; defaults to `GOPRIVATE` |
| `GOINSECURE` | Prefixes that may use HTTP or skip certificate checks |
| `go env -w GOPRIVATE=corp.example/*` | Save the setting |

```sh
go env -w GOPRIVATE=github.com/myorg/*
GOPRIVATE=corp.example/* go get corp.example/lib@latest
git config --global url."git@github.com:".insteadOf "https://github.com/"
```

**Watch out:** `GOPRIVATE` patterns use `path.Match` syntax, and a pattern matches a path prefix. Setting it does not set up credentials.

<DocLink href="https://go.dev/ref/mod#private-modules" />

## Default flags (`GOFLAGS`) {#goflags}

Set flags that the go command applies to every command that knows them. Entries use `-flag=value` form, separated by spaces.

| Form | Meaning |
|---|---|
| `GOFLAGS=-mod=vendor` | Always build from the `vendor` directory |
| `GOFLAGS=-trimpath` | Always remove local paths from binaries |
| `GOFLAGS="-tags=integration -race"` | Several flags, separated by spaces |
| `GOFLAGS=-count=1` | A flag that only some commands (`go test`) know |
| `go env -w GOFLAGS=-mod=mod` | Save the setting in the config file |

```sh
go env -w GOFLAGS=-trimpath
GOFLAGS=-mod=mod go list -m all
go env GOFLAGS
```

**Watch out:** A flag on the command line overrides `GOFLAGS`. Values with spaces do not work in `GOFLAGS`.

<DocLink href="https://pkg.go.dev/cmd/go#hdr-Environment_variables" />

## Toolchain selection (`GOTOOLCHAIN`) {#gotoolchain}

Choose which Go toolchain the go command runs. The command can switch to the version that `go.mod` needs.

| Form | Meaning |
|---|---|
| `GOTOOLCHAIN=auto` | The default: use the local toolchain; download a newer one when `go.mod` needs it |
| `GOTOOLCHAIN=local` | Always use the toolchain that came with the `go` binary |
| `GOTOOLCHAIN=go1.24.3` | Use exactly this version; download it when absent |
| `GOTOOLCHAIN=go1.24.3+auto` | Use at least this version; may switch to a newer one |
| `GOTOOLCHAIN=path` | Search `PATH` for a suitable `go` program; no download |
| `GOTOOLCHAIN=local+path` | Same as `path` |
| `go get toolchain@patch` | Update the `toolchain` line of `go.mod` |

```sh
go env GOTOOLCHAIN
GOTOOLCHAIN=local go version
GOTOOLCHAIN=go1.24.3 go version
```

**Watch out:** With `auto`, a `go` line newer than the local toolchain causes a download. It is not an error.

<SinceBadge v="1.21" />

<DocLink href="https://go.dev/doc/toolchain#select" />

## Runtime debug settings (`GODEBUG`) {#godebug}

Set a comma-separated list of `name=value` settings. The runtime and standard library read them.

| Form | Meaning |
|---|---|
| `GODEBUG=name=value,name2=value2` | Set several settings in the environment |
| `//go:debug name=value` | Source directive at the top of a `main` package file (Go 1.21+) |
| `godebug name=value` | `go.mod` or `go.work` directive (Go 1.23+) |
| `godebug default=go1.21` | Use the `GODEBUG` defaults of an older Go version |
| `GODEBUG=panicnil=1` | Behavior change: `panic(nil)` does not become a run-time error (Go 1.21+) |
| `GODEBUG=containermaxprocs=0` | Behavior change: ignore cgroup CPU limits for `GOMAXPROCS` (Go 1.25+) |
| `GODEBUG=updatemaxprocs=0` | Behavior change: do not update `GOMAXPROCS` while running (Go 1.25+) |
| `GODEBUG=gctrace=1` | Diagnostic: print one line per garbage collection |
| `GODEBUG=schedtrace=1000` | Diagnostic: print scheduler state every 1000 ms |

```go
//go:debug panicnil=1
package main

import "fmt"

func main() {
	defer func() { fmt.Println("recovered:", recover()) }()
	panic(nil)
}

// Output:
// recovered: <nil>
```

```sh
GODEBUG=gctrace=1 ./app
GODEBUG=http2client=0 ./app
```

**Watch out:** The setting `asynctimerchan` was removed in Go 1.27. Behavior settings that exist for compatibility can be removed later.

<DocLink href="https://go.dev/doc/godebug" />

## Toolchain experiments (`GOEXPERIMENT`) {#goexperiment}

Turn toolchain experiments on or off at build time. This variable is meant for development of the toolchain.

| Form | Meaning |
|---|---|
| `GOEXPERIMENT=name` | Enable an experiment |
| `GOEXPERIMENT=noname` | Disable an experiment that is on by default |
| `GOEXPERIMENT=a,b` | Several experiments, separated by commas |
| `go env GOEXPERIMENT` | Print the experiments that this toolchain enables |
| `GOROOT/src/internal/goexperiment/flags.go` | The source file that lists the valid experiments |

```sh
go env GOEXPERIMENT
GOEXPERIMENT=nogreenteagc go build ./...
```

**Watch out:** Experiments can change or disappear in any release. Do not rely on them in production builds.

<DocLink href="https://pkg.go.dev/cmd/go#hdr-Environment_variables" />

## Processor limit (`GOMAXPROCS`) {#gomaxprocs}

Set the maximum number of operating system threads that run Go code at the same time.

| Form | Meaning |
|---|---|
| `GOMAXPROCS=n` | Fix the limit to `n`; this turns off the automatic updates below |
| `GOMAXPROCS` unset | Number of logical CPUs available to the process |
| Unset, in a Linux container | The lower of the CPU count and the cgroup CPU limit (Go 1.25+) |
| Unset, while running | The runtime checks again and updates the value (Go 1.25+) |
| `runtime.GOMAXPROCS(0)` | Read the current value without a change |
| `runtime.GOMAXPROCS(n)` | Set the value at run time; returns the previous one |

```go
package main

import (
	"fmt"
	"runtime"
)

func main() {
	fmt.Println(runtime.GOMAXPROCS(0) >= 1)
}

// Output:
// true
```

**Watch out:** The cgroup limit is the CPU limit, not the CPU request. Go 1.24 and earlier ignore both.

<DocLink href="https://pkg.go.dev/runtime#hdr-Environment_Variables" />

## Garbage collector target (`GOGC`) {#gogc}

Set the garbage collection target percentage. A higher value uses more memory and collects less often.

| Form | Meaning |
|---|---|
| `GOGC=100` | The default: collect when new data equals the live data |
| `GOGC=200` | Collect less often; use about twice the heap growth |
| `GOGC=50` | Collect more often; use less memory |
| `GOGC=off` | Disable the collector, unless `GOMEMLIMIT` applies |
| `debug.SetGCPercent(n)` | Change the value at run time; returns the old value |

```sh
GOGC=200 ./app
GOGC=off GOMEMLIMIT=2GiB ./app
```

**Watch out:** `GOGC=off` without a memory limit lets the heap grow until the process runs out of memory.

<DocLink href="https://pkg.go.dev/runtime#hdr-Environment_Variables" />

## Soft memory limit (`GOMEMLIMIT`) {#gomemlimit}

Set a soft limit for memory that the runtime manages. The collector works harder near the limit.

| Form | Meaning |
|---|---|
| `GOMEMLIMIT=512MiB` | Limit in bytes with a suffix: `B`, `KiB`, `MiB`, `GiB`, `TiB` |
| `GOMEMLIMIT=1073741824` | Limit as a plain number of bytes |
| `GOMEMLIMIT` unset | No limit; the value is `math.MaxInt64` |
| `debug.SetMemoryLimit(n)` | Set the limit at run time; a negative `n` only reads it |

```go
package main

import (
	"fmt"
	"math"
	"runtime/debug"
)

func main() {
	fmt.Println(debug.SetMemoryLimit(-1) == math.MaxInt64)
}

// Output:
// true
```

```sh
GOMEMLIMIT=512MiB ./app
```

**Watch out:** The limit is soft. The program can exceed it, and memory outside the Go runtime does not count.

<SinceBadge v="1.19" />

<DocLink href="https://pkg.go.dev/runtime#hdr-Environment_Variables" />

## Failure output (`GOTRACEBACK`) {#gotraceback}

Control how much a program prints when it fails with an unrecovered panic or a run-time error.

| Form | Meaning |
|---|---|
| `GOTRACEBACK=none` | Print no goroutine stack traces |
| `GOTRACEBACK=single` | The default: print the failing goroutine only |
| `GOTRACEBACK=all` | Print all user goroutines |
| `GOTRACEBACK=system` | Also print run-time frames and internal goroutines |
| `GOTRACEBACK=crash` | As `system`, then crash in a system way, such as a core dump on Unix |

```sh
GOTRACEBACK=all ./app
GOTRACEBACK=crash ./app
```

**Watch out:** A failure exits with code 2. `crash` can write core files, so use it with care in production.

<DocLink href="https://pkg.go.dev/runtime#hdr-Environment_Variables" />

## Module download variables (`GOSUMDB`, `GOVCS`, `GOAUTH`, `GOMODCACHE`, `GOWORK`) {#module-vars}

More variables for downloading, checking, and caching modules, and for workspaces.

| Form | Meaning |
|---|---|
| `GOSUMDB` | Checksum database name, with an optional key and URL; `off` disables checks; default `sum.golang.org` |
| `GONOSUMDB` | Prefixes that skip the checksum database; see `GOPRIVATE` |
| `GONOPROXY` | Prefixes fetched directly, not through a proxy; see `GOPRIVATE` |
| `GOINSECURE` | Prefixes that may be fetched over HTTP; the checksum database still applies |
| `GOVCS` | Which version control commands may run for which servers, for example `github.com:git,*:off` |
| `GOAUTH` | Authentication for private modules (Go 1.24+) |
| `GOMODCACHE` | Directory of the module cache; default `$GOPATH/pkg/mod` |
| `GOWORK` | Path of a `go.work` file; `off` disables workspace mode (Go 1.18+) |
| `GO111MODULE` | `on`, `off`, or `auto`; module mode is on by default |
| `GIT_ALLOW_PROTOCOL` | Git variable: colon-separated schemes that `go get` may use |

```sh
go env -w GOSUMDB=off
GOWORK=off go build ./...
GOVCS='github.com:git,evil.example:off' go get example.com/m@latest
```

**Watch out:** `GOSUMDB=off` removes a security check. Prefer `GOPRIVATE` for private modules.

<DocLink href="https://go.dev/ref/mod#environment-variables" />

## Build and tool variables (`GOROOT`, `GOCACHE`, `GOTMPDIR`, `GOFIPS140`) {#build-vars}

Variables for the location of the Go tree, the build cache, temporary files, and special build modes.

| Form | Meaning |
|---|---|
| `GOROOT` | Root of the Go tree; the default is the tree of the running go command |
| `GOCACHE` | Build cache directory; absolute path |
| `GOCACHEPROG` | Command that implements an external build cache (stable since Go 1.24) |
| `GOTMPDIR` | Directory for temporary files of the go command; overrides `/tmp` |
| `GOCOVERDIR` | Directory where a `go build -cover` binary writes coverage data (Go 1.20+) |
| `GOFIPS140` | FIPS 140-3 mode for builds: `off`, `latest`, or a version (Go 1.24+) |
| `GO_EXTLINK_ENABLED` | `0` or `1`: turn external linking off or on with `-linkmode=auto` |
| `GCCGO` | The `gccgo` command for `go build -compiler=gccgo` |
| `GCCGOTOOLDIR` | Directory of the tools of `gccgo`, such as `cgo` |

```sh
go env GOROOT GOCACHE GOTMPDIR
GOCACHE=$PWD/.cache go build ./...
go build -cover -o app . && GOCOVERDIR=cov ./app
```

**Watch out:** Do not set `GOROOT` by hand unless you know why. A wrong value breaks the standard library lookup.

<DocLink href="https://pkg.go.dev/cmd/go#hdr-Environment_variables" />

## cgo variables (`CC`, `CXX`, `CGO_CFLAGS`, `CGO_LDFLAGS`) {#cgo-vars}

Variables for the C compilers and flags that cgo uses. `CGO_ENABLED` has [its own entry](#cgo-enabled).

| Form | Meaning |
|---|---|
| `CC` | C compiler command |
| `CXX` | C++ compiler command |
| `FC` | Fortran compiler command |
| `AR` | Archive tool, for builds with `gccgo` |
| `PKG_CONFIG` | Path of the `pkg-config` program |
| `CGO_CFLAGS` | Flags for C compilation |
| `CGO_CPPFLAGS` | Flags for the C preprocessor |
| `CGO_CXXFLAGS` | Flags for C++ compilation |
| `CGO_FFLAGS` | Flags for Fortran compilation |
| `CGO_LDFLAGS` | Flags for the linker |
| `CGO_CFLAGS_ALLOW` | Regular expression: extra flags allowed in `#cgo CFLAGS` lines |
| `CGO_CFLAGS_DISALLOW` | Regular expression: flags not allowed in `#cgo CFLAGS` lines |
| `CGO_CPPFLAGS_ALLOW`, `CGO_CXXFLAGS_ALLOW`, `CGO_FFLAGS_ALLOW`, `CGO_LDFLAGS_ALLOW` | The same allow list for the other flag kinds |
| `CGO_CPPFLAGS_DISALLOW`, `CGO_CXXFLAGS_DISALLOW`, `CGO_FFLAGS_DISALLOW`, `CGO_LDFLAGS_DISALLOW` | The same deny list for the other flag kinds |

```sh
CC=clang CGO_CFLAGS="-O2 -g" go build ./...
CGO_LDFLAGS="-L/opt/lib" go build ./...
```

**Watch out:** The `_ALLOW` and `_DISALLOW` variables apply to `#cgo` source lines. They do not apply to the matching `CGO_*FLAGS` variables.

<DocLink href="https://pkg.go.dev/cmd/cgo" />

## Architecture variables (`GOAMD64`, `GOARM`, `GOARM64`, `GO386`) {#arch-vars}

Select the instruction set level for a target architecture. A higher level runs on fewer machines.

| Form | Meaning |
|---|---|
| `GOAMD64` | For `amd64`: `v1` (default), `v2`, `v3`, `v4` (Go 1.18+) |
| `GOARM` | For `arm`: `5`, `6`, `7`; add `,softfloat` or `,hardfloat` |
| `GOARM64` | For `arm64`: `v8.0` (default), `v8.1` to `v8.9`, `v9.0` to `v9.5`; add `,lse` or `,crypto` (Go 1.23+) |
| `GO386` | For `386`: `sse2` (default) or `softfloat` |
| `GOMIPS` | For `mips` and `mipsle`: `hardfloat` (default) or `softfloat` |
| `GOMIPS64` | For `mips64` and `mips64le`: `hardfloat` (default) or `softfloat` |
| `GOPPC64` | For `ppc64` and `ppc64le`: `power8` (default), `power9`, `power10` |
| `GORISCV64` | For `riscv64`: `rva20u64` (default), `rva22u64`, `rva23u64` (Go 1.23+; `rva23u64` since Go 1.25) |
| `GOWASM` | For `wasm`: list of experimental features, `satconv`, `signext` |

```sh
GOARCH=amd64 GOAMD64=v3 go build -o app-v3 ./cmd/app
GOOS=linux GOARCH=arm GOARM=7 go build -o app-arm ./cmd/app
```

**Watch out:** A binary built for `GOAMD64=v3` fails on a CPU that lacks the v3 features.

<DocLink href="https://pkg.go.dev/cmd/go#hdr-Environment_variables" />

## Values that go env reports (`GOMOD`, `GOVERSION`, `GOHOSTOS`) {#reported}

These values come from `go env` but are not read from the environment. You cannot set them.

| Form | Meaning |
|---|---|
| `GOMOD` | Absolute path of the `go.mod` of the main module; `/dev/null` (`NUL` on Windows) with no `go.mod`; empty in GOPATH mode |
| `GOVERSION` | Version of the Go tree, as `runtime.Version` reports it |
| `GOEXE` | Executable suffix: `.exe` on Windows, empty elsewhere |
| `GOHOSTOS` | `GOOS` of the toolchain binaries |
| `GOHOSTARCH` | `GOARCH` of the toolchain binaries |
| `GOTOOLDIR` | Directory of the tools such as `compile` and `cover` |
| `GOGCCFLAGS` | Arguments that the go command passes to `CC` |
| `GOTELEMETRY` | Telemetry mode: `off`, `local`, or `on` (Go 1.23+) |
| `GOTELEMETRYDIR` | Directory where telemetry data is written (Go 1.23+) |

```sh
go env GOMOD GOVERSION GOHOSTOS GOHOSTARCH
go env -json GOEXE GOTOOLDIR
```

**Watch out:** `go env -w GOMOD=...` has no effect. These values describe the current state.

<DocLink href="https://pkg.go.dev/cmd/go#hdr-Environment_variables" />
