# Progress

The work log required by SPEC.md section 15. Newest session first.

## Current phase

**Phase 2: Built-ins and Helpers.** Complete locally. Stopped for owner review (SPEC.md section 15, rule 4). Phase 3 is not started.

| Exit criterion (SPEC.md section 14) | State |
|---|---|
| All pages in sections 7.2 and 7.3 | Done: 6 built-in pages (A to Z generated), 6 helper pages |
| `checkbuiltins` shows 100% | Done: 53/53 |
| `checkhelpers` shows 100% | Done: 231/231 (200 functions, types, and methods; 22 fmt verbs; counted by the tool) |

Phase 0 items that are still open: the site is not live (needs a GitHub repository and Pages set to "GitHub Actions"), and the one-week owner trial of the entry format did not happen.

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
