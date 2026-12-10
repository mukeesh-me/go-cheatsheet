# Progress

The work log required by SPEC.md section 15. Newest session first.

## Current phase

**Phase 3: Toolchain and Standard Library Index.** Complete. All phases of SPEC.md section 14 are done. Stopped for owner review (SPEC.md section 15, rule 4).

| Exit criterion (SPEC.md section 14) | State |
|---|---|
| All pages in section 7.4 | Done: 7 pages, 108 entries |
| The generated page in section 7.5 | Done: 181 packages |
| Every standard library package appears with a working link | Done: `checklinks` fetched all 181 package pages online, 0 errors |

### Definition of done (SPEC.md section 16)

| Condition | State |
|---|---|
| 1. Builds locally and deploys to GitHub Pages | Done. The Deploy workflow has deployed every commit of `main` to https://mukeesh-me.github.io/go-cheatsheet/. The Phase 3 commit deploys when it is pushed. |
| 2. Sidebar, outline, search, light and dark themes, mobile layout | Done: `npm run test:ui` 14/14 |
| 3. `checksyntaxmap`, `checksymbols`, `checkbuiltins`, `checkhelpers` at 100% | Done: 166/166, 73/73, 53/53, 231/231 (and `checktoolchain` 181/181) |
| 4. All snippets pass `checksnippets` on Go 1.27 | Done: 602/602 |
| 5. Standard library index lists every public package with a working link | Done: 181 packages, all links fetched online |
| 6. Search test of section 9 | Done: 20/20 |
| 7. No `<!-- VERIFY -->` marks | Done: 0 |
| 8. README: setup, deployment, specification update | Done |

Open items that only the owner can close:

1. The one-week trial of the entry format (Phase 0, exit criterion 3) did not happen.
2. SPEC.md section 11, rule 6: add a non-blocking CI job for Go 1.28 when it has a release candidate. On 2026-12-10, https://go.dev/dl/ lists no Go 1.28 release candidate.
3. SPEC.md version 1.1 applies the changes that the earlier sessions proposed (see the change log at the end of SPEC.md). Revert them if you do not agree.
4. SPEC.md still has `[OWNER: fill in]` in the Owner field.

## Session 2026-12-10 (4): Phase 3 toolchain and wrap-up

### Pages written

7 new pages in `docs/toolchain/`, 108 entries. Three workers wrote the pages in parallel; the lead built the tools, reviewed every **Watch out** line, and merged.

| Page | Entries | Page | Entries |
|---|---|---|---|
| go-command | 25 | build-constraints | 11 |
| go-mod | 14 | testing | 19 |
| go-work | 11 | environment | 21 |
| conventions | 7 | | |

Regenerated: `docs/stdlib.md` (181 packages, unchanged), `docs/symbols.md`, `docs/builtins/a-to-z.md` (unchanged), `docs/coverage.md`.

### Check results

| Check | Result |
|---|---|
| `checksnippets` | 602/602 snippets (100%), 0 errors (111 new, including `sh` blocks with go commands) |
| `checkentries` | 526/526 entries (100%), 0 errors, 0 `<!-- VERIFY -->` marks. 48 notes: go.dev links whose anchors are not checked offline |
| `checksyntaxmap` | 166/166 (100%), 0 errors |
| `checksymbols` | 73/73 (100%), 0 errors |
| `checkbuiltins` | 53/53 (100%), 0 errors |
| `checkhelpers` | 231/231 (100%), 0 errors |
| `checktoolchain` (new) | 181/181 (100%), 0 errors |
| `checklinks` (new, online) | 489/489 external links (100%), 0 errors: every page answers and has its `#fragment`, including the 181 standard library packages |
| `go -C tools test ./...` (new) | pass |
| `npm test` | 11/11 pass |
| `npm run test:search` | 20/20 pass |
| `npm run test:ui` | 14/14 pass |

