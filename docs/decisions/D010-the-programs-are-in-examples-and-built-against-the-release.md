# D10. The programs are in examples/, and built against the release

Status: Proposed.

Proposed on 2026-12-11. Every program that a page shows is a `main` package in
`examples/<name>/`, in the root `go.mod`. `go.mod` requires
`github.com/xo/rline v0.18.0`, the release that the pages name in
`src/lib/site.mjs`, with no `replace`. A page shows a program with
`::program` and never holds a copy. A page holds no other Go code.

## The checks

- `TestEveryProgramBuilds` builds every program for linux, darwin, windows
  and freebsd with no cgo, and the demo for js/wasm.
- `TestTheProgramsUseTheTestedVersion` fails when `go.mod` and
  `src/lib/site.mjs` name different versions, or when `go.mod` has a
  `replace`.
- `TestTheDemoHasTheSQLOfTheExample` fails when the demo and the SQL example
  differ.
- `TestHelloReadsLinesFromAPipe` runs the smallest program.

## Why

A reader copies a program from a page and expects it to build with the
release that `go get` gives. A program that the tests build cannot go stale
without a failure. A feature of the main branch of rline that no release has
is not on the site.
