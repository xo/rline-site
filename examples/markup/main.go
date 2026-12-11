// Command markup writes colored text with the markup of rline, such as
// [red]text[/red], and then reads lines.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/xo/rline"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	p, err := rline.New(rline.WithPrompt("> ", ""))
	if err != nil {
		return fmt.Errorf("starting rline: %w", err)
	}
	defer func() { _ = p.Close() }()
	// A style is a name for a set of attributes, which a tag can use.
	p.DefineStyle("warning", "bold ansi-yellow")
	// What goes to p.Markup() is markup. A tag opens a style, and [/] closes
	// the last one.
	out := p.Markup()
	fmt.Fprintln(out, "[b]bold[/b], [i]italic[/i], [u]underline[/u] and [reverse]reverse[/reverse]")
	fmt.Fprintln(out, "[ansi-red]red[/], [ansi-green]green[/], [#ff8700]orange[/] and [on ansi-blue] a background [/]")
	fmt.Fprintln(out, "[warning]a style of the program[/warning]")
	// What goes to p itself is plain text, and a bracket in it is not a tag.
	fmt.Fprintln(p, "plain text keeps [brackets]")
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
		// The line came from the user, so it goes out as plain text, after
		// a label in markup.
		fmt.Fprint(out, "[rline-info]read:[/] ")
		fmt.Fprintln(p, line)
	}
}