Review: the lead read every **Watch out** line of the new pages and tested the doubtful ones with Go 1.27.5. Fixes:

1. `go-command#ldflags-x`: "the linker ignores other types without an error" was wrong. For an `int` variable the link fails (`cannot set with -X: not a var of type string`). A constant is ignored without an error.
2. `go-command#fmt`: "`go fmt` accepts packages, not files" was wrong (`go fmt main.go` works). It now says that `go fmt` has no `-s` or `-d` flag.
3. `go-mod#exclude`: "moves to the next higher version" described the behavior before Go 1.16. Since 1.16 the requirement is ignored, and `go mod tidy` can add a higher version (go.dev/ref/mod).
4. `go-mod#ignore`: "can still be imported" had no source. It now says only what go.dev/ref/mod says: the directive affects package patterns.
5. `build-constraints#debug`: tested. A repeated or unknown setting is a build error; the directive is valid only in package `main` and test files.
6. `syntax/structs#field-tags` is now titled "Struct tags (field tags)". The new pages changed the search ranking, and the query "struct tag" no longer found the entry in the first three results.

Confirmed by running code or by the docs: `go env -w` refuses `GODEBUG`, `GOENV`, and `GOROOT`; `go version -json` needs `-m`; subtest names turn spaces into `_`; `T.Setenv` cannot run in parallel tests; `T.Context` is canceled before cleanup functions run; the three `go work` statements (sync, use, replace) match go.dev/ref/mod.

### Decisions

1. **Links to command documentation.** `checkentries` accepts `https://pkg.go.dev/cmd/<command>` for each `package main` in `$GOROOT/src/cmd`, and checks `hdr-` anchors against the command's doc comment in GOROOT. The workarounds of the Phase 1 session are gone: `packages-and-imports#internal-packages` links to `cmd/go#hdr-Internal_packages`, and `program-structure#gofmt` links to `cmd/gofmt`.
2. **New tool `checktoolchain`** (SPEC.md section 15, rule 1: a tool must confirm coverage). Sources of truth: `go help`, `go help mod`, `go help work` (commands); the `add` methods of the `modfile` package that GOROOT vendors (`go.mod` and `go.work` directives); `go tool dist list` (every GOOS and GOARCH); `go help environment` (variables). Fixed lists from SPEC.md section 7.4: common flags, version queries, build directives, test forms, runtime variables. A name counts in inline code in a heading or in the Form column. It runs in CI; it is not in `GAPS_ALLOWED`.
3. **`sh` blocks are checked.** Each `go` and `gofmt` line must use a real subcommand, and each flag must appear in `go help <command>` (with `go help build` for build commands and `go help testflag` for `go test` and `go vet`). Commands do not run.
4. **New tool `checklinks`** fetches each external link and checks the `#fragment` against the `id` attributes of the page. It needs the network, so `.github/workflows/links.yml` runs it every Monday and on demand, not on pull requests. This closes the known gap "links to go.dev/doc/... are not checked".
5. **Escaped pipes in tables.** `tableCells` now splits only at unescaped `|`, so a Form cell such as `` `\|\|` `` counts as `||`.
6. **Unit tests for the tools** (`tools/internal/.../*_test.go`) run in CI with `go -C tools test ./...`.
7. **SPEC.md 1.1.** The proposed changes of the earlier sessions are applied, with a change log at the end of the document.
8. **No Go 1.28 CI job.** go.dev/dl lists no 1.28 release candidate on 2026-12-10.

### Version facts verified

Sources: the release notes at https://go.dev/doc/go1.N (fetched), `$GOROOT/api/go1.N.txt`, and https://go.dev/doc/godebug.

