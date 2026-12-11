# D13. The live demo runs rline in WebAssembly

Status: Proposed.

Proposed on 2026-12-11. The page `/demo/` runs the SQL example in the browser.
`examples/web` is the SQL example with `WithTerminal` and a terminal of
ghostty-web. `scripts/prepare.mjs` builds it with the Go of `go.mod` for
GOOS=js GOARCH=wasm, with `-trimpath -ldflags='-s -w'`, and writes it to
`public/demo/rline.wasm.gz`, compressed with gzip, with the `wasm_exec.js` of
the same Go. The browser takes the gzip off with `DecompressionStream`, so the
host need not set `Content-Encoding`.

Nothing loads until the reader presses the button. The terminal takes every
key, and Escape pressed twice moves the focus out of it. The page has a
static description and an example session.

## Size

The program is about 7.0 MB, and about 1.8 MB with gzip. Brotli at level 11
makes it about 1.3 MB, but GitHub Pages cannot serve a file with its
encoding set. TinyGo would make it smaller, and CI has no TinyGo (W5).
