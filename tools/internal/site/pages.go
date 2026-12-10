package site

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Page is one Markdown page in docs/.
type Page struct {
	Path     string            // relative to the repository root, for example docs/syntax/slices.md
	Rel      string            // link path without .md, for example syntax/slices
	Text     string            // the whole file
	Lines    []string          // the lines of the file; Lines[0] is line 1
	Front    map[string]string // frontmatter keys
	Headings []Heading
	Sections []Section // one for each "##" heading
	Blocks   []Block   // fenced code blocks
}

// Heading is a Markdown ATX heading.
type Heading struct {
	Level    int
	Line     int
	Text     string // without the {#id} part
	ID       string // explicit id, or the VitePress slug of the text
	Explicit bool
}

// Section is a "##" heading and the lines up to the next "#" or "##" heading.
type Section struct {
	Heading Heading
	Start   int // line number of the first line after the heading
	Lines   []string
}

// Block is a fenced code block.
type Block struct {
	Line  int    // line number of the opening fence
	Info  string // the info string, for example "go body imports=fmt"
	Fence Fence
	Code  string // the lines between the fences, each followed by "\n"
	N     int    // number of code lines
}

// Line returns the text of the section line with number n.
func (s Section) Line(n int) string { return s.Lines[n-s.Start] }

var (
	headingRe  = regexp.MustCompile(`^(#{1,6})\s+(.*?)\s*$`)
	explicitRe = regexp.MustCompile(`\s*\{#([A-Za-z0-9_-]+)\}$`)
	fenceRe    = regexp.MustCompile("^\\s{0,3}(`{3,}|~{3,})(.*)$")
)

// LoadPages reads every Markdown page under docs/, without the .vitepress folder.
func LoadPages(root string) ([]*Page, error) {
	var pages []*Page
	docs := filepath.Join(root, "docs")
	err := filepath.WalkDir(docs, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == ".vitepress" || d.Name() == "public") {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(p, ".md") {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		pages = append(pages, ParsePage(filepath.ToSlash(rel), string(data)))
		return nil
	})
	sort.Slice(pages, func(i, j int) bool { return pages[i].Path < pages[j].Path })
	return pages, err
}

// ParsePage parses the text of a page. path is relative to the repository root.
func ParsePage(path, text string) *Page {
	p := &Page{
		Path:  path,
		Rel:   strings.TrimSuffix(strings.TrimPrefix(path, "docs/"), ".md"),
		Text:  text,
		Lines: strings.Split(strings.TrimSuffix(text, "\n"), "\n"),
		Front: map[string]string{},
	}
	start := 0
	if len(p.Lines) > 0 && p.Lines[0] == "---" {
		for i := 1; i < len(p.Lines); i++ {
			if p.Lines[i] == "---" {
				start = i + 1
				break
			}
			if k, v, ok := strings.Cut(p.Lines[i], ":"); ok {
				p.Front[strings.TrimSpace(k)] = strings.Trim(strings.TrimSpace(v), `"'`)
			}
		}
	}

	var cur *Section
	var block *Block
	var fence string
	var code strings.Builder
	for i := start; i < len(p.Lines); i++ {
		n, line := i+1, p.Lines[i]
		if block != nil {
			if m := fenceRe.FindStringSubmatch(line); m != nil && strings.HasPrefix(m[1], fence) && strings.TrimSpace(m[2]) == "" {
				block.Code = code.String()
				p.Blocks = append(p.Blocks, *block)
				block = nil
			} else {
				code.WriteString(line + "\n")
				block.N++
			}
			if cur != nil {
				cur.Lines = append(cur.Lines, line)
			}
			continue
		}
		if m := fenceRe.FindStringSubmatch(line); m != nil {
			fence = m[1]
			info := strings.TrimSpace(m[2])
			block = &Block{Line: n, Info: info, Fence: ParseFence(info)}
			code.Reset()
		} else if m := headingRe.FindStringSubmatch(line); m != nil {
			h := Heading{Level: len(m[1]), Line: n, Text: m[2]}
			if id := explicitRe.FindStringSubmatch(h.Text); id != nil {
				h.ID, h.Explicit = id[1], true
				h.Text = strings.TrimSpace(explicitRe.ReplaceAllString(h.Text, ""))
			} else {
				h.ID = Slugify(h.Text)
			}
			p.Headings = append(p.Headings, h)
			if h.Level <= 2 {
				if cur != nil {
					p.Sections = append(p.Sections, *cur)
					cur = nil
				}
				if h.Level == 2 {
					cur = &Section{Heading: h, Start: n + 1}
				}
				continue
			}
		}
		if cur != nil {
			cur.Lines = append(cur.Lines, line)
		}
	}
	if cur != nil {
		p.Sections = append(p.Sections, *cur)
	}
	return p
}

