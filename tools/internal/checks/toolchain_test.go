package checks

import "testing"

func TestMentions(t *testing.T) {
	for _, tc := range []struct {
		code, name string
		want       bool
	}{
		{"go build -o app", "-o", true},
		{"go build -out", "-o", false},
		{"GOARCH=arm64", "arm", false},
		{"linux_arm.go", "arm", true},
		{"GOARCH", "AR", false},
		{"x != y", "!", false},
		{"!linux && amd64", "!", true},
		{"!linux && amd64", "&&", true},
		{"x_test.go", "_test.go", true},
		{"go get example.com/m@latest", "@latest", true},
		{"go mod tidy", "go mod tidy", true},
		{"go modx", "go mod", false},
		{"GOMIPS64", "GOMIPS", false},
	} {
		if got := mentions([]string{tc.code}, tc.name); got != tc.want {
			t.Errorf("mentions(%q, %q) = %v, want %v", tc.code, tc.name, got, tc.want)
		}
	}
}

func TestToolchainItems(t *testing.T) {
	items, err := ToolchainItems()
	if err != nil {
		t.Fatal(err)
	}
	count := map[string]int{}
	for _, it := range items {
		count[it.Page]++
	}
	t.Log(len(items), count)
	mod, _ := modfileDirectives("File")
	work, _ := modfileDirectives("WorkFile")
	t.Log(mod, work)
	if len(mod) < 10 || len(work) < 5 {
		t.Errorf("directives: go.mod %v, go.work %v", mod, work)
	}
}

func TestCheckShell(t *testing.T) {
	good := `go build -o app -trimpath -ldflags "-X main.version=1.0" ./cmd/app
GOOS=linux GOARCH=arm64 go build ./...
go test -race -count=1 -run 'TestX/sub' -bench=. -benchmem ./... # comment
go test -cover -coverprofile=c.out ./... && go tool cover -html=c.out
go run . -port 8080
go mod tidy -v
go mod edit -require=example.com/m@v1.2.3
go work use -r ./tools
go get example.com/m@latest
go list -m -json all
go vet -vettool=x ./...
go env -w GOPRIVATE=example.com
go doc -all strings
go clean -cache -testcache
gofmt -l -w .`
	if errs := checkShell(good); len(errs) > 0 {
		t.Errorf("good lines: %v", errs)
	}
	for _, bad := range []string{"go biuld .", "go mod tidyx", "go test -racey ./...", "go build -frob ./...", "gofmt -z ."} {
		if errs := checkShell(bad); len(errs) == 0 {
			t.Errorf("%q: no error", bad)
		}
	}
}

func TestTableCells(t *testing.T) {
	got := tableCells("| `a \\|\\| b` | or |")
	if len(got) != 2 || got[0] != "`a || b`" || got[1] != "or" {
		t.Errorf("tableCells = %q", got)
	}
}
