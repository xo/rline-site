// Command recall keeps the lines that a person types. Up and Down walk the
// history, and Ctrl-R searches it. With -file, the history is also kept in
// a file, so that the next run finds it. The line "history" prints the
// entries, oldest first.
package main

import (
	"errors"
	"flag"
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
	file := flag.String("file", "", "keep the history in this file")
	flag.Parse()
	opts := []rline.Option{
		rline.WithPrompt("> ", ""),
		// Keep at most 1000 lines.
		rline.WithHistoryLimit(1000),
		// Leave out a line that starts with a space, and a line that is the
		// same as the line before it, as HISTCONTROL=ignoreboth does in bash.
		rline.WithHistoryControl(rline.HistoryIgnoreBoth),
	}
	if *file != "" {
		opts = append(opts, rline.WithHistoryFile(*file))
	}
	p, err := rline.New(opts...)
	if err != nil {
		return fmt.Errorf("starting rline: %w", err)
	}
	defer func() { _ = p.Close() }()
	// New reads the file. It returns no error for it, so ask.
	if err := p.HistoryErr(); err != nil {
		fmt.Fprintln(p.Stderr(), "the history is not saved:", err)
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
		if line == "history" {
			// History gives the newest entry first. This prints the oldest
			// first, as the history command of bash does.
			entries := p.History()
			for i := range entries {
				fmt.Fprintf(p, "%3d  %s\n", i+1, entries[len(entries)-1-i])
			}
			continue
		}
		fmt.Fprintf(p, "read: %s\n", line)
	}
}
