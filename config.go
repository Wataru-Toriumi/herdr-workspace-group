package main

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/pelletier/go-toml/v2"
)

const maxHeadingRunes = 80 // Herdr's limit for a workspace metadata token value.

type rule struct {
	heading      string
	labels       []*regexp.Regexp
	repositories []*regexp.Regexp
}

func readRules(path string) ([]rule, error) {
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var config struct {
		Groups []struct {
			Name         string   `toml:"name"`
			Icon         string   `toml:"icon"`
			Labels       []string `toml:"labels"`
			Repositories []string `toml:"repositories"`
		} `toml:"groups"`
	}
	if err := toml.NewDecoder(file).DisallowUnknownFields().Decode(&config); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	var rules []rule
	names := make(map[string]bool)
	for _, g := range config.Groups {
		if g.Name == "" || strings.TrimSpace(g.Name) != g.Name || utf8.RuneCountInString(g.Name) > maxHeadingRunes ||
			strings.IndexFunc(g.Name, func(r rune) bool { return !unicode.IsPrint(r) }) >= 0 {
			return nil, fmt.Errorf("invalid group name %q: use 1–80 printable characters with no outer whitespace", g.Name)
		}
		if names[g.Name] {
			return nil, fmt.Errorf("duplicate group name: %s", g.Name)
		}
		heading := g.Name
		if g.Icon != "" {
			if strings.TrimSpace(g.Icon) != g.Icon || strings.IndexFunc(g.Icon, unicode.IsControl) >= 0 ||
				strings.ContainsAny(g.Icon, "\u2028\u2029") {
				return nil, fmt.Errorf("%s: icon must be a single line with no control characters or outer whitespace", g.Name)
			}
			heading = g.Icon + " " + g.Name
			if utf8.RuneCountInString(heading) > maxHeadingRunes {
				return nil, fmt.Errorf("%s: icon, space and group name must fit within %d characters", g.Name, maxHeadingRunes)
			}
		}
		if len(g.Labels)+len(g.Repositories) == 0 {
			return nil, fmt.Errorf("%s: supply at least one label or repository pattern", g.Name)
		}
		labels, err := compilePatterns(g.Labels)
		if err != nil {
			return nil, fmt.Errorf("%s labels: %w", g.Name, err)
		}
		repos, err := compilePatterns(g.Repositories)
		if err != nil {
			return nil, fmt.Errorf("%s repositories: %w", g.Name, err)
		}
		names[g.Name] = true
		rules = append(rules, rule{heading: heading, labels: labels, repositories: repos})
	}
	return rules, nil
}

// Match whole labels, including slashes. Backslashes are literal in these globs.
func compilePatterns(patterns []string) ([]*regexp.Regexp, error) {
	var compiled []*regexp.Regexp
	for _, pattern := range patterns {
		if pattern == "" {
			return nil, errors.New("empty pattern")
		}
		var expr strings.Builder
		expr.WriteString("(?s)^")
		runes := []rune(pattern)
		for i := 0; i < len(runes); i++ {
			switch runes[i] {
			case '*':
				expr.WriteString(".*")
			case '?':
				expr.WriteByte('.')
			case '[':
				class, size := globClass(runes[i+1:])
				expr.WriteString(class)
				i += size
			default:
				expr.WriteString(regexp.QuoteMeta(string(runes[i])))
			}
		}
		expr.WriteByte('$')
		re, err := regexp.Compile(expr.String())
		if err != nil {
			return nil, fmt.Errorf("pattern %q: %w", pattern, err)
		}
		compiled = append(compiled, re)
	}
	return compiled, nil
}

// A leading ] belongs to the class; an unclosed [ is literal.
func globClass(tail []rune) (string, int) {
	start := 0
	negated := len(tail) > 0 && tail[0] == '!'
	if negated {
		start++
	}
	end := start
	if end < len(tail) && tail[end] == ']' {
		end++
	}
	for end < len(tail) && tail[end] != ']' {
		end++
	}
	if end == len(tail) {
		return `\[`, 0
	}
	var members strings.Builder
	for i := start; i < end; i++ {
		if i+2 < end && tail[i+1] == '-' {
			if tail[i] <= tail[i+2] {
				fmt.Fprintf(&members, `\x{%x}-\x{%x}`, tail[i], tail[i+2])
			}
			i += 2
		} else {
			fmt.Fprintf(&members, `\x{%x}`, tail[i])
		}
	}
	if members.Len() == 0 {
		if negated {
			return ".", end + 1
		}
		return `[^\x{0}-\x{10ffff}]`, end + 1
	}
	if negated {
		return "[^" + members.String() + "]", end + 1
	}
	return "[" + members.String() + "]", end + 1
}
