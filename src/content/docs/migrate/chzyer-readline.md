---
title: Migrate from chzyer/readline to rline
description: "Move a Go prompt from github.com/chzyer/readline to rline. Before and after programs show the session, completion, the history file, Ctrl-C and EOF."
sidebar:
  order: 1
  label: From chzyer/readline
---

This page moves a small prompt from [chzyer/readline](https://github.com/chzyer/readline) v1.5.1 to rline v0.19.0. Both programs are in the repository of this site, and both compile. The prompt completes three commands, keeps a history file, gives up a line on Ctrl-C, and ends on Ctrl-D.

## Before

::program{name="chzyer-before"}

## After

::program{name="chzyer-after"}

## What changes

| | chzyer/readline | rline |
| --- | --- | --- |
| Make a session | `readline.NewEx(&readline.Config{...})` | `rline.New(options...)` |
| The prompt | `Config.Prompt` | `rline.WithPrompt("> ", "")` |
| Read a line | `l.Readline()` | `p.ReadLine("")` |
| Completion | `Config.AutoComplete`, with `NewPrefixCompleter` and `PcItem` | `rline.WithCompleter`, with a function that calls `c.Add` |
| History file | `Config.HistoryFile` | `rline.WithHistoryFile` |
| Ctrl-C | `readline.ErrInterrupt` | `rline.ErrInterrupted` |
| Ctrl-D on an empty line | `io.EOF` | `io.EOF` |
| Write output | `l.Stdout()` | `p`, which is an `io.Writer` |
| Close | `l.Close()` | `p.Close()` |

## The completer

chzyer/readline builds a tree of words with `PcItem`. rline calls a function with the line up to the cursor, and the function offers the words that fit. `c.Add(word)` puts a word in the place of all that the function got. For a line of more than one word, use `c.AddCandidate` with `DeleteBefore`, as [the completion guide](/guides/completion/) shows.

## The history

Both keep the history file that the program names, and both add each line that the user enters. rline moves a line that is already in the history to the end by default. `rline.WithHistoryDuplicates(true)` keeps every copy. Call `p.HistoryErr()` to learn whether rline could read and write the file.

## Output

Write the output through the `Prompt`, as the program writes through `l.Stdout()` with chzyer/readline. rline counts the columns of what goes through it, so that it knows where the next prompt starts.

## Keys

The keys of rline are those of GNU readline, and rline reads the inputrc file of the user with `WithUserInputrc(true)`. `VimMode` of chzyer/readline is `rline.WithViMode(true)`. See [keymaps and inputrc](/guides/keymaps/).
