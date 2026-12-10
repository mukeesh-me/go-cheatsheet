// Package site holds what the checks and generators share: the repository layout, the
// Markdown pages, the snippet fence formats, the vendored specification, and the result type.
package site

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// GoVersion is the Go version that the reference documents (SPEC.md).
const GoVersion = "1.27"

// Root returns the repository root: the nearest directory, from the working directory up,
// that has SPEC.md and docs/.
func Root() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if isFile(filepath.Join(dir, "SPEC.md")) && isDir(filepath.Join(dir, "docs")) {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("repository root not found: run the tool inside the repository")
		}
		dir = parent
	}
}

func isFile(p string) bool { st, err := os.Stat(p); return err == nil && st.Mode().IsRegular() }
func isDir(p string) bool  { st, err := os.Stat(p); return err == nil && st.IsDir() }

// CheckGoVersion fails unless the go command on PATH is Go 1.27.x.
func CheckGoVersion() error {
	out, err := exec.Command("go", "env", "GOVERSION").Output()
	if err != nil {
		return fmt.Errorf("go env GOVERSION: %w", err)
	}
	v := strings.TrimSpace(string(out))
	if v != "go"+GoVersion && !strings.HasPrefix(v, "go"+GoVersion+".") {
		return fmt.Errorf("the checks need Go %s; the go command is %s", GoVersion, v)
	}
	return nil
}

// Result is the outcome of one check.
//
// Errors always fail the check. Gaps are content that is not written yet: they fail the
// check unless -allow-gaps is set. Notes never fail.
type Result struct {
	Name    string
	Total   int
	Covered int
	Errors  []string
	Gaps    []string
	Notes   []string
}

func (r *Result) Errorf(format string, args ...any) {
	r.Errors = append(r.Errors, fmt.Sprintf(format, args...))
}
func (r *Result) Gapf(format string, args ...any) {
	r.Gaps = append(r.Gaps, fmt.Sprintf(format, args...))
}
func (r *Result) Notef(format string, args ...any) {
	r.Notes = append(r.Notes, fmt.Sprintf(format, args...))
}

// Percent is the share of covered items, 100 when there is nothing to cover.
func (r *Result) Percent() float64 {
	if r.Total == 0 {
		return 100
	}
	return 100 * float64(r.Covered) / float64(r.Total)
}

// Main runs a check as a command. run gets the positional arguments. Relative paths in the
// arguments are relative to the repository root, because Main changes to it first.
func Main(name, usage string, run func(root string, args []string) (*Result, error)) {
	allowGaps := flag.Bool("allow-gaps", false, "report gaps (content not written yet) without failing")
	quiet := flag.Bool("quiet", false, "do not list gaps and notes")
	jsonOut := flag.String("json", "", "also write the result as JSON to this file (for gencoverage -from)")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "%s: %s\n\nUsage: %s [flags] [args]\n", name, usage, name)
		flag.PrintDefaults()
	}
	flag.Parse()
	root, err := Root()
	if err == nil {
		err = os.Chdir(root)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", name, err)
		os.Exit(2)
	}
	r, err := run(root, flag.Args())
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", name, err)
		os.Exit(2)
	}
	if *jsonOut != "" {
		data, _ := json.MarshalIndent(r, "", "  ")
		if err := os.WriteFile(*jsonOut, data, 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", name, err)
			os.Exit(2)
		}
	}
	os.Exit(Report(os.Stdout, r, *allowGaps, *quiet))
}

// Report prints a result and returns the exit code.
func Report(w *os.File, r *Result, allowGaps, quiet bool) int {
	section := func(title string, items []string) {
		if len(items) == 0 {
			return
		}
		fmt.Fprintf(w, "%s (%d):\n", title, len(items))
		for _, it := range items {
			fmt.Fprintf(w, "  %s\n", strings.ReplaceAll(it, "\n", "\n    "))
		}
	}
	section("ERRORS", r.Errors)
	if !quiet {
		section("GAPS", r.Gaps)
		section("NOTES", r.Notes)
	}
	fmt.Fprintf(w, "%s: %d/%d covered (%.1f%%), %d errors, %d gaps, %d notes\n",
		r.Name, r.Covered, r.Total, r.Percent(), len(r.Errors), len(r.Gaps), len(r.Notes))
	switch {
	case len(r.Errors) > 0:
		return 1
	case len(r.Gaps) > 0 && !allowGaps:
		fmt.Fprintf(w, "%s: gaps fail the check; use -allow-gaps while a phase is in progress\n", r.Name)
		return 1
	}
	return 0
}
