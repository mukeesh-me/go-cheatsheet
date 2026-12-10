package checks

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"gocheatsheet/tools/internal/site"
)

// Entries checks the entry contract (SPEC.md section 8.1), the writing rules (section 8.5),
// and every official link. It applies to the "##" entries of the pages in docs/syntax,
// docs/builtins, docs/helpers, and docs/toolchain. A page can leave the entry structure with
// "entries: false" in its frontmatter (for example a generated table); the writing rules and
// the link checks still apply to it.
//
// Each <!-- VERIFY --> mark is a gap (SPEC.md section 15, rule 6).
func Entries(root string, paths []string) (*site.Result, error) {
	r := &site.Result{Name: "checkentries"}
	s, err := site.LoadSite(root)
	if err != nil {
		return nil, err
	}
	spec, err := site.LoadSpec(root)
	if err != nil {
		return nil, err
	}
	links, err := site.NewLinkChecker(spec)
	if err != nil {
		return nil, err
	}
	for _, p := range site.Selected(s.Pages, paths) {
		for i, line := range p.Lines {
			for _, m := range docLinkRe.FindAllStringSubmatch(line, -1) {
				switch msg := links.Check(m[1]); {
				case msg == "":
				case strings.HasPrefix(msg, "note: "):
					r.Notef("%s:%d: %s", p.Path, i+1, strings.TrimPrefix(msg, "note: "))
				default:
					r.Errorf("%s:%d: %s", p.Path, i+1, msg)
				}
			}
			// A mark inside inline code is text about the mark, not a mark.
			if strings.Contains(site.StripCode(line), VerifyMark) {
				r.Gapf("%s:%d: unverified statement (%s)", p.Path, i+1, VerifyMark)
			}
		}
		if !p.IsContent() {
			continue
		}
		checkWriting(p, r)
		if p.Front["entries"] == "false" {
			continue
		}
		ids := map[string]int{}
		for _, h := range p.Headings {
			if prev, ok := ids[h.ID]; ok {
				r.Errorf("%s:%d: heading id %q is also used on line %d", p.Path, h.Line, h.ID, prev)
			}
			ids[h.ID] = h.Line
		}
		if len(p.Sections) == 0 {
			r.Errorf("%s: page has no entries", p.Path)
		}
		for _, sec := range p.Sections {
			r.Total++
			if checkEntry(p, sec, r) {
				r.Covered++
			}
		}
	}
	return r, nil
}

// VerifyMark marks a statement that is not verified yet.
const VerifyMark = "<!-- VERIFY -->"

var (
	docLinkRe = regexp.MustCompile(`<DocLink\s+href="([^"]+)"[^>]*/>`)
	sinceRe   = regexp.MustCompile(`<SinceBadge\s+v="([^"]*)"(\s+mod)?\s*/>`)
	bannedRe  = regexp.MustCompile(`(?i)\b(simply|just|obviously|easy|easily)\b`)
	htmlTagRe = regexp.MustCompile(`<[^>]+>`)
	mdLinkRe  = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
	sentRe    = regexp.MustCompile(`[.!?](\s+|$)`)
)

const (
	maxWords  = 20
	maxBlocks = 3
	minSince  = 18 // Since badges for Go 1.18 or later only
)

type part struct {
	kind string // line, table, code, subheading, watch, since, doclink, and "+" for continuation lines
	line int
	text string
}

