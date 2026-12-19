// Command render-cards fills the landing page with a card for every exp/ and
// cmd/ folder.
//
// Playable experiments (Under the Bridge, Unkernel Dojo) stay hardcoded in
// the template. Every other exp/ folder becomes a "source" or "CLI" card
// linking to its tree on GitHub, and every cmd/ folder (the stable commands)
// becomes a card labelled "Stable command". Titles and blurbs come from each
// README, or from a package comment / main.go when there is no README.
//
// Usage (from site/):
//
//	go run ./scripts/render-cards \
//	    -template index.html -exp ../exp -cmd ../cmd -out ../_site/index.html
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const (
	githubTree     = "https://github.com/qjcg/arcadia/tree/main"
	expPlaceholder = "<!-- exp-cards -->"
	cmdPlaceholder = "<!-- cmd-cards -->"
)

// playable experiments have hand-authored cards in the template.
var playable = map[string]bool{"billy-bear": true, "under-the-bridge": true, "unkernel-dojo": true}

// card is one generated landing-page card.
type card struct {
	name, title, blurb, badge string
}

// section is the cards that replace one placeholder in the template.
type section struct {
	placeholder string
	group       string // directory the cards come from: "exp" or "cmd"
	kind        string // the card's kicker, e.g. "Experiment"
	cards       []card
}

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "render-cards:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("render-cards", flag.ContinueOnError)
	fs.SetOutput(stderr)
	templatePath := fs.String("template", "", "landing page template (required)")
	expDir := fs.String("exp", "", "the exp/ directory (required)")
	cmdDir := fs.String("cmd", "../cmd", "the cmd/ directory")
	outPath := fs.String("out", "", "where to write the page (required)")
	list := fs.Bool("print", false, "print the catalog to stdout (still writes -out)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *templatePath == "" || *expDir == "" || *outPath == "" {
		fs.Usage()
		return errors.New("-template, -exp and -out are required")
	}

	tmpl, err := os.ReadFile(*templatePath)
	if err != nil {
		return err
	}
	sections := []section{
		{expPlaceholder, "exp", "Experiment", collect(*expDir, cliOrSource, playable)},
		{cmdPlaceholder, "cmd", "Stable command", collect(*cmdDir, cliOrSource, nil)},
	}
	page, err := render(string(tmpl), sections)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(*outPath), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(*outPath, []byte(page), 0o644); err != nil {
		return err
	}
	if *list {
		for _, s := range sections {
			for _, c := range s.cards {
				fmt.Fprintf(stdout, "%s/%s\t%s\t%s\t%s\n", s.group, c.name, c.badge, c.title, c.blurb)
			}
		}
		fmt.Fprintf(stderr, "# %d exp cards, %d cmd cards -> %s\n",
			len(sections[0].cards), len(sections[1].cards), *outPath)
	}
	return nil
}

// collect makes one card per subfolder of root. badge labels each card from
// its folder and blurb. A missing root yields no cards.
func collect(root string, badge func(dir, blurb string) string, skip map[string]bool) []card {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil
	}
	var names []string
	for _, e := range entries {
		dir := filepath.Join(root, e.Name())
		if info, err := os.Stat(dir); err != nil || !info.IsDir() {
			continue
		}
		if skip[e.Name()] || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		names = append(names, e.Name())
	}
	sort.Strings(names)

	cards := make([]card, 0, len(names))
	for _, name := range names {
		dir := filepath.Join(root, name)
		title, blurb := describe(dir)
		cards = append(cards, card{name, title, blurb, badge(dir, blurb)})
	}
	return cards
}

// render replaces each section's placeholder with its cards.
func render(tmpl string, sections []section) (string, error) {
	for _, s := range sections {
		if !strings.Contains(tmpl, s.placeholder) {
			return "", fmt.Errorf("template is missing %s", s.placeholder)
		}
		var b strings.Builder
		for i, c := range s.cards {
			if i > 0 {
				b.WriteString("\n\n")
			}
			b.WriteString(cardHTML(c, s.group, s.kind))
		}
		tmpl = strings.ReplaceAll(tmpl, s.placeholder, b.String())
	}
	return tmpl, nil
}

func cardHTML(c card, group, kind string) string {
	href := fmt.Sprintf("%s/%s/%s", githubTree, group, c.name)
	return fmt.Sprintf(`        <li>
          <article class="card card-source">
            <div class="art art-plain" aria-hidden="true">
              <span>%[1]s/%[2]s</span>
            </div>
            <div class="card-body">
              <p class="kicker">%[3]s &middot; %[4]s</p>
              <h3>
                <a class="stretch" href="%[5]s">%[6]s</a>
              </h3>
              <p>
                %[7]s
              </p>
              <p class="cta">
                <span class="btn">View source <b aria-hidden="true">&rarr;</b></span>
              </p>
            </div>
          </article>
        </li>`, group, escape(c.name), kind, escape(c.badge), escape(href), escape(c.title), escape(c.blurb))
}

var escaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#x27;")

// escape is HTML escaping for text and attribute values.
func escape(s string) string { return escaper.Replace(s) }
