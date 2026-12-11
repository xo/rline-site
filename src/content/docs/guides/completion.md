---
title: Tab completion in a Go CLI
description: "Add Tab completion to a Go command line with rline. A completer gets the line up to the cursor and offers words, listed as readline does or in a menu."
sidebar:
  order: 2
  label: Completion
---

A completer is a function that rline calls when the user presses Tab. It gets the text of the line up to the cursor, and offers the words that fit. rline then fills in the line, as GNU readline does.

::program{name="completion"}

::recording[Completion as readline does it: Tab fills in what the names share, and a second Tab lists them]{name="completion"}

## The completer

`WithCompleter(rline.CompleterFunc(complete))` sets the completer. Its second argument is the line from its start to the cursor.

There are two ways to offer a word:

- `c.Add(word)` puts the word in the place of all that the completer got. It is the simple form, for a line that holds one word.
- `c.AddCandidate(rline.Candidate{...})` says how many bytes before the cursor to take away with `DeleteBefore`, and what to put there with `Replacement`. The program above takes the last word with `DeleteBefore` and puts the whole name in its place. `Suffix` goes after the word when it is the only one, and `Help` is a line that shows below the menu.

Both return false when rline wants no more words. A completer that walks a long list must stop then.

## The keys of readline

Without more options, Tab completes as readline does:

- The first Tab fills in the longest start that every word shares.
- A second Tab lists the words below the line, in columns. A long list stops at each full screen with `--More--`.
- When only one word fits, Tab puts it in, with its `Suffix`.

The readline variables `completion-display-width`, `print-completions-horizontally` and `page-completions` change the list. A program can set them with `p.SetVariable`, and a user can set them in an inputrc file.

## The menu

`WithCompletionMenu(true)` gives a numbered menu in place of the list. Tab fills in what the words share and opens the menu. The arrow keys, Tab and Shift-Tab move through it, a digit or Enter takes an entry, and Escape closes it.

```sh
go run ./completion -menu
```

::recording[The completion menu: Down and Enter take an entry, and a digit takes the entry with that number]{name="completion-menu"}

The [hints](/guides/hints/) of rline come from the completer too.
