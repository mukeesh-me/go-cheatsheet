// Command checktoolchain: Check that each toolchain page exists and shows each go command, go.mod and go.work directive, port, test form, and environment variable.
package main

import (
	"gocheatsheet/tools/internal/checks"
	"gocheatsheet/tools/internal/site"
)

func main() {
	site.Main("checktoolchain", "Check that each toolchain page exists and shows each go command, go.mod and go.work directive, port, test form, and environment variable.", func(root string, _ []string) (*site.Result, error) {
		return checks.Toolchain(root)
	})
}
