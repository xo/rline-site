---
title: Multi-line input in a Go REPL
description: "Read a statement over several rows with rline. WithContinue decides whether Enter ends the line or starts a new row, and Up brings back all the rows."
sidebar:
  order: 5
  label: Multi-line input
---

A program can let one line go over several rows, as a SQL prompt does until a statement ends at a semicolon. Enter then starts a new row in the same line, and the rows are one buffer. When the line is finished, `ReadLine` returns every row at once, with a newline between the rows.

::program{name="multiline"}

::recording[Multi-line input: Enter starts a new row while a bracket is open, and Up brings back the whole list]{name="multiline"}

## WithContinue

`WithContinue(func(text string) bool)` decides what Enter does. rline calls the function with all the text of the line, every row of it. When it returns true, the line is not finished, and Enter starts a new row at the cursor. When it returns false, Enter returns the line.

The program above counts the brackets. rline closes a bracket as it is typed, so the program turns that off with `WithBraceInsertion(false)`. Without that, the line would always have as many closing brackets as opening ones.

The keys of readline treat the rows as one line. Ctrl-A goes to the start of the line, and Up puts an earlier line, with all of its rows, in the place of this one.

## The prompt of each row

`WithPrompt(marker, continuation)` sets two markers. The first row has `marker`, and each row after it has `continuation`. `WithRowPrompt` gives each row a prompt of its own, from a function that gets the text before the row, as psql does with its `PROMPT2`.

## Without WithContinue

A program without `WithContinue` still lets the user continue a line with a backslash at the end of a row, as a shell does. `WithMultilineEOL` sets another character, and zero turns this off. `WithMultiline(false)` refuses line breaks, so that a line is always one row.
