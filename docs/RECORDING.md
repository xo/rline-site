# Recording

A recording is an asciicast v2 file in `public/casts/`. `cmd/record` makes it
from the script of the same name in `recordings/`, and writes its transcript
to `src/data/casts/<name>.json`. Never edit a recording or a transcript by
hand (D5, D12).

## Make a recording

You need Go, bash, CMake, Zig and a C compiler, on Linux or macOS. The
recorder writes the output to a terminal of libghostty-vt, the terminal of
Ghostty as a library, through the Go module `go.mitchellh.com/libghostty`.
`scripts/record.sh` builds libghostty-vt the first time, into
`~/.cache/rline-site/libghostty/`, and then runs the recorder.

Run the script by its name, in the repository root:

```bash
bash scripts/record.sh sql
```

`bash scripts/record.sh -all` makes every recording again. Do that after a
change to `go.mod` that changes the release of rline. Review the change of
each transcript before you stage it.

## Write a script

```yaml
# What the recording shows, and the page that shows it.
title: Tab completion
size: 80x12
programs: [complete]
files:
  .inputrc: |
    set show-all-if-ambiguous on
steps:
  - type: complete
  - wait: "> "
  - keys: "sel\t"
  - sleep: 1s
  - keys: "\x04"
  - wait: "$ "
```

| Key        | What it does                                                                             |
| ---------- | ---------------------------------------------------------------------------------------- |
| `title`    | the title of the recording                                                               |
| `size`     | the size of the terminal, as `COLSxROWS`. The default is `80x20`                         |
| `programs` | the folders of `examples/` to build. Each one is on the `PATH` by the name of its folder |
| `files`    | files to write into the home directory before the recording                              |
| `steps`    | what to type, in order                                                                   |

Each step has one key, and `say` can go with `type` or `keys`:

| Step          | What it does                                                                  |
| ------------- | ----------------------------------------------------------------------------- |
| `type: TEXT`  | types the text, then Enter                                                    |
| `keys: TEXT`  | types the text with no Enter. `\t` is Tab, `\r` is Enter and `\x1b` is Escape |
| `wait: TEXT`  | waits until the terminal shows the text, for up to 20 seconds                 |
| `sleep: 1.5s` | waits, so that the reader can read                                            |
| `say: TEXT`   | what the transcript says for the step, in the place of its keys               |

Wait for the prompt of the program after each line, and end the script at
the shell prompt, `$ `.

Do not name a program `history`, `type` or another builtin of bash. bash
runs its builtin, and the program never starts.

## What the recorder does

1. It makes a new temporary directory, and uses it as the home directory and
   the working directory. `INPUTRC` names a file in it, so no inputrc file of
   yours reaches the recording.
2. It builds each program of `programs` into the folder `bin` of that
   directory, and writes `files`.
3. It starts `bash` in a pseudo-terminal of `size`, with the prompt `$ `,
   `TERM=xterm-256color` and `COLORTERM=truecolor`. Only `PATH` comes from
   your environment.
4. It types each step at a fixed speed, records what the terminal shows, and
   writes the output to the terminal of libghostty-vt.
5. It writes `public/casts/<name>.cast`, and the steps in words with the text
   of the last screen to `src/data/casts/<name>.json`.
