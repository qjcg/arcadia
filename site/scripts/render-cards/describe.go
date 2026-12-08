package main

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// reservedTitles are headings that name a section, not a project.
var reservedTitles = map[string]bool{
	"features": true, "useful links": true, "install": true, "usage": true,
	"quickstart": true, "layout": true, "run": true, "notes": true,
	"development": true, "develop": true, "contributing": true,
	"license": true, "changelog": true, "overview": true,
	"table of contents": true, "background": true, "requirements": true,
	"configuration": true, "examples": true, "docs": true,
	"documentation": true,
}

var (
	// skipLine matches lines that carry no prose: blanks, comments, badges,
	// images, link definitions and rules.
	skipLine = regexp.MustCompile(`^(?:\s*$|\s*<!--|\s*\[!\[|\s*!\[|\s*\[[^\]]+\]:|\s*[-*]{3,}\s*$|\s*={3,}\s*$)`)

	h1Line       = regexp.MustCompile(`^#\s+`)
	subHeading   = regexp.MustCompile(`^#{2,6}\s+`)
	listItem     = regexp.MustCompile(`^(?:[-*+]\s+|\d+\.\s+)`)
	quoteMarker  = regexp.MustCompile(`^>\s?`)
	quoteLines   = regexp.MustCompile(`(?m)^>\s?`)
	frontMatter  = regexp.MustCompile(`(?s)^---\n.*?\n---\n`)
	titleSplit   = regexp.MustCompile(`\s+[—–|:]\s+`)
	linkInline   = regexp.MustCompile(`\[([^\]]+)\]\([^)]+\)`)
	linkRef      = regexp.MustCompile(`\[([^\]]+)\]\[[^\]]*\]`)
	linkBare     = regexp.MustCompile(`\[([^\]]+)\]`)
	codeSpan     = regexp.MustCompile("`([^`]+)`")
	strong       = regexp.MustCompile(`\*\*([^*]+)\*\*`)
	emStar       = regexp.MustCompile(`\*([^*]+)\*`)
	emUnderscore = regexp.MustCompile(`_([^_]+)_`)
	listIntro    = regexp.MustCompile(`(?i)[,;:]?\s*(?:(?:it )?(?:also )?(?:provides|includes?|features|such as)|the following)\.?$`)
	instruction  = regexp.MustCompile(`(?i)^(?:Run|Install|Usage|Type|Execute|Add |See |From the |For scope)\b`)
	endsSentence = regexp.MustCompile(`[.!?]"?$`)
	definition   = regexp.MustCompile(`^(?:(?:A|An|The|This|It|Named)\b|[\pL\pN_][\pL\pN_.-]{0,24}(?:\s*\([^)]+\))?\s+(?:is|are|generates|combines|brings|transforms|defines)\b)`)
	library      = regexp.MustCompile(`(?i)^A library\b|\bis a library\b`)
	packageDoc   = regexp.MustCompile(`(?s)^((?://.*\n)+)\s*package\s+\w+`)
	packagePrefx = regexp.MustCompile(`(?i)^Package\s+\w+\s+`)
	commentMark  = regexp.MustCompile(`^//\s?`)
	pangramVar   = regexp.MustCompile(`pangrams?\s*:=`)
)

// describe returns a folder's card title and blurb: from its README, else
// from a Go package comment, else a plain note that there is no README.
func describe(dir string) (title, blurb string) {
	name := filepath.Base(dir)
	title = name
	if text, err := os.ReadFile(filepath.Join(dir, "README.md")); err == nil {
		title, blurb = parseReadme(string(text), name)
	}
	if blurb == "" {
		blurb = fallbackFromGo(dir)
	}
	if blurb == "" {
		blurb = "No README yet."
	}
	return title, blurb
}

// cliOrSource labels a card "CLI" when the folder has a main package, and
// "source" for libraries and everything else.
func cliOrSource(dir, blurb string) string {
	if library.MatchString(blurb) {
		return "source"
	}
	if isFile(filepath.Join(dir, "main.go")) {
		return "CLI"
	}
	if len(findMains(filepath.Join(dir, "cmd"))) > 0 {
		return "CLI"
	}
	return "source"
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

// findMains lists main.go files under root, sorted.
func findMains(root string) []string {
	var found []string
	_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && d.Name() == "main.go" {
			found = append(found, path)
		}
		return nil
	})
	sort.Strings(found)
	return found
}

type block struct {
	heading bool
	text    string
}

