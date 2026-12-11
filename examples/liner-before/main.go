// Command liner-before is a small prompt written with github.com/peterh/liner.
// examples/liner-after is the same prompt written with rline.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/peterh/liner"
)

// historyFile is where the prompt keeps its history.
const historyFile = ".example_history"

// commands are the words that Tab completes.
var commands = []string{"help", "list", "quit"}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	l := liner.NewLiner()
	defer func() { _ = l.Close() }()
	// Without this, Ctrl-C clears the line and Prompt does not return.
	l.SetCtrlCAborts(true)
	l.SetCompleter(func(line string) []string {
		var found []string
		for _, cmd := range commands {
			if strings.HasPrefix(cmd, line) {
				found = append(found, cmd)
			}
		}
		return found
	})
	// liner keeps the history in memory. The program reads and writes the
	// file.
	if f, err := os.Open(historyFile); err == nil {
		_, _ = l.ReadHistory(f)
		_ = f.Close()
	}
	defer func() {
		if f, err := os.Create(historyFile); err == nil {
			_, _ = l.WriteHistory(f)
			_ = f.Close()
		}
	}()
	for {
		line, err := l.Prompt("> ")
		switch {
		case errors.Is(err, liner.ErrPromptAborted):
			// Ctrl-C.
			continue
		case errors.Is(err, io.EOF):
			// Ctrl-D on an empty line.
			return nil
		case err != nil:
			return fmt.Errorf("reading a line: %w", err)
		}
		l.AppendHistory(line)
		switch strings.TrimSpace(line) {
		case "quit":
			return nil
		case "help":
			fmt.Println("commands: help, list, quit")
		default:
			fmt.Printf("read: %s\n", line)
		}
	}
}
