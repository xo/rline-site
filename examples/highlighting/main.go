// Command highlighting colors a small command language as it is typed:
// the commands, the strings in double quotes, the numbers and the comments
// after #.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/xo/rline"
)

// commands are the words that the highlighter colors as keywords.
var commands = map[string]bool{"get": true, "set": true, "delete": true, "list": true}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	p, err := rline.New(
		rline.WithPrompt("> ", ""),
		rline.WithHighlighter(rline.HighlighterFunc(highlight)),
	)
	if err != nil {
		return fmt.Errorf("starting rline: %w", err)
	}
	defer func() { _ = p.Close() }()
	// A style is a name for a set of attributes. These change four of the
	// styles that rline has, so that the colors show on any terminal.
	p.DefineStyle("keyword", "bold ansi-blue")
	p.DefineStyle("string", "ansi-green")
	p.DefineStyle("number", "ansi-magenta")
	p.DefineStyle("comment", "italic ansi-gray")
	for {
		line, err := p.ReadLine("")
		switch {
		case errors.Is(err, io.EOF):
			return nil
		case errors.Is(err, rline.ErrInterrupted):
			continue
		case err != nil:
			return fmt.Errorf("reading a line: %w", err)
		}
		fmt.Fprintf(p, "read: %s\n", line)
	}
}

// highlight walks the line once, and marks each part that it knows with a
// style. rline calls it after each key. A part that it does not mark keeps
// the color of the terminal. Every position is a byte offset.
func highlight(l *rline.LineStyle) {
	s := l.Text()
	for i := 0; i < len(s); {
		switch c := s[i]; {
		case c == '#':
			// A comment goes to the end of the line.
			l.Style(i, len(s)-i, "comment")
			return
		case c == '"':
			// A string goes to the next quote, or to the end of the line
			// while the quote is still open.
			n := strings.IndexByte(s[i+1:], '"')
			if n < 0 {
				n = len(s) - i
			} else {
				n += 2
			}
			l.Style(i, n, "string")
			i += n
		case isDigit(c):
			n := span(s[i:], isDigit)
			l.Style(i, n, "number")
			i += n
		case isLetter(c):
			n := span(s[i:], isLetter)
			if commands[s[i:i+n]] {
				l.Style(i, n, "keyword")
			}
			i += n
		default:
			i++
		}
	}
}

// span returns the number of bytes at the start of s for which ok is true.
func span(s string, ok func(byte) bool) int {
	n := 0
	for n < len(s) && ok(s[n]) {
		n++
	}
	return n
}

func isDigit(c byte) bool  { return '0' <= c && c <= '9' }
func isLetter(c byte) bool { return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' }