func checkEntry(p *site.Page, sec site.Section, r *site.Result) bool {
	h := sec.Heading
	where := fmt.Sprintf("%s:%d (%s)", p.Path, h.Line, h.Text)
	var errs []string
	if !h.Explicit {
		errs = append(errs, "heading needs an explicit id, for example {#slice-expressions}")
	}

	var parts []part
	inFence := false
	for i, line := range sec.Lines {
		n, s := sec.Start+i, strings.TrimSpace(line)
		if strings.HasPrefix(s, "```") || strings.HasPrefix(s, "~~~") {
			if !inFence {
				parts = append(parts, part{"code", n, s})
			}
			inFence = !inFence
			continue
		}
		if inFence || s == "" || strings.HasPrefix(s, "<!--") {
			continue
		}
		last := ""
		if len(parts) > 0 {
			last = parts[len(parts)-1].kind
		}
		switch {
		case strings.HasPrefix(s, "#"):
			parts = append(parts, part{"subheading", n, s})
		case strings.HasPrefix(s, "|"):
			if last != "table" {
				parts = append(parts, part{"table", n, s})
			}
		case strings.HasPrefix(s, "**Watch out:**"):
			parts = append(parts, part{"watch", n, s})
		case sinceRe.MatchString(s):
			parts = append(parts, part{"since", n, s})
		case docLinkRe.MatchString(s):
			parts = append(parts, part{"doclink", n, s})
		case last == "watch" || last == "line":
			parts = append(parts, part{last + "+", n, s})
		case strings.HasSuffix(last, "+"):
			parts = append(parts, part{last, n, s})
		default:
			parts = append(parts, part{"line", n, s})
		}
	}

	count := map[string]int{}
	var order []string
	for _, pt := range parts {
		count[pt.kind]++
		order = append(order, pt.kind)
	}
	if len(parts) == 0 || parts[0].kind != "line" {
		errs = append(errs, "the first part must be one line that says what the construct does")
	} else {
		if w := len(strings.Fields(site.StripCode(parts[0].text))); w > maxWords {
			errs = append(errs, fmt.Sprintf("the one line has %d words; the maximum is %d", w, maxWords))
		}
		if count["line+"] > 0 {
			errs = append(errs, "the one line continues over more than one line")
		}
	}
	var table string
	for _, pt := range parts {
		if pt.kind == "table" {
			table = pt.text
			break
		}
	}
	if table == "" {
		errs = append(errs, "no forms table")
	} else if cols := tableCells(table); len(cols) != 2 || cols[0] != "Form" || cols[1] != "Meaning" {
		errs = append(errs, "the forms table must have the columns | Form | Meaning |")
	}
	if n := count["code"]; n < 1 || n > maxBlocks {
		errs = append(errs, fmt.Sprintf("%d code blocks; an entry needs 1 to %d", n, maxBlocks))
	}
	if count["watch"] > 1 {
		errs = append(errs, "more than one **Watch out:**")
	}
	if count["watch"]+count["watch+"] > 3 {
		errs = append(errs, "**Watch out:** is longer than three lines")
	}
	if count["since"] > 1 {
		errs = append(errs, "more than one SinceBadge")
	}
	if count["doclink"] != 1 {
		errs = append(errs, fmt.Sprintf("%d DocLink components; an entry needs exactly one", count["doclink"]))
	} else if order[len(order)-1] != "doclink" {
		errs = append(errs, "the DocLink must be the last part of the entry")
	}
	rank := map[string]int{"line": 0, "line+": 0, "table": 1, "code": 2, "subheading": 2, "watch": 3, "watch+": 3, "since": 4, "doclink": 5}
	for i := 1; i < len(order); i++ {
		if rank[order[i]] < rank[order[i-1]] {
			errs = append(errs, "parts are out of order (line, table, code, watch out, since, link)")
			break
		}
	}
	for _, pt := range parts {
		if pt.kind != "since" {
			continue
		}
		v := sinceRe.FindStringSubmatch(pt.text)[1]
		minor, ok := strings.CutPrefix(v, "1.")
		n, err := strconv.Atoi(minor)
		current, _ := strconv.Atoi(strings.TrimPrefix(site.GoVersion, "1."))
		switch {
		case !ok || err != nil:
			errs = append(errs, fmt.Sprintf("line %d: SinceBadge version must look like 1.x: %q", pt.line, v))
		case n < minSince || n > current:
			errs = append(errs, fmt.Sprintf("line %d: SinceBadge %s is outside 1.%d to %s", pt.line, v, minSince, site.GoVersion))
		}
	}
	for _, e := range errs {
		r.Errorf("%s: %s", where, e)
	}
	return len(errs) == 0
}

// tableCells splits a table row at each "|" that is not escaped as "\|". An escaped pipe
// becomes "|" in the cell, as in the rendered table.
func tableCells(row string) []string {
	row = strings.TrimSpace(row)
	row = strings.TrimPrefix(row, "|")
	if strings.HasSuffix(row, "|") && !strings.HasSuffix(row, "\\|") {
		row = row[:len(row)-1]
	}
	var cells []string
	var cell strings.Builder
	for i := 0; i < len(row); i++ {
		switch {
		case row[i] == '\\' && i+1 < len(row) && row[i+1] == '|':
			cell.WriteByte('|')
			i++
		case row[i] == '|':
			cells = append(cells, strings.TrimSpace(cell.String()))
			cell.Reset()
		default:
			cell.WriteByte(row[i])
		}
	}
	return append(cells, strings.TrimSpace(cell.String()))
}

// checkWriting applies the writing rules of SPEC.md section 8.5 to the prose of a page.
func checkWriting(p *site.Page, r *site.Result) {
	inFence := false
	start := 0
	if len(p.Front) > 0 {
		for i := 1; i < len(p.Lines); i++ {
			if p.Lines[i] == "---" {
				start = i + 1
				break
			}
		}
	}
	for i := start; i < len(p.Lines); i++ {
		n, line := i+1, p.Lines[i]
		s := strings.TrimSpace(line)
		if strings.HasPrefix(s, "```") || strings.HasPrefix(s, "~~~") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		prose := htmlTagRe.ReplaceAllString(site.StripCode(line), " ")
		if m := bannedRe.FindString(prose); m != "" {
			r.Errorf("%s:%d: do not use the word %q", p.Path, n, m)
		}
		if strings.HasPrefix(s, "|") || strings.HasPrefix(s, "#") || strings.HasPrefix(s, "<") {
			continue
		}
		text := mdLinkRe.ReplaceAllString(prose, "$1")
		for _, sentence := range splitSentences(text) {
			if w := len(strings.Fields(sentence)); w > maxWords {
				r.Notef("%s:%d: sentence has %d words: %.60s...", p.Path, n, w, sentence)
			}
		}
	}
}

func splitSentences(text string) []string {
	var out []string
	last := 0
	for _, loc := range sentRe.FindAllStringIndex(text, -1) {
		out = append(out, strings.TrimSpace(text[last:loc[1]]))
		last = loc[1]
	}
	if rest := strings.TrimSpace(text[last:]); rest != "" {
		out = append(out, rest)
	}
	return out
}
