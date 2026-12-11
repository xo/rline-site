# D8. The code has the colors of transit

Status: Proposed.

Proposed on 2026-12-11. The program `highlight/` colors the code of the
pages with the grammars of transit and its style onedark: Go with the Go
grammar, and `sh` and `bash` blocks with the grammar of bash. It colors the
Go files of `examples/` that `::program` shows too. Expressive Code draws
every other block with the theme one-dark-pro, so that every block looks the
same.

`highlight/` is a Go module of its own, so that transit stays out of the root
`go.mod`, which holds only what the programs need. Each build runs it, and
`src/data/generated/highlight.json`, its output, is not committed.
