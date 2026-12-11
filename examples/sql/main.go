// Command sql is a small SQL prompt. It runs nothing. It shows a statement
// over several rows, colors that change as each word is typed, and a menu of
// the words that Tab completes. A statement ends at a semicolon. \q or
// Ctrl-D leaves.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/xo/rline"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	p, err := rline.New(
		rline.WithPrompt("sql> ", "...> "),
		rline.WithHighlighter(rline.HighlighterFunc(highlight)),
		rline.WithCompleter(rline.CompleterFunc(complete)),
		rline.WithCompletionMenu(true),
		rline.WithContinue(incomplete),
		rline.WithHistoryFile(".sql_history"),
	)
	if err != nil {
		return fmt.Errorf("starting rline: %w", err)
	}
	defer func() { _ = p.Close() }()
	defineStyles(p)
	fmt.Fprintln(p.Markup(), "[b]rline[/b] SQL example. A statement ends at a semicolon. \\q leaves.")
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
		text := strings.TrimSpace(line)
		switch {
		case text == `\q`:
			return nil
		case text != "":
			fmt.Fprintf(p, "ran %d row(s): %s\n", strings.Count(text, "\n")+1,
				strings.ReplaceAll(text, "\n", " "))
		}
	}
}
