---
title: Command history in a Go CLI
description: "Keep the lines a user types with rline, in memory or in a history file. Up, Down and Ctrl-R walk and search it, and HISTCONTROL rules leave lines out."
sidebar:
  order: 1
  label: History
---

rline keeps a history of the lines that `ReadLine` returns. Up and Down walk it, and Ctrl-R searches it, as in bash. The history is in memory by default. With `WithHistoryFile`, it is also kept in a file, so that the next run of the program finds it.

::program{name="recall"}

::recording[History: Up brings back a line, the line moves to the end, and the next run finds it with Ctrl-R]{name="history"}

## In memory

Without a file, the history lasts as long as the program. It keeps 500 lines by default. `WithHistoryLimit` sets another number, and `rline.NoHistoryLimit` keeps every line.

`p.History()` returns the entries, newest first, in a new slice. The program above prints them oldest first, as the `history` command of bash does.

## In a file

`WithHistoryFile(path)` names the file. `New` reads it. After each line, `ReadLine` appends to the file the lines that went into the history since the last write, as bash's `history -a` does. It takes a lock first, the file `.NAME.lock` beside the history file, so two programs on one file keep the lines of both. A program does not read what other programs append until it calls `p.LoadHistory`, as bash does not. `ReadLine` cannot return an error for the file, because it has a line to return. So call `p.HistoryErr()` after `New` and after a line, to learn whether the last read or write of the file failed.

```sh
go run ./recall -file history.txt
```

`WithHistoryFileLimit` keeps only the newest entries in the file, as `HISTFILESIZE` does in bash. Without it, the file keeps as many entries as the history, as `HISTFILESIZE` is `HISTSIZE` by default. `p.SaveHistory` writes the history over the file, as `history -w` does, and so takes away what other programs appended.

A new history file is 0600. On Windows, where the mode sets only the read-only attribute, a mode such as 0600 gets an access control list that allows only the user, SYSTEM and Administrators.

## Which lines go in

By default, a line that is already in the history moves to the end, and its earlier copy goes, so that Up does not show it twice. The recording shows this: `open the door` was typed again, and it is now the newest entry. `WithHistoryDuplicates(true)` keeps every copy, as readline does.

`WithHistoryControl` leaves lines out as `HISTCONTROL` does in bash:

- `rline.HistoryIgnoreSpace` leaves out a line that starts with a space.
- `rline.HistoryIgnoreDups` leaves out a line that is the same as the newest entry.
- `rline.HistoryEraseDups` takes each earlier copy of a line out of the history.
- `rline.HistoryIgnoreBoth` is the first two.

`WithHistoryFilter` asks a function of your program about each line, as bash tests a line against `HISTIGNORE`. A program can also add a line with `p.AddHistory`, and take the newest one out with `p.RemoveLastHistory`.

## The keys

| Key | What it does |
| --- | --- |
| Up, Ctrl-P | The line before, in the history |
| Down, Ctrl-N | The line after |
| Ctrl-R | Search back in the history as you type. Enter takes the line. |
| Ctrl-S | Search forward |
| Alt-<, Alt-> | The first and the last line of the history |
