package checks

import (
	"fmt"
	"go/token"
	"go/types"
	"regexp"
	"strings"

	"gocheatsheet/tools/internal/site"
)

// anchorCheck records an anchor that a data file maps a name to.
// It returns true when the anchor exists.
func anchorCheck(s *site.Site, r *site.Result, what, anchor string) bool {
	if anchor == "" {
		r.Gapf("%s: no entry yet", what)
		return false
	}
	switch s.Anchor(anchor) {
	case site.AnchorOK:
		return true
	case site.AnchorNoPage:
		r.Gapf("%s: page of %s is not written yet", what, anchor)
	case site.AnchorMissing:
		r.Errorf("%s: no heading for %s; fix the page or the data file", what, anchor)
	case site.AnchorMalformed:
		r.Errorf("%s: anchor %q must look like syntax/slices#slice-expressions", what, anchor)
	}
	return false
}

// ---------------------------------------------------------------------------
// checksyntaxmap
// ---------------------------------------------------------------------------

// SyntaxMapFile maps each EBNF production of the specification to an entry.
const SyntaxMapFile = "syntax-map.json"

// SyntaxTarget is one value of data/syntax-map.json: an anchor, or "internal" with a reason.
type SyntaxTarget struct {
	Anchor   string `json:"anchor,omitempty"`
	Internal string `json:"internal,omitempty"`
}

// SyntaxMap checks that each EBNF production of the Go 1.27 specification maps to a page
// anchor, or is marked internal with a reason.
func SyntaxMap(root string) (*site.Result, error) {
	r := &site.Result{Name: "checksyntaxmap"}
	spec, err := site.LoadSpec(root)
	if err != nil {
		return nil, err
	}
	s, err := site.LoadSite(root)
	if err != nil {
		return nil, err
	}
	m := map[string]SyntaxTarget{}
	if err := site.ReadJSON(root, SyntaxMapFile, &m); err != nil {
		return nil, err
	}
	known := map[string]bool{}
	for _, prod := range spec.Productions {
		known[prod] = true
		r.Total++
		t, ok := m[prod]
		switch {
		case !ok:
			r.Gapf("production %s: not in data/%s", prod, SyntaxMapFile)
		case t.Anchor != "" && t.Internal != "":
			r.Errorf("production %s: give an anchor or internal, not both", prod)
		case t.Internal != "":
			r.Covered++
		case anchorCheck(s, r, "production "+prod, t.Anchor):
			r.Covered++
		}
	}
	for _, k := range site.SortedKeys(m) {
		if !known[k] {
			r.Errorf("data/%s: %s is not a production in %s", SyntaxMapFile, k, site.SpecFile)
		}
	}
	return r, nil
}

// ---------------------------------------------------------------------------
// checksymbols
// ---------------------------------------------------------------------------

// SymbolsFile lists every keyword, operator, and punctuation token.
const SymbolsFile = "symbols.json"

// SymbolRow is one row of data/symbols.json and of docs/symbols.md.
type SymbolRow struct {
	Token  string `json:"token"`
	Name   string `json:"name"`   // the token in words, for search (SPEC.md section 9)
	Kind   string `json:"kind"`   // operator, punctuation, or keyword
	Anchor string `json:"anchor"` // the entry, for example syntax/operators#bit-clear
}

// GoTokens returns every token of go/token that is a keyword or an operator.
// go/token counts punctuation such as "(" and "," as operators.
func GoTokens() []token.Token {
	var out []token.Token
	for t := token.ILLEGAL; t < token.Token(200); t++ {
		if t.IsKeyword() || t.IsOperator() {
			out = append(out, t)
		}
	}
	return out
}

