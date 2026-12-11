// Command record makes the terminal recordings of the site. It reads a script
// from recordings/<name>.yml, builds the example programs that the script
// names, runs a shell in a pseudo-terminal, types each step of the script into
// it, and writes what the terminal showed to public/casts/<name>.cast in the
// asciicast v2 format, which the player of the site reads.
//
// It also writes src/data/casts/<name>.json: the keys of the script in words,
// and the text of the screen at the end. The pages show them next to the
// player, as a transcript that a reader, a search engine or an agent can read
// without the player (D12).
//
// The output of the shell goes through a terminal of libghostty-vt, the
// terminal of Ghostty, which gives the text of the screen at the end. The
// build needs libghostty-vt and the build tag ghostty, which
// scripts/record.sh gives:
//
//	bash scripts/record.sh sql
//	bash scripts/record.sh -all
//
// A script runs in a new temporary directory, which is also the home
// directory of the shell, so that no configuration of the person who records
// it reaches the recording. See docs/RECORDING.md.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/creack/pty"
	"github.com/goccy/go-yaml"
)

func main() {
	all := flag.Bool("all", false, "record every script in the scripts directory")
	dir := flag.String("dir", "recordings", "the directory of the scripts")
	out := flag.String("out", filepath.Join("public", "casts"), "the directory of the recordings")
	data := flag.String("data", filepath.Join("src", "data", "casts"), "the directory of the transcripts")
	flag.Parse()
	names := flag.Args()
	if *all {
		var err error
		if names, err = scripts(*dir); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	}
	if len(names) == 0 {
		fmt.Fprintln(os.Stderr, "usage: record [-all] [name...]")
		os.Exit(2)
	}
	ctx := context.Background()
	failed := false
	for _, name := range names {
		err := record(ctx, filepath.Join(*dir, name+".yml"), filepath.Join(*out, name+".cast"),
			filepath.Join(*data, name+".json"))
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %s: %v\n", name, err)
			failed = true
			continue
		}
		fmt.Println("recorded", name)
	}
	if failed {
		os.Exit(1)
	}
}

// scripts returns the names of the scripts in dir.
func scripts(dir string) ([]string, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.yml"))
	if err != nil {
		return nil, fmt.Errorf("listing %s: %w", dir, err)
	}
	names := make([]string, 0, len(files))
	for _, file := range files {
		names = append(names, strings.TrimSuffix(filepath.Base(file), ".yml"))
	}
	slices.Sort(names)
	return names, nil
}

// Script is one recording.
type Script struct {
	// Title is the title of the recording.
	Title string `yaml:"title"`
	// Size is the size of the terminal, as COLSxROWS.
	Size string `yaml:"size"`
	// Programs names the folders of examples/ to build before the
	// recording. Each program is on the PATH of the shell by the name of its
	// folder.
	Programs []string `yaml:"programs"`
	// Files are written to the home directory before the recording.
	Files map[string]string `yaml:"files"`
	// Steps are typed into the terminal, in order.
	Steps []Step `yaml:"steps"`
}

// Step is one step of a script. Exactly one of Type, Keys, Wait and Sleep is
// set.
type Step struct {
	// Type types the text and then Enter.
	Type string `yaml:"type"`
	// Keys types the text with no Enter. Escape sequences such as \t and \x1b
	// are read as in a Go string.
	Keys string `yaml:"keys"`
	// Wait waits until the terminal shows the text.
	Wait string `yaml:"wait"`
	// Sleep pauses, as a Go duration such as 1.5s.
	Sleep string `yaml:"sleep"`
	// Say is what the transcript says for a step of Type or Keys, in the
	// place of the keys in words, such as "chooses `select`".
	Say string `yaml:"say"`
}

// Transcript is what src/data/casts/<name>.json holds.
type Transcript struct {
	// Title is the title of the script.
	Title string `json:"title"`
	// Cols and Rows are the size of the terminal.
	Cols int `json:"cols"`
	Rows int `json:"rows"`
	// Steps are the keys of the script in words, one item for each step that
	// types.
	Steps []string `json:"steps"`
	// Screen is the text of the screen at the end, with no blank rows at the
	// end and no spaces at the end of a row.
	Screen string `json:"screen"`
}

