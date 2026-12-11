---
title: Colored terminal output in Go with markup
description: "Write colored and bold text in a Go CLI with rline markup, such as [b]bold[/b] and [ansi-red]red[/], and give your own styles names that tags can use."
sidebar:
  order: 7
  label: Colored output
---

rline has a markup for colored output, with tags in square brackets. `p.Markup()` returns a writer that reads the markup and writes the colors that the terminal supports. The `Prompt` itself writes plain text, in which a bracket is only a bracket.

::program{name="markup"}

::recording[Markup: bold, italic, colors, a background and a style of the program, then plain text]{name="markup"}

## Tags

| Tag | What it does |
| --- | --- |
| `[b]`, `[i]`, `[u]`, `[reverse]` | Bold, italic, underline and reverse |
| `[ansi-red]`, `[ansi-blue]` | One of the 16 colors of the terminal, which follow its theme |
| `[#ff8700]` | A color by its RGB value |
| `[on ansi-blue]` | A background color |
| `[warning]` | A style that the program named with `DefineStyle` |
| `[/b]`, `[/]` | Closes the tag that it names, or the last tag |

A style is a name for a set of attributes. `p.DefineStyle("warning", "bold ansi-yellow")` gives the name `warning` to bold yellow. rline has its own styles too, such as `rline-info`, `rline-error` and `rline-hint`, and a program can change them the same way.

## Plain text and markup

Write the text of a user, such as a line that `ReadLine` returned, to the `Prompt`, and not to the markup writer. Then a bracket in the text is not read as a tag. The program above writes its label with markup and the line as plain text. The prompt markers of `WithPrompt` are plain text too.

## Colors and terminals

rline learns which colors the terminal shows from `COLORTERM`, `TERM` and the variables of some terminals. `p.Palette()` returns what it found. It writes no color with `WithColor(false)`, with `NO_COLOR` set, on a dumb terminal, and when the output is not a terminal, such as a pipe or a file.
