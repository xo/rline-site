// Command hello reads lines until the input ends, and prints each line back.
// It is the smallest program that uses rline.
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
	for {
		line, err := p.ReadLine("")
		switch {
		case errors.Is(err, io.EOF):
			// Ctrl-D on an empty line ends the input.
			return nil
		case errors.Is(err, rline.ErrInterrupted):
			// Ctrl-C gives up the line. Read the next one.
			continue
		case err != nil:
			return fmt.Errorf("reading a line: %w", err)
		}
		// Write through the Prompt, so that rline knows where the next
		// prompt starts.
		fmt.Fprintf(p, "read: %s\n", line)
	}
}
