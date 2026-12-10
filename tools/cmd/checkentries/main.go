// Command checkentries: Check the entry contract, the writing rules, and every official link. Arguments: Markdown paths to check only those pages.
package main

import (
	"gocheatsheet/tools/internal/checks"
	"gocheatsheet/tools/internal/site"
)

func main() {
	site.Main("checkentries", "Check the entry contract, the writing rules, and every official link. Arguments: Markdown paths to check only those pages.", checks.Entries)
}
