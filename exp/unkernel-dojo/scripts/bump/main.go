// Command bump moves the dojo to unkernel's latest release (or -tag): it
// resolves the release's commit, hashes GitHub's source tarball of that
// commit and the release's page.json, and rewrites unkernel.json, the one
// place the dojo names its unkernel version.
//
//	go run ./scripts/bump [-tag v0.3.0-261208-e33fa0c] [-check]
//
// -check only reports whether a newer release exists (exit status 0
// either way). $GITHUB_TOKEN, if set, raises the API rate limit. When
// $GITHUB_OUTPUT is set (in GitHub Actions) it also writes changed, tag,
// previous, commit and compare there for the workflow that opens the PR.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/qjcg/arcadia/exp/unkernel-dojo/internal/dojo"
)

func main() {
	log.SetFlags(0)
	tag := flag.String("tag", "", "release tag to pin (default: the latest release)")
	check := flag.Bool("check", false, "only report whether the pin is out of date")
	flag.Parse()
	if err := run(*tag, *check); err != nil {
		log.Fatal("bump: ", err)
	}
}

func run(tag string, check bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	paths, err := dojo.Locate()
	if err != nil {
		return err
	}
	old, err := paths.LoadPin()
	if err != nil {
		return err
	}
	up := dojo.Upstream{Token: os.Getenv("GITHUB_TOKEN")}
	if tag == "" {
		if tag, err = up.Latest(ctx, old.Repo); err != nil {
			return err
		}
	}
	if tag == old.Tag {
		fmt.Printf("unkernel %s is current\n", old.Tag)
		return output(map[string]string{"changed": "false", "tag": tag, "previous": old.Tag})
	}
	if check {
		fmt.Printf("unkernel %s is out of date: %s is out\n", old.Tag, tag)
		return output(map[string]string{"changed": "true", "tag": tag, "previous": old.Tag})
	}
	pin, page, err := up.PinFor(ctx, old.Repo, tag)
	if err != nil {
		return err
	}
	if err := paths.SavePin(pin); err != nil {
		return err
	}
	fmt.Printf("unkernel %s -> %s (commit %s, Linux %s)\n", old.Tag, pin.Tag, pin.Commit[:12], page.Linux)
	return output(map[string]string{
		"changed":  "true",
		"tag":      pin.Tag,
		"previous": old.Tag,
		"commit":   pin.Commit,
		"linux":    page.Linux,
		"compare":  fmt.Sprintf("https://github.com/%s/compare/%s...%s", pin.Repo, old.Tag, pin.Tag),
	})
}

// output appends key=value lines to $GITHUB_OUTPUT, if set.
func output(kv map[string]string) error {
	file := os.Getenv("GITHUB_OUTPUT")
	if file == "" {
		return nil
	}
	f, err := os.OpenFile(file, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	for _, k := range []string{"changed", "tag", "previous", "commit", "linux", "compare"} {
		if v, ok := kv[k]; ok {
			if _, err := fmt.Fprintf(f, "%s=%s\n", k, v); err != nil {
				f.Close()
				return err
			}
		}
	}
	return f.Close()
}
