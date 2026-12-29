// Package test holds the browser test of the site. It is a module of its
// own, so that chromedp and cdproto stay out of the go.mod of the site.
package test

// TestSite builds the site, serves dist/ on 127.0.0.1, and opens it in a
// headless Chrome through chromedp. For each page that has a recording, it
// checks that the transcript is text of the HTML, loads each player, compares
// the text of its last screen with the screen of the transcript, plays the
// recording to its end and compares again. It reads the screen from the
// buffer of ghostty-web, and not from pixels. It then runs the live demo,
// types a statement into it, and leaves the terminal with the keyboard. Every
// page must load nothing from another host and log no error.
//
// The test builds the site and plays every recording, so it runs only when
// RLINE_SITE_BROWSER_TEST is set. It skips when no Chrome is found.
// CONTRIBUTING.md says how to run it.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

// findChrome returns the path of Chrome. RLINE_SITE_CHROME names Chrome when
// it has another name or is not on the path.
func findChrome() string {
	if p := os.Getenv("RLINE_SITE_CHROME"); p != "" {
		return p
	}
	for _, name := range []string{"google-chrome-stable", "google-chrome", "chromium", "chromium-browser", "chrome"} {
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
	}
	return ""
}

func TestSite(t *testing.T) {
	if os.Getenv("RLINE_SITE_BROWSER_TEST") == "" {
		t.Skip("RLINE_SITE_BROWSER_TEST is not set: no recording and no demo was played")
	}
	chrome := findChrome()
	if chrome == "" {
		t.Skip("no Chrome is on the path, and RLINE_SITE_CHROME is not set: no recording and no demo was played")
	}
	pages := findPages(t)
	if len(pages) == 0 {
		t.Fatal("no page of src/content/docs has a ::recording directive")
	}
	base := serve(t, buildSite(t))

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Minute)
	defer cancel()
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.ExecPath(chrome),
		chromedp.WindowSize(1280, 900),
	)
	ctx, cancel = chromedp.NewExecAllocator(ctx, opts...)
	defer cancel()
	browser, cancel := chromedp.NewContext(ctx)
	defer cancel()
	if err := chromedp.Do(browser); err != nil {
		t.Fatal(err)
	}

	t.Run("a page with no recording", func(t *testing.T) {
		p := openTab(t, browser, base)
		p.load("/start/install/")
		time.Sleep(time.Second)
		for _, u := range p.requestURLs() {
			if strings.Contains(u, "ghostty") || strings.HasSuffix(u, ".cast") || strings.Contains(u, "cast.") {
				t.Errorf("the page loads %s", u)
			}
		}
		p.checkClean()
	})
	t.Run("pages", func(t *testing.T) {
		for _, sp := range pages {
			name := strings.Trim(sp.path, "/")
			if name == "" {
				name = "index"
			}
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				testPage(t, openTab(t, browser, base), base, sp)
			})
		}
	})
	t.Run("demo", func(t *testing.T) {
		testDemo(t, openTab(t, browser, base))
	})
}

