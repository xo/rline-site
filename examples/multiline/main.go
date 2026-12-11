// Command multiline reads a list over as many rows as it takes. Enter starts
// a new row while a bracket is still open, and the rows are one line. When
// the brackets close, Enter hands the whole line back.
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
		// The first row has "> ", and each row after it has ". ".
		rline.WithPrompt("> ", ". "),
		rline.WithContinue(open),
		// rline closes a bracket as it is typed. This program counts the
		// brackets to know whether the list is finished, so it turns that
		// off.
		rline.WithBraceInsertion(false),
	)
	if err != nil {
		return fmt.Errorf("starting rline: %w", err)
	}
	defer func() { _ = p.Close() }()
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
		rows := strings.Count(line, "\n") + 1
		fmt.Fprintf(p, "read %d rows: %s\n", rows, strings.ReplaceAll(line, "\n", " "))
	}
}

// open reports whether text has a bracket that is not closed. rline calls it
// at each Enter, with every row typed so far, and starts a new row when it
// returns true.
func open(text string) bool {
	return strings.Count(text, "[") > strings.Count(text, "]")
}
