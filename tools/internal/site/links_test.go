package site

import "testing"

func TestCommandLinks(t *testing.T) {
	for _, tc := range []struct {
		path string
		want bool
	}{{"cmd/go", true}, {"cmd/gofmt", true}, {"cmd/compile", true}, {"cmd/internal/obj", false}, {"cmd/vendor", false}, {"fmt", false}} {
		if got := IsCommand(tc.path); got != tc.want {
			t.Errorf("IsCommand(%q) = %v", tc.path, got)
		}
	}
	for _, id := range []string{"hdr-Build_constraints", "hdr-Testing_functions", "hdr-Environment_variables", "hdr-The_go_mod_file"} {
		api, err := LoadAPI("cmd/go")
		if err != nil {
			t.Fatal(err)
		}
		if !api.Anchor(id) {
			t.Errorf("cmd/go has no anchor %s", id)
		}
	}
	api, err := LoadAPI("cmd/compile")
	if err != nil {
		t.Fatal(err)
	}
	t.Log(len(api.Headings), api.Headings)
}
