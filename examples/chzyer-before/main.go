// Command chzyer-before is a small prompt written with
// github.com/chzyer/readline. examples/chzyer-after is the same prompt
// written with rline.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/chzyer/readline"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	completer := readline.NewPrefixCompleter(
		readline.PcItem("help"),
		readline.PcItem("list"),
		readline.PcItem("quit"),
	)
	l, err := readline.NewEx(&readline.Config{
		Prompt:       "> ",
		HistoryFile:  ".example_history",
		AutoComplete: completer,
	})
	if err != nil {
		return fmt.Errorf("starting readline: %w", err)
	}
	defer func() { _ = l.Close() }()
	for {
		line, err := l.Readline()
		switch {
		case errors.Is(err, readline.ErrInterrupt):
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
			fmt.Fprintln(l.Stdout(), "commands: help, list, quit")
		default:
			fmt.Fprintf(l.Stdout(), "read: %s\n", line)
		}
	}
}
