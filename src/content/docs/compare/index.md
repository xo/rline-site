---
title: Go readline libraries compared
description: "rline and seven other Go packages that read a line from a terminal, grouped by kind, with what the documentation of each says about history, keys and Ctrl-C."
---

Several Go packages read a line from a terminal. They are not all the same kind of thing, so this page puts each one in its kind first. The tables then say only what the documentation of each project says: its README, its package documentation on pkg.go.dev, and its license file. "Not documented" means that the documentation does not say, and not that the package cannot do it.

Each project was read at the version in the table: rline on 2026-12-25, and the others on 2026-12-11. A later version can differ. If a fact here is wrong, [report it](/project/about/).

## The kinds

- A line editor reads one line at a time and returns it to the program, as GNU readline does. rline, chzyer/readline, ergochat/readline, peterh/liner and reeflective/readline are line editors.
- A prompt library runs its own loop, shows a menu of suggestions, and calls the program back with each line. c-bata/go-prompt is a prompt library.
- A component of a TUI framework is one part of a full-screen program. The program owns the screen and sends the component its key messages. The textinput of charmbracelet/bubbles is a component of Bubble Tea.
- A minimal terminal reader is golang.org/x/term. Its `Terminal` reads lines with a few keys and a history in memory.

## Line editors

| | rline | chzyer/readline | ergochat/readline | peterh/liner | reeflective/readline |
| --- | --- | --- | --- | --- | --- |
| Version read | v0.19.6 | v1.5.1 (2022-07-15) | v0.1.3 (2024-09-09) | v1.2.3 (2026-10-08) | v1.3.0 (2026-07-05) |
| License | MIT | MIT | MIT | X11 in the README, MIT on GitHub | Apache-2.0 in the license file, BSD-3 on a badge |
| Ctrl-C | `ErrInterrupted` | `ErrInterrupt` | `ErrInterrupt`, with an empty line | `ErrPromptAborted`, after `SetCtrlCAborts(true)` | `ErrInterrupt` |
| Ctrl-D on an empty line | `io.EOF` | `io.EOF` | not documented | `io.EOF` | `io.EOF` |
| History file | `WithHistoryFile` | `HistoryFile` | `HistoryFile` | `ReadHistory` and `WriteHistory`, which the program calls | yes |
| Completion | yes | `AutoComplete` | not documented | `SetCompleter` | yes |
| vi keys | yes | `VimMode` | `VimMode` | no | yes |
| inputrc file | yes | no | not documented | not documented | yes |
| Syntax highlighting | yes | a `Painter` hook | not documented | no | yes |
| Hints | yes | not documented | not documented | not documented | yes |
| Input over several rows | yes | not documented | not documented | not documented | yes |
| A terminal that the program gives | `WithTerminal` | the `Stdin` and `Stdout` fields, and the `Func` fields of `Config` | not documented | no | not documented |
| Windows | yes | not documented | not documented | yes | not documented |

ergochat/readline is a fork of chzyer/readline. The `shortcut.md` file of chzyer/readline says that Ctrl-C sends `io.EOF`, and its package documentation says `ErrInterrupt`. The table gives the package documentation.

Links: [rline](https://github.com/xo/rline), [chzyer/readline](https://github.com/chzyer/readline), [ergochat/readline](https://github.com/ergochat/readline), [peterh/liner](https://github.com/peterh/liner), [reeflective/readline](https://github.com/reeflective/readline).

## Other kinds

| | c-bata/go-prompt | bubbles textinput | golang.org/x/term |
| --- | --- | --- | --- |
| Kind | Prompt library | Component of Bubble Tea | Minimal terminal reader |
| Version read | v0.2.6 (2021-03-03) | `charm.land/bubbles/v2` v2.2.2 (2026-11-20) | v0.49.0 (2026-12-09) |
| License | MIT | MIT | BSD-3-Clause |
| Ctrl-C | clears the line, and returns no error | a key message to the program | `io.EOF` |
| Ctrl-D | ends `Run` | deletes a character | `io.EOF` |
| History | in memory | not documented | in memory, 100 lines |
| Completion | a menu of suggestions | inline suggestions | `AutoCompleteCallback` |
| vi keys | no, Emacs keys only | not documented | not documented |
| Password | not documented | `EchoPassword` | `ReadPassword` |
| A terminal that the program gives | not documented | the program owns the terminal | `NewTerminal(io.ReadWriter, prompt)` |

Links: [c-bata/go-prompt](https://github.com/c-bata/go-prompt), [charmbracelet/bubbles](https://github.com/charmbracelet/bubbles), [golang.org/x/term](https://pkg.go.dev/golang.org/x/term).

## Moving to rline

Two pages show a small program before and after a move to rline, with how a session is made, completion, history, Ctrl-C and the end of the input:

- [Migrate from chzyer/readline to rline](/migrate/chzyer-readline/)
- [Migrate from peterh/liner to rline](/migrate/peterh-liner/)
