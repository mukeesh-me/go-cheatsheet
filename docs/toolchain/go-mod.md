---
title: go.mod
---

# go.mod

The `go.mod` file describes one module: its path, its Go version, and its dependencies. This page covers each directive, version queries, `go.sum`, and version naming.

## Module path (`module`) {#module}

The `module` directive gives the module path. Every import path in the module starts with it.

| Form | Meaning |
|---|---|
| `module example.com/app` | Sets the module path |
| `module example.com/app/v2` | A path with a major version suffix for v2 and later |
| `// Deprecated: reason` | A comment above `module` that marks the module as deprecated |

```gomod
// Deprecated: use example.com/app/v2 instead.
module example.com/app

go 1.21
```

**Watch out:** Each `go.mod` file has exactly one `module` line. The deprecation comment must be a paragraph that starts with `Deprecated:`.

<DocLink href="https://go.dev/ref/mod#go-mod-file-module" />

## Go version (`go`) {#go}

The `go` directive sets the minimum Go version for the module. It also selects language and GODEBUG defaults.

| Form | Meaning |
|---|---|
| `go 1.21.0` | Minimum Go version. Older toolchains cannot use this module (Go 1.21+). |
| `go 1.22` | Language version of the module. It controls rules such as loop variable scope. |

```gomod
module example.com/app

go 1.24.0
```

**Watch out:** Since Go 1.21 the `go` line is a strict requirement. The go command can fetch a newer toolchain when the line asks for one.

<SinceBadge v="1.21" />

<DocLink href="https://go.dev/ref/mod#go-mod-file-go" />

## Toolchain (`toolchain`) {#toolchain}

The `toolchain` directive suggests the lowest Go toolchain to run. It can be newer than the `go` line.

| Form | Meaning |
|---|---|
| `toolchain go1.24.3` | Suggested minimum toolchain. It cannot be older than the `go` line. |

```gomod
module example.com/app

go 1.23.0

toolchain go1.24.3
```

**Watch out:** The `toolchain` line does nothing when the running go command is already newer than the line.

<SinceBadge v="1.21" />

<DocLink href="https://go.dev/ref/mod#go-mod-file-toolchain" />

## Dependencies (`require`) {#require}

The `require` directive lists a module and the minimum version that the build needs.

| Form | Meaning |
|---|---|
| `require example.com/lib v1.2.3` | One direct dependency |
| `require ( ... )` | A block with one requirement on each line |
| `// indirect` | A comment for a module that no package of this module imports |

```gomod
module example.com/app

go 1.21

require example.com/lib v1.2.3

require (
	example.com/other v0.4.0
	example.com/dep v1.0.1 // indirect
)
```

**Watch out:** The go command adds and removes `// indirect` for you. Run `go mod tidy` to keep the list correct.

<DocLink href="https://go.dev/ref/mod#go-mod-file-require" />

## Replace a module (`replace`) {#replace}

The `replace` directive swaps the content of a module version with another module or a local directory.

| Form | Meaning |
|---|---|
| `replace example.com/old v1.2.3 => example.com/new v1.4.0` | Replace one version |
| `replace example.com/old => example.com/new v1.4.0` | Replace all versions |
| `replace example.com/old => ../old` | Replace with a local directory. The path starts with `./`, `../`, or `/`. |

```gomod
module example.com/app

go 1.21

require example.com/old v1.2.3

replace example.com/old => ../old

replace example.com/lib v1.0.0 => example.com/fork v1.0.1
```

**Watch out:** Only the `replace` lines of the main module count. A local directory needs its own `go.mod` file.

<DocLink href="https://go.dev/ref/mod#go-mod-file-replace" />

## Exclude a version (`exclude`) {#exclude}

The `exclude` directive stops the go command from loading one version of a module.

| Form | Meaning |
|---|---|
| `exclude example.com/lib v1.3.0` | Do not use this version |
| `exclude ( ... )` | A block with one version on each line |

```gomod
module example.com/app

go 1.21

exclude example.com/lib v1.3.0
```

**Watch out:** Only the main module can exclude versions. A requirement on an excluded version is ignored, so `go mod tidy` can add a higher version.

<DocLink href="https://go.dev/ref/mod#go-mod-file-exclude" />

## Retract a version (`retract`) {#retract}

The `retract` directive tells users not to use a version of your own module. Publish a new version to apply it.

| Form | Meaning |
|---|---|
| `retract v1.0.1` | Retract one version |
| `retract [v1.0.0, v1.1.0]` | Retract a range, both ends included |
| `// reason` | A comment above or beside the directive. The go command shows it. |

```gomod
module example.com/lib

go 1.21

// Published by mistake.
retract v1.0.1

retract [v1.0.0, v1.1.0] // Broken build.
```

**Watch out:** A retracted version stays available to builds that already use it. It does not appear in `@latest` results.

<DocLink href="https://go.dev/ref/mod#go-mod-file-retract" />

## Tool dependencies (`tool`) {#tool}

The `tool` directive records a package that the module uses as a command. Run it with `go tool`.

