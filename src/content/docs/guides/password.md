---
title: Read a password in a Go terminal program
description: "Read a password with rline. Session.Password shows nothing of what is typed, keeps nothing in the history, and returns ErrInterrupted on Ctrl-C."
sidebar:
  order: 8
  label: Reading a password
---

`p.Password(prompt)` reads a line without showing it. The program below reads a user name with the editor, and then a password.

::program{name="password"}

::recording[A password: the user name shows as it is typed, and the password does not]{name="password"}

## What Password does

- Nothing that the user types shows on the screen.
- Nothing goes into the history, and no completion, hint or highlighting runs.
- Backspace deletes the last character, Ctrl-U clears what was typed, and Enter finishes.
- It returns `io.EOF` when the user presses Ctrl-D on an empty line, and `rline.ErrInterrupted` when the user presses Ctrl-C. A program usually treats Ctrl-C as "do not ask again", and not as a failure.
- On Unix, Ctrl-Z and Ctrl-\\ do not stop or end the program while it reads a password. They go into the password as characters.
- On Unix, a signal from another program puts the echo back on before it ends the program. A program with its own handler gets that signal twice, during `Password` and during `ReadLine`. The option `rline.WithHandledSignals` names the signals that the program handles, and each of those comes once. The program must then call `p.Close` before it ends on one.

## With no terminal

When the input is not a terminal, such as a pipe, `Password` reads the line plainly. Nothing is hidden, because there is no terminal to hide it from. That is what a program that a script drives needs. A program that must not read a password from a pipe checks `p.Interactive()` first, as the program above does.

Do not print the password. The program above prints only its length.
