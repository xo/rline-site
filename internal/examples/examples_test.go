// Package examples holds the tests of the programs of examples/, which the
// pages show with ::program (D10). Each program is built against the release
// of rline that go.mod requires, for each system that the site names.
package examples

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// root is the repository root, from the directory of this package.
var root = filepath.Join("..", "..")

// web is the program of the live demo, which builds only for js/wasm.
const web = "web"

// systems are the systems that every program other than web is built for.
var systems = []string{"linux/amd64", "darwin/arm64", "windows/amd64", "freebsd/amd64"}

// programs returns the names of the folders of examples/.
func programs(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(root, "examples"))
	if err != nil {
		t.Fatalf("reading examples: %v", err)
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() {
			out = append(out, e.Name())
		}
	}
	if len(out) == 0 {
		t.Fatal("examples/ holds no program")
	}
	return out
}

// build builds the program name for goos/goarch, and returns the path of
// the binary.
func build(t *testing.T, name, goos, goarch string) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), name)
	cmd := exec.CommandContext(t.Context(), "go", "build", "-o", out, "./examples/"+name)
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "GOOS="+goos, "GOARCH="+goarch, "CGO_ENABLED=0")
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Errorf("building examples/%s for %s/%s: %v\n%s", name, goos, goarch, err, b)
	}
	return out
}

// TestEveryProgramBuilds builds every program of examples/, with no cgo,
// for each of the systems, and the demo for js/wasm.
func TestEveryProgramBuilds(t *testing.T) {
	if testing.Short() {
		t.Skip("-short: the programs of examples/ were not built")
	}
	for _, name := range programs(t) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if name == web {
				build(t, name, "js", "wasm")
				return
			}
			for _, sys := range systems {
				goos, goarch, _ := strings.Cut(sys, "/")
				build(t, name, goos, goarch)
			}
		})
	}
}

// TestTheDemoHasTheSQLOfTheExample checks that examples/web/sql.go is
// examples/sql/sql.go with a build tag, so that the demo shows what the
// recording of the SQL example shows.
func TestTheDemoHasTheSQLOfTheExample(t *testing.T) {
	t.Parallel()
	example, err := os.ReadFile(filepath.Join(root, "examples", "sql", "sql.go"))
	if err != nil {
		t.Fatal(err)
	}
	demo, err := os.ReadFile(filepath.Join(root, "examples", web, "sql.go"))
	if err != nil {
		t.Fatal(err)
	}
	const tag = "//go:build js && wasm\n\n"
	if !strings.HasPrefix(string(demo), tag) || strings.TrimPrefix(string(demo), tag) != string(example) {
		t.Errorf("examples/web/sql.go is not examples/sql/sql.go after the line %q. Copy the file again", strings.TrimSpace(tag))
	}
}

// TestHelloReadsLinesFromAPipe runs examples/hello with its input from a
// pipe. With no terminal, rline reads plain lines, and the program prints
// each one back and ends at the end of the input.
func TestHelloReadsLinesFromAPipe(t *testing.T) {
	t.Parallel()
	bin := build(t, "hello", "", "")
	if t.Failed() {
		return
	}
	cmd := exec.CommandContext(t.Context(), bin)
	cmd.Stdin = strings.NewReader("first line\nsecond line\n")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("running hello: %v", err)
	}
	var got []string
	for line := range strings.Lines(string(out)) {
		if after, ok := strings.CutPrefix(strings.TrimSpace(line), "read: "); ok {
			got = append(got, after)
		} else if i := strings.Index(line, "read: "); i >= 0 {
			got = append(got, strings.TrimSpace(line[i+len("read: "):]))
		}
	}
	if want := []string{"first line", "second line"}; !slices.Equal(got, want) {
		t.Errorf("hello printed %q, and the lines it read are %q, want %q", out, got, want)
	}
}