// The timing of the typing and of the waits.
const (
	keyDelay    = 60 * time.Millisecond
	enterDelay  = 300 * time.Millisecond
	waitTimeout = 20 * time.Second
	exitTimeout = 10 * time.Second
	// idleLimit is the longest pause that the player shows.
	idleLimit = 2.0
)

// record runs the script in file, and writes the recording to out and the
// transcript to transcript.
func record(ctx context.Context, file, out, transcript string) error {
	buf, err := os.ReadFile(file)
	if err != nil {
		return fmt.Errorf("reading script: %w", err)
	}
	var s Script
	if err := yaml.UnmarshalWithOptions(buf, &s, yaml.Strict()); err != nil {
		return fmt.Errorf("parsing %s: %w", file, err)
	}
	cols, rows, err := size(s.Size)
	if err != nil {
		return err
	}
	words, err := describe(s.Steps)
	if err != nil {
		return err
	}
	home, err := os.MkdirTemp("", "rline-record-")
	if err != nil {
		return fmt.Errorf("making the home directory: %w", err)
	}
	defer os.RemoveAll(home)
	if err := build(ctx, home, s.Programs); err != nil {
		return err
	}
	for name, content := range s.Files {
		if err := writeFile(home, name, content); err != nil {
			return err
		}
	}
	if err := os.WriteFile(filepath.Join(home, bashrc), []byte(bashrcText), 0o600); err != nil {
		return fmt.Errorf("writing %s: %w", bashrc, err)
	}
	events, screen, err := run(ctx, home, environ(home), cols, rows, s.Steps)
	if err != nil {
		return err
	}
	if err := writeCast(out, s.Title, cols, rows, events); err != nil {
		return err
	}
	return writeTranscript(transcript, Transcript{
		Title:  s.Title,
		Cols:   cols,
		Rows:   rows,
		Steps:  words,
		Screen: screen,
	})
}

// build builds each program of examples/ that names lists into the folder
// bin of home, which is first on the PATH of the shell.
func build(ctx context.Context, home string, names []string) error {
	for _, name := range names {
		if !nameRE.MatchString(name) {
			return fmt.Errorf("the program %q is not the name of a folder of examples/", name)
		}
		out := filepath.Join(home, "bin", name)
		cmd := exec.CommandContext(ctx, "go", "build", "-o", out, "./examples/"+name)
		if buf, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("building examples/%s: %w: %s", name, err, buf)
		}
	}
	return nil
}

// nameRE matches the name of a folder of examples/.
var nameRE = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// bashrc is the startup file of the shell, in the home directory, and
// bashrcText is its text. The prompt is "$ ". As in a terminal that shows
// what runs, the title of the window is the command while it runs, and bash
// at the prompt. The player of the site shows the title in the bar of the
// window.
const (
	bashrc     = ".bashrc"
	bashrcText = `PS1='$ '
PROMPT_COMMAND='printf "\033]0;bash\007"'
trap '[[ $BASH_COMMAND == "$PROMPT_COMMAND" ]] || printf "\033]0;%s\007" "$BASH_COMMAND"' DEBUG
`
)

// size parses COLSxROWS.
func size(s string) (int, int, error) {
	if s == "" {
		return 80, 20, nil
	}
	c, r, ok := strings.Cut(s, "x")
	cols, err1 := strconv.Atoi(c)
	rows, err2 := strconv.Atoi(r)
	if !ok || err1 != nil || err2 != nil || cols < 20 || rows < 5 {
		return 0, 0, fmt.Errorf("invalid size %q, want COLSxROWS", s)
	}
	return cols, rows, nil
}

// environ returns the environment of the shell. Only PATH comes from the
// environment of the recorder, after the folder of the programs, so that the
// recording is the same on every machine. INPUTRC names a file that the
// script can write, so that no inputrc file of the machine reaches the
// recording.
func environ(home string) []string {
	return []string{
		"PATH=" + filepath.Join(home, "bin") + string(os.PathListSeparator) + os.Getenv("PATH"),
		"HOME=" + home,
		"INPUTRC=" + filepath.Join(home, ".inputrc"),
		"XDG_CONFIG_HOME=" + filepath.Join(home, ".config"),
		"XDG_STATE_HOME=" + filepath.Join(home, ".local", "state"),
		"XDG_CACHE_HOME=" + filepath.Join(home, ".cache"),
		"TERM=xterm-256color",
		"COLORTERM=truecolor",
		"LANG=C.UTF-8",
	}
}

