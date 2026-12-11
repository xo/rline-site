//go:build js && wasm

// Command web runs the SQL example of examples/sql in a web page. It is the
// live demo of the site. Build it for the browser:
//
//	GOOS=js GOARCH=wasm go build -o rline.wasm ./examples/web
//
// The page loads rline.wasm with wasm_exec.js, the loader that Go ships in
// $(go env GOROOT)/lib/wasm/, and draws the terminal with ghostty-web. The
// program sets globalThis.rlineDemo, which the page calls:
//
//	const session = rlineDemo.start(write, cols, rows, done);
//	term.onData((data) => session.input(data));
//	term.onResize(({ cols, rows }) => session.resize(cols, rows));
//
// write gets each piece of output as a Uint8Array, and done is called when
// the session ends, after \q or Ctrl-D. src/scripts/demo.ts is that page.
package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"syscall/js"

	"github.com/xo/rline"
)

func main() {
	start := js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) < 4 {
			panic("rlineDemo.start needs write, cols, rows and done")
		}
		t := newTerminal(args[0], args[1].Int(), args[2].Int())
		done := args[3]
		go func() {
			if err := run(t); err != nil {
				t.writeString(fmt.Sprintf("\r\nerror: %v\r\n", err))
			}
			done.Invoke()
		}()
		return t.value()
	})
	js.Global().Set("rlineDemo", map[string]any{"start": start})
	// The functions of JavaScript call into the program, so it never ends.
	select {}
}

// run reads statements from t until \q or Ctrl-D.
func run(t *terminal) error {
	p, err := rline.New(
		// The terminal of the page, in the place of standard input and
		// output.
		rline.WithTerminal(t),
		rline.WithPrompt("sql> ", "...> "),
		rline.WithHighlighter(rline.HighlighterFunc(highlight)),
		rline.WithCompleter(rline.CompleterFunc(complete)),
		rline.WithCompletionMenu(true),
		rline.WithContinue(incomplete),
	)
	if err != nil {
		return fmt.Errorf("starting rline: %w", err)
	}
	defer func() { _ = p.Close() }()
	defineStyles(p)
	fmt.Fprintln(p.Markup(), "[b]rline[/b] SQL example, in WebAssembly. A statement ends at a semicolon. \\q leaves.")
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
		text := strings.TrimSpace(line)
		switch {
		case text == `\q`:
			return nil
		case text != "":
			fmt.Fprintf(p, "ran %d row(s): %s\n", strings.Count(text, "\n")+1,
				strings.ReplaceAll(text, "\n", " "))
		}
	}
}

// terminal is a rline.Terminal on the terminal of the page. The page gives
// it the keys with input, and it gives the page the output with write.
type terminal struct {
	write js.Value

	mu      sync.Mutex
	keys    []byte
	ended   bool
	cols    int
	rows    int
	typed   chan struct{}
	resized chan struct{}
}

// newTerminal returns a terminal of cols and rows that writes with write.
func newTerminal(write js.Value, cols, rows int) *terminal {
	return &terminal{
		write:   write,
		cols:    cols,
		rows:    rows,
		typed:   make(chan struct{}, 1),
		resized: make(chan struct{}, 1),
	}
}

// value returns the object that the page calls: input(data) gives it what
// the user typed, resize(cols, rows) its new size, and end() ends the input.
func (t *terminal) value() js.Value {
	obj := js.Global().Get("Object").New()
	obj.Set("input", js.FuncOf(func(_ js.Value, args []js.Value) any {
		t.input(args[0].String())
		return nil
	}))
	obj.Set("resize", js.FuncOf(func(_ js.Value, args []js.Value) any {
		t.resize(args[0].Int(), args[1].Int())
		return nil
	}))
	obj.Set("end", js.FuncOf(func(js.Value, []js.Value) any {
		t.end()
		return nil
	}))
	return obj
}

// input keeps what the user typed for Read. A function that JavaScript
// calls must not wait, so it only wakes Read.
func (t *terminal) input(s string) {
	t.mu.Lock()
	t.keys = append(t.keys, s...)
	t.mu.Unlock()
	notify(t.typed)
}

// resize keeps the new size, and tells rline that it changed.
func (t *terminal) resize(cols, rows int) {
	t.mu.Lock()
	t.cols, t.rows = cols, rows
	t.mu.Unlock()
	notify(t.resized)
}

// end ends the input, so that ReadLine returns io.EOF.
func (t *terminal) end() {
	t.mu.Lock()
	t.ended = true
	t.mu.Unlock()
	notify(t.typed)
}

// Read gives rline the keys, and waits until there are some.
func (t *terminal) Read(p []byte) (int, error) {
	for {
		t.mu.Lock()
		if len(t.keys) > 0 {
			n := copy(p, t.keys)
			t.keys = t.keys[n:]
			t.mu.Unlock()
			return n, nil
		}
		ended := t.ended
		t.mu.Unlock()
		if ended {
			return 0, io.EOF
		}
		<-t.typed
	}
}

// Write gives the page what rline draws. rline writes a newline as LF
// alone, and leaves it to the terminal to go back to the start of the row,
// as the ONLCR flag of a terminal on Unix does. The terminal of the page
// does not, so Write puts a CR before each LF that has none.
func (t *terminal) Write(p []byte) (int, error) {
	out := make([]byte, 0, len(p)+bytes.Count(p, []byte{'\n'}))
	for i, c := range p {
		if c == '\n' && (i == 0 || p[i-1] != '\r') {
			out = append(out, '\r')
		}
		out = append(out, c)
	}
	b := js.Global().Get("Uint8Array").New(len(out))
	js.CopyBytesToJS(b, out)
	t.write.Invoke(b)
	return len(p), nil
}

// writeString writes s to the page.
func (t *terminal) writeString(s string) {
	_, _ = t.Write([]byte(s))
}

// Size returns the size of the terminal of the page.
func (t *terminal) Size() (int, int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.cols, t.rows
}

// Resized tells rline that the size changed, as SIGWINCH does.
func (t *terminal) Resized() <-chan struct{} {
	return t.resized
}

// notify wakes the reader of c, unless a wake is already waiting.
func notify(c chan struct{}) {
	select {
	case c <- struct{}{}:
	default:
	}
}
