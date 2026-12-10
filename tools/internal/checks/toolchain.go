package checks

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"gocheatsheet/tools/internal/site"
)

// ---------------------------------------------------------------------------
// checktoolchain
// ---------------------------------------------------------------------------

// ToolchainItem is one name that a toolchain page (SPEC.md section 7.4) must show.
type ToolchainItem struct {
	Page   string // for example toolchain/go-command
	Name   string // for example "go build", "GOOS", "replace", "linux"
	Source string // where the name comes from
}

// Toolchain pages.
const (
	GoCommandPage   = "toolchain/go-command"
	GoModPage       = "toolchain/go-mod"
	GoWorkPage      = "toolchain/go-work"
	BuildPage       = "toolchain/build-constraints"
	TestingPage     = "toolchain/testing"
	EnvironmentPage = "toolchain/environment"
	ConventionsPage = "toolchain/conventions"
)

// ToolchainPages lists every page of SPEC.md section 7.4.
var ToolchainPages = []string{GoCommandPage, GoModPage, GoWorkPage, BuildPage, TestingPage, EnvironmentPage, ConventionsPage}

// Fixed lists from SPEC.md section 7.4, for names that the toolchain has no list of.
var (
	commonFlags   = []string{"-race", "-cover", "-run", "-bench", "-count", "-v", "-tags", "-ldflags", "-trimpath", "-o"}
	versionQuery  = []string{"@latest", "@upgrade", "@patch", "@none"} // go help get, go help modules
	buildSyntax   = []string{"//go:build", "&&", "||", "!", "_test.go", "//go:embed", "embed.FS", "//go:generate", "//go:debug", "//line", `import "C"`}
	testingForms  = []string{"TestXxx", "BenchmarkXxx", "ExampleXxx", "FuzzXxx", "TestMain", "t.Run", "t.Helper", "t.Cleanup", "t.Parallel", "t.Context", "t.TempDir", "b.Loop", "// Output:", "// Unordered output:", "package p_test"}
	runtimeEnvVar = []string{"GOGC", "GOMEMLIMIT", "GOMAXPROCS", "GODEBUG", "GOTRACEBACK"} // runtime package documentation
)

// ToolchainItems lists the names of the toolchain pages. The sources of truth are the go
// command of Go 1.27 (go help, go tool dist list), the go.mod and go.work parser that the go
// command vendors, and the fixed lists of SPEC.md section 7.4.
func ToolchainItems() ([]ToolchainItem, error) {
	var items []ToolchainItem
	add := func(page, source string, names ...string) {
		for _, n := range names {
			items = append(items, ToolchainItem{page, n, source})
		}
	}
	for _, sub := range []struct{ page, args string }{{GoCommandPage, ""}, {GoCommandPage, "mod"}, {GoWorkPage, "work"}} {
		cmds, err := goHelpCommands(sub.args)
		if err != nil {
			return nil, err
		}
		prefix := strings.TrimSpace("go " + sub.args)
		for _, c := range cmds {
			add(sub.page, strings.TrimSpace("go help "+sub.args), prefix+" "+c)
		}
	}
	add(GoCommandPage, "SPEC.md section 7.4", commonFlags...)

	modDirs, err := modfileDirectives("File")
	if err != nil {
		return nil, err
	}
	add(GoModPage, "go.mod parser (golang.org/x/mod/modfile)", modDirs...)
	add(GoModPage, "go help get", versionQuery...)
	workDirs, err := modfileDirectives("WorkFile")
	if err != nil {
		return nil, err
	}
	add(GoWorkPage, "go.work parser (golang.org/x/mod/modfile)", workDirs...)

	ports, err := site.Platforms()
	if err != nil {
		return nil, err
	}
	oses, arches := map[string]bool{}, map[string]bool{}
	for _, p := range ports {
		oses[p.GOOS], arches[p.GOARCH] = true, true
	}
	add(BuildPage, "go tool dist list (GOOS)", site.SortedKeys(oses)...)
	add(BuildPage, "go tool dist list (GOARCH)", site.SortedKeys(arches)...)
	add(BuildPage, "SPEC.md section 7.4", buildSyntax...)

	add(TestingPage, "SPEC.md section 7.4", testingForms...)

	vars, err := goEnvironmentVars()
	if err != nil {
		return nil, err
	}
	add(EnvironmentPage, "go help environment", vars...)
	for _, v := range runtimeEnvVar {
		if !contains(vars, v) {
			add(EnvironmentPage, "runtime package documentation", v)
		}
	}
	return items, nil
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// Toolchain checks that each toolchain page exists and shows each of its names in inline
// code, in a "##" heading or in the first column of a table row.
func Toolchain(root string) (*site.Result, error) {
	r := &site.Result{Name: "checktoolchain"}
	if err := site.CheckGoVersion(); err != nil {
		return nil, err
	}
	s, err := site.LoadSite(root)
	if err != nil {
		return nil, err
	}
	items, err := ToolchainItems()
	if err != nil {
		return nil, err
	}
	codes := map[string][]string{} // page -> inline code in headings and first table cells
	for _, rel := range ToolchainPages {
		r.Total++
		p := s.Page(rel)
		if p == nil {
			r.Gapf("page %s is not written yet", rel)
			continue
		}
		r.Covered++
		for _, h := range p.Headings {
			codes[rel] = append(codes[rel], site.InlineCode(h.Text)...)
		}
		inFence := false
		for _, l := range p.Lines {
			t := strings.TrimSpace(l)
			if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
				inFence = !inFence
			}
			if inFence || !strings.HasPrefix(t, "|") {
				continue
			}
			if cells := tableCells(t); len(cells) > 0 {
				codes[rel] = append(codes[rel], site.InlineCode(cells[0])...)
			}
		}
	}
	for _, it := range items {
		r.Total++
		what := fmt.Sprintf("%s (%s)", it.Name, it.Source)
		switch {
		case s.Page(it.Page) == nil:
			r.Gapf("%s: page %s is not written yet", what, it.Page)
		case !mentions(codes[it.Page], it.Name):
			r.Gapf("%s: no heading or Form cell on %s shows `%s`", what, it.Page, it.Name)
		default:
			r.Covered++
		}
	}
	return r, nil
}

