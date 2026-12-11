//go:build ghostty

package main

import (
	"fmt"
	"io"
	"strings"

	"go.mitchellh.com/libghostty"
)

// ghosttyScreen is a terminal of libghostty-vt, the terminal of Ghostty as a
// library. It answers the queries that a program writes, as Ghostty does,
// and gives the text of the screen.
type ghosttyScreen struct {
	term *libghostty.Terminal
	rows int
}

// newScreen returns a terminal of cols and rows that writes its answers to
// pty.
func newScreen(cols, rows int, pty io.Writer) (screen, func(), error) {
	term, err := libghostty.NewTerminal(
		libghostty.WithSize(uint16(cols), uint16(rows)),
		libghostty.WithMaxScrollbackLines(100000),
	)
	if err != nil {
		return nil, nil, fmt.Errorf("making the terminal: %w", err)
	}
	term.SetEffectWritePty(func(_ *libghostty.Terminal, data []byte) {
		_, _ = pty.Write(data)
	})
	return &ghosttyScreen{term: term, rows: rows}, term.Close, nil
}

// Write satisfies the screen interface.
func (s *ghosttyScreen) Write(p []byte) {
	if len(p) != 0 {
		_, _ = s.term.Write(p)
	}
}

// Text satisfies the screen interface. The formatter gives the rows of the
// scrollback and of the screen, one line for each row, and leaves out the
// blank rows at the end. The screen is the last rows of them.
func (s *ghosttyScreen) Text() string {
	f, err := libghostty.NewFormatter(s.term,
		libghostty.WithFormatterFormat(libghostty.FormatterFormatPlain),
		libghostty.WithFormatterTrim(true),
		libghostty.WithFormatterUnwrap(false),
	)
	if err != nil {
		return ""
	}
	defer f.Close()
	text, err := f.FormatString()
	if err != nil {
		return ""
	}
	total, err := s.term.TotalRows()
	if err != nil {
		return ""
	}
	lines := strings.Split(text, "\n")
	for uint(len(lines)) < total {
		lines = append(lines, "")
	}
	lines = lines[len(lines)-s.rows:]
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " ")
	}
	return strings.TrimRight(strings.Join(lines, "\n"), "\n")
}
