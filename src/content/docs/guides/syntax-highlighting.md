---
title: Syntax highlighting in a Go terminal prompt
description: "Color the line as it is typed with an rline highlighter. The function marks byte ranges with named styles, and rline draws them again after each key."
sidebar:
  order: 3
  label: Syntax highlighting
---

A highlighter is a function that rline calls after each key. It reads the line and marks parts of it with styles. rline then draws the line with those colors. The program below colors a small command language: its commands, its strings, its numbers and its comments.

::program{name="highlighting"}

::recording[Highlighting: the command, the string, the number and the comment take their colors as they are typed]{name="highlighting"}

## The highlighter

`WithHighlighter(rline.HighlighterFunc(highlight))` sets the highlighter. It gets a `*rline.LineStyle`:

- `l.Text()` is the whole line, every row of it.
- `l.Style(pos, count, style)` marks `count` bytes from the byte offset `pos` with the style named `style`.

A part that the highlighter does not mark keeps the color of the terminal. The positions are byte offsets, not columns, so a highlighter that slices the string with the offsets of `strings` functions gets them right. `l.StyleMarkup` takes markup, such as `[b]`, for a program that already has its text in markup.

## Styles

A style is a name for a set of attributes. rline has styles for code, which a highlighter can use as they are: `keyword`, `type`, `constant`, `number`, `string` and `comment`. `p.DefineStyle(name, spec)` changes a style or adds one. The spec is written as the inside of a tag of [markup](/guides/markup/), such as `bold ansi-blue` or `#ff8700`.

The program above sets its colors with the 16 colors of the terminal, such as `ansi-blue`, so that they follow the theme of the terminal.

## Braces

rline shows the brace that matches the brace at the cursor, with the style `rline-bracematch`. When the user types an opening brace, rline puts the closing one after the cursor. `WithBraceMatching(false)` and `WithBraceInsertion(false)` turn these off. `WithMatchPairs` and `WithAutoPairs` set the pairs.

## A parser

A highlighter can use a real parser. The repository of rline has an example that colors code with [transit](https://github.com/xo/transit), a pure Go port of tree-sitter, in [`_examples/transit`](https://github.com/xo/rline/tree/main/_examples/transit).
