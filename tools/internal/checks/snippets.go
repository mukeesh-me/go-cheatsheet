// Package checks holds the completeness and correctness checks of SPEC.md section 10.
// Each check is a function that returns a site.Result; the commands in tools/cmd and
// gencoverage call them.
package checks

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"gocheatsheet/tools/internal/site"
)

const (
	maxSnippetLines = 15               // SPEC.md section 8.1, item 4
	runTimeout      = 10 * time.Second // per run of a snippet (SPEC.md section 8.3, rule 8)
	buildTimeout    = 2 * time.Minute  // per go command, including compilation
	runCount        = 3                // SPEC.md section 8.3, rule 7
)

var (
	outputRe     = regexp.MustCompile(`(?i)^//\s*(unordered )?output:(.*)$`)
	compileErrRe = regexp.MustCompile(`^//\s*error:\s*(.+)$`)
)

// Snippets runs or compiles every snippet on the selected pages (SPEC.md section 8.3).
func Snippets(root string, paths []string) (*site.Result, error) {
	r := &site.Result{Name: "checksnippets"}
	if err := site.CheckGoVersion(); err != nil {
		return nil, err
	}
	pages, err := site.LoadPages(root)
	if err != nil {
		return nil, err
	}
	pages = site.Selected(pages, paths)
	if len(paths) > 0 && len(pages) != len(paths) {
		return nil, fmt.Errorf("some paths are not pages in docs/: %v", paths)
	}

	type job struct {
		page  *site.Page
		block site.Block
	}
	var jobs []job
	for _, p := range pages {
		for _, b := range p.Blocks {
			where := fmt.Sprintf("%s:%d", p.Path, b.Line)
			switch {
			case b.Fence.Lang == "":
				r.Errorf("%s: code block has no language; use go, gomod, sh, or text", where)
			case !site.Languages[b.Fence.Lang]:
				r.Errorf("%s: unknown code block language %q; use go, gomod, sh, or text", where, b.Fence.Lang)
			case len(b.Fence.Unknown) > 0:
				r.Errorf("%s: unknown words in the fence: %v", where, b.Fence.Unknown)
			case b.Fence.Lang == "go" || b.Fence.Lang == "gomod":
				jobs = append(jobs, job{p, b})
			case b.Fence.Lang == "sh" && hasGoCommand(b.Code):
				jobs = append(jobs, job{p, b})
			}
		}
	}

	errs := make([][]string, len(jobs))
	var wg sync.WaitGroup
	sem := make(chan struct{}, max(2, runtime.NumCPU()))
	for i, j := range jobs {
		wg.Go(func() {
			sem <- struct{}{}
			defer func() { <-sem }()
			errs[i] = checkBlock(j.page, j.block)
		})
	}
	wg.Wait()
	for i, j := range jobs {
		r.Total++
		if len(errs[i]) == 0 {
			r.Covered++
		}
		for _, e := range errs[i] {
			r.Errorf("%s:%d: %s", j.page.Path, j.block.Line, e)
		}
	}
	return r, nil
}

// hasGoCommand reports whether an sh snippet runs go or gofmt, so that checkShell applies.
func hasGoCommand(code string) bool {
	return regexp.MustCompile(`(?m)(^|[\s;&|])(go|gofmt)\s`).MatchString(code)
}

func checkBlock(p *site.Page, b site.Block) []string {
	var errs []string
	if b.N > maxSnippetLines {
		errs = append(errs, fmt.Sprintf("snippet has %d lines; the maximum is %d", b.N, maxSnippetLines))
	}
	if strings.TrimSpace(b.Code) == "" {
		return append(errs, "empty snippet")
	}
	race := p.Front["race"] == "true"
	dir, err := os.MkdirTemp("", "snippet-")
	if err != nil {
		return append(errs, err.Error())
	}
	defer os.RemoveAll(dir)
	// Resolve symbolic links (/var is /private/var on macOS) so that tool output shows
	// file names without the temporary folder.
	if real, err := filepath.EvalSymlinks(dir); err == nil {
		dir = real
	}
	switch {
	case b.Fence.Lang == "sh":
		return append(errs, checkShell(b.Code)...)
	case b.Fence.Lang == "gomod":
		return append(errs, checkGomod(dir, b.Code)...)
	case b.Fence.Kind == "body":
		return append(errs, checkBody(dir, b.Code, b.Fence.Imports, race)...)
	case b.Fence.Kind == "file":
		return append(errs, checkFile(dir, b.Code, race)...)
	case b.Fence.Kind == "norun":
		return append(errs, checkNorun(dir, b.Code, b.Fence.Imports)...)
	}
	return errs
}

// ---------------------------------------------------------------------------
// go body
// ---------------------------------------------------------------------------

func indent(code string) string {
	var sb strings.Builder
	for _, l := range strings.Split(strings.TrimRight(code, "\n"), "\n") {
		if strings.TrimSpace(l) != "" {
			sb.WriteString("\t" + l)
		}
		sb.WriteString("\n")
	}
	return sb.String()
}

