---
title: rline
description: "rline is a readline library for Go, in pure Go with no cgo. It gives a terminal prompt line editing, history, Tab completion, highlighting and hints."
tableOfContents: false
prev: false
next:
  link: /start/install/
  label: Install rline
head:
  - tag: title
    content: "Go readline library: rline"
hero:
  title: rline
  tagline: "rline is a readline library for Go, written in pure Go with no cgo. It reads a line from a terminal, with editing, history, completion and color."
  actions:
    - text: Get started
      link: /start/install/
      icon: right-arrow
      variant: primary
    - text: Try it in the browser
      link: /demo/
      variant: secondary
---

rline gives a command line program the keys of GNU readline: the Emacs keys by default, the vi keys on request, and the inputrc file of the user. It also gives it a history file, Tab completion, syntax highlighting, hints and input over several rows. It works on Linux, macOS and Windows, and in a web page through WebAssembly. It is written for [usql](https://github.com/xo/usql), the universal command line interface for SQL databases.

::recording[The SQL example: Tab completion, the completion menu, highlighting and a statement over two rows]{name="sql"}

## Install

```sh
go get github.com/xo/rline@v0.19.4
```

## The smallest program

This program reads lines until Ctrl-D, and prints each line back.

::program{name="hello"}

## Where to go next

- [Install rline and write a first program](/start/install/).
- [The guides](/guides/history/): history, completion, highlighting, hints, keymaps and more.
- [The API reference on pkg.go.dev](https://pkg.go.dev/github.com/xo/rline).
- [The repository on GitHub](https://github.com/xo/rline).
