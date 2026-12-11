// Command chzyer-after is examples/chzyer-before, the small prompt written
// with github.com/chzyer/readline, written with rline.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/xo/rline"
)

// commands are the words that Tab completes.
var commands = []string{"help", "list", "quit"}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	p, err := rline.New(
		rline.WithPrompt("> ", ""),
		rline.WithHistoryFile(".example_history"),
		rline.WithCompleter(rline.CompleterFunc(complete)),
	)
	if err != nil {
		return fmt.Errorf("starting rline: %w", err)
	}
	defer func() { _ = p.Close() }()
	for {
		line, err := p.ReadLine("")
		switch {
		case errors.Is(err, rline.ErrInterrupted):
			// Ctrl-C.
			continue
		case errors.Is(err, io.EOF):
			// Ctrl-D on an empty line.
			return nil
		case err != nil:
			return fmt.Errorf("reading a line: %w", err)
		}
		switch strings.TrimSpace(line) {
		case "quit":
			return nil
		case "help":
			fmt.Fprintln(p, "commands: help, list, quit")
		default:
			fmt.Fprintf(p, "read: %s\n", line)
		}
	}
}

// complete offers the commands that start with the line before the cursor.
// Add puts the command in the place of all that was typed.
func complete(c *rline.Completion, prefix string) {
	for _, cmd := range commands {
		if strings.HasPrefix(cmd, prefix) && !c.Add(cmd) {
			return
		}
	}
}
