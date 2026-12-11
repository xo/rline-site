// Command password reads a user name with the editor, and then a password
// that does not show on the screen.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"unicode/utf8"

	"github.com/xo/rline"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	p, err := rline.New(rline.WithPrompt(": ", ""))
	if err != nil {
		return fmt.Errorf("starting rline: %w", err)
	}
	defer func() { _ = p.Close() }()
	// With no terminal, such as when the input is a pipe, Password reads
	// the line and hides nothing.
	if !p.Interactive() {
		fmt.Fprintln(p.Stderr(), "the input is not a terminal: the password will show")
	}
	user, err := p.ReadLine("user")
	if err != nil {
		return fmt.Errorf("reading the user: %w", err)
	}
	// Password shows nothing of what is typed, keeps nothing in the
	// history, and runs no completion and no highlighting.
	pass, err := p.Password("password: ")
	switch {
	case errors.Is(err, rline.ErrInterrupted), errors.Is(err, io.EOF):
		fmt.Fprintln(p, "no password")
		return nil
	case err != nil:
		return fmt.Errorf("reading the password: %w", err)
	}
	fmt.Fprintf(p, "user %s, password of %d characters\n", user, utf8.RuneCountInString(pass))
	return nil
}
