// Command checklinks: Fetch every external link of the site (needs the network) and check that each page answers and has the link's #fragment.
package main

import (
	"flag"

	"gocheatsheet/tools/internal/checks"
	"gocheatsheet/tools/internal/site"
)

func main() {
	concurrency := flag.Int("concurrency", 4, "number of pages fetched at the same time")
	site.Main("checklinks", "Fetch every external link of the site (needs the network) and check that each page answers and has the link's #fragment. Optional arguments: Markdown paths to check only those pages.", func(root string, args []string) (*site.Result, error) {
		return checks.Links(root, args, *concurrency)
	})
}