// Symbols checks that each keyword, operator, and punctuation token has a row with a name
// and a valid anchor.
func Symbols(root string) (*site.Result, error) {
	r := &site.Result{Name: "checksymbols"}
	s, err := site.LoadSite(root)
	if err != nil {
		return nil, err
	}
	var rows []SymbolRow
	if err := site.ReadJSON(root, SymbolsFile, &rows); err != nil {
		return nil, err
	}
	byToken := map[string]SymbolRow{}
	for _, row := range rows {
		if _, dup := byToken[row.Token]; dup {
			r.Errorf("data/%s: token %q has two rows", SymbolsFile, row.Token)
		}
		byToken[row.Token] = row
	}
	known := map[string]bool{}
	for _, t := range GoTokens() {
		tok := t.String()
		known[tok] = true
		r.Total++
		row, ok := byToken[tok]
		if !ok {
			r.Gapf("token %s: not in data/%s", tok, SymbolsFile)
			continue
		}
		if wantKind := SymbolKind(tok); row.Kind != wantKind {
			r.Errorf("token %s: kind is %q; want %q", tok, row.Kind, wantKind)
		}
		if strings.TrimSpace(row.Name) == "" {
			r.Errorf("token %s: needs a name in words", tok)
			continue
		}
		if anchorCheck(s, r, "token "+tok, row.Anchor) {
			r.Covered++
		}
	}
	for _, row := range rows {
		if !known[row.Token] {
			r.Errorf("data/%s: %q is not a keyword or operator in go/token", SymbolsFile, row.Token)
		}
	}
	return r, nil
}

// SymbolKind gives the group of a token on the symbol page.
func SymbolKind(tok string) string {
	for _, t := range GoTokens() {
		if t.String() == tok {
			if t.IsKeyword() {
				return "keyword"
			}
			if !strings.ContainsAny(tok, "+-*/%&|^<>=!~:") || tok == ":" {
				return "punctuation"
			}
			return "operator"
		}
	}
	return ""
}

// ---------------------------------------------------------------------------
// checkbuiltins
// ---------------------------------------------------------------------------

// BuiltinsFile maps each predeclared name and each name of package unsafe to an entry.
const BuiltinsFile = "builtins.json"

// BuiltinNames returns the names of the universe scope and, with an "unsafe." prefix,
// the names of package unsafe.
func BuiltinNames() []string {
	var out []string
	out = append(out, types.Universe.Names()...)
	for _, n := range types.Unsafe.Scope().Names() {
		out = append(out, "unsafe."+n)
	}
	return out
}

// Builtins checks that each name in the universe scope and in package unsafe has an entry
// that names it in code.
func Builtins(root string) (*site.Result, error) {
	r := &site.Result{Name: "checkbuiltins"}
	s, err := site.LoadSite(root)
	if err != nil {
		return nil, err
	}
	m := map[string]string{}
	if err := site.ReadJSON(root, BuiltinsFile, &m); err != nil {
		return nil, err
	}
	known := map[string]bool{}
	for _, name := range BuiltinNames() {
		known[name] = true
		r.Total++
		anchor, ok := m[name]
		if !ok {
			r.Gapf("%s: not in data/%s", name, BuiltinsFile)
			continue
		}
		if !anchorCheck(s, r, name, anchor) {
			continue
		}
		// A name of package unsafe counts in either form: `Sizeof` or `unsafe.Sizeof`.
		short := strings.TrimPrefix(name, "unsafe.")
		if sec := s.Section(anchor); !sectionMentions(sec, short) && !sectionMentions(sec, name) {
			r.Errorf("%s: the entry %s does not name it in code (`%s`)", name, anchor, short)
			continue
		}
		r.Covered++
	}
	for _, k := range site.SortedKeys(m) {
		if !known[k] {
			r.Errorf("data/%s: %s is not a predeclared name or a name of package unsafe", BuiltinsFile, k)
		}
	}
	return r, nil
}