var (
	slugSpecial = regexp.MustCompile("[\\s~`!@#$%^&*()\\-_+=\\[\\]{}|\\\\;:\"'“”‘’<>,.?/]+")
	slugDashes  = regexp.MustCompile(`-{2,}`)
)

// Slugify gives the heading id that VitePress makes from a heading text (@mdit-vue/shared).
func Slugify(text string) string {
	s := strings.ReplaceAll(text, "`", "")
	s = strings.Map(func(r rune) rune {
		if r < 0x20 {
			return -1
		}
		return r
	}, s)
	s = slugSpecial.ReplaceAllString(s, "-")
	s = slugDashes.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if s != "" && s[0] >= '0' && s[0] <= '9' {
		s = "_" + s
	}
	return strings.ToLower(s)
}

// Site is the set of pages with an index of their anchors.
type Site struct {
	Pages []*Page
	byRel map[string]*Page
	ids   map[string]map[string]bool
}

// LoadSite reads all pages.
func LoadSite(root string) (*Site, error) {
	pages, err := LoadPages(root)
	if err != nil {
		return nil, err
	}
	s := &Site{Pages: pages, byRel: map[string]*Page{}, ids: map[string]map[string]bool{}}
	for _, p := range pages {
		s.byRel[p.Rel] = p
		s.ids[p.Rel] = map[string]bool{}
		for _, h := range p.Headings {
			s.ids[p.Rel][h.ID] = true
		}
	}
	return s, nil
}

// Page returns the page with the link path rel (for example "syntax/slices"), or nil.
func (s *Site) Page(rel string) *Page { return s.byRel[rel] }

// AnchorState says whether an anchor such as "syntax/slices#slice-expressions" exists.
type AnchorState int

const (
	AnchorOK        AnchorState = iota
	AnchorNoPage                // the page is not written yet: a gap
	AnchorMissing               // the page exists but has no such heading: an error
	AnchorMalformed             // not of the form "page#id"
)

func (s *Site) Anchor(anchor string) AnchorState {
	rel, id, ok := strings.Cut(anchor, "#")
	if !ok || rel == "" || id == "" || strings.HasPrefix(rel, "/") {
		return AnchorMalformed
	}
	ids, ok := s.ids[rel]
	switch {
	case !ok:
		return AnchorNoPage
	case !ids[id]:
		return AnchorMissing
	}
	return AnchorOK
}

// Section returns the "##" section with the anchor "page#id", or nil.
func (s *Site) Section(anchor string) *Section {
	rel, id, _ := strings.Cut(anchor, "#")
	p := s.byRel[rel]
	if p == nil {
		return nil
	}
	for i := range p.Sections {
		if p.Sections[i].Heading.ID == id {
			return &p.Sections[i]
		}
	}
	return nil
}

// ContentDirs are the folders whose pages follow the entry contract (SPEC.md section 8.1).
var ContentDirs = []string{"syntax/", "builtins/", "helpers/", "toolchain/"}

// IsContent reports whether the page is an entry page (not generated, not the home page).
func (p *Page) IsContent() bool {
	for _, d := range ContentDirs {
		if strings.HasPrefix(p.Rel, d) {
			return true
		}
	}
	return false
}

// Selected filters pages by command-line paths. No paths selects all pages.
func Selected(pages []*Page, paths []string) []*Page {
	if len(paths) == 0 {
		return pages
	}
	want := map[string]bool{}
	for _, a := range paths {
		want[filepath.ToSlash(filepath.Clean(a))] = true
	}
	var out []*Page
	for _, p := range pages {
		if want[p.Path] {
			out = append(out, p)
		}
	}
	return out
}

var inlineCodeRe = regexp.MustCompile("`+[^`]*`+")

// InlineCode returns the contents of the inline code spans in a line.
func InlineCode(line string) []string {
	var out []string
	for _, m := range inlineCodeRe.FindAllString(line, -1) {
		out = append(out, strings.TrimSpace(strings.Trim(m, "`")))
	}
	return out
}

// StripCode removes inline code spans from a line.
func StripCode(line string) string { return inlineCodeRe.ReplaceAllString(line, " ") }
