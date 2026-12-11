---
title: Inline hints in a Go terminal prompt
description: "Show the rest of a command in grey after the cursor with rline hints. Right takes the hint. The hint comes from the completer, with an optional help line."
sidebar:
  order: 4
  label: Hints
---

A hint is the rest of a word, shown in grey after the cursor while the user types. rline shows one when only one completion fits what was typed. The Right arrow key takes it. The hints come from the [completer](/guides/completion/), so a program that completes can show hints with one more option.

::program{name="hints"}

::recording[Hints: con shows nect in grey, and Right takes it]{name="hints"}

## How it works

- `WithHints(true)` turns hints on.
- `WithHintDelay(d)` waits `d` before it shows a hint. The default is 400 milliseconds. The program above uses 0, so the hint shows at once.
- The hint is the rest of the only completion that fits. When more than one fits, no hint shows.
- The `Help` of the candidate shows on a row below the line.

Right takes the hint. It runs the command `rline-accept-hint`, which an inputrc file can bind to another key. Any other key goes on as usual, and the hint changes with the line. The style `rline-hint` draws the hint. Change it with `p.DefineStyle("rline-hint", "...")`.

A hint takes no `Suffix`. Tab still completes, and puts the `Suffix` after the word.
