package checks

import (
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"sync"
)

// checkShell checks the go and gofmt command lines of an sh snippet: the subcommand exists
// in Go 1.27, and each flag before the first argument of "go run", or before -args, appears in
// the help text of the command. It does not run the commands.
func checkShell(code string) []string {
	var errs []string
	for _, line := range shellCommands(code) {
		words := strings.Fields(line)
		// Leading variable assignments: GOOS=linux GOARCH=arm64 go build
		for len(words) > 0 && regexp.MustCompile(`^[A-Z_][A-Z0-9_]*=`).MatchString(words[0]) {
			words = words[1:]
		}
		if len(words) == 0 {
			continue
		}
		switch words[0] {
		case "go":
			if err := checkGoLine(words[1:]); err != "" {
				errs = append(errs, fmt.Sprintf("%s: %s", line, err))
			}
		case "gofmt":
			help, err := gofmtHelp()
			if err != nil {
				return append(errs, err.Error())
			}
			for _, f := range flagsOf(words[1:], false) {
				if !hasFlag(help, f) {
					errs = append(errs, fmt.Sprintf("%s: gofmt has no flag -%s", line, f))
				}
			}
		}
	}
	return errs
}

// shellCommands splits an sh snippet into commands: it joins continued lines, removes
// comments, and splits at ;, &&, ||, and |.
func shellCommands(code string) []string {
	code = strings.ReplaceAll(code, "\\\n", " ")
	var out []string
	for _, l := range strings.Split(code, "\n") {
		if i := strings.Index(l, " #"); i >= 0 {
			l = l[:i]
		}
		if strings.HasPrefix(strings.TrimSpace(l), "#") {
			continue
		}
		for _, part := range regexp.MustCompile(`&&|\|\||;|\|`).Split(l, -1) {
			if p := strings.TrimSpace(part); p != "" {
				out = append(out, p)
			}
		}
	}
	return out
}

// Commands whose help text points to "go help build" for the shared build flags.
var buildFlagCommands = map[string]bool{"build": true, "clean": true, "generate": true, "get": true, "install": true, "list": true, "run": true, "test": true, "vet": true}

func checkGoLine(args []string) string {
	if len(args) == 0 {
		return ""
	}
	top, err := goHelpCommands("")
	if err != nil {
		return err.Error()
	}
	cmd := args[0]
	if !contains(top, cmd) && cmd != "help" {
		return fmt.Sprintf("go has no command %q", cmd)
	}
	path := []string{cmd}
	rest := args[1:]
	if cmd == "mod" || cmd == "work" {
		if len(rest) == 0 {
			return ""
		}
		subs, err := goHelpCommands(cmd)
		if err != nil {
			return err.Error()
		}
		if !contains(subs, rest[0]) {
			return fmt.Sprintf("go %s has no command %q", cmd, rest[0])
		}
		path, rest = append(path, rest[0]), rest[1:]
	}
	if cmd == "tool" || cmd == "help" {
		return "" // the flags belong to the tool
	}
	help, err := cachedHelp(path...)
	if err != nil {
		return err.Error()
	}
	if buildFlagCommands[cmd] {
		b, err := cachedHelp("build")
		if err != nil {
			return err.Error()
		}
		help += b
	}
	if cmd == "test" || cmd == "vet" {
		t, err := cachedHelp("testflag")
		if err != nil {
			return err.Error()
		}
		help += t
	}
	for _, f := range flagsOf(rest, cmd == "run") {
		if !hasFlag(help, f) {
			return fmt.Sprintf("flag -%s is not in go help %s", f, strings.Join(path, " "))
		}
	}
	return ""
}

// flagsOf returns the flag names (without "-" and "=value") of a command line. It stops at
// -args, at --, and for go run at the first argument that names the program.
func flagsOf(args []string, stopAtProgram bool) []string {
	var out []string
	for _, a := range args {
		if a == "-args" || a == "--" {
			break
		}
		if stopAtProgram && (strings.HasSuffix(a, ".go") || a == "." || strings.HasPrefix(a, "./") || strings.Contains(a, "@")) {
			break
		}
		if !strings.HasPrefix(a, "-") || a == "-" {
			continue
		}
		name := strings.TrimLeft(a, "-")
		name, _, _ = strings.Cut(name, "=")
		if name != "" && regexp.MustCompile(`^[a-zA-Z][\w.]*$`).MatchString(name) {
			out = append(out, name)
		}
	}
	return out
}

func hasFlag(help, name string) bool {
	return regexp.MustCompile(`(^|[\s\[(,'"])--?(test\.)?` + regexp.QuoteMeta(name) + `($|[\s=\[\],.:)'"])`).MatchString(help)
}

var (
	helpMu    sync.Mutex
	helpCache = map[string]string{}
)

func cachedHelp(args ...string) (string, error) {
	key := strings.Join(args, " ")
	helpMu.Lock()
	defer helpMu.Unlock()
	if h, ok := helpCache[key]; ok {
		return h, nil
	}
	h, err := goHelp(args...)
	if err != nil {
		return "", err
	}
	helpCache[key] = h
	return h, nil
}

func gofmtHelp() (string, error) {
	helpMu.Lock()
	defer helpMu.Unlock()
	if h, ok := helpCache["gofmt"]; ok {
		return h, nil
	}
	out, _ := exec.Command("gofmt", "-h").CombinedOutput() // exits 2 after the usage text
	if !strings.Contains(string(out), "usage") {
		return "", fmt.Errorf("gofmt -h: no usage text: %s", out)
	}
	helpCache["gofmt"] = string(out)
	return string(out), nil
}
