package main

import (
	"fmt"
	"regexp"
	"strings"
)

// pruner matches paths against shell-style globs with the semantics of
// Python's fnmatch: * matches anything including "/", ? matches one
// character, and [seq] and [!seq] match a set.
type pruner struct {
	globs []glob
}

type glob struct {
	re       *regexp.Regexp
	hasSlash bool
}

func newPruner(patterns []string) (*pruner, error) {
	p := &pruner{}
	for _, pattern := range patterns {
		re, err := regexp.Compile(translate(pattern))
		if err != nil {
			return nil, fmt.Errorf("bad -prune pattern %q: %w", pattern, err)
		}
		p.globs = append(p.globs, glob{re, strings.Contains(pattern, "/")})
	}
	return p, nil
}

// matches reports whether rel, a slash-separated path, is pruned. A pattern
// without a slash also matches the last element alone.
func (p *pruner) matches(rel string) bool {
	if p == nil {
		return false
	}
	base := rel[strings.LastIndex(rel, "/")+1:]
	for _, g := range p.globs {
		if g.re.MatchString(rel) || (!g.hasSlash && g.re.MatchString(base)) {
			return true
		}
	}
	return false
}

// translate turns a glob into an anchored regular expression.
func translate(pattern string) string {
	var b strings.Builder
	b.WriteString(`(?s)^`)
	runes := []rune(pattern)
	for i := 0; i < len(runes); i++ {
		switch c := runes[i]; c {
		case '*':
			b.WriteString(`.*`)
		case '?':
			b.WriteString(`.`)
		case '[':
			j := i + 1
			if j < len(runes) && runes[j] == '!' {
				j++
			}
			if j < len(runes) && runes[j] == ']' {
				j++
			}
			for j < len(runes) && runes[j] != ']' {
				j++
			}
			if j >= len(runes) {
				b.WriteString(`\[`)
				continue
			}
			set := string(runes[i+1 : j])
			set = strings.NewReplacer(`\`, `\\`, `[`, `\[`).Replace(set)
			switch {
			case strings.HasPrefix(set, "!"):
				set = "^" + set[1:]
			case strings.HasPrefix(set, "^"):
				set = `\` + set
			}
			b.WriteString("[" + set + "]")
			i = j
		default:
			b.WriteString(regexp.QuoteMeta(string(c)))
		}
	}
	b.WriteString(`$`)
	return b.String()
}
