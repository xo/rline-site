package main

import (
	"context"
	"slices"
	"testing"
)

func TestLinesOfGoAndShell(t *testing.T) {
	h, err := newHighlighter()
	if err != nil {
		t.Fatal(err)
	}
	// The colors are those of onedark: purple for a keyword, green for a
	// string, orange for a number, blue for a command, and grey italic for
	// a comment. An operator of Go keeps the default color.
	for _, test := range []struct {
		language string
		src      string
		want     []string
	}{
		{"go", "package main\n// a <b>\nvar s = \"x\" + 1", []string{
			`<span style="color:#c678dd">package</span> main`,
			`<span style="color:#5c6370;font-style:italic">// a &lt;b&gt;</span>`,
			`<span style="color:#c678dd">var</span> s = <span style="color:#98c379">&#34;x&#34;</span> + <span style="color:#d19a66">1</span>`,
		}},
		{"sh", "go get github.com/xo/rline # x", []string{
			`<span style="color:#61afef">go</span> get github.com/xo/rline <span style="color:#5c6370;font-style:italic"># x</span>`,
		}},
	} {
		got, err := h.lines(context.Background(), test.language, []byte(test.src))
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(got, test.want) {
			t.Errorf("%s %q: got\n%q\nwant\n%q", test.language, test.src, got, test.want)
		}
	}
}

func TestLinesOfAnotherLanguage(t *testing.T) {
	h, err := newHighlighter()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.lines(context.Background(), "text", []byte("a: 1")); err == nil {
		t.Error("lines colored text, which has no grammar")
	}
}

func TestKey(t *testing.T) {
	// src/lib/highlight.test.mjs checks the same key.
	if got, want := Key("go", "package main"), "go:512843855fcc92a51c810b1b58e0731c01eac9a6a23c157bfa02aad71edffbe7"; got != want {
		t.Errorf("Key = %s, want %s", got, want)
	}
}
