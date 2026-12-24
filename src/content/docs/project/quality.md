---
title: How rline is tested
description: "How rline was checked against the C of isocline and against GNU readline 8.3, with recorded corpora, sessions in a pseudo-terminal and real terminal emulators."
sidebar:
  order: 1
  label: How rline is tested
---

This page says how rline is tested. It is written from three documents of rline v0.19.0: the section "How the port was checked" of the [README](https://github.com/xo/rline/blob/v0.19.0/README.md#how-the-port-was-checked), [docs/TESTING.md](https://github.com/xo/rline/blob/v0.19.0/docs/TESTING.md) and [uitest/README.md](https://github.com/xo/rline/blob/v0.19.0/uitest/README.md). It says only what they say.

rline is a port of [isocline](https://github.com/daanx/isocline), a line editor in C, and its commands follow GNU readline 8.3. So there are two references to check it against: the C of isocline, and readline.

## Against the C of isocline

A probe program links the C code, calls it with a fixed corpus of inputs, and writes down what it returns. The Go port then answers the same corpus, and the two are compared. The README counts fifteen such corpora, with about 130000 recorded calls. docs/TESTING.md counts roughly 130,000 calls across 19 corpora. The folder `tools/` of rline holds the probe that made each one. Every corpus of the C is recorded from one commit of isocline, which the file `internal/pin/isocline.commit` names.

## Against GNU readline

The commands of readline are checked the same way. A probe drives readline 8.3 one key at a time and records the line, the cursor, the mark, and whether the line was handed back. rline replays the recordings. Every command that readline 8.3 has is in rline, and a test holds that rline has no command name that readline does not.

## The whole editor

`internal/capture` starts a program under a pseudo-terminal, sends it keys, and records every byte that it writes. A third kind of test feeds a string of keys to the editor and checks the line and the cursor that come out. It covers which key reaches which operation, how a line ends, input that is not UTF-8, characters wider than one column, and a completion list too long to show.

## Tests that were broken on purpose

Before a corpus is trusted, the code that it covers is broken on purpose, once for each thing that the corpus is meant to hold, and each break has to fail it. `tools/mutate.sh` does this, and reports "did not compile" as an answer of its own.

## The layers

docs/TESTING.md names seven layers, ordered by what each one can see:

1. The model: pure functions and small state machines, tested in memory.
2. Conformance with the C: the recorded corpora.
3. Session semantics: a `Session` driven over fixed input, with the line, the history and the completions that come out.
4. The pseudo-terminal: the bytes of each redraw.
5. Real terminals: real terminal emulators, a virtual keyboard and screenshots.
6. The consumer contract: a fake of usql that owns the read loop.
7. Robustness: fuzzing, mutation testing, the race detector and cross-compilation.

It also says what is not tested on purpose: pixels across machines, the C library itself, terminals that nobody has, such as vt52, and performance as correctness.

## Real terminals

`uitest` opens real terminal emulators, types into them as a person does, and records what was sent and what was drawn. On Linux it runs on a private compositor, so that no key reaches the desktop. It does not run in CI. Its matrix:

| System | Terminals |
| --- | --- |
| Linux, X11 and Wayland | wezterm, ghostty, kitty, gnome-terminal (VTE), tmux |
| macOS | wezterm, ghostty, iTerm2, Terminal.app, tmux |
| Windows | conhost and Windows Terminal, each with cmd.exe and PowerShell, and wezterm with cmd.exe |

foot runs only when a run names it. tmux runs inside wezterm.

## A terminal in a web page

The module `test/` of rline runs a session on ghostty-web, a terminal in a web page, in headless Chrome. ghostty-web has the API of xterm.js and the parser of Ghostty. The tests type keys as Chrome sends them, and read the screen and the cursor from the terminal. They cover typing, a line that wraps, cursor keys, history search, completion and a resize. They run in CI, on Linux only.

The tests do not cover the parser of xterm.js. They also do not run rline as WebAssembly, because rline runs in Go outside the page.

## Systems

The README says that Linux, macOS and Windows are supported and tested, and that the full suite, the linter and `go vet` for all three pass on each. The race detector runs clean on Linux and macOS. On Windows, a person drove the editor by hand from a real console. The README of v0.19.0 says that everything passes there except the recorded sessions, which do not exist yet. docs/TESTING.md of the same release describes them: on Windows, a session records the screen of a console after each step, and not the bytes. FreeBSD 15.1, NetBSD 11.0 and OmniOS r151058 pass the whole suite. OpenBSD, Dragonfly and Solaris compile, and are not tested.

## This site

Every program on this site is a file in [examples/](https://github.com/xo/rline-site/tree/main/examples), built by a test against rline v0.19.0. Every recording was made by a program from a script, and a browser test plays each one and compares its last screen with its transcript.
