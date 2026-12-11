// Command keymaps edits with the keys of Emacs, or with the keys of vi with
// -vi. It reads the inputrc file of the user, as GNU readline does, and adds
// a command of its own, upcase-line, which Ctrl-X u runs.
package main

import (
	"errors"
	"flag"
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
	vi := flag.Bool("vi", false, "edit with the keys of vi")
	flag.Parse()
	// upcase-line makes the whole line upper case, and keeps the cursor
	// where it was.
	upcase := rline.CommandFunc(func(l *rline.Line) {
		l.Replace(strings.ToUpper(l.Text()), l.Cursor())
	})
	p, err := rline.New(
		rline.WithPrompt("> ", ""),
		rline.WithViMode(*vi),
		// Read $INPUTRC, or ~/.inputrc, or /etc/inputrc.
		rline.WithUserInputrc(true),
		// $if in an inputrc file tests this name.
		rline.WithAppName("keymaps"),
		rline.WithCommand("upcase-line", upcase),
		// These lines apply after the file of the user, as one more file.
		rline.WithInputrcLines([]string{
			`"\C-xu": upcase-line`,
			"set show-mode-in-prompt on",
		}),
	)
	if err != nil {
		return fmt.Errorf("starting rline: %w", err)
	}
	defer func() { _ = p.Close() }()
	// Notices lists what rline did not understand in the inputrc file.
	for _, n := range p.Notices() {
		fmt.Fprintln(p.Stderr(), "inputrc:", n)
	}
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
