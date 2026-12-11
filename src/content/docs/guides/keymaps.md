---
title: Emacs and vi keys, and inputrc, in Go
description: "rline has the keys of GNU readline 8.3, Emacs by default and vi on request. It reads the inputrc file of the user, and a program can add commands of its own."
sidebar:
  order: 6
  label: Keymaps and inputrc
---

The keys of rline are those of GNU readline, and its commands behave as the commands of readline 8.3 do. rline has all 143 commands of readline, those that no key is bound to too, so an inputrc file can bind any of them. The Emacs keys are the default. `WithViMode(true)` gives the insert mode and the command mode of vi.

::program{name="keymaps"}

::recording[vi keys: Escape, b and cw change a word, and Ctrl-X u runs a command of the program]{name="keymaps"}

## The inputrc file of the user

`WithUserInputrc(true)` reads the inputrc file of the user, as readline finds it: the file that `$INPUTRC` names, or else `~/.inputrc`, or else `/etc/inputrc`. On Windows the file is `~/_inputrc`. Its bindings, macros and variables apply, and `set editing-mode vi` turns vi mode on.

`WithAppName("keymaps")` sets the name that `$if` tests in the file, so a user can write lines for your program only:

```text
$if keymaps
"\C-xd": "delete "
$endif
```

`p.Notices()` lists what rline does not support in the file, and each line that it cannot read, as `FILE: line N:` and what is wrong. The program above prints them. `WithInputrcFile` reads a file that you name in place of the file of the user. `WithInputrcLines` applies lines of your program after the file, so that they win over those of the user.

## Commands of your program

`WithCommand(name, rline.CommandFunc(...))` adds a command that a key or an inputrc file can bind by name, as `rl_add_defun` does in readline. The command gets a `*rline.Line`, with the text and the cursor, and changes the line through it: `Replace`, `Insert`, `Kill`, `Print` and more. The program above adds `upcase-line` and binds Ctrl-X u to it with an inputrc line. `New` returns `rline.ErrCommandExists` for a name that readline or rline already has.

A program can also change the keys while it runs, as the `bind` builtin of bash does:

- `p.Bind(keymap, seq, name)` binds a key sequence in a keymap, such as `emacs`, to a command.
- `p.SetVariable(name, value)` sets a variable, such as `editing-mode` to `vi`.
- `p.ParseAndBind(line)` applies one line of an inputrc file.

## The mode in the prompt

`set show-mode-in-prompt on` puts the mode in front of the prompt, as readline does: `@` in Emacs mode, and `(ins)` and `(cmd)` in the two modes of vi. The recording shows `(ins)`. The variables `emacs-mode-string`, `vi-ins-mode-string` and `vi-cmd-mode-string` change these strings.