| Fact | Version | Source |
|---|---|---|
| `go doc pkg@version`, `go doc -ex`; `asynctimerchan` setting removed | 1.27 | go1.27 notes |
| `go fix` rebuilt; `go mod init` writes the previous release in the `go` line; `T.ArtifactDir` and `go test -artifacts` | 1.26 | go1.26 notes |
| `ignore` directive; container-aware `GOMAXPROCS`; `go doc -http`; `testing/synctest`; `T.Output`, `T.Attr` | 1.25 | go1.25 notes, `api/go1.25.txt` |
| `tool` directive, `go get -tool`; `GOAUTH`, `GOFIPS140`; `b.Loop`, `T.Context`, `T.Chdir` | 1.24 | go1.24 notes, `api/go1.24.txt` |
| `godebug` directive in `go.mod` and `go.work`; `go telemetry`; `go env -changed`; `go mod tidy -diff` | 1.23 | go1.23 notes |
| `go work vendor` | 1.22 | go1.22 notes |
| `toolchain` directive and `GOTOOLCHAIN`; strict `go` line; `//go:debug` | 1.21 | go1.21 notes, go.dev/doc/toolchain, go.dev/doc/godebug |
| `go build -cover`, `GOCOVERDIR`, `go test -skip` | 1.20 | go1.20 notes |
| `unix` build tag; `GOMEMLIMIT` | 1.19 | go1.19 notes |
| Workspaces (`go work`), fuzzing (`testing.F`), `GOAMD64`, `//go:embed` `all:` prefix | 1.18 | go1.18 notes, `api/go1.18.txt` |

### Failed checks

None.

### Known gaps

- CI runs the snippets on one platform (linux/amd64). Snippets with build constraints accept both linux and darwin.
- Sizes and alignments: as in the Phase 2 session.
- `go.dev/ref/mod`, `go.dev/doc`, and `go.dev/wiki` anchors are checked online by `checklinks` only (weekly), not on each pull request.
- Two Conventions entries link to the nearest Effective Go section, because Effective Go has no heading for them: functional options (`#functions`) and useful zero values (`#allocation_new`).

## Session 2026-12-10 (3): Phase 2 built-ins and helpers

### Pages written

11 new entry pages and 1 generated page, 122 entries:

| Page | Entries | Page | Entries |
|---|---|---|---|
| builtins/functions | 14 | helpers/fmt | 22 |
| builtins/types | 11 | helpers/strings | 15 |
| builtins/constants | 3 | helpers/strconv | 14 |
| builtins/unsafe | 9 | helpers/slices | 12 |
| builtins/zero-values | 4 | helpers/maps | 8 |
| builtins/a-to-z (generated, `entries: false`) | 53 names | helpers/errors-and-cmp | 10 |

Regenerated: `docs/builtins/a-to-z.md` (53 names, 53 linked), `docs/symbols.md` (unchanged), `docs/stdlib.md` (181 packages, unchanged), `docs/coverage.md`.

### Check results

| Check | Result |
|---|---|
| `checksnippets` | 491/491 snippets (100%), 0 errors (125 new) |
| `checkentries` | 418/418 entries (100%), 0 errors, 0 `<!-- VERIFY -->` marks. 10 notes: external links whose anchors are not checked offline (unchanged) |
| `checksyntaxmap` | 166/166 (100%), 0 errors |
| `checksymbols` | 73/73 (100%), 0 errors |
| `checkbuiltins` | 53/53 (100%), 0 errors |
| `checkhelpers` | 231/231 (100%), 0 errors |
| `npm test` | 11/11 pass |
| `npm run test:search` | 20/20 pass, 0 skipped |
| `npm run test:ui` | 14/14 pass (the outline test now covers the 12 new pages) |

Review: the lead read every **Watch out** line of the new pages against the specification and the Go 1.27 package documentation. Fixes:

