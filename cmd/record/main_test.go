package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestSize(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in         string
		cols, rows int
		ok         bool
	}{
		{"", 80, 20, true},
		{"80x12", 80, 12, true},
		{"80", 0, 0, false},
		{"axb", 0, 0, false},
		{"10x24", 0, 0, false},
	}
	for _, test := range tests {
		cols, rows, err := size(test.in)
		if (err == nil) != test.ok || cols != test.cols || rows != test.rows {
			t.Errorf("size(%q) = %d, %d, %v", test.in, cols, rows, err)
		}
	}
}

func TestStripEscapes(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in, want string
	}{
		{"\x1b[32m> \x1b[39m", "> "},
		{"\x1b[?2004h$ ", "$ "},
		{"\x1b]0;title\x07text", "text"},
		{"plain", "plain"},
	}
	for _, test := range tests {
		if got := stripEscapes(test.in); got != test.want {
			t.Errorf("stripEscapes(%q) = %q, want %q", test.in, got, test.want)
		}
	}
}

func TestSplitKeys(t *testing.T) {
	t.Parallel()
	// An escape sequence of a key goes to the terminal in one write, as a
	// terminal sends it. Text goes one character at a time, and a character
	// of more than one byte stays whole.
	got := splitKeys("a\x1b[Aé\x1bOP\x1b[3~\x1bb")
	want := []string{"a", "\x1b[A", "é", "\x1bOP", "\x1b[3~", "\x1b", "b"}
	if !slices.Equal(got, want) {
		t.Errorf("splitKeys = %q, want %q", got, want)
	}
}

func TestKeysInWords(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in, want string
	}{
		{"\t", "presses Tab"},
		{"\x1b[A\x1b[A", "presses Up, then presses Up"},
		{"\x18u", "presses Ctrl-X, then types `u`"},
		{"cw", "types `cw`"},
		{"ab\r", "types `ab`, then presses Enter"},
		{"\x04", "presses Ctrl-D"},
	}
	for _, test := range tests {
		if got := keysInWords(test.in); got != test.want {
			t.Errorf("keysInWords(%q) = %q, want %q", test.in, got, test.want)
		}
	}
}

func TestDescribe(t *testing.T) {
	t.Parallel()
	steps := []Step{
		{Type: "hello"},
		{Wait: "> "},
		{Keys: `sel\t`},
		{Keys: "secret\\r", Say: "types a password"},
		{Sleep: "1s"},
	}
	got, err := describe(steps)
	if err != nil {
		t.Fatalf("describe: %v", err)
	}
	want := []string{"types `hello`, then presses Enter", "types `sel`, then presses Tab", "types a password"}
	if !slices.Equal(got, want) {
		t.Errorf("describe = %q, want %q", got, want)
	}
	if _, err := describe([]Step{{Say: "nothing"}}); err == nil {
		t.Error("say without type or keys: got no error")
	}
}

func TestWriteFile(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	if err := writeFile(home, ".inputrc", "set bell-style none\n"); err != nil {
		t.Fatalf("writeFile: %v", err)
	}
	buf, err := os.ReadFile(filepath.Join(home, ".inputrc"))
	if err != nil || string(buf) != "set bell-style none\n" {
		t.Errorf("the file holds %q, %v", buf, err)
	}
	if err := writeFile(home, "../outside.txt", "x"); err == nil {
		t.Error("a file outside the home directory: got no error")
	}
}
