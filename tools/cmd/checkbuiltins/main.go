// Command checkbuiltins: Check that each predeclared name and each name of package unsafe has an entry.
package main

import (
	"gocheatsheet/tools/internal/checks"
	"gocheatsheet/tools/internal/site"
)

func main() {
	site.Main("checkbuiltins", "Check that each predeclared name and each name of package unsafe has an entry.", func(root string, _ []string) (*site.Result, error) {
		return checks.Builtins(root)
	})
}
