package site

import (
	"go/build"
	"net/url"
	"path/filepath"
	"strings"
)

// LinkChecker validates the href of a DocLink (SPEC.md section 8.1, item 7).
type LinkChecker struct {
	Spec *Spec
	std  map[string]bool
}

func NewLinkChecker(spec *Spec) (*LinkChecker, error) {
	pkgs, err := StdPackages()
	if err != nil {
		return nil, err
	}
	lc := &LinkChecker{Spec: spec, std: map[string]bool{}}
	for _, p := range pkgs {
		lc.std[p.ImportPath] = true
	}
	return lc, nil
}

// IsCommand reports whether path is a command of the Go distribution, such as cmd/go or
// cmd/gofmt: a package main in $GOROOT/src/cmd. pkg.go.dev shows their documentation, and
// LoadAPI reads its headings (hdr- anchors) from GOROOT.
func IsCommand(path string) bool {
	name, ok := strings.CutPrefix(path, "cmd/")
	if !ok || name == "" {
		return false
	}
	for _, el := range strings.Split(name, "/") {
		if el == "internal" || el == "vendor" || el == "testdata" {
			return false
		}
	}
	bp, err := build.Default.ImportDir(filepath.Join(build.Default.GOROOT, "src", filepath.FromSlash(path)), 0)
	return err == nil && bp.Name == "main"
}

// Unchecked lists official pages whose anchors the build cannot check offline.
// A link to them is accepted with a note.
var Unchecked = []string{
	"https://go.dev/doc/",
	"https://go.dev/ref/mod",
	"https://go.dev/ref/mem",
	"https://go.dev/blog/",
	"https://go.dev/wiki/",
}

// Check returns "" for a valid link, "note: ..." for a link that is accepted but not
// checked, or an error message.
func (lc *LinkChecker) Check(href string) string {
	u, err := url.Parse(href)
	if err != nil || u.Scheme != "https" {
		return "link must be an https URL: " + href
	}
	switch {
	case u.Host == "go.dev" && u.Path == "/ref/spec":
		if u.Fragment == "" {
			return "link to the specification needs a section anchor: " + href
		}
		if !lc.Spec.IDs[u.Fragment] {
			return "no anchor #" + u.Fragment + " in " + SpecFile
		}
		return ""
	case u.Host == "pkg.go.dev":
		path := strings.Trim(u.Path, "/")
		if !lc.std[path] && !IsCommand(path) {
			return "not a public standard library package or a command in cmd/: " + path
		}
		if u.Fragment == "" {
			return ""
		}
		api, err := LoadAPI(path)
		if err != nil {
			return err.Error()
		}
		if !api.Anchor(u.Fragment) {
			return "package " + path + " has no symbol or heading #" + u.Fragment
		}
		return ""
	}
	for _, prefix := range Unchecked {
		if strings.HasPrefix(href, prefix) || href == strings.TrimSuffix(prefix, "/") {
			return "note: anchor not checked offline: " + href
		}
	}
	return "link must point to go.dev or pkg.go.dev: " + href
}
