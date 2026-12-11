// Command completion completes the names of fruit with Tab. By default, Tab
// completes as GNU readline does: the first Tab fills in what the names
// share, and the second Tab lists them below the line. With -menu, Tab opens
// a numbered menu of the names.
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

// fruit are the words that the completer offers.
var fruit = []string{
	"apple", "apricot", "avocado", "banana", "blackberry", "blueberry",
	"cherry", "grape", "grapefruit", "lemon", "lime", "mango", "melon",
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	menu := flag.Bool("menu", false, "complete with a numbered menu")
	flag.Parse()
	p, err := rline.New(
		rline.WithPrompt("> ", ""),
		rline.WithCompleter(rline.CompleterFunc(complete)),
		rline.WithCompletionMenu(*menu),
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
		fmt.Fprintf(p, "read: %s\n", line)
	}
}

// complete offers each name that starts with the word before the cursor.
// prefix is the line up to the cursor, so the word is the text after the
// last space.
func complete(c *rline.Completion, prefix string) {
	word := prefix[strings.LastIndexByte(prefix, ' ')+1:]
	for _, name := range fruit {
		if !strings.HasPrefix(name, word) {
			continue
		}
		// DeleteBefore takes the word out of the line, and Replacement puts
		// the whole name in its place. Suffix adds a space after the name
		// when it is the only one.
		cand := rline.Candidate{Replacement: name, DeleteBefore: len(word), Suffix: " "}
		if !c.AddCandidate(cand) {
			return
		}
	}
}