// testPage checks the recordings of one page.
func testPage(t *testing.T, p *tab, base string, sp sitePage) {
	page := fetch(t, base+sp.path)
	for _, name := range sp.casts {
		tr := readTranscript(t, name)
		if !strings.Contains(page, `data-cast="/casts/`+name+`.cast"`) {
			t.Errorf("%s: the HTML has no figure for the recording", name)
		}
		// The transcript is text of the page before any script runs: the
		// keys in words, and the last screen, which the poster shows too.
		text := pageText(page)
		switch {
		case !strings.Contains(text, "Transcript of the recording"):
			t.Errorf("%s: the HTML has no transcript", name)
		case strings.Count(text, tr.Screen) < 2:
			t.Errorf("%s: the HTML does not hold the last screen twice, in the poster and in the transcript", name)
		case !strings.Contains(text, strings.ReplaceAll(tr.Steps[0], "`", "")):
			t.Errorf("%s: the HTML does not hold the first step of the transcript, %q", name, tr.Steps[0])
		}
	}
	p.load(sp.path)
	p.waitFor("the player script loads", 10*time.Second, `window.rlCasts !== undefined`)
	for i, name := range sp.casts {
		tr := readTranscript(t, name)
		eval[bool](p, fmt.Sprintf(`rlCasts.players[%d].load().then(() => true)`, i))
		p.waitFor(name+" loads", 30*time.Second, fmt.Sprintf(`rlCasts.players[%d].state === "poster"`, i))
		want := normalize(tr.Screen)
		if got := normalize(p.screen(i)); got != want {
			t.Errorf("%s: the poster differs from the screen of the transcript:\n%s\nwant:\n%s", name, got, want)
		}
		// Play at twice the speed, to the end.
		duration := eval[float64](p, fmt.Sprintf(`rlCasts.players[%d].duration`, i))
		eval[bool](p, fmt.Sprintf(`(() => {
			const f = document.querySelectorAll("figure.rl-cast[data-cast]")[%d];
			const s = f.querySelector(".rl-cast__speed");
			s.value = "2"; s.dispatchEvent(new Event("change"));
			f.querySelector(".rl-cast__start").click();
			return true;
		})()`, i))
		p.waitFor(name+" plays", 5*time.Second, fmt.Sprintf(`rlCasts.players[%d].state === "playing"`, i))
		p.waitFor(name+" ends", time.Duration(duration/2+30)*time.Second,
			fmt.Sprintf(`rlCasts.players[%d].state === "ended"`, i))
		if got := normalize(p.screen(i)); got != want {
			t.Errorf("%s: the last frame after play differs from the transcript:\n%s\nwant:\n%s", name, got, want)
		}
	}
	requested := strings.Join(p.requestURLs(), "\n")
	for _, name := range sp.casts {
		if !strings.Contains(requested, "/casts/"+name+".cast") {
			t.Errorf("the page does not request /casts/%s.cast", name)
		}
	}
	p.checkClean()
}

// testDemo runs the live demo: it loads only on the press of its button,
// reads a statement, lets the keyboard leave the terminal, and ends on \q.
func testDemo(t *testing.T, p *tab) {
	p.load("/demo/")
	time.Sleep(time.Second)
	for _, u := range p.requestURLs() {
		if strings.Contains(u, "rline.wasm") || strings.Contains(u, "wasm_exec") || strings.Contains(u, "ghostty") {
			t.Errorf("the page loads %s before the button is pressed", u)
		}
	}
	if err := chromedp.Do(p.ctx, chromedp.Click(chromedp.CSS(".rl-demo__start"))); err != nil {
		t.Fatal(err)
	}
	p.waitFor("the demo runs", 60*time.Second, `window.rlDemo && rlDemo.state === "running" && rlDemo.screen().includes("sql>")`)
	// The terminal draws its own cursor, so the browser must not draw one too
	// in the element that has the focus.
	if got := eval[string](p, `getComputedStyle(document.activeElement).caretColor`); got != "rgba(0, 0, 0, 0)" {
		t.Errorf("the browser draws its cursor over the terminal in the color %s, want a transparent one", got)
	}
	if err := chromedp.Do(p.ctx, chromedp.KeyEvent("sel\tname from users\rwhere id = 1;\r")); err != nil {
		t.Fatal(err)
	}
	// The output starts a row of its own. rline writes CR LF to a Terminal
	// (rline D152), and without the CR it starts in the column where the
	// row before it ended.
	p.waitFor("the demo reads a statement over two rows", 10*time.Second,
		`("\n" + rlDemo.screen()).includes("\nran 2 row(s): select name from users where id = 1;")`)
	if err := chromedp.Do(p.ctx, chromedp.KeyEvent(kb.Escape), chromedp.KeyEvent(kb.Escape)); err != nil {
		t.Fatal(err)
	}
	p.waitFor("Escape twice leaves the terminal", 5*time.Second,
		`!document.activeElement.closest(".rl-cast__stage")`)
	if err := chromedp.Do(p.ctx, chromedp.Focus(chromedp.CSS(".rl-cast__term")), chromedp.KeyEvent(`\q`+"\r")); err != nil {
		t.Fatal(err)
	}
	p.waitFor("the demo ends on \\q", 10*time.Second, `rlDemo.state === "ended"`)
	// The Enter after \q reaches the button, which takes the focus at the
	// end, and must not start the demo again.
	time.Sleep(time.Second)
	if got := eval[string](p, `rlDemo.state`); got != "ended" {
		t.Errorf("after \\q and Enter, the demo is %q, want ended", got)
	}
	requested := strings.Join(p.requestURLs(), "\n")
	for _, w := range []string{"/demo/rline.wasm.gz", "/demo/wasm_exec.js"} {
		if !strings.Contains(requested, w) {
			t.Errorf("the demo does not request %s", w)
		}
	}
	p.checkClean()
}

