package site

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/build"
	"go/doc"
	"go/doc/comment"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// StdPackage is one entry of "go list -json std".
type StdPackage struct {
	ImportPath string
	Dir        string
	Doc        string // first sentence of the package documentation
}

var (
	stdOnce sync.Once
	stdList []StdPackage
	stdErr  error
)

// Platform is one port of "go tool dist list -json".
type Platform struct {
	GOOS, GOARCH string
	CgoSupported bool
}

// Platforms lists every port that the go command supports.
func Platforms() ([]Platform, error) {
	out, err := exec.Command("go", "tool", "dist", "list", "-json").Output()
	if err != nil {
		return nil, fmt.Errorf("go tool dist list: %w", err)
	}
	var ps []Platform
	if err := json.NewDecoder(bytes.NewReader(out)).Decode(&ps); err != nil {
		return nil, err
	}
	return ps, nil
}

// StdPackages lists the public standard library packages: no internal or vendor
// packages and no cmd/ packages (SPEC.md section 7.5).
//
// "go list std" lists only the packages of the host platform: syscall/js is missing on
// Linux, and runtime/cgo is missing without cgo. So the list is the union over every port,
// with cgo on where the port supports it. The result is the same on every machine.
func StdPackages() ([]StdPackage, error) {
	stdOnce.Do(func() {
		platforms, err := Platforms()
		if err != nil {
			stdErr = err
			return
		}
		lists := make([][]StdPackage, len(platforms))
		errs := make([]error, len(platforms))
		var wg sync.WaitGroup
		sem := make(chan struct{}, 8)
		for i, p := range platforms {
			wg.Go(func() {
				sem <- struct{}{}
				defer func() { <-sem }()
				lists[i], errs[i] = listStd(p)
			})
		}
		wg.Wait()
		seen := map[string]bool{}
		for i := range platforms {
			if errs[i] != nil {
				stdErr = errs[i]
				return
			}
			for _, p := range lists[i] {
				if !seen[p.ImportPath] {
					seen[p.ImportPath] = true
					stdList = append(stdList, p)
				}
			}
		}
		sort.Slice(stdList, func(i, j int) bool { return stdList[i].ImportPath < stdList[j].ImportPath })
	})
	return stdList, stdErr
}

func listStd(p Platform) ([]StdPackage, error) {
	cgo := "0"
	if p.CgoSupported {
		cgo = "1"
	}
	cmd := exec.Command("go", "list", "-e", "-json=ImportPath,Dir,Doc", "std")
	cmd.Env = append(os.Environ(), "GOOS="+p.GOOS, "GOARCH="+p.GOARCH, "CGO_ENABLED="+cgo, "GOFLAGS=")
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go list std for %s/%s: %w", p.GOOS, p.GOARCH, err)
	}
	var list []StdPackage
	dec := json.NewDecoder(bytes.NewReader(out))
	for dec.More() {
		var sp StdPackage
		if err := dec.Decode(&sp); err != nil {
			return nil, err
		}
		if IsPublicStd(sp.ImportPath) {
			list = append(list, sp)
		}
	}
	return list, nil
}

// IsPublicStd reports whether an import path is a public standard library package path.
func IsPublicStd(path string) bool {
	for _, el := range strings.Split(path, "/") {
		if el == "internal" || el == "vendor" {
			return false
		}
	}
	return !strings.HasPrefix(path, "cmd/") && path != "cmd"
}

// API is the exported API of a package, as pkg.go.dev shows it for the build platform.
type API struct {
	Path     string
	Doc      string          // full package documentation
	Funcs    map[string]bool // package-level functions, including constructors
	Types    map[string]bool // exported types
	Methods  map[string]bool // "Type.Method" for exported types
	Values   map[string]bool // exported constants and variables
	Headings map[string]bool // "hdr-..." anchors of the package documentation
	Parsed   *doc.Package    // for checks that need more
	Fset     *token.FileSet
}

// Anchors returns the pkg.go.dev anchors of the package: names, Type.Method, and hdr- ids.
func (a *API) Anchor(id string) bool {
	return a.Funcs[id] || a.Types[id] || a.Methods[id] || a.Values[id] || a.Headings[id]
}

var (
	apiMu    sync.Mutex
	apiCache = map[string]*API{}
)

// LoadAPI reads the exported API of a standard library package from GOROOT.
func LoadAPI(path string) (*API, error) {
	apiMu.Lock()
	defer apiMu.Unlock()
	if a, ok := apiCache[path]; ok {
		return a, nil
	}
	dir := filepath.Join(build.Default.GOROOT, "src", filepath.FromSlash(path))
	bp, err := build.Default.ImportDir(dir, 0)
	if err != nil {
		return nil, fmt.Errorf("package %s: %w", path, err)
	}
	fset := token.NewFileSet()
	var files []*ast.File
	for _, name := range append(append([]string{}, bp.GoFiles...), bp.CgoFiles...) {
		f, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, parser.ParseComments)
		if err != nil {
			return nil, err
		}
		files = append(files, f)
	}
	d, err := doc.NewFromFiles(fset, files, path)
	if err != nil {
		return nil, err
	}
	a := &API{
		Path: path, Doc: d.Doc, Parsed: d, Fset: fset,
		Funcs: map[string]bool{}, Types: map[string]bool{}, Methods: map[string]bool{},
		Values: map[string]bool{}, Headings: map[string]bool{},
	}
	for _, f := range d.Funcs {
		a.Funcs[f.Name] = true
	}
	addValues := func(vs []*doc.Value) {
		for _, v := range vs {
			for _, n := range v.Names {
				if token.IsExported(n) {
					a.Values[n] = true
				}
			}
		}
	}
	addValues(d.Consts)
	addValues(d.Vars)
	for _, t := range d.Types {
		a.Types[t.Name] = true
		for _, f := range t.Funcs {
			a.Funcs[f.Name] = true
		}
		for _, m := range t.Methods {
			a.Methods[t.Name+"."+m.Name] = true
		}
		addValues(t.Consts)
		addValues(t.Vars)
	}
	var p comment.Parser
	for _, blk := range p.Parse(d.Doc).Content {
		if h, ok := blk.(*comment.Heading); ok {
			a.Headings[h.DefaultID()] = true
		}
	}
	apiCache[path] = a
	return a, nil
}

// ReadJSON decodes a file in data/ and rejects unknown fields.
func ReadJSON(root, name string, v any) error {
	data, err := os.ReadFile(filepath.Join(root, "data", name))
	if err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("data/%s: %w", name, err)
	}
	return nil
}