// sectionMentions reports whether a section (heading or body) has name in inline code,
// as a whole word.
func sectionMentions(sec *site.Section, name string) bool {
	if sec == nil {
		return false
	}
	word := regexp.MustCompile(`(^|[^\w.])` + regexp.QuoteMeta(name) + `($|\W)`)
	lines := append([]string{sec.Heading.Text}, sec.Lines...)
	for _, l := range lines {
		for _, c := range site.InlineCode(l) {
			if word.MatchString(c) {
				return true
			}
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// checkhelpers
// ---------------------------------------------------------------------------

// HelperPages maps the core helper packages (SPEC.md section 7.3) to their pages.
var HelperPages = map[string]string{
	"fmt":     "helpers/fmt",
	"strings": "helpers/strings",
	"strconv": "helpers/strconv",
	"slices":  "helpers/slices",
	"maps":    "helpers/maps",
	"errors":  "helpers/errors-and-cmp",
	"cmp":     "helpers/errors-and-cmp",
}

var fmtVerbRe = regexp.MustCompile(`(?m)^\t(%[^\s%]*[a-zA-Z%])\t`)

// FmtVerbs returns the verbs of the fmt package documentation, in order.
func FmtVerbs() ([]string, error) {
	api, err := site.LoadAPI("fmt")
	if err != nil {
		return nil, err
	}
	var out []string
	seen := map[string]bool{}
	for _, m := range fmtVerbRe.FindAllStringSubmatch(api.Doc, -1) {
		if !seen[m[1]] {
			seen[m[1]] = true
			out = append(out, m[1])
		}
	}
	return out, nil
}

// Helpers checks that each exported function, type, and method of the core helper packages
// has an entry, and that each fmt verb has a table row.
//
// A function or type is covered when its page has it in inline code as pkg.Name, for example
// `strings.Cut(s, sep)`. A method is covered by `Type.Method` or `(*Type).Method`, with or
// without the package name, for example `(*strings.Builder).WriteString`.
func Helpers(root string) (*site.Result, error) {
	r := &site.Result{Name: "checkhelpers"}
	s, err := site.LoadSite(root)
	if err != nil {
		return nil, err
	}
	for _, pkg := range site.SortedKeys(HelperPages) {
		rel := HelperPages[pkg]
		api, err := site.LoadAPI(pkg)
		if err != nil {
			return nil, err
		}
		page := s.Page(rel)
		var codes []string
		if page != nil {
			for _, l := range page.Lines {
				codes = append(codes, site.InlineCode(l)...)
			}
		}
		has := func(re *regexp.Regexp) bool {
			for _, c := range codes {
				if re.MatchString(c) {
					return true
				}
			}
			return false
		}
		q := regexp.QuoteMeta
		var names []string
		for _, n := range site.SortedKeys(api.Funcs) {
			names = append(names, "func "+n)
		}
		for _, n := range site.SortedKeys(api.Types) {
			names = append(names, "type "+n)
		}
		for _, n := range site.SortedKeys(api.Methods) {
			names = append(names, "method "+n)
		}
		for _, item := range names {
			kind, name, _ := strings.Cut(item, " ")
			r.Total++
			var re *regexp.Regexp
			if kind == "method" {
				typ, meth, _ := strings.Cut(name, ".")
				re = regexp.MustCompile(`(\(\*?(` + q(pkg) + `\.)?` + q(typ) + `\)|\b(` + q(pkg) + `\.)?` + q(typ) + `)\.` + q(meth) + `\b`)
			} else {
				re = regexp.MustCompile(`(^|[^\w.])` + q(pkg) + `\.` + q(name) + `\b`)
			}
			what := fmt.Sprintf("%s %s.%s", kind, pkg, name)
			switch {
			case page == nil:
				r.Gapf("%s: page %s is not written yet", what, rel)
			case !has(re):
				r.Gapf("%s: no entry on %s", what, rel)
			default:
				r.Covered++
			}
		}
	}

	verbs, err := FmtVerbs()
	if err != nil {
		return nil, err
	}
	page := s.Page(HelperPages["fmt"])
	firstCells := map[string]bool{}
	if page != nil {
		for _, l := range page.Lines {
			if cells := tableCells(l); strings.HasPrefix(strings.TrimSpace(l), "|") && len(cells) > 0 {
				for _, c := range site.InlineCode(cells[0]) {
					firstCells[c] = true
				}
			}
		}
	}
	for _, v := range verbs {
		r.Total++
		switch {
		case page == nil:
			r.Gapf("fmt verb %s: page %s is not written yet", v, HelperPages["fmt"])
		case !firstCells[v]:
			r.Gapf("fmt verb %s: no table row with `%s` in the first column", v, v)
		default:
			r.Covered++
		}
	}
	return r, nil
}