| Form | Meaning |
|---|---|
| `tool example.com/cmd/gen` | Tracks a main package in the module graph |
| `tool ( ... )` | A block with one package on each line |

```gomod
module example.com/app

go 1.24

tool example.com/cmd/gen

require example.com/cmd v1.0.0
```

```sh
go get -tool example.com/cmd/gen@latest
go tool gen
```

**Watch out:** The path is a package path, not a module path. The module that holds it still needs a `require` line.

<SinceBadge v="1.24" />

<DocLink href="https://go.dev/ref/mod#go-mod-file-tool" />

## Default GODEBUG settings (`godebug`) {#godebug}

The `godebug` directive sets GODEBUG defaults for the main packages of the module.

| Form | Meaning |
|---|---|
| `godebug panicnil=1` | Set one setting |
| `godebug default=go1.21` | Take all defaults of an older Go version |
| `godebug ( ... )` | A block with one setting on each line |

```gomod
module example.com/app

go 1.23

godebug (
	default=go1.21
	panicnil=1
)
```

**Watch out:** The go command reads `godebug` lines only from the main module. An unknown setting is an error.

<SinceBadge v="1.23" />

<DocLink href="https://go.dev/ref/mod#go-mod-file-godebug" />

## Ignore directories (`ignore`) {#ignore}

The `ignore` directive makes the go command skip a directory when it expands `./...` and similar patterns.

| Form | Meaning |
|---|---|
| `ignore ./node_modules` | Skip this directory and all below it |
| `ignore ( ... )` | A block with one directory on each line |

```gomod
module example.com/app

go 1.25

ignore ./node_modules

ignore (
	./testdata/big
	./third_party
)
```

**Watch out:** The directive affects only package patterns such as `./...` and `all`.

<SinceBadge v="1.25" />

<DocLink href="https://go.dev/ref/mod#go-mod-file-ignore" />

## Version queries (`go get`) {#version-queries}

A version query follows `@` in `go get`. It names a version, or a rule to choose one.

| Form | Meaning |
|---|---|
| `@latest` | Highest release version. A pre-release is used only if no release exists. |
| `@v1.2.3` | This exact version |
| `@v1.2` | Highest version with this prefix |
| `@<commit>` | A commit hash. The go command makes a pseudo-version. |
| `@<branch>` | The tip of a branch or tag name |
| `@upgrade` | The highest version that is not lower than the current one |
| `@patch` | The latest patch release of the current minor version |
| `@none` | Remove the module from the requirements |
| `@<v1.5.0` | The highest version below `v1.5.0`. `@>v1.2.0` picks the lowest version above. |

```sh
go get example.com/lib@latest
go get example.com/lib@v1.2.3
go get example.com/lib@upgrade
go get example.com/lib@none
```

**Watch out:** In most shells, quote a comparison query such as `'example.com/lib@<v1.5.0'`. Without quotes, `<` is a redirect.

<DocLink href="https://go.dev/ref/mod#version-queries" />

## Checksums (`go.sum`) {#go-sum}

The `go.sum` file holds cryptographic hashes of module content. The go command checks downloads against it.

| Form | Meaning |
|---|---|
| `go.sum` | One line per module version and hash. It is not a lock file. |
| `h1:...` | Hash of the module content |
| `/go.mod h1:...` | Hash of only the `go.mod` file of that version |

```text
example.com/lib v1.2.3 h1:AbCd...=
example.com/lib v1.2.3/go.mod h1:EfGh...=
```

**Watch out:** Commit `go.sum` with `go.mod`. Do not edit it by hand: run `go mod tidy`. See the go command page for `go mod verify`.

<DocLink href="https://go.dev/ref/mod#go-sum-files" />

## Major version suffixes (`/v2`) {#major-version-suffix}

A module at version 2 or higher adds `/vN` to its module path. The suffix is part of every import path.

| Form | Meaning |
|---|---|
| `module example.com/lib/v2` | Module path for major version 2 |
| `import "example.com/lib/v2/sub"` | Import a package of the v2 module |
| `v0.x.y`, `v1.x.y` | No suffix |

```gomod
module example.com/app

go 1.21

require (
	example.com/lib v1.9.0
	example.com/lib/v2 v2.1.0
)
```

**Watch out:** `v1` and `v2` of one library are two different modules. A program can use both at the same time.

<DocLink href="https://go.dev/ref/mod#major-version-suffixes" />

## Pseudo-versions {#pseudo-versions}

A pseudo-version names one commit in a form that sorts like a version. The go command writes it for you.

| Form | Meaning |
|---|---|
| `v0.0.0-20191109021931-daa7c04131f5` | Commit with no earlier tag |
| `v1.2.4-0.20191109021931-daa7c04131f5` | Commit after the tag `v1.2.3` |
| `v1.2.3-pre.0.20191109021931-daa7c04131f5` | Commit after the pre-release tag `v1.2.3-pre` |

```sh
go get example.com/lib@daa7c04131f5
```

**Watch out:** The time part is UTC as `yyyymmddhhmmss`. The last part is the first 12 characters of the commit hash.

<DocLink href="https://go.dev/ref/mod#pseudo-versions" />
