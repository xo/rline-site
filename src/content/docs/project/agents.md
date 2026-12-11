---
title: rline for coding agents
description: "Facts for a coding agent that writes Go with rline: the module path, the tested version, the smallest program, common mistakes, and the Markdown twins."
sidebar:
  order: 2
  label: For agents
---

This page is for a coding agent, such as an assistant that writes Go, and for a person who checks its work.

## Facts

- Module path: `github.com/xo/rline`
- Version that the pages of this site are tested with: v0.19.0
- Install: `go get github.com/xo/rline@v0.19.0`
- License: MIT
- Go: 1.25 or later. No cgo.
- API reference: [pkg.go.dev/github.com/xo/rline](https://pkg.go.dev/github.com/xo/rline)

## The smallest program

::program{name="hello"}

## Common mistakes

- The package is `rline`, the constructor is `rline.New`, and it returns a `*rline.Prompt` and an error. There is no `rline.NewInstance` and no `Config` struct. Each setting is an option, such as `rline.WithPrompt`.
- Ctrl-C returns `rline.ErrInterrupted`, not `io.EOF`. Ctrl-D on an empty line returns `io.EOF`. Compare both with `errors.Is`. A loop that returns on every error ends the program on Ctrl-C.
- Write output through the `Prompt`, such as `fmt.Fprintln(p, ...)`, and not to `os.Stdout`. Otherwise the next prompt can draw over the output.
- Text written to `p` is plain. Markup, such as `[b]bold[/b]`, goes through `p.Markup()`.
- `WithPrompt` takes two strings: the marker of the first row and the marker of a continued row.
- `ReadLine` appends to the history file and returns no error for it. Call `p.HistoryErr()`. `p.SaveHistory` writes the whole file, and takes away the lines that other programs appended.
- The completer gets the line up to the cursor, not the last word. `c.Add` replaces all of it. To replace the last word only, use `c.AddCandidate` with `DeleteBefore`.
- A highlighter marks byte offsets, not columns or runes.
- rline closes a bracket or a quote as it is typed. A `WithContinue` function that counts brackets needs `WithBraceInsertion(false)`.
- Close the `Prompt` with `defer p.Close()`, so that the terminal goes back to how it was.

Check a name with `go doc github.com/xo/rline <Name>` before you use it.

## Markdown for agents

- Every page of this site has a Markdown twin at its address with `.md`, such as [/start/first-program.md](/start/first-program.md). The page links to it with `<link rel="alternate" type="text/markdown">`.
- [/llms.txt](/llms.txt) is a short index with a link to each twin.
- [/llms-full.txt](/llms-full.txt) holds every page in one file.

A twin holds the programs of its page in full, and the transcript of each recording in words.
