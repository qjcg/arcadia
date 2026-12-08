package main

import (
	"testing"

	"github.com/qjcg/arcadia/exp/unkernel-dojo/internal/dojo"
)

func TestDropWisp(t *testing.T) {
	for in, want := range map[string]string{
		"It has tools, and outbound TCP goes through this page’s Wisp proxy. Enjoy.": "It has tools. Enjoy.",
		"It has tools. Outbound TCP goes through this page’s Wisp proxy.":            "It has tools.",
		"No proxy here.": "No proxy here.",
	} {
		if got := dropWisp(in); got != want {
			t.Errorf("dropWisp(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestOffline(t *testing.T) {
	kata := &dojo.Kata{Network: true, Try: []string{"emacs -nw", "wget -qO- https://example.com/", "curl x", "elbereth version"}}
	entry := &dojo.Object{}
	entry.Set("network", true)
	entry.Set("try", kata.Try)
	entry.Set("image", "alpine.erofs")
	offline(kata, entry)
	got, _ := dojo.Marshal(entry)
	want := `{"network":false,"try":["emacs -nw","elbereth version"],"image":"alpine.erofs","note":"Guest networking is off on this static copy."}`
	if string(got) != want {
		t.Fatalf("got %s\nwant %s", got, want)
	}
}