func parseReadme(text, folder string) (title, blurb string) {
	if loc := frontMatter.FindStringIndex(text); loc != nil {
		text = text[loc[1]:]
	}
	var h1 string
	var haveTitle bool
	var paras []string
	for _, b := range blocks(splitLines(text)) {
		if b.heading && !haveTitle {
			// An H1 after the intro is a section, not the project title.
			if len(paras) > 0 || reservedTitles[strings.ToLower(strings.TrimSpace(b.text))] {
				continue
			}
			h1, haveTitle = b.text, true
			continue
		}
		if !b.heading {
			if plain := stripMarkdown(b.text); plain != "" {
				paras = append(paras, plain)
			}
		}
	}
	if !haveTitle {
		h1 = ""
	}
	return pickTitle(h1, folder), pickBlurb(paras)
}

func splitLines(text string) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	lines := strings.Split(text, "\n")
	if n := len(lines); n > 0 && lines[n-1] == "" {
		lines = lines[:n-1]
	}
	return lines
}

// blocks walks a Markdown body and returns its H1 headings and prose
// paragraphs, skipping code fences, tables, lists, badges and sub-headings.
func blocks(lines []string) []block {
	var out []block
	i, n := 0, len(lines)
	for i < n {
		raw := lines[i]
		line := strings.TrimSpace(raw)
		switch {
		case strings.HasPrefix(line, "```"):
			i++
			for i < n && !strings.HasPrefix(strings.TrimSpace(lines[i]), "```") {
				i++
			}
			i++
			continue
		case skipLine.MatchString(raw) || strings.HasPrefix(line, "|"):
			i++
			continue
		case h1Line.MatchString(line) && !strings.HasPrefix(line, "##"):
			out = append(out, block{true, strings.TrimSpace(h1Line.ReplaceAllString(line, ""))})
			i++
			continue
		case subHeading.MatchString(line):
			i++
			continue
		case listItem.MatchString(line):
			for i < n {
				t := strings.TrimSpace(lines[i])
				if t != "" && !listItem.MatchString(t) && !strings.HasPrefix(lines[i], "  ") {
					break
				}
				i++
			}
			continue
		}
		var buf []string
		for i < n {
			s := strings.TrimRightFunc(lines[i], unicode.IsSpace)
			t := strings.TrimSpace(s)
			if t == "" || strings.HasPrefix(t, "```") || strings.HasPrefix(t, "#") ||
				strings.HasPrefix(t, "|") || listItem.MatchString(t) || skipLine.MatchString(s) {
				break
			}
			buf = append(buf, quoteMarker.ReplaceAllString(s, ""))
			i++
		}
		if len(buf) > 0 {
			out = append(out, block{false, strings.Join(buf, " ")})
		} else {
			i++
		}
	}
	return out
}

func pickTitle(h1, folder string) string {
	if h1 == "" {
		return folder
	}
	short := strings.TrimSpace(titleSplit.Split(h1, 2)[0])
	folderL, shortL := strings.ToLower(folder), strings.ToLower(short)
	if folderL == shortL || strings.HasPrefix(folderL, shortL) {
		return short
	}
	if strings.HasPrefix(shortL, folderL) {
		return short
	}
	// A real project title that does not repeat the folder name, such as
	// "RouletTEa Roubaisienne" in exp/roubaix.
	_, size := utf8.DecodeRuneInString(h1)
	if strings.Contains(h1, " ") || strings.IndexFunc(h1[size:], unicode.IsUpper) >= 0 {
		return h1
	}
	return folder
}

// stripMarkdown reduces inline Markdown to its words.
func stripMarkdown(text string) string {
	text = linkInline.ReplaceAllString(text, "$1")
	text = linkRef.ReplaceAllString(text, "$1")
	text = linkBare.ReplaceAllString(text, "$1")
	text = codeSpan.ReplaceAllString(text, "$1")
	text = strong.ReplaceAllString(text, "$1")
	text = unwrapEmphasis(text, emStar)
	text = unwrapEmphasis(text, emUnderscore)
	text = quoteLines.ReplaceAllString(text, "")
	text = strings.Join(strings.Fields(text), " ")
	text = strings.ReplaceAll(text, "its'", "its")
	// A colon or "it provides" that introduced a list we skipped.
	text = listIntro.ReplaceAllString(text, "")
	return strings.TrimRight(text, " ,;:")
}

// unwrapEmphasis drops the markers of re's matches (group 1 is the content)
// unless a word character touches them, as in snake_case_names.
func unwrapEmphasis(text string, re *regexp.Regexp) string {
	var b strings.Builder
	pos := 0
	for pos < len(text) {
		loc := re.FindStringSubmatchIndex(text[pos:])
		if loc == nil {
			break
		}
		start, end := pos+loc[0], pos+loc[1]
		before, _ := utf8.DecodeLastRuneInString(text[:start])
		after, _ := utf8.DecodeRuneInString(text[end:])
		if (start > 0 && isWord(before)) || (end < len(text) && isWord(after)) {
			// Not emphasis; resume just past this opening marker.
			b.WriteString(text[pos : start+1])
			pos = start + 1
			continue
		}
		b.WriteString(text[pos:start])
		b.WriteString(text[pos+loc[2] : pos+loc[3]])
		pos = end
	}
	b.WriteString(text[pos:])
	return b.String()
}

