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

rline uses three more methods when the terminal has them. `Resized` returns a channel that gets a value when the size changes. `SetRaw` is called when rline starts and stops reading keys. `Palette` says which colors the terminal shows. Without it, rline writes 256 colors.

With `WithTerminal`, rline edits on the terminal whatever `TERM` says, and reads it as UTF-8.

## Newlines

rline writes a newline as LF alone. On Unix, the terminal driver puts a CR before it, with its flag `ONLCR`, so that the next row starts at the left edge. A terminal in a web page has no driver. So the `Write` of the program above puts a CR before each LF that has none. Without that, each line after a newline starts in the column where the line before it ended. The `convertEol` option of xterm.js does the same, but only for a string, and the program writes bytes.

## Calls from JavaScript

A function that JavaScript calls must not wait. So `input` in the program above only keeps the keys and wakes `Read`, which runs in a goroutine of its own. `ReadLine` runs in that goroutine too, and the page never waits for it.

## Build and serve it

```sh
GOOS=js GOARCH=wasm go build -trimpath -ldflags='-s -w' -o rline.wasm ./web
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" .
```

The page loads `wasm_exec.js`, the loader that Go ships, and then `rline.wasm`. The demo of this site serves the file compressed with gzip, and the browser takes the gzip off with `DecompressionStream`. The README of rline says that TinyGo builds rline for js/wasm too.
