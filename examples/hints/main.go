// Command hints shows the rest of a command in grey after the cursor, when
// only one command starts with what was typed. Right takes the hint. The help
// of the command shows below the line.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/xo/rline"
)

// commands are the commands that the completer offers, with their help.
var commands = []struct{ name, help string }{
	{"connect", "open a connection to a database"},
	{"describe", "show the columns of a table"},
	{"disconnect", "close the connection"},
	{"help", "list the commands"},
	{"quit", "leave the program"},
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	p, err := rline.New(
		rline.WithPrompt("> ", ""),
		rline.WithCompleter(rline.CompleterFunc(complete)),
		rline.WithHints(true),
		// Show the hint at once. The default waits 400 milliseconds.
		rline.WithHintDelay(0),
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
		if strings.TrimSpace(line) == "quit" {
			return nil
		}
		fmt.Fprintf(p, "read: %s\n", line)
	}
}

// complete offers the commands that start with the line. A hint is the rest
// of the only completion, so the hints come from the completer.
func complete(c *rline.Completion, prefix string) {
	for _, cmd := range commands {
		if prefix == "" || !strings.HasPrefix(cmd.name, prefix) {
			continue
		}
		cand := rline.Candidate{Replacement: cmd.name, DeleteBefore: len(prefix), Help: cmd.help}
		if !c.AddCandidate(cand) {
			return
		}
	}
}
