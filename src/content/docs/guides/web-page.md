---
title: Run a Go readline prompt in a web page
description: "Build an rline program for js/wasm and give it a terminal in the page with WithTerminal. The live demo of this site is a program that does this."
sidebar:
  order: 10
  label: Running in a web page
---

rline runs in a web page when a Go program is built for `GOOS=js GOARCH=wasm`. A web page has no terminal device, so the program gives rline a terminal with `WithTerminal`: something that reads the keys, takes what rline draws, and knows its size. The terminal in the page can be xterm.js, or ghostty-web, which has the API of xterm.js. The [live demo](/demo/) of this site is the program below.

::program{name="web" file="main.go"}

The file `sql.go` of the program holds the highlighter and the completer, and it is a copy of the one of [examples/sql](https://github.com/xo/rline-site/tree/main/examples/sql). A test of this site makes sure that the two stay the same.

## The Terminal interface

`rline.Terminal` has three methods:

- `Read` gives the bytes that the user types, as a terminal in raw mode sends them, with escape sequences. It returns `io.EOF` when the input ends.
- `Write` takes what rline draws, with the escape sequences that rline writes to a real terminal.
- `Size` gives the width and the height in characters.

rline uses five more methods when the terminal has them:

- `Resized` returns a channel that gets a value when the size changes. Without it, rline asks `Size` after each key.
- `SetRaw` is called when rline starts and stops reading keys.
- `Palette` says which colors the terminal shows. Without it, rline writes 256 colors.
- `Reflows` says whether the terminal moves the text of a row onto other rows when its width changes. xterm.js 6.0.0 does not, so a `Terminal` on it returns false. Without the method, rline counts the rows as a terminal that moves them shows them, as Ghostty does.
- `SumsCodePoints` says that the terminal gives a grapheme cluster, such as an emoji joined with U+200D, the sum of the widths of its code points. xterm.js does this without its graphemes addon. Without the method, rline gives a cluster one width, as Ghostty does.

The bell goes to the writer of `WithStderr`. Give `WithStderr` the `Terminal` too, as the program above does, so that the bell reaches the page.

With `WithTerminal`, rline edits on the terminal whatever `TERM` says, and reads it as UTF-8.

## Newlines

On Unix, the terminal driver puts a CR before each LF that a program writes, with its flag `ONLCR`, so that the next row starts at the left edge. A terminal in a web page has no driver. So rline writes CR LF to a `Terminal` where it writes a newline, and the `Write` of the program above gives the page the bytes as they are. This holds for what rline draws, for what the program writes through the `Session`, and for the errors when `WithStderr` gets the `Terminal` too, as in the program above. Other output of the program, which does not go through rline, needs a CR of its own. The `convertEol` option of xterm.js is not needed.

## Calls from JavaScript

A function that JavaScript calls must not wait. So `input` in the program above only keeps the keys and wakes `Read`, which runs in a goroutine of its own. `ReadLine` runs in that goroutine too, and the page never waits for it.

## Build and serve it

```sh
GOOS=js GOARCH=wasm go build -trimpath -ldflags='-s -w' -o rline.wasm ./web
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" .
```

The page loads `wasm_exec.js`, the loader that Go ships, and then `rline.wasm`. The demo of this site serves the file compressed with gzip, and the browser takes the gzip off with `DecompressionStream`. The README of rline says that TinyGo builds rline for js/wasm too.