1. `builtins/types#overview`: the sizes of `bool` and `string` are now labeled "Implementation detail". The snippet prints only sizes that the spec guarantees, so its checked output does not depend on a 64-bit platform. The entry links to "Size and alignment guarantees".
2. `builtins/unsafe#pointer`: the one line said "four valid conversion patterns". The package documentation lists six; the table shows four, and the Watch out names the other two (`reflect`).
3. `helpers/strconv#quote`, `#quote-rune`, `#predicates`: a writer's tool turned `\u` escapes into literal characters, so two examples printed string lengths instead of the quoted text, and U+3000 was an invisible literal. The snippets now write `"\u3000"` and show the real output of `QuoteToASCII` and `QuoteRuneToASCII`.
4. `builtins/functions#make`: "`n` larger than `c` does not compile" holds only when both are constants.
5. `builtins/functions#recover`: added the `panicnil` GODEBUG setting with a link to go.dev/doc/godebug (SPEC.md section 11, rule 5).
6. `helpers/fmt#integer`: "`%c` and `%q` take a code point, not text" was misleading (`%q` also takes strings). It now says "With an integer, ...".

Two statements in `builtins/functions` were confirmed by running code: `delete` with an interface key of a non-comparable dynamic type panics, and an unrecovered panic exits with status 2.

### Decisions

1. **CI:** `checkbuiltins` and `checkhelpers` are removed from `GAPS_ALLOWED` in `validate.yml`. The list is now empty: a gap in any coverage check fails the build.
2. **`checkbuiltins` accepts `unsafe.Name` in code.** Before, an entry had to show the bare name (`String`), because the word match did not allow a dot before the name. `unsafe.String(ptr, n)` now also counts.
3. **New tool `genbuiltins`** generates `docs/builtins/a-to-z.md` from `go/types` and `data/builtins.json`, like `gensymbols`. One `##` heading per first letter, then "Package unsafe". It runs in CI after `gensymbols`. README updated.
4. **Grouped entries.** Built-ins: `complex`, `real`, `imag` share `#complex`; `min` and `max` share `#min-max`; `print` and `println` share `#print`; the sized integer types share `types#integers`. Helpers: functions are grouped by task (for example `strings#cut` has `Cut`, `CutLast`, `CutPrefix`, `CutSuffix`), and each name is in inline code in a table row, which `checkhelpers` requires.
5. **Version marks in mixed entries** follow decision 6 of the Phase 1 session. Example: `strings#cut` has a 1.18 badge, and its `CutPrefix`/`CutSuffix` rows say "(Go 1.20+)" and the `CutLast` row "(Go 1.27+)".
6. **Wrong-argument fmt output** (`%!d(string=x)` and others) is shown through `f := fmt.Sprintf`, so `go vet` does not stop the snippet. A body snippet that calls `fmt.Sprintf` directly with a wrong verb fails vet.
7. **Zero values page** has four entries: the full table, nil versus empty, useful zero values, and the zero value of a type parameter. The spec has no `zero` identifier in Go 1.27.

### Version facts verified

Sources: `$GOROOT/api/go1.N.txt` and the "Language versions" appendix of `data/go-spec-1.27.html`.

| Fact | Version | Source |
|---|---|---|
| `strings.CutLast` | 1.27 | `api/go1.27.txt` |
| `errors.AsType` | 1.26 | `api/go1.26.txt` |
| `strings.Lines`, `SplitSeq`, `SplitAfterSeq`, `FieldsSeq`, `FieldsFuncSeq` | 1.24 | `api/go1.24.txt` |
| `slices.All`, `AppendSeq`, `Backward`, `Chunk`, `Collect`, `Repeat`, `Sorted`, `SortedFunc`, `SortedStableFunc`, `Values`; `maps.All`, `Collect`, `Insert`, `Keys`, `Values` | 1.23 | `api/go1.23.txt` |
| `slices.Concat`, `cmp.Or` | 1.22 | `api/go1.22.txt` |
| Package `slices` (other functions), `maps.Clone`, `Copy`, `DeleteFunc`, `Equal`, `EqualFunc`; `cmp.Compare`, `Less`, `Ordered`; `errors.ErrUnsupported`; `strings.ContainsFunc`; `clear`, `min`, `max`; `panic(nil)` gives `*runtime.PanicNilError` | 1.21 | `api/go1.21.txt`, spec appendix, `doc/godebug.md` |
| `errors.Join`; `fmt.FormatString`; `strings.CutPrefix`, `CutSuffix`; `unsafe.SliceData`, `String`, `StringData`; interfaces satisfy `comparable` | 1.20 | `api/go1.20.txt`, spec appendix |
| `fmt.Append`, `Appendf`, `Appendln` | 1.19 | `api/go1.19.txt` |
| `any`, `comparable`; `strings.Clone`, `Cut` | 1.18 | spec appendix, `api/go1.18.txt` |
| `unsafe.Add`, `unsafe.Slice` (no badge) | 1.17 | spec appendix |
| Many `%w` in one `fmt.Errorf` | 1.20 | https://go.dev/doc/go1.20 (the api files do not record it) |

