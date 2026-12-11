# The plan of the site

rline-site is the site of rline, the readline library for Go, at
`https://rline.xoxo.sh`. It shows what rline does with programs that compile
and recordings that a program made, and it is written to be found by a
search engine and read by an agent.

## The pages

| Group               | Pages                                                                                                                                                               |
| ------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Home                | What rline is, the SQL recording, `go get`, the smallest program, links                                                                                             |
| Get started         | Install, a first program                                                                                                                                            |
| Guides              | History, completion, syntax highlighting, hints, multi-line input, keymaps and inputrc, colored output, reading a password, Windows consoles, running in a web page |
| Try it              | The live demo in WebAssembly                                                                                                                                        |
| Compare and migrate | Go readline libraries compared, from chzyer/readline, from peterh/liner                                                                                             |
| Project             | How rline is tested, for agents, about                                                                                                                              |

Every page is tested with rline v0.19.0. A new release of rline changes
`go.mod`, `src/lib/site.mjs`, the recordings and the pages that name the
version, in one change.

## What a page holds

- A program on a page is a folder of `examples/` that a test builds (D10).
- A behavior on a page is a recording that `cmd/record` made (D5), with its
  transcript (D12).
- A fact about rline comes from the documentation of rline v0.19.0 or from
  `go doc`. A fact about another library comes from its own documentation,
  with the version read.

## Open questions for a maintainer

1. Every decision in [decisions/](decisions/README.md) is Proposed. Which of
   them stand?
2. Is GitHub Pages the host? D13 serves the demo compressed with gzip,
   because GitHub Pages cannot set `Content-Encoding`.
3. W3 of [BACKLOG.md](BACKLOG.md): who turns LF into CR LF for a `Terminal`
   of rline? Answered: rline v0.19.0 writes CR LF (its D152), and W3 is
   Done.
4. The license file names the holder of the copyright. Is that the holder
   that the site uses?
