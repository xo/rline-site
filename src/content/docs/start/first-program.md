---
title: A first program with rline
description: "A Go program that reads lines with rline until Ctrl-D, gives up a line on Ctrl-C, and prints each line back through the prompt. It runs as it is."
sidebar:
  order: 2
---

This program reads lines in a loop until the input ends. It is the smallest program that uses rline, and every other program on this site starts from it.

::program{name="hello"}

Run it from the root of a module that has rline, with the file in a folder of its own:

```sh
go run ./hello
```

::recording[The first program: two lines read, and a line edited with Ctrl-A before Enter]{name="hello"}

## What the program does

`rline.New` makes a `*rline.Prompt`. The options set what it does. `WithPrompt("> ", "")` sets the marker that comes before each line. The second string is the marker of a continued row, which this program does not use.

`p.ReadLine("")` reads one line with the editor. The string is a prompt that goes before the marker. It returns three kinds of result:

- A line, without its newline, when the user presses Enter.
- `io.EOF` when the input ends. That is Ctrl-D on an empty line.
- `rline.ErrInterrupted` when the user gives up the line with Ctrl-C. The program asks for the next line.

Compare the errors with `errors.Is`. `p.Close()` puts the terminal back as it was.

## Write through the prompt

While a program reads lines with rline, it must write its output through the `Prompt`, as `fmt.Fprintf(p, ...)` does in the program. rline counts the columns of the output that goes through it, so that it knows where the next prompt starts. It cannot see output that goes straight to `os.Stdout`, and the next prompt can then draw over that output. A `Prompt` is an `io.Writer`, so you can give it to any function that takes one.

## The keys

The keys are those of GNU readline. Ctrl-A goes to the start of the line, Ctrl-E to the end, and Ctrl-W deletes the word before the cursor. Up and Down walk the history, and Ctrl-R searches it. [Keymaps and inputrc](/guides/keymaps/) shows how to change them.

Next, the guides: [history](/guides/history/), [completion](/guides/completion/) and [syntax highlighting](/guides/syntax-highlighting/).