// writeFile writes content to name under home.
func writeFile(home, name, content string) error {
	path := filepath.Join(home, filepath.FromSlash(name))
	if !strings.HasPrefix(path, home+string(filepath.Separator)) {
		return fmt.Errorf("the file %s is outside the home directory", name)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("making the directory of %s: %w", name, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		return fmt.Errorf("writing %s: %w", name, err)
	}
	return nil
}

// event is one event of a recording: the time in seconds and the output.
type event struct {
	t    float64
	data string
}

// terminal is the output of the shell, as it arrives.
type terminal struct {
	start  time.Time
	screen screen

	mu     sync.Mutex
	events []event
	// seen is the output since the last wait, with no escape sequences.
	seen strings.Builder
	// changed is closed and replaced when output arrives.
	changed chan struct{}
}

// read copies the output of r into t until r ends.
func (t *terminal) read(r io.Reader) {
	buf := make([]byte, 32*1024)
	for {
		n, err := r.Read(buf)
		if n > 0 {
			t.mu.Lock()
			t.screen.Write(buf[:n])
			data := string(buf[:n])
			t.events = append(t.events, event{time.Since(t.start).Seconds(), data})
			t.seen.WriteString(stripEscapes(data))
			close(t.changed)
			t.changed = make(chan struct{})
			t.mu.Unlock()
		}
		if err != nil {
			return
		}
	}
}

// wait waits until the output since the last wait holds s.
func (t *terminal) wait(ctx context.Context, s string) error {
	ctx, cancel := context.WithTimeout(ctx, waitTimeout)
	defer cancel()
	for {
		t.mu.Lock()
		seen := t.seen.String()
		changed := t.changed
		if i := strings.Index(seen, s); i != -1 {
			rest := seen[i+len(s):]
			t.seen.Reset()
			t.seen.WriteString(rest)
			t.mu.Unlock()
			return nil
		}
		t.mu.Unlock()
		select {
		case <-changed:
		case <-ctx.Done():
			return fmt.Errorf("waiting for %q: the terminal showed %q", s, tail(seen, 200))
		}
	}
}

// run runs the steps in a shell, and returns the events of the recording
// and the text of the screen at the end.
func run(ctx context.Context, home string, env []string, cols, rows int, steps []Step) ([]event, string, error) {
	cmd := exec.CommandContext(ctx, "bash", "--noprofile", "--rcfile", filepath.Join(home, bashrc))
	cmd.Dir, cmd.Env = home, env
	f, err := pty.StartWithSize(cmd, &pty.Winsize{Cols: uint16(cols), Rows: uint16(rows)})
	if err != nil {
		return nil, "", fmt.Errorf("starting the shell: %w", err)
	}
	defer f.Close()
	scr, closeScreen, err := newScreen(cols, rows, f)
	if err != nil {
		return nil, "", err
	}
	defer closeScreen()
	t := &terminal{start: time.Now(), changed: make(chan struct{}), screen: scr}
	done := make(chan struct{})
	go func() {
		t.read(f)
		close(done)
	}()
	if err := t.wait(ctx, "$ "); err != nil {
		return nil, "", err
	}
	for i, step := range steps {
		if err := do(ctx, f, t, step); err != nil {
			return nil, "", fmt.Errorf("step %d: %w", i+1, err)
		}
	}
	// the recording ends before the exit that closes the shell
	t.mu.Lock()
	end := len(t.events)
	text := t.screen.Text()
	t.mu.Unlock()
	if _, err := io.WriteString(f, "exit\r"); err != nil {
		return nil, "", fmt.Errorf("ending the shell: %w", err)
	}
	select {
	case <-done:
	case <-time.After(exitTimeout):
		return nil, "", errors.New("the shell did not exit")
	}
	_ = cmd.Wait()
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.events[:end], text, nil
}

// do runs one step.
func do(ctx context.Context, w io.Writer, t *terminal, step Step) error {
	switch {
	case step.Type != "":
		return typeLine(ctx, w, step.Type)
	case step.Keys != "":
		s, err := unquote(step.Keys)
		if err != nil {
			return err
		}
		return typeText(ctx, w, s)
	case step.Wait != "":
		return t.wait(ctx, step.Wait)
	case step.Sleep != "":
		d, err := time.ParseDuration(step.Sleep)
		if err != nil {
			return fmt.Errorf("reading sleep %q: %w", step.Sleep, err)
		}
		time.Sleep(d)
		return nil
	}
	return errors.New("the step is empty")
}

// unquote reads the escape sequences of keys as in a Go string.
func unquote(keys string) (string, error) {
	s, err := strconv.Unquote(`"` + strings.ReplaceAll(keys, `"`, `\"`) + `"`)
	if err != nil {
		return "", fmt.Errorf("reading keys %q: %w", keys, err)
	}
	return s, nil
}

// typeLine types s, and then Enter.
func typeLine(ctx context.Context, w io.Writer, s string) error {
	if err := typeText(ctx, w, s); err != nil {
		return err
	}
	time.Sleep(enterDelay)
	_, err := io.WriteString(w, "\r")
	return err
}

// typeText types s one key at a time. The escape sequence of a key, such as
// Up, goes in one write, as a terminal sends it.
func typeText(ctx context.Context, w io.Writer, s string) error {
	for _, k := range splitKeys(s) {
		if err := ctx.Err(); err != nil {
			return err
		}
		if _, err := io.WriteString(w, k); err != nil {
			return fmt.Errorf("typing: %w", err)
		}
		time.Sleep(keyDelay)
	}
	return nil
}

// keyRE matches the escape sequence of one key: CSI and SS3 sequences.
var keyRE = regexp.MustCompile(`^\x1b(\[[0-?]*[ -/]*[@-~]|O.)`)

// splitKeys splits s into keys: an escape sequence of a key, or one
// character.
func splitKeys(s string) []string {
	var keys []string
	for s != "" {
		if m := keyRE.FindString(s); m != "" {
			keys = append(keys, m)
			s = s[len(m):]
			continue
		}
		_, n := utf8.DecodeRuneInString(s)
		keys = append(keys, s[:n])
		s = s[n:]
	}
	return keys
}

// writeCast writes the events to out in the asciicast v2 format.
func writeCast(out, title string, cols, rows int, events []event) error {
	var buf bytes.Buffer
	header := map[string]any{
		"version":         2,
		"width":           cols,
		"height":          rows,
		"idle_time_limit": idleLimit,
		"env":             map[string]string{"TERM": "xterm-256color", "SHELL": "/bin/bash"},
	}
	if title != "" {
		header["title"] = title
	}
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(header); err != nil {
		return fmt.Errorf("encoding the header: %w", err)
	}
	for _, e := range events {
		t := strconv.FormatFloat(e.t, 'f', 3, 64)
		data, err := json.Marshal(e.data)
		if err != nil {
			return fmt.Errorf("encoding an event: %w", err)
		}
		fmt.Fprintf(&buf, "[%s, \"o\", %s]\n", t, data)
	}
	return writeOut(out, buf.Bytes())
}

// writeTranscript writes tr to out as JSON.
func writeTranscript(out string, tr Transcript) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "    ")
	if err := enc.Encode(tr); err != nil {
		return fmt.Errorf("encoding the transcript: %w", err)
	}
	return writeOut(out, buf.Bytes())
}

// writeOut writes buf to the file out, and makes its directory.
func writeOut(out string, buf []byte) error {
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return fmt.Errorf("making the directory of %s: %w", out, err)
	}
	if err := os.WriteFile(out, buf, 0o644); err != nil {
		return fmt.Errorf("writing %s: %w", out, err)
	}
	return nil
}

// escapeRE matches the escape sequences of a terminal: CSI, OSC and the
// two-byte forms.
var escapeRE = regexp.MustCompile(`\x1b(\[[0-?]*[ -/]*[@-~]|\][^\x07\x1b]*(\x07|\x1b\\)|_[^\x1b]*\x1b\\|[@-Z\\-_])`)

// stripEscapes removes the escape sequences from s.
func stripEscapes(s string) string {
	return escapeRE.ReplaceAllString(s, "")
}

// tail returns the last n bytes of s.
func tail(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[len(s)-n:]
}