### Failed checks

None.

### Known gaps

- Same as the Phase 1 session: the site is not live, there is no Go 1.28 CI job, and links to `go.dev/doc/...` and similar pages are accepted with a note.
- Snippets that print sizes or alignments use only layouts with the same result on 32-bit and 64-bit platforms. CI runs on one platform only, so a platform-dependent output would not be caught.
- The proposed SPEC.md changes of the first session are still open. A new one: section 10, record `genbuiltins` next to `gensymbols`.

## Session 2026-12-10 (2): Phase 1 syntax

### Pages written

22 new pages in `docs/syntax/`, 251 entries:

| Page | Entries | Page | Entries |
|---|---|---|---|
| program-structure | 10 | conditionals | 9 |
| names-and-keywords | 8 | loops | 16 |
| literals | 15 | defer-panic-recover | 8 |
| constants | 9 | functions | 15 |
| variables | 10 | methods | 10 |
| types-and-conversions | 15 | generics | 16 |
| operators | 17 | errors | 13 |
| strings-bytes-runes | 11 | synchronization (`race: true`) | 13 |
| arrays | 8 | packages-and-imports | 9 |
| maps | 13 | reflection-and-unsafe | 4 |
| structs | 12 | | |
| pointers | 10 | | |

Regenerated: `docs/symbols.md` (73 rows, 73 linked), `docs/coverage.md`, `docs/stdlib.md` (181 packages, unchanged).

### Check results

| Check | Result |
|---|---|
| `checksnippets` | 366/366 snippets (100%), 0 errors |
| `checkentries` | 296/296 entries (100%), 0 errors, 0 `<!-- VERIFY -->` marks. 10 notes: external links whose anchors are not checked offline |
| `checksyntaxmap` | 166/166 productions (100%), 0 errors |
| `checksymbols` | 73/73 tokens (100%), 0 errors |
| `checkbuiltins` | 0/53 (Phase 2), 0 errors |
| `checkhelpers` | 0/231 (Phase 2), 0 errors |
| `npm test` | 11/11 pass |
| `npm run test:search` | 20/20 pass, 0 skipped |
| `npm run test:ui` | 14/14 pass |

Review: the lead read every **Watch out** line of the new pages against the specification. Three fixes: "No conversion causes a panic" became "A numeric conversion never causes a panic" (slice to array conversion can panic); the alias example `type S = string` became `type B = strings.Builder`; the decomposed `"é"` example is now written as `"é"`.

### Decisions