func importBlock(imports []string) string {
	if len(imports) == 0 {
		return ""
	}
	sorted := append([]string{}, imports...)
	sort.Strings(sorted)
	var sb strings.Builder
	sb.WriteString("import (\n")
	for _, imp := range sorted {
		fmt.Fprintf(&sb, "\t%q\n", imp)
	}
	sb.WriteString(")\n\n")
	return sb.String()
}

// expectedOutput finds the output comment at the end of a body: "// Output:" or
// "// Unordered output:" followed only by comment lines.
func expectedOutput(code string) (want string, unordered, ok bool) {
	lines := strings.Split(strings.TrimRight(code, "\n"), "\n")
	i := len(lines)
	for i > 0 && strings.HasPrefix(strings.TrimSpace(lines[i-1]), "//") {
		i--
	}
	for k := i; k < len(lines); k++ {
		m := outputRe.FindStringSubmatch(strings.TrimSpace(lines[k]))
		if m == nil {
			continue
		}
		var out []string
		if s := strings.TrimSpace(m[2]); s != "" {
			out = append(out, s)
		}
		for _, l := range lines[k+1:] {
			l = strings.TrimPrefix(strings.TrimSpace(l), "//")
			out = append(out, strings.TrimPrefix(l, " "))
		}
		return strings.Join(out, "\n"), m[1] != "", true
	}
	return "", false, false
}

func checkBody(dir, code string, imports []string, race bool) []string {
	var errs []string
	// gofmt: the body must not change when gofmt formats it inside a function.
	wrapped := "package p\n\nfunc _() {\n" + indent(code) + "}\n"
	if formatted, err := format.Source([]byte(wrapped)); err != nil {
		return append(errs, "does not parse: "+firstLine(err.Error()))
	} else if string(formatted) != wrapped {
		errs = append(errs, "not gofmt-formatted:\n"+lineDiff(wrapped, string(formatted)))
	}
	if _, _, ok := expectedOutput(code); ok {
		src := "package snippet\n\n" + importBlock(imports) + "func Example() {\n" + indent(code) + "}\n"
		if err := writeModule(dir, "example_test.go", src); err != nil {
			return append(errs, err.Error())
		}
		if out, err := goCmd(dir, "vet", "."); err != nil {
			return append(errs, "go vet:\n"+out)
		}
		args := []string{"test", "-count=" + fmt.Sprint(runCount), "-timeout=" + runTimeout.String(), "-run=^Example$"}
		if race {
			args = append(args, "-race")
		}
		if out, err := goCmd(dir, append(args, ".")...); err != nil {
			return append(errs, "go test (output must match on every run):\n"+out)
		}
		return errs
	}
	src := "package main\n\n" + importBlock(imports) + "func main() {\n" + indent(code) + "}\n"
	if err := writeModule(dir, "main.go", src); err != nil {
		return append(errs, err.Error())
	}
	if out, err := goCmd(dir, "vet", "."); err != nil {
		errs = append(errs, "go vet:\n"+out)
	}
	return errs
}

// ---------------------------------------------------------------------------
// go (a complete file)
// ---------------------------------------------------------------------------

func checkFile(dir, code string, race bool) []string {
	var errs []string
	if formatted, err := format.Source([]byte(code)); err != nil {
		return append(errs, "does not parse: "+firstLine(err.Error()))
	} else if string(formatted) != code {
		errs = append(errs, "not gofmt-formatted:\n"+lineDiff(code, string(formatted)))
	}
	f, err := parser.ParseFile(token.NewFileSet(), "snippet.go", code, parser.ImportsOnly)
	if err != nil {
		return append(errs, "does not parse: "+firstLine(err.Error()))
	}
	isTest := false
	for _, imp := range f.Imports {
		if imp.Path.Value == `"testing"` {
			isTest = true
		}
	}
	name := "snippet.go"
	if isTest {
		name = "snippet_test.go"
	}
	if err := writeModule(dir, name, code); err != nil {
		return append(errs, err.Error())
	}
	if out, err := goCmd(dir, "vet", "."); err != nil {
		return append(errs, "go vet:\n"+out)
	}
	raceFlag := func(args ...string) []string {
		if race {
			return append(args, "-race")
		}
		return args
	}
	if isTest {
		args := raceFlag("test", "-count="+fmt.Sprint(runCount), "-timeout="+runTimeout.String())
		if out, err := goCmd(dir, append(args, ".")...); err != nil {
			errs = append(errs, "go test:\n"+out)
		}
		return errs
	}
	bin := filepath.Join(dir, "snippet.bin")
	if out, err := goCmd(dir, append(raceFlag("build", "-o", bin), ".")...); err != nil {
		return append(errs, "go build:\n"+out)
	}
	want, unordered, hasOutput := fileOutput(code)
	if f.Name.Name != "main" || !hasOutput {
		return errs
	}
	for range runCount {
		ctx, cancel := context.WithTimeout(context.Background(), runTimeout)
		cmd := exec.CommandContext(ctx, bin)
		cmd.Dir = dir
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		err := cmd.Run()
		cancel()
		if err != nil {
			return append(errs, fmt.Sprintf("program failed: %v\n%s", err, stderr.String()))
		}
		if !sameOutput(stdout.String(), want, unordered) {
			return append(errs, fmt.Sprintf("output does not match.\ngot:\n%s\nwant:\n%s", strings.TrimSpace(stdout.String()), want))
		}
	}
	return errs
}

