// Command checksymbols: Check that each keyword, operator, and punctuation token of go/token has a row in data/symbols.json with a valid anchor.
package main

import (
	"gocheatsheet/tools/internal/checks"
	"gocheatsheet/tools/internal/site"
)

func main() {
	site.Main("checksymbols", "Check that each keyword, operator, and punctuation token of go/token has a row in data/symbols.json with a valid anchor.", func(root string, _ []string) (*site.Result, error) {
		return checks.Symbols(root)
	})
}