// transcript is a file of src/data/casts/, which cmd/record writes.
type transcript struct {
	Title  string   `json:"title"`
	Cols   int      `json:"cols"`
	Rows   int      `json:"rows"`
	Steps  []string `json:"steps"`
	Screen string   `json:"screen"`
}

func readTranscript(t *testing.T, name string) transcript {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "src", "data", "casts", name+".json"))
	if err != nil {
		t.Fatalf("reading the transcript: %v", err)
	}
	var tr transcript
	if err := json.Unmarshal(b, &tr); err != nil {
		t.Fatalf("reading the transcript of %s: %v", name, err)
	}
	return tr
}

// normalize returns a screen with no spaces at the end of a line and no
// empty lines at the end.
func normalize(s string) string {
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " ")
	}
	return strings.TrimRight(strings.Join(lines, "\n"), "\n")
}

// tagRE matches a tag of HTML.
var tagRE = regexp.MustCompile(`<[^>]*>`)

// pageText returns the text of a page of HTML, as a reader with no script
// gets it: the tags taken out and the entities read.
func pageText(s string) string {
	return html.UnescapeString(tagRE.ReplaceAllString(s, ""))
}

// sitePage is a page of the site, and the recordings that its directives
// name, in order.
type sitePage struct {
	path  string
	casts []string
}

var recordingRE = regexp.MustCompile(`(?m)^::recording\[[^\]\n]*\]\{name="([a-z0-9-]+)"\}`)

// findPages returns the pages of src/content/docs that have a ::recording
// directive, with the address of each.
func findPages(t *testing.T) []sitePage {
	t.Helper()
	root := filepath.Join("..", "src", "content", "docs")
	var pages []sitePage
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".md" {
			return err
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		matches := recordingRE.FindAllSubmatch(outsideCode(b), -1)
		if len(matches) == 0 {
			return nil
		}
		rel, err := filepath.Rel(root, strings.TrimSuffix(path, ".md"))
		if err != nil {
			return err
		}
		rel = strings.TrimSuffix(filepath.ToSlash(rel), "index")
		sp := sitePage{path: "/" + rel}
		if !strings.HasSuffix(sp.path, "/") {
			sp.path += "/"
		}
		for _, m := range matches {
			sp.casts = append(sp.casts, string(m[1]))
		}
		pages = append(pages, sp)
		return nil
	})
	if err != nil {
		t.Fatalf("reading the pages: %v", err)
	}
	return pages
}

// outsideCode returns the lines of a page that are not in a fenced code
// block.
func outsideCode(b []byte) []byte {
	var out []byte
	fence := false
	for line := range bytes.Lines(b) {
		t := bytes.TrimSpace(line)
		if bytes.HasPrefix(t, []byte("```")) {
			fence = !fence
			continue
		}
		if !fence {
			out = append(out, line...)
		}
	}
	return out
}

// buildSite builds the site with pnpm run build, and returns the folder of
// the build. When RLINE_SITE_NO_BUILD is set, it uses dist/ as it is.
func buildSite(t *testing.T) string {
	t.Helper()
	dist := filepath.Join("..", "dist")
	if os.Getenv("RLINE_SITE_NO_BUILD") == "" {
		cmd := exec.CommandContext(t.Context(), "pnpm", "--silent", "run", "build")
		cmd.Dir = ".."
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("building the site: %v\n%s", err, out)
		}
	}
	if _, err := os.Stat(filepath.Join(dist, "index.html")); err != nil {
		t.Fatalf("the site is not built: %v", err)
	}
	return dist
}

// serve serves the folder dir on 127.0.0.1, and returns its address.
func serve(t *testing.T, dir string) string {
	t.Helper()
	srv := httptest.NewServer(http.FileServer(http.Dir(dir)))
	t.Cleanup(srv.Close)
	return srv.URL
}

