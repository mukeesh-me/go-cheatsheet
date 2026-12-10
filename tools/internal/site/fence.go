package site

import "strings"

// Fence is the snippet format of a code block (SPEC.md section 8.3).
// docs/.vitepress/fence.ts parses the same info strings for the "Copy as program" button.
type Fence struct {
	Lang    string   // first word of the info string
	Kind    string   // for Lang "go": "body", "file", or "norun"
	Imports []string // from imports=a,b
	Unknown []string // words that the format does not define
}

// Languages that a page may use.
var Languages = map[string]bool{"go": true, "gomod": true, "sh": true, "text": true}

func ParseFence(info string) Fence {
	words := strings.Fields(info)
	if len(words) == 0 {
		return Fence{}
	}
	f := Fence{Lang: words[0]}
	if f.Lang == "go" {
		f.Kind = "file"
	}
	for _, w := range words[1:] {
		switch {
		case f.Lang == "go" && w == "body":
			f.Kind = "body"
		case f.Lang == "go" && w == "norun":
			f.Kind = "norun"
		case f.Lang == "go" && strings.HasPrefix(w, "imports="):
			for _, imp := range strings.Split(strings.TrimPrefix(w, "imports="), ",") {
				if imp != "" {
					f.Imports = append(f.Imports, imp)
				}
			}
		default:
			f.Unknown = append(f.Unknown, w)
		}
	}
	return f
}
