# D5. A program makes the recordings from scripts

Status: Proposed.

Proposed on 2026-12-11. Each recording is an asciicast v2 file in
`public/casts/`. `cmd/record` makes it from a script of the same name in
`recordings/`. A recording is never written by hand.

## How

`cmd/record` builds the programs that the script names from `examples/`,
starts bash in a pseudo-terminal with a home directory of its own, types the
keys of the script, and waits for the text that each step names. It writes
the output to a terminal of libghostty-vt, the terminal of Ghostty as a
library, through `go.mitchellh.com/libghostty`, and takes the last screen
from it for the transcript (D12). `scripts/record.sh` builds libghostty-vt
once and runs the recorder with the build tag `ghostty`. This is the
recorder of usql-site, with the steps for databases taken out.

## Why

A recording made by a program can be made again when rline or a program
changes. The script is the source, and it is short enough to review.
`TestEveryRecordingHasAScript` fails when a recording has no script or no
transcript.
