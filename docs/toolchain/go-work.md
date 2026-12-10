---
title: go.work
---

# go.work

A `go.work` file joins several modules into one workspace. This page covers its directives, the `go work` commands, and `GOWORK`.

## Workspace modules (`use`) {#use}

The `use` directive lists a module directory. All listed modules become main modules of the workspace.

| Form | Meaning |
|---|---|
| `use ./app` | Add the module in directory `./app` |
| `use ( ... )` | A block with one directory on each line |
| `use .` | Add the module in the directory of `go.work` |

```gomod
go 1.24

use (
	./app
	./lib
)
```

**Watch out:** Each directory needs its own `go.mod` file. Paths are relative to the `go.work` file.

<SinceBadge v="1.18" />

<DocLink href="https://go.dev/ref/mod#go-work-file-use" />

## Go version (`go`) {#go}

The `go` directive sets the Go version of the workspace. It chooses language and GODEBUG defaults.

| Form | Meaning |
|---|---|
| `go 1.24.0` | Minimum Go version for the workspace (Go 1.21+ treats it as a strict minimum) |

```gomod
go 1.24.0

use ./app
```

**Watch out:** The workspace `go` line must be at least as high as the `go` line of each module that it uses.

<SinceBadge v="1.18" />

<DocLink href="https://go.dev/ref/mod#go-work-file-go" />

## Toolchain (`toolchain`) {#toolchain}

The `toolchain` directive suggests the lowest Go toolchain for the workspace.

| Form | Meaning |
|---|---|
| `toolchain go1.24.3` | Suggested minimum toolchain |

```gomod
go 1.23.0

toolchain go1.24.3

use ./app
```

**Watch out:** The line only has an effect when the default toolchain is older than the suggested one.

<SinceBadge v="1.21" />

<DocLink href="https://go.dev/ref/mod#go-work-file-toolchain" />

## Default GODEBUG settings (`godebug`) {#godebug}

The `godebug` directive sets GODEBUG defaults for the workspace.

| Form | Meaning |
|---|---|
| `godebug panicnil=1` | Set one setting |
| `godebug ( ... )` | A block with one setting on each line |

```gomod
go 1.23

godebug panicnil=1

use ./app
```

**Watch out:** In workspace mode, the go command ignores `godebug` lines in `go.mod` files.

<SinceBadge v="1.23" />

<DocLink href="https://go.dev/ref/mod#go-work-file-godebug" />

## Replace a module (`replace`) {#replace}

The `replace` directive in `go.work` has the same form as in `go.mod`. It applies to the whole workspace.

| Form | Meaning |
|---|---|
| `replace example.com/old v1.2.3 => example.com/new v1.4.0` | Replace one version |
| `replace example.com/old => ../old` | Replace all versions with a local directory |

```gomod
go 1.24

use ./app

replace example.com/old => ../old
```

**Watch out:** A `replace` in `go.work` overrides a `replace` of the same module in a `go.mod` file.

<SinceBadge v="1.18" />

<DocLink href="https://go.dev/ref/mod#go-work-file-replace" />

## Create a workspace (`go work init`) {#init}

`go work init` writes a new `go.work` file. It can add module directories at the same time.

| Form | Meaning |
|---|---|
| `go work init` | Create an empty `go.work` |
| `go work init ./app ./lib` | Create `go.work` with `use` lines for these directories |

```sh
go work init ./app ./lib
```

<SinceBadge v="1.18" />

<DocLink href="https://go.dev/ref/mod#go-work-init" />

## Add a module (`go work use`) {#work-use}

`go work use` adds directories to the `use` list of `go.work`.

| Form | Meaning |
|---|---|
| `go work use ./lib` | Add one directory |
| `go work use -r .` | Add every module below a directory |

```sh
go work use ./lib
go work use -r .
```

**Watch out:** If a listed directory no longer exists, `go work use` removes its line.

<SinceBadge v="1.18" />

<DocLink href="https://go.dev/ref/mod#go-work-use" />

## Sync dependencies (`go work sync`) {#sync}

`go work sync` copies the build list of the workspace back into the `go.mod` file of each module.

| Form | Meaning |
|---|---|
| `go work sync` | Raise dependency versions in each used module to the workspace versions |

```sh
go work sync
```

**Watch out:** The command can raise versions in a `go.mod` file. Review the change before you commit it.

<SinceBadge v="1.18" />

<DocLink href="https://go.dev/ref/mod#go-work-sync" />

## Edit from tools (`go work edit`) {#edit}

`go work edit` changes `go.work` from scripts. It does not read or change module files.

| Form | Meaning |
|---|---|
| `go work edit -use=./lib` | Add a `use` line |
| `go work edit -dropuse=./lib` | Remove a `use` line |
| `go work edit -go=1.24` | Set the `go` line |
| `go work edit -json` | Print the file as JSON |

```sh
go work edit -use=./lib
go work edit -json
```

<SinceBadge v="1.18" />

<DocLink href="https://go.dev/ref/mod#go-work-edit" />

## Vendor a workspace (`go work vendor`) {#vendor}

`go work vendor` copies all dependencies of the workspace into a `vendor` directory next to `go.work`.

| Form | Meaning |
|---|---|
| `go work vendor` | Create or update `vendor` for the workspace |

```sh
go work vendor
go build -mod=vendor ./...
```

<SinceBadge v="1.22" />

<DocLink href="https://pkg.go.dev/cmd/go#hdr-Make_vendored_copy_of_dependencies" />

## Select the file (`GOWORK`) {#gowork}

The `GOWORK` environment variable chooses the workspace file. The go command otherwise looks upward from the current directory.

| Form | Meaning |
|---|---|
| `GOWORK=off` | Ignore any `go.work` file |
| `GOWORK=/path/go.work` | Use this file |
| `go env GOWORK` | Print the file in use. It is empty outside workspace mode. |

```sh
GOWORK=off go build ./...
go env GOWORK
```

**Watch out:** Commit `go.work` only if all developers share the same layout. A file with local paths belongs in `.gitignore`. CI often sets `GOWORK=off`.

<DocLink href="https://pkg.go.dev/cmd/go#hdr-Workspace_maintenance" />
