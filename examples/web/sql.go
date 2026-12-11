//go:build js && wasm

// The SQL of the example: when a statement ends, its colors, and the words
// that Tab completes. examples/web/sql.go is a copy of this file, for the
// live demo of the site. TestTheDemoHasTheSQLOfTheExample checks that the two
// are the same.

package main

import (
	"sort"
	"strings"

	"github.com/xo/rline"
)

// keywords, types and constants are the words that the example colors and
// completes.
var (
	keywords = words("select from where insert into values update set delete join left inner " +
		"on group order by having limit as distinct create table drop alter index " +
		"case cast coalesce column constraint count check commit")
	types     = words("int integer text varchar boolean timestamp date numeric serial")
	constants = words("null true false and or not")
)

// words returns a set of the words of s.
func words(s string) map[string]bool {
	m := make(map[string]bool)
	for _, w := range strings.Fields(s) {
		m[w] = true
	}
	return m
}

// defineStyles gives the styles of the example their colors.
func defineStyles(p *rline.Prompt) {
	p.DefineStyle("sql-keyword", "bold ansi-red")
	p.DefineStyle("sql-type", "bold ansi-yellow")
	p.DefineStyle("sql-const", "bold ansi-fuchsia")
	p.DefineStyle("sql-number", "bold ansi-aqua")
	p.DefineStyle("sql-string", "bold ansi-lime")
	p.DefineStyle("sql-comment", "ansi-gray")
}

// incomplete reports whether Enter starts a new row: until the statement
// ends with a semicolon. A command that starts with a backslash, and a line
// with nothing in it, end at Enter.
func incomplete(text string) bool {
	last := strings.TrimSpace(text[strings.LastIndexByte(text, '\n')+1:])
	if strings.TrimSpace(text) == "" || strings.HasPrefix(last, `\`) {
		return false
	}
	return !strings.HasSuffix(strings.TrimSpace(text), ";")
}

// highlight colors a statement as it is typed. It marks the comments, the
// strings, the numbers and the words that it knows.
func highlight(l *rline.LineStyle) {
	s := l.Text()
	for i := 0; i < len(s); {
		switch {
		case strings.HasPrefix(s[i:], "--"):
			n := strings.IndexByte(s[i:], '\n')
			if n < 0 {
				n = len(s) - i
			}
			l.Style(i, n, "sql-comment")
			i += n
		case s[i] == '\'':
			n := strings.IndexByte(s[i+1:], '\'')
			if n < 0 {
				n = len(s) - i
			} else {
				n += 2
			}
			l.Style(i, n, "sql-string")
			i += n
		case isDigit(s[i]):
			n := 0
			for i+n < len(s) && (isDigit(s[i+n]) || s[i+n] == '.') {
				n++
			}
			l.Style(i, n, "sql-number")
			i += n
		case isWordByte(s[i]):
			n := 0
			for i+n < len(s) && isWordByte(s[i+n]) {
				n++
			}
			switch w := strings.ToLower(s[i : i+n]); {
			case keywords[w]:
				l.Style(i, n, "sql-keyword")
			case types[w]:
				l.Style(i, n, "sql-type")
			case constants[w]:
				l.Style(i, n, "sql-const")
			}
			i += n
		default:
			i++
		}
	}
}

// complete offers the words that start with the word before the cursor.
func complete(c *rline.Completion, prefix string) {
	// With the cursor inside a word, there is nothing to complete.
	if line, at := c.Text(), c.Cursor(); at < len(line) && isWordByte(line[at]) {
		return
	}
	word := prefix[strings.LastIndexAny(prefix, " \t\n(,")+1:]
	if word == "" {
		return
	}
	lower := strings.ToLower(word)
	var found []string
	for _, set := range []map[string]bool{keywords, types, constants} {
		for w := range set {
			if strings.HasPrefix(w, lower) && w != lower {
				found = append(found, w)
			}
		}
	}
	sort.Strings(found)
	for _, w := range found {
		if !c.AddCandidate(rline.Candidate{Replacement: w, DeleteBefore: len(word), Suffix: " "}) {
			return
		}
	}
}

func isDigit(c byte) bool { return '0' <= c && c <= '9' }

func isWordByte(c byte) bool {
	return c == '_' || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || isDigit(c)
}