1. **Parallel writing, central data files.** Eight workers wrote the pages. Each worker owned a fixed list of productions and tokens and wrote a mapping fragment; the lead merged the fragments into `syntax-map.json` and `symbols.json`.
2. **CI:** `checksyntaxmap` and `checksymbols` are removed from `GAPS_ALLOWED` in `validate.yml`. A missing production or token now fails the build.
3. **Generics: no "core-type rules" entry.** Go 1.25 removed core types from the specification. `generics#type-parameter-operations` describes the operations allowed on type parameters with the Go 1.27 type set rules (proposed SPEC.md change 1 in the first session).
4. **Extra entries beyond SPEC.md section 7.1:** `literals#basic-literals`, `literals#escape-sequences`, `structs#promoted-field-keys` (1.27), `pointers#new-expression` (1.26), `generics#function-type-inference` (1.27), `generics#self-referential` (1.26), `generics#zero-value`, `errors#errors-astype` (1.26), `errors#wrap-many` (1.20), `variables#declarations`, `operators#receive`.
5. **Shared productions:** `FunctionLit` maps to `functions#function-literals` (Literals also has `literals#function-literals`). `Index` maps to `arrays#index` (Slices also has `slices#index`). `Declaration` and `TopLevelDecl` map to `variables#declarations`. The grouping productions `Statement`, `SimpleStmt`, `EmptyStmt`, and `ExpressionStmt` map to `program-structure#statements`.
6. **Version statements in table rows.** When most of an entry is older than Go 1.18 but one form is newer, the form's table row says "(Go 1.2x+)" and the entry has no Since badge, because an entry has at most one badge.
7. **`text` blocks for multi-package examples.** `packages-and-imports#import-cycles` and `#internal-packages` need more than one package, so their snippet is a `text` block with a directory layout.
8. **Links the checker does not accept.** `checkentries` refuses `pkg.go.dev/cmd/...`, so `#internal-packages` links to the Go 1.4 release notes, and the `gofmt` entry links to `pkg.go.dev/go/format`.
9. **UI test:** the outline test required more than 5 entries on each page. Reflection and unsafe has 4 entries by design (SPEC.md section 7.1), so the test now requires at least one.

### Version facts verified

Sources: the "Language versions" appendix and the inline `[Go 1.xx]` marks of `data/go-spec-1.27.html`, `$GOROOT/api/go1.N.txt`, and the table of the first session.

| Fact | Version | Source |
|---|---|---|
| Struct literal keys can name promoted fields | 1.27 | spec appendix, Composite literals |
| Generic methods; interface methods cannot have type parameters | 1.27 | spec appendix, Method declarations |
| Function type inference in composite literals, conversions, channel sends | 1.27 | spec appendix |
| `errors.AsType` | 1.26 | `api/go1.26.txt` |
| `new(expr)`, self-referential generic types | 1.26 | first-session table (release notes); the spec appendix has no 1.26 section |
| `sync.WaitGroup.Go` | 1.25 | `api/go1.25.txt` |
| Generic type aliases | 1.24 | spec appendix |
| Range over iterator functions; `slices.Sorted`, `maps.Keys` iterators; atomic `And`/`Or` | 1.23 | spec appendix, `api/go1.23.txt` |
| Per-iteration loop variables (go.mod), range over integers, `reflect.TypeFor` | 1.22 | spec appendix, `api/go1.22.txt` |
| `clear`, `min`, `max`; `sync.OnceFunc` family; `context.AfterFunc`, `WithoutCancel`, `WithDeadlineCause`; `cmp.Ordered`; `panic(nil)` is a run-time panic | 1.21 | spec appendix, `api/go1.21.txt`, `doc/godebug.md` |
| Slice to array conversion; `errors.Join`; many `%w`; interfaces satisfy `comparable`; `context.WithCancelCause` | 1.20 | spec appendix, `api/go1.20.txt` |
| `sync/atomic` types | 1.19 | `api/go1.19.txt` |

### Observations for the owner

1. **Language version gating.** With `go 1.26` in `go.mod`, the Go 1.27.5 compiler rejects generic methods but accepts the 1.27 inference forms. The pages state versions from the specification, not from compiler behavior.
2. **Raw strings in `go body` snippets.** `checksnippets` and "Copy as program" both indent every body line with a tab, also inside a raw string that spans lines. The two agree, so the checked output is the output of the copied program. The multi-line string snippet prints only output that the indent does not change.
3. **Package name in `%T`.** A `go body` snippet runs in package `snippet` and a `go` file in package `main`, so `%T` of a named type differs between the check and "Copy as program". No snippet prints `%T` of a named type in a body snippet.