// fileOutput finds an output comment in a complete file: the "// Output:" line and the
// comment lines after it.
func fileOutput(code string) (want string, unordered, ok bool) {
	lines := strings.Split(code, "\n")
	for i, l := range lines {
		m := outputRe.FindStringSubmatch(strings.TrimSpace(l))
		if m == nil {
			continue
		}
		var out []string
		if s := strings.TrimSpace(m[2]); s != "" {
			out = append(out, s)
		}
		for _, l := range lines[i+1:] {
			t := strings.TrimSpace(l)
			if !strings.HasPrefix(t, "//") {
				break
			}
			out = append(out, strings.TrimPrefix(strings.TrimPrefix(t, "//"), " "))
		}
		return strings.Join(out, "\n"), m[1] != "", true
	}
	return "", false, false
}

// sameOutput compares output like go test compares example output.
func sameOutput(got, want string, unordered bool) bool {
	norm := func(s string) []string {
		var lines []string
		for _, l := range strings.Split(strings.TrimSpace(strings.ReplaceAll(s, "\r\n", "\n")), "\n") {
			lines = append(lines, strings.TrimSpace(l))
		}
		if unordered {
			sort.Strings(lines)
		}
		return lines
	}
	return strings.Join(norm(got), "\n") == strings.Join(norm(want), "\n")
}

// ---------------------------------------------------------------------------
// go norun
// ---------------------------------------------------------------------------

func checkNorun(dir, code string, imports []string) []string {
	first := strings.TrimSpace(strings.SplitN(code, "\n", 2)[0])
	if !strings.HasPrefix(first, "//") || len(strings.Fields(strings.TrimPrefix(first, "//"))) < 2 {
		return []string{"a norun snippet must start with a comment that gives the reason, for example // norun: reads standard input"}
	}
	if !strings.Contains(strings.ToLower(first), "does not compile") {
		return nil
	}
	// A compile error snippet: the compiler must reject it with the error text in the comment.
	var want []string
	for _, l := range strings.Split(code, "\n") {
		if m := compileErrRe.FindStringSubmatch(strings.TrimSpace(l)); m != nil {
			want = append(want, strings.TrimSpace(m[1]))
		}
	}
	if len(want) == 0 {
		return []string{`a "does not compile" snippet needs the compiler error in a comment: // error: <text>`}
	}
	src := code
	if !regexp.MustCompile(`(?m)^package\s+\w+`).MatchString(code) {
		src = "package main\n\n" + importBlock(imports) + "func main() {\n" + indent(code) + "}\n"
	}
	if err := writeModule(dir, "main.go", src); err != nil {
		return []string{err.Error()}
	}
	out, err := goCmd(dir, "build", "-o", os.DevNull, ".")
	if err == nil {
		return []string{"the snippet says it does not compile, but it compiles"}
	}
	var errs []string
	for _, w := range want {
		if !strings.Contains(out, w) {
			errs = append(errs, fmt.Sprintf("the compiler output does not contain %q:\n%s", w, out))
		}
	}
	return errs
}

// ---------------------------------------------------------------------------
// gomod
// ---------------------------------------------------------------------------

var useDirectiveRe = regexp.MustCompile(`(?m)^use\s`)

func checkGomod(dir, code string) []string {
	name, args := "go.mod", []string{"mod", "edit", "-json"}
	if useDirectiveRe.MatchString(code) {
		name, args = "go.work", []string{"work", "edit", "-json", "go.work"}
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte(code), 0o644); err != nil {
		return []string{err.Error()}
	}
	if out, err := goCmd(dir, args...); err != nil {
		return []string{"go " + strings.Join(args[:2], " ") + " cannot parse the file:\n" + out}
	}
	return nil
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func writeModule(dir, name, src string) error {
	mod := "module snippet\n\ngo " + site.GoVersion + "\n"
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(mod), 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644)
}

// goCmd runs the go command in dir with a fixed, offline environment.
func goCmd(dir string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), buildTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GOTOOLCHAIN=local", "GOWORK=off", "GOFLAGS=", "GOPROXY=off", "GO111MODULE=on", "TZ=UTC")
	out, err := cmd.CombinedOutput()
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return string(out), fmt.Errorf("timed out after %s", buildTimeout)
	}
	return strings.TrimSpace(strings.ReplaceAll(string(out), dir+string(filepath.Separator), "")), err
}

func firstLine(s string) string { return strings.SplitN(s, "\n", 2)[0] }

// lineDiff shows the first line that gofmt changes.
func lineDiff(a, b string) string {
	al, bl := strings.Split(a, "\n"), strings.Split(b, "\n")
	for i := 0; i < max(len(al), len(bl)); i++ {
		var x, y string
		if i < len(al) {
			x = al[i]
		}
		if i < len(bl) {
			y = bl[i]
		}
		if x != y {
			return fmt.Sprintf("  shown:  %q\n  gofmt:  %q", x, y)
		}
	}
	return ""
}