// fetch returns the body of the page at u.
func fetch(t *testing.T, u string) string {
	t.Helper()
	res, err := http.Get(u)
	if err != nil {
		t.Fatalf("fetching %s: %v", u, err)
	}
	defer res.Body.Close()
	var b bytes.Buffer
	if _, err := b.ReadFrom(res.Body); err != nil {
		t.Fatalf("reading %s: %v", u, err)
	}
	return b.String()
}

// tab is a tab of Chrome, and what it saw.
type tab struct {
	t    *testing.T
	ctx  context.Context
	base string

	mu       sync.Mutex
	requests []string
	errors   []string
}

// openTab opens a tab in the browser, and records its requests and its
// errors.
func openTab(t *testing.T, browser context.Context, base string) *tab {
	t.Helper()
	ctx, cancel := chromedp.NewContext(browser)
	t.Cleanup(cancel)
	p := &tab{t: t, ctx: ctx, base: base}
	err := chromedp.Listen(ctx, func(ev any) {
		p.mu.Lock()
		defer p.mu.Unlock()
		switch ev := ev.(type) {
		case *network.EventRequestWillBeSent:
			p.requests = append(p.requests, ev.Request.URL)
		case *runtime.EventConsoleAPICalled:
			if ev.Type == runtime.ConsoleAPICalledTypeError {
				var args []string
				for _, a := range ev.Args {
					args = append(args, a.Description+string(a.Value))
				}
				p.errors = append(p.errors, "console.error: "+strings.Join(args, " "))
			}
		case *runtime.EventExceptionThrown:
			d := ev.ExceptionDetails
			msg := d.Text
			if d.Exception != nil {
				msg += " " + d.Exception.Description
			}
			p.errors = append(p.errors, "exception: "+msg)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// load opens the page at path.
func (p *tab) load(path string) {
	p.t.Helper()
	if err := chromedp.Do(p.ctx, chromedp.Navigate(p.base+path)); err != nil {
		p.t.Fatalf("opening %s: %v", path, err)
	}
}

// eval runs js, waits for a promise that it returns, and returns its
// value.
func eval[T any](p *tab, js string) T {
	p.t.Helper()
	v, err := chromedp.Run(p.ctx, chromedp.Evaluate[T](js, chromedp.EvalAwaitPromise))
	if err != nil {
		p.t.Fatalf("running %s: %v", js, err)
	}
	return v
}

// waitFor waits until the expression js is true.
func (p *tab) waitFor(what string, d time.Duration, js string) {
	p.t.Helper()
	for end := time.Now().Add(d); time.Now().Before(end); time.Sleep(100 * time.Millisecond) {
		ok, err := chromedp.Run(p.ctx, chromedp.Evaluate[bool](js))
		if err != nil {
			p.t.Fatalf("%s: %v", what, err)
		}
		if ok {
			return
		}
	}
	// The screen of the demo says what the program showed instead.
	screen, _ := chromedp.Run(p.ctx, chromedp.Evaluate[string](`window.rlDemo ? rlDemo.screen() : ""`))
	if screen != "" {
		p.t.Fatalf("%s: it did not happen in %v. The demo shows:\n%s", what, d, screen)
	}
	p.t.Fatalf("%s: it did not happen in %v", what, d)
}

// screen returns the text of the rows of the screen of player i.
func (p *tab) screen(i int) string {
	p.t.Helper()
	return eval[string](p, fmt.Sprintf(`rlCasts.players[%d].screen()`, i))
}

// requestURLs returns the addresses that the tab requested.
func (p *tab) requestURLs() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]string(nil), p.requests...)
}

// checkClean fails the test when the tab logged an error, or requested
// anything from another host than the site.
func (p *tab) checkClean() {
	p.t.Helper()
	host, err := url.Parse(p.base)
	if err != nil {
		p.t.Fatal(err)
	}
	for _, u := range p.requestURLs() {
		pu, err := url.Parse(u)
		if err != nil || pu.Scheme == "data" || pu.Scheme == "blob" {
			continue
		}
		if pu.Host != host.Host {
			p.t.Errorf("the page requests %s, from another host", u)
		}
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, e := range p.errors {
		p.t.Errorf("the page logged %s", e)
	}
}