// mentions reports whether a code span has name as a whole token. At a letter or digit
// edge of name, the next character must not be a letter or digit: "arm" does not match
// "arm64", and "AR" does not match "GOARCH". At a punctuation edge, the next character must
// be a letter, digit, "_", space, or bracket: "!" does not match "!=", and "-o" does not
// match "--o".
func mentions(codes []string, name string) bool {
	alnum := func(b byte) bool { return b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' }
	fits := func(neighbor, edge byte) bool {
		if alnum(edge) {
			return !alnum(neighbor)
		}
		return alnum(neighbor) || strings.IndexByte("_ ()[]\"'", neighbor) >= 0
	}
	for _, c := range codes {
		for i := 0; i < len(c); {
			k := strings.Index(c[i:], name)
			if k < 0 {
				break
			}
			start, end := i+k, i+k+len(name)
			if (start == 0 || fits(c[start-1], name[0])) && (end == len(c) || fits(c[end], name[len(name)-1])) {
				return true
			}
			i = start + 1
		}
	}
	return false
}

var helpCmdRe = regexp.MustCompile(`^\t([a-z][a-z0-9.]*)\s{2,}\S`)

// goHelpCommands lists the commands of "go help" (args ""), "go help mod", or "go help work".
func goHelpCommands(args string) ([]string, error) {
	out, err := goHelp(strings.Fields(args)...)
	if err != nil {
		return nil, err
	}
	_, list, ok := strings.Cut(out, "The commands are:")
	if !ok {
		return nil, fmt.Errorf("go help %s: no command list", args)
	}
	list, _, _ = strings.Cut(list, "\nUse ")
	var cmds []string
	for _, l := range strings.Split(list, "\n") {
		if m := helpCmdRe.FindStringSubmatch(l); m != nil {
			cmds = append(cmds, m[1])
		}
	}
	if len(cmds) == 0 {
		return nil, fmt.Errorf("go help %s: empty command list", args)
	}
	return cmds, nil
}

var envVarRe = regexp.MustCompile(`(?m)^\t([A-Z][A-Z0-9_]+)$`)

// goEnvironmentVars lists the variables of "go help environment", in order.
func goEnvironmentVars() ([]string, error) {
	out, err := goHelp("environment")
	if err != nil {
		return nil, err
	}
	var vars []string
	for _, m := range envVarRe.FindAllStringSubmatch(out, -1) {
		if !contains(vars, m[1]) {
			vars = append(vars, m[1])
		}
	}
	if len(vars) < 20 {
		return nil, fmt.Errorf("go help environment: found only %d variables", len(vars))
	}
	return vars, nil
}

func goHelp(args ...string) (string, error) {
	cmd := exec.Command("go", append([]string{"help"}, args...)...)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("go help %s: %v\n%s", strings.Join(args, " "), err, out.String())
	}
	return out.String(), nil
}

// GoHelp returns the text of "go help <args>", for the sh snippet check.
func GoHelp(args ...string) (string, error) { return goHelp(args...) }

// modfileDirectives reads the directives that the go command accepts in go.mod (receiver
// "File") or go.work (receiver "WorkFile"): the cases of "switch verb" in the add method of
// the modfile package that GOROOT vendors.
func modfileDirectives(receiver string) ([]string, error) {
	path := filepath.Join(build.Default.GOROOT, "src", "cmd", "vendor", "golang.org", "x", "mod", "modfile", "rule.go")
	f, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	if err != nil {
		return nil, err
	}
	var dirs []string
	for _, decl := range f.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Name.Name != "add" || fn.Recv == nil || len(fn.Recv.List) != 1 {
			continue
		}
		if star, ok := fn.Recv.List[0].Type.(*ast.StarExpr); !ok || !isIdent(star.X, receiver) {
			continue
		}
		for _, stmt := range fn.Body.List {
			sw, ok := stmt.(*ast.SwitchStmt)
			if !ok || !isIdent(sw.Tag, "verb") {
				continue
			}
			for _, cc := range sw.Body.List {
				for _, e := range cc.(*ast.CaseClause).List {
					if lit, ok := e.(*ast.BasicLit); ok && lit.Kind == token.STRING {
						if s, err := strconv.Unquote(lit.Value); err == nil && !contains(dirs, s) {
							dirs = append(dirs, s)
						}
					}
				}
			}
		}
	}
	if len(dirs) == 0 {
		return nil, fmt.Errorf("%s: no directives found for (*%s).add", path, receiver)
	}
	sort.Strings(dirs)
	return dirs, nil
}

func isIdent(e ast.Expr, name string) bool {
	id, ok := e.(*ast.Ident)
	return ok && id.Name == name
}
