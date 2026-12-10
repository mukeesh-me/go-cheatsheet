# Progress

The work log required by SPEC.md section 15. Newest session first.

## Current phase

**Phase 0: Foundation.** Built and checked locally. Not deployed yet: the repository is not on GitHub.

| Exit criterion (SPEC.md section 14) | State |
|---|---|
| 1. The site is live | Open: needs a GitHub repository and Pages set to "GitHub Actions" |
| 2. All checks pass for the three pages, including `-race` | Done locally (see the check results below) |
| 3. The owner uses the three pages for one week and confirms the entry format | Open: owner action |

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