## Session 2026-12-10: Phase 0 foundation

### Pages written

- `docs/syntax/slices.md`: 16 entries
- `docs/syntax/interfaces.md`: 13 entries
- `docs/syntax/goroutines-and-channels.md`: 16 entries (snippets run with `-race`)
- Generated: `docs/stdlib.md` (181 packages), `docs/symbols.md` (73 tokens), `docs/coverage.md`

### Check results

| Check | Result |
|---|---|
| `checksnippets` | 55/55 snippets pass (100%), 0 errors |
| `checkentries` | 45/45 entries (100%), 0 errors, 0 notes, 0 `<!-- VERIFY -->` marks |
| `checksyntaxmap` | 20/166 productions (12.0%), 0 errors, gaps for later pages |
| `checksymbols` | 6/73 tokens (8.2%), 0 errors, gaps for later pages |
| `checkbuiltins` | 0/53 (Phase 2), 0 errors |
| `checkhelpers` | 0/231 (Phase 2), 0 errors |
| `npm test` | 11/11 unit tests pass |
| `npm run test:search` | 7 queries pass, 13 skipped (pages of Phase 1) |
| `npm run test:ui` | 14/14 pass: sidebar, outline, search keys, copy buttons, page keys, themes, phone, stdlib filter, 404, AA contrast |

Review: the parent session read all three pages against the specification. One fix: a malformed form (`map[K comparable]V`) in the `comparable` entry.

### Decisions

1. **JSON instead of YAML for `data/`.** The tools use the Go standard library only, which has no YAML parser (SPEC.md section 6 note). Files: `syntax-map.json`, `symbols.json`, `builtins.json`, `stdlib-categories.json`.
2. **Repository root is this folder** (`go-cheatsheet/`), not a `go-core-reference/` subfolder. The npm package name is `go-core-reference`.
3. **Two extra tools.** `checkentries` enforces the entry contract (section 8.1), the writing rules (section 8.5), the `<!-- VERIFY -->` count, and every `DocLink`: spec anchors against the vendored specification, and `pkg.go.dev` packages, symbols, `Type.Method`, and `hdr-` anchors against the Go 1.27 sources in GOROOT. `builtins.json` is an extra data file so that `checkbuiltins` can map names such as `int8` to a shared entry.
4. **Explicit heading ids** (`## Name {#id}`) on every entry, so that data files and search tests have stable anchors.
5. **Errors versus gaps.** Each check separates errors (always fail) from gaps (not written yet). CI passes `-allow-gaps` only to the checks listed in `GAPS_ALLOWED` in `validate.yml`.
6. **Snippet checks, beyond SPEC.md section 8.3:**
   - A `go norun` snippet with `// norun: does not compile` must have a `// error: <text>` line. The tool compiles it and requires that error text.
   - A `go` file that imports `testing` runs with `go test`.
   - A `gomod` block with a `use` directive is parsed as `go.work`.
   - `-race` is selected by `race: true` in the page frontmatter, not by page name.
   - Allowed fence languages: `go`, `gomod`, `sh`, `text`. Anything else is an error.
   - Snippets run offline (`GOPROXY=off`, `GOTOOLCHAIN=local`) in parallel, one temporary module each.
