---
title: A Go readline that works in Windows consoles
description: "rline edits lines in cmd.exe, Windows PowerShell and pwsh on Windows 11, with no cgo. The same Go program builds for Windows, Linux and macOS without changes."
sidebar:
  order: 9
  label: Windows consoles
---

rline works on Windows with the same code as on Linux and macOS. The programs on this site build for Windows as they are, and the tests of this site build each one for Windows. No cgo and no C compiler are needed.

```sh
GOOS=windows GOARCH=amd64 go build -o hello.exe ./hello
```

## What works, and where

The README of rline v0.19.1 says:

- The editor works in `cmd.exe`, Windows PowerShell 5.1 and pwsh, under the classic console host.
- rline is tested on Windows 11, and nothing older.
- A person drove the editor by hand from a real console: typing, syntax highlighting, Backspace, statements over three and four rows, the completion menu, the arrow keys in and between rows, the password read, and leaving. Those runs found no fault.
- The full test suite passes there. A session recorded on Windows is the screen of the console after each step, and not the bytes that a program writes.

The terminal test harness of rline also lists conhost and Windows Terminal, each with `cmd.exe` and PowerShell, and wezterm, in its matrix for Windows.

## What rline needs from the console

rline asks the console to read escape sequences, and does not drive it through the console API. So it does not support a console that cannot read them:

- Windows 10 before version 1511.
- A console with "Use legacy console" set in its properties.

Go itself needs Windows 10 or later.

## Differences from Unix

- The inputrc file of the user is `~/_inputrc`, and not `~/.inputrc`.
- The history file is a plain file, as on Unix. `WithHistoryFile` takes a path that works on Windows, such as one under `os.UserHomeDir()`.

There is no recording on this page. The recordings of this site are made on Linux, in a terminal of [libghostty-vt](https://github.com/ghostty-org/ghostty), and they cannot show a Windows console.
