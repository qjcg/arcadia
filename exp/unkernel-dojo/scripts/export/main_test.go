package main

import (
	"strings"
	"testing"
)

func TestIsolate(t *testing.T) {
	got, err := isolate("<!doctype html>\n<html>\n<head>\n<meta charset=\"utf-8\">\n<script type=\"module\" src=\"assets/page.js\"></script>")
	if err != nil {
		t.Fatal(err)
	}
	if i, j := strings.Index(got, coiTag), strings.Index(got, "assets/page.js"); i < 0 || i > j {
		t.Fatalf("coi.js is not ahead of the page's scripts:\n%s", got)
	}
	if _, err := isolate("<html></html>"); err == nil {
		t.Fatal("isolate accepted a page without <head>")
	}
}

func TestSkip(t *testing.T) {
	if !skip("distros/alpine-03-emacs.erofs.json") || skip("distros/alpine-03-emacs.erofs") {
		t.Fatal("skip should drop build stamps only")
	}
}