7. **Standard library list is the union over all ports.** `go list std` depends on the host: `syscall/js` is missing on Linux and macOS, and `runtime/cgo` is missing without cgo. `genstdlib` and the link checks list `std` for every port of `go tool dist list` with cgo set as the port allows, so the index is the same on every machine (181 packages).
8. **Platform notes** in the standard library index come from build constraints. A package "works" on an OS when at least one port of that OS builds files with exported declarations.
9. **"Copy as program"** comes from a markdown-it fence hook (`docs/.vitepress/fence.ts`) that writes the fence format as `data-snippet` and `data-imports` attributes, and adds the second button at build time. `gomod` blocks are highlighted as Go (Shiki has no go.mod grammar).
10. **Theme reuse.** Copied from the Python reference: `custom.css`, `NotFound`, `PageGrid`, `StdlibFilter`, `page-keys`, and the browser test. `DocLink` and `SinceBadge` are Go versions. `SinceBadge` has a `mod` flag for "Go 1.x+ (go.mod)".
11. **Coverage page in CI** is built from the JSON results of the checks (`-json`, then `gencoverage -from results`), so CI runs the snippets once.
12. **License:** MIT, the same as the Python reference (SPEC.md section 12). The vendored specification keeps the Go BSD-style license note.
13. **Pinned versions** (each release at least 14 days old on 2026-12-10): vitepress 1.6.4, vue 3.5.46 (3.5.47 is 7 days old), minisearch 7.2.0; actions/checkout v7.0.1, actions/setup-node v7.1.0 (v7.2.0 is 8 days old), actions/setup-go v7.1.0, actions/upload-pages-artifact v5.0.0, actions/deploy-pages v5.0.1. Actions are pinned to full commit SHAs.

### Version facts verified against the release notes

| Fact | Version | Source |
|---|---|---|
| Generic methods; interface methods cannot have type parameters | 1.27 | https://go.dev/doc/go1.27 |
| Struct literal keys can be any field selector (promoted fields) | 1.27 | https://go.dev/doc/go1.27 |
| Function type inference in assignment and conversion contexts | 1.27 | https://go.dev/doc/go1.27 |
| `new(expr)`: `new` with an expression | 1.26 | https://go.dev/doc/go1.26 |
| A generic type can refer to itself in its type parameter list | 1.26 | https://go.dev/doc/go1.26 |
| `go fix` rebuilt as the home of modernizers | 1.26 | https://go.dev/doc/go1.26 |
| Core types removed from the specification | 1.25 | https://go.dev/doc/go1.25 |
| `sync.WaitGroup.Go` | 1.25 | https://go.dev/doc/go1.25 |
| `ignore` directive in `go.mod` | 1.25 | https://go.dev/doc/go1.25 |
| Generic type aliases | 1.24 | https://go.dev/doc/go1.24 |
| `tool` directive in `go.mod` | 1.24 | https://go.dev/doc/go1.24 |
| `testing.B.Loop`, `T.Context` | 1.24 | https://go.dev/doc/go1.24 |

### Proposed changes to SPEC.md (owner decision)

1. Section 7.1, **Generics** row: "core-type rules" is out of date. Go 1.25 removed core types from the specification. Proposal: replace it with "operations allowed on type parameters".
2. Section 7.1, **Generics** and **Structs** rows: add the Go 1.27 changes that the spec does not list: struct literal keys with promoted fields, and the wider function type inference.
3. Section 7.1, **Pointers** row: `new` with an expression is Go 1.26 (the "verify version" mark can go). **Synchronization** row: `WaitGroup.Go` is Go 1.25. **go.mod** row: `ignore` is Go 1.25.
4. Section 6: record JSON data files and the extra tool `checkentries` (decisions 1 and 3).

### Failed checks

None for the Phase 0 pages.

### Known gaps

- Coverage checks have gaps for pages of Phases 1 to 3 (expected).
- Search queries of SPEC.md section 9 whose pages are not written yet are skipped in `npm run test:search`. Their anchors in `search.test.ts` are planned targets; correct them when the pages are written.
- Links to `go.dev/doc/...`, `go.dev/ref/mod`, `go.dev/ref/mem`, and `go.dev/blog/...` are accepted with a note: their anchors are not checked offline.
- Platform notes follow exported declarations. `plugin` has stub files with the full API on every OS, so it has no platform note, but plugins load only on Linux, FreeBSD, and macOS.
- No CI job for Go 1.28 yet (SPEC.md section 11, rule 6): add it when 1.28 has a release candidate.