func isWord(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }

// sentencesOf splits text after ., ! or ? (and an optional closing quote)
// that is followed by whitespace or the end.
func sentencesOf(text string) []string {
	runes := []rune(text)
	var out []string
	last := 0
	for i := 1; i <= len(runes); i++ {
		if i < len(runes) && !unicode.IsSpace(runes[i]) {
			continue
		}
		prev := runes[i-1]
		ends := strings.ContainsRune(".!?", prev) ||
			(i >= 2 && strings.ContainsRune(".!?", runes[i-2]) && strings.ContainsRune("\"'”’", prev))
		if !ends {
			continue
		}
		if s := strings.TrimSpace(string(runes[last:i])); s != "" {
			out = append(out, s)
		}
		last = i
	}
	if s := strings.TrimSpace(string(runes[last:])); s != "" {
		out = append(out, s)
	}
	return out
}

// firstSentences keeps up to two sentences, at most 240 characters,
// skipping sentences that are instructions ("Run ...").
func firstSentences(text string) string {
	const maxChars, maxSentences = 240, 2
	all := sentencesOf(text)
	var parts []string
	for _, s := range all {
		if !instruction.MatchString(s) {
			parts = append(parts, s)
		}
	}
	if len(parts) == 0 {
		parts = all
	}
	var out []string
	for _, part := range parts {
		candidate := strings.Join(append(append([]string{}, out...), part), " ")
		if len(out) > 0 && (len(out) >= maxSentences || utf8.RuneCountInString(candidate) > maxChars) {
			break
		}
		out = append(out, part)
	}
	if len(out) > 0 {
		text = strings.Join(out, " ")
	}
	if runes := []rune(text); len(runes) > maxChars {
		cut := string(runes[:maxChars-1])
		if i := strings.LastIndex(cut, " "); i >= 0 {
			cut = cut[:i]
		}
		text = strings.TrimRight(cut, ".,;:") + "…"
	}
	return text
}

func endsASentence(text string) bool { return endsSentence.MatchString(text) }

// looksLikeSlogan reports whether text is a short tagline that should be
// followed by the real one-sentence blurb.
func looksLikeSlogan(text string) bool {
	n := utf8.RuneCountInString(text)
	if n > 90 {
		return false
	}
	if r, _ := utf8.DecodeRuneInString(text); strings.ContainsRune("\"“'", r) {
		return true
	}
	return n <= 70
}

func pickBlurb(paras []string) string {
	if len(paras) == 0 {
		return ""
	}
	first := strings.TrimSpace(paras[0])
	if looksLikeSlogan(first) && len(paras) > 1 {
		second := strings.TrimSpace(paras[1])
		// Only append a following definition, not leftover usage text.
		if definition.MatchString(second) || !endsASentence(first) {
			if !endsASentence(first) {
				first = strings.TrimRight(first, ".,;:—–- ") + "."
			}
			return firstSentences(first + " " + second)
		}
	}
	if !endsASentence(first) {
		first = strings.TrimRight(first, ".,;:—–- ") + "."
	}
	return firstSentences(first)
}

// packageComment returns the doc comment that opens a Go file, as plain text.
func packageComment(path string) string {
	src, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	m := packageDoc.FindStringSubmatch(string(src))
	if m == nil {
		return ""
	}
	var lines []string
	for _, line := range strings.Split(strings.TrimRight(m[1], "\n"), "\n") {
		lines = append(lines, commentMark.ReplaceAllString(line, ""))
	}
	return stripMarkdown(strings.TrimSpace(strings.Join(lines, " ")))
}

// fallbackFromGo describes a folder that has no usable README from the doc
// comment of its main package.
func fallbackFromGo(dir string) string {
	var mains []string
	if isFile(filepath.Join(dir, "main.go")) {
		mains = append(mains, filepath.Join(dir, "main.go"))
	}
	mains = append(mains, findMains(filepath.Join(dir, "cmd"))...)
	if len(mains) == 0 {
		mains, _ = filepath.Glob(filepath.Join(dir, "*.go"))
		sort.Strings(mains)
	}
	for _, path := range mains {
		if doc := packageComment(path); doc != "" {
			doc = packagePrefx.ReplaceAllString(doc, "")
			return firstSentences(doc)
		}
	}
	if src, err := os.ReadFile(filepath.Join(dir, "main.go")); err == nil {
		if pangramVar.Match(src) && strings.Contains(string(src), "rand.") {
			return "Prints a randomly chosen pangram."
		}
	}
	return ""
}
