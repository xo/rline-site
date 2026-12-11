---
title: Install rline
description: "Add rline to a Go module with go get. rline needs Go 1.25 or later, uses no cgo, and builds for Linux, macOS, Windows, the BSDs and js/wasm."
sidebar:
  order: 1
---

rline is the Go module `github.com/xo/rline`. It is pure Go: it uses no cgo and links no C library, so `go build` is all that a program needs.

## What you need

- Go 1.25 or later. The `go.mod` of rline v0.18.0 asks for Go 1.25.0.
- A Go module for your program. If you do not have one, run `go mod init` with the path of your program.

## Add rline to your module

Run this in the folder of your module:

```sh
go get github.com/xo/rline@v0.18.0
```

The pages of this site are tested with v0.18.0. A later release can add to the API, and the [release notes](https://github.com/xo/rline/releases) say what changed.

## Read the API

The reference of every type, function and option is on [pkg.go.dev](https://pkg.go.dev/github.com/xo/rline). You can also read it in a terminal:

```sh
go doc github.com/xo/rline
go doc github.com/xo/rline.New
```

## Where rline runs

The README of rline names these systems:

- Linux, macOS and Windows are supported and tested.
- FreeBSD 15.1, NetBSD 11.0 and OmniOS r151058 pass the whole test suite.
- OpenBSD, Dragonfly and Solaris compile, and are not tested.
- Go and TinyGo build rline for js/wasm. A web page gives rline a terminal with `WithTerminal`. See [Run rline in a web page](/guides/web-page/).
- On any other system, rline reads plain lines with no editing.

Next, [write a first program](/start/first-program/).
