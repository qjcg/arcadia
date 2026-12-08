package main

import (
	"testing"

	"github.com/rogpeppe/go-internal/testscript"
)

func TestMain(m *testing.M) {
	testscript.Main(m, map[string]func(){
		"render-cards": main,
	})
}

func TestCLI(t *testing.T) {
	testscript.Run(t, testscript.Params{
		Dir: "testdata",
	})
}

func TestFirstSentences(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"one sentence", "A tool.", "A tool."},
		{"two sentences", "One. Two. Three.", "One. Two."},
		{"skips instructions", "Run it first. Does a thing.", "Does a thing."},
		{"keeps closing quote", `He said "stop." Then left.`, `He said "stop." Then left.`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := firstSentences(tt.in); got != tt.want {
				t.Errorf("firstSentences(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestStripMarkdown(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"link", "See [the docs](http://x.test/y).", "See the docs."},
		{"code and bold", "Use `go run` for **speed**.", "Use go run for speed."},
		{"emphasis", "An *interactive* tool", "An interactive tool"},
		{"snake case is not emphasis", "set my_var_name now", "set my_var_name now"},
		{"drops a dangling list intro", "Written in Lisp, it provides", "Written in Lisp"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := stripMarkdown(tt.in); got != tt.want {
				t.Errorf("stripMarkdown(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
