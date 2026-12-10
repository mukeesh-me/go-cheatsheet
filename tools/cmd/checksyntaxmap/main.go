// Command checksyntaxmap: Check that each EBNF production of the Go 1.27 specification maps to an entry or is marked internal.
package main

import (
	"gocheatsheet/tools/internal/checks"
	"gocheatsheet/tools/internal/site"
)

func main() {
	site.Main("checksyntaxmap", "Check that each EBNF production of the Go 1.27 specification maps to an entry or is marked internal.", func(root string, _ []string) (*site.Result, error) {
		return checks.SyntaxMap(root)
	})
}
