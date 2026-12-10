package site

import (
	"html"
	"os"
	"path/filepath"
	"regexp"
	"sort"
)

// SpecFile is the vendored Go specification (SPEC.md section 10).
const SpecFile = "data/go-spec-1.27.html"

// Spec holds what the checks need from the specification.
type Spec struct {
	IDs         map[string]bool // id="..." attributes: the anchors of https://go.dev/ref/spec
	Productions []string        // EBNF production names, in document order
}

var (
	ebnfBlockRe = regexp.MustCompile(`(?s)<pre class="ebnf">(.*?)</pre>`)
	tagRe       = regexp.MustCompile(`<[^>]+>`)
	productRe   = regexp.MustCompile(`(?m)^([A-Za-z_]\w*)\s*=`)
	idRe        = regexp.MustCompile(`\sid="([^"]+)"`)
)

func LoadSpec(root string) (*Spec, error) {
	data, err := os.ReadFile(filepath.Join(root, SpecFile))
	if err != nil {
		return nil, err
	}
	return ParseSpec(string(data)), nil
}

func ParseSpec(text string) *Spec {
	s := &Spec{IDs: map[string]bool{}}
	for _, m := range idRe.FindAllStringSubmatch(text, -1) {
		s.IDs[m[1]] = true
	}
	seen := map[string]bool{}
	for _, b := range ebnfBlockRe.FindAllStringSubmatch(text, -1) {
		body := html.UnescapeString(tagRe.ReplaceAllString(b[1], ""))
		for _, m := range productRe.FindAllStringSubmatch(body, -1) {
			if !seen[m[1]] {
				seen[m[1]] = true
				s.Productions = append(s.Productions, m[1])
			}
		}
	}
	return s
}

// SortedKeys returns the keys of a map in order.
func SortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
