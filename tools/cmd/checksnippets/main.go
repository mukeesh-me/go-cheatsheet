// Command checksnippets: Run or compile every snippet in docs/ with Go 1.27 (SPEC.md section 8.3). Arguments: Markdown paths to check only those pages.
package main

import (
	"gocheatsheet/tools/internal/checks"
	"gocheatsheet/tools/internal/site"
)

func main() {
	site.Main("checksnippets", "Run or compile every snippet in docs/ with Go 1.27 (SPEC.md section 8.3). Arguments: Markdown paths to check only those pages.", checks.Snippets)
}
