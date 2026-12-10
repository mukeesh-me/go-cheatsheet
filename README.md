# Go Core Reference

A static reference website for the Go 1.27 language and toolchain: every syntax form, built-in, and core helper package on dense lookup pages, plus an index of the standard library. Each entry links to the Go specification or to pkg.go.dev. [SPEC.md](SPEC.md) is the build contract.

Tools prove completeness. Each EBNF production of the specification, each keyword and operator, each predeclared name, each function of the core helper packages, and each go command, `go.mod` directive, port, and environment variable must have an entry, and CI reports what is missing. Every snippet compiles, and most run, on Go 1.27 in CI.

## Requirements

| Tool | Version | Note |
|---|---|---|
| Node.js | 26 (see `.node-version`) | npm 11 |
| Go | 1.27 | For the tools in `tools/` and the snippet checks. Standard library only, no dependencies. |
| Chrome or Chromium | any recent | Only for `npm run test:ui` |

## Local setup

```sh
npm ci --ignore-scripts
go -C tools build -o bin/ ./cmd/...
```

The project `.npmrc` uses the public npm registry, so a company registry in your global npm settings does not apply here. The tools build into `tools/bin/` (not committed).

## Development server

```sh
npm run dev
```

Open the URL that the command prints (usually <http://localhost:5173/>).

## Validation

Run the tools from the repository root (they also work from any folder inside it):

```sh
npm test                    # copy handler, fence formats, and page keys unit tests
tools/bin/checksnippets     # compile and run every snippet on Go 1.27 (SPEC.md section 8.3)
tools/bin/checkentries      # entry contract, writing rules, and every official link
tools/bin/checksyntaxmap    # each EBNF production of the specification has an entry
tools/bin/checksymbols      # each keyword, operator, and punctuation token has a row
tools/bin/checkbuiltins     # each predeclared name and each name of package unsafe has an entry
tools/bin/checkhelpers      # each function, type, and method of fmt, strings, strconv, slices, maps, errors, cmp
tools/bin/checktoolchain    # each go command, go.mod and go.work directive, GOOS and GOARCH, test form, and variable
go -C tools test ./...      # unit tests of the tools
```

`checktoolchain` takes its lists from Go 1.27 itself: `go help` (commands of `go`, `go mod`, and `go work`), the `go.mod` parser that the go command vendors (directives), `go tool dist list` (ports), and `go help environment` (variables). The other lists (common flags, version queries, build directives, test forms, runtime variables) are fixed in `tools/internal/checks/toolchain.go` from SPEC.md section 7.4. A name counts when it is in inline code in a `##` heading or in the Form column of a table on its page.

One check needs the network, so CI runs it on a schedule (`.github/workflows/links.yml`, every Monday) and not on pull requests:

```sh
tools/bin/checklinks        # fetch every external link (pkg.go.dev, go.dev) and check each #fragment
```

`checksnippets` and `checkentries` also accept Markdown paths, to check only those pages:

```sh
tools/bin/checksnippets docs/syntax/slices.md
```

Each check separates **errors** (always fail) from **gaps** (content not written yet). `-allow-gaps` reports gaps without failing. `-quiet` hides the list of gaps and notes. A phase is complete when its checks pass without `-allow-gaps`. In CI, the `GAPS_ALLOWED` list in `.github/workflows/validate.yml` names the checks that may still have gaps; remove a check from it when its phase ends.

Generate the pages that the tools own (do not edit these by hand):

```sh
tools/bin/genstdlib      # docs/stdlib.md from go list std
tools/bin/gensymbols     # docs/symbols.md from data/symbols.json
tools/bin/genbuiltins    # docs/builtins/a-to-z.md from data/builtins.json
tools/bin/gencoverage    # docs/coverage.md (runs all checks; -snippets=false skips the slowest)
```

## Build

```sh
npm run build         # output in docs/.vitepress/dist
npm run preview       # serve the build output
npm run test:search   # the search queries of SPEC.md section 9 against the built index
npm run test:ui       # layout, themes, phone menu, copy buttons, and WCAG AA contrast in headless Chrome
```

`test:ui` looks for Chrome in the usual places on macOS and Linux; set `CHROME_PATH` to use another binary. Set `UI_SCREENSHOTS=<folder>` to save screenshots for a visual review.

The search tokenizer in `docs/.vitepress/search.ts` keeps operators such as `:=`, `<-`, and `&^` as search terms. A search query whose page is not written yet is skipped, with the reason.

The build fails on a dead internal link. To test a project-site build locally, set the base path:

```sh
VITEPRESS_BASE=/go-cheatsheet/ npm run build
```

## Deployment

1. Push the repository to GitHub.
2. In **Settings → Pages**, set **Source** to **GitHub Actions**.
3. Push to `main`. `deploy.yml` runs every check, builds the site, and deploys it.

The base path is set automatically: `/<repository-name>/` for a project site, `/` for a `<owner>.github.io` repository. For a custom domain, add the repository variable `SITE_BASE` with the value `/`.

`validate.yml` runs the same checks on each pull request. `links.yml` checks the external links every Monday; run it by hand from the **Actions** tab after a large change.

## Update the vendored specification

The checks do not use the network. `data/go-spec-1.27.html` is a copy of `doc/go_spec.html` from the Go repository at tag `go1.27.0`, with its source and license note at the top. To update it:

```sh
tools/bin/updatespec                 # or: tools/bin/updatespec -tag go1.27.1
git diff --stat data/
```

Then run all checks, fix what fails (a renamed anchor or a new production), and commit the file with the fixes.

## Data files

The tools use the Go standard library only, so the files in `data/` are JSON, not YAML.

| File | Content | Used by |
|---|---|---|
| `go-spec-1.27.html` | The vendored specification | `checksyntaxmap`, `checkentries` (spec anchors) |
| `syntax-map.json` | EBNF production → entry anchor, or `{"internal": "reason"}` | `checksyntaxmap` |
| `symbols.json` | Token, name in words, kind, entry anchor | `checksymbols`, `gensymbols` |
| `builtins.json` | Predeclared name (and `unsafe.Name`) → entry anchor | `checkbuiltins`, `genbuiltins` |
| `stdlib-categories.json` | Category → first elements of import paths | `genstdlib` |

An anchor has the form `syntax/slices#slice-expressions`: the page path without `.md`, and the explicit id of the `##` heading.

## Add an entry

Each entry follows one contract (SPEC.md section 8), in this order:

1. `## Name (\`symbol\`) {#id}`: the heading, with the symbol name in words and an explicit id.
2. One line of at most 20 words.
3. A `| Form | Meaning |` table.
4. One to three snippets of at most 15 lines.
5. An optional `**Watch out:**` of at most three lines.
6. An optional `<SinceBadge v="1.x" />` for Go 1.18 or later. Use `<SinceBadge v="1.22" mod />` for behavior that depends on the `go` line in `go.mod`.
7. One `<DocLink href="..." />` to a section of `https://go.dev/ref/spec` or a symbol on `https://pkg.go.dev`.

Then map the productions in `data/syntax-map.json`, the tokens in `data/symbols.json`, and the names in `data/builtins.json`.

Snippet fences (SPEC.md section 8.3):

| Fence | Check |
|---|---|
| `go body imports=fmt,strings` | Statements for a function body. Ends with `// Output:` or `// Unordered output:` → runs as an `Example` with `go test -count=3`; otherwise `go vet`. |
| `go` | A complete file. `gofmt`, `go vet`, `go build`; a `package main` with an output comment runs three times and the output must match. A file that imports `testing` runs with `go test`. |
| `go norun` | Not run. The first line is a comment with the reason. With `// norun: does not compile`, a `// error: <text>` line is required, and the tool confirms that the compiler rejects the snippet with that text. |
| `gomod` | A `go.mod` (or a `go.work`, when it has a `use` directive), parsed with `go mod edit -json` or `go work edit -json`. |
| `sh` | Each `go` and `gofmt` command line is checked, not run: the subcommand must exist, and each flag must appear in its `go help` text. |
| `text` | Not checked. |

A page with `race: true` in its frontmatter runs its snippets with `-race`.

Helper package entries (`docs/helpers/`): `checkhelpers` finds a function or type by inline code such as `` `strings.Cut(s, sep)` ``, and a method by `` `(*strings.Builder).WriteString` `` or `` `Builder.WriteString` ``. Each fmt verb needs a table row with the verb in the first column.

Writing rules (the tools enforce the first three):

- Write the one line in at most 20 words. Sentences of more than 20 words are reported as notes.
- Do not use "simply", "just", "obviously", or "easy".
- Mark a statement you could not verify with `<!-- VERIFY -->`. It counts as a gap, and the project is done only when none remain.
- Use active voice and simple words, one idea per sentence (ASD-STE100). Use the terms of the Go specification.
- Mark `gc` or runtime behavior that the specification does not define as "Implementation detail".
- Link official pages: `https://go.dev/ref/spec#...` and `https://pkg.go.dev/...` (standard library packages and commands such as `cmd/go#hdr-...`) are checked offline; `go.dev/ref/mod`, `go.dev/doc`, `go.dev/wiki`, and `go.dev/blog` links are checked by `checklinks`.
- Check every version statement against the release notes at <https://go.dev/doc/devel/release>, not memory.
- Write all text and snippets as original work. Link to the official documentation; do not copy it.
