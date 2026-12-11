---
title: "Try rline in the browser: a live demo"
description: "A live demo of rline in the browser. The SQL example runs as WebAssembly in a terminal of ghostty-web, with Tab completion, highlighting and history."
---

This page runs the SQL example of rline in your browser. The program is Go, built for WebAssembly, and rline draws its prompt in a terminal of ghostty-web. Nothing runs on a server. Nothing loads until you press the button.

::demo

## What to type

- `sel` and Tab completes `select`. A second Tab when several words fit opens a numbered menu. Down and Enter take an entry.
- A statement ends at a semicolon. Until then, Enter starts a new row of the same statement.
- Up brings back an earlier statement, and Ctrl-R searches for one.
- Keywords, strings, numbers and comments take their colors as you type.
- `\q` or Ctrl-D ends the program. The button then starts it again.

The program prints each statement back. It runs nothing.

## An example session

```text
sql> select name, count(*) from users
...> where active = true group by name;
ran 2 row(s): select name, count(*) from users where active = true group by name;
sql> \q
```

## The keyboard

The terminal takes every key, Tab and Escape too, because rline reads them. To move the focus out of the terminal, press Escape twice within a second. The focus then goes to the line under the terminal, and Tab goes on to the rest of the page.

## How it works

The program is [examples/web](https://github.com/xo/rline-site/tree/main/examples/web), and [Run rline in a web page](/guides/web-page/) explains it. The page downloads `wasm_exec.js`, about 1.8 MB of WebAssembly compressed with gzip, and ghostty-web. A browser that cannot run it can play the recording of the same example on the [home page](/).
