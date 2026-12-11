---
title: Migrate from peterh/liner to rline
description: "Move a Go prompt from github.com/peterh/liner to rline. Before and after programs show the session, completion, the history file, Ctrl-C and EOF."
sidebar:
  order: 2
  label: From peterh/liner
---

This page moves a small prompt from [peterh/liner](https://github.com/peterh/liner) v1.2.3 to rline v0.18.0. Both programs are in the repository of this site, and both compile. The prompt completes three commands, keeps a history file, gives up a line on Ctrl-C, and ends on Ctrl-D.

## Before

::program{name="liner-before"}

## After

::program{name="liner-after"}

## What changes

| | peterh/liner | rline |
| --- | --- | --- |
| Make a session | `liner.NewLiner()` | `rline.New(options...)` |
| Read a line | `l.Prompt("> ")` | `p.ReadLine("")`, with the marker of `rline.WithPrompt("> ", "")` |
| Completion | `l.SetCompleter(func(line string) []string)` | `rline.WithCompleter`, with a function that calls `c.Add` |
| History | `l.AppendHistory`, and `ReadHistory` and `WriteHistory` on a file that the program opens | `rline.WithHistoryFile`. rline adds each line and writes the file. |
| Ctrl-C | `liner.ErrPromptAborted`, after `l.SetCtrlCAborts(true)` | `rline.ErrInterrupted` |
| Ctrl-D on an empty line | `io.EOF` | `io.EOF` |
| Write output | `os.Stdout` | `p`, which is an `io.Writer` |
| Close | `l.Close()` | `p.Close()` |

## The completer

liner calls the completer with the whole line, and the completer returns whole lines. rline calls it with the line up to the cursor, and the completer offers each word with `c.Add`, which puts the word in the place of all that the completer got. For a line of more than one word, use `c.AddCandidate` with `DeleteBefore`, as [the completion guide](/guides/completion/) shows.

## The history

liner keeps the history in memory, and the program reads and writes the file. rline does both when the program names the file with `WithHistoryFile`. It reads the file in `New` and writes it after each line, so the program has no code for it. Call `p.HistoryErr()` to learn whether a read or a write failed.

## Ctrl-C

Without `SetCtrlCAborts(true)`, liner clears the line on Ctrl-C and goes on reading. rline always returns `rline.ErrInterrupted`, and the program decides what to do. The program above asks for the next line.

## Output

liner leaves the output to the program, which writes to `os.Stdout`. With rline, write the output through the `Prompt`. rline counts the columns of what goes through it, so that it knows where the next prompt starts.
