// Command checkhelpers: Check that each exported function, type, and method of the core helper packages, and each fmt verb, has an entry.
package main

import (
	"gocheatsheet/tools/internal/checks"
	"gocheatsheet/tools/internal/site"
)

func main() {
	site.Main("checkhelpers", "Check that each exported function, type, and method of the core helper packages, and each fmt verb, has an entry.", func(root string, _ []string) (*site.Result, error) {
		return checks.Helpers(root)
	})
}
