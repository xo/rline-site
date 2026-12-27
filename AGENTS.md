# Rules for agents working on rline-site

This repository is the site of rline, the readline library for Go, at
`https://rline.xoxo.sh`. It is a static site built with Astro and Starlight.
Its pages are Markdown files in this repository. This file holds the rules
that an agent can break without noticing. The reasons are in the documents
listed below.

## Standing rules

These hold in every `xo` repository, for every coding agent (D1).

1. Stage changes for review. Commit and push only when a maintainer says so.
2. Load the `simple-english` skill before you write any text that a person
   reads: a page of the site, a document, a code comment, an error message or
   a commit message. Follow it for that text.
3. Load the `go-pedantry` skill before you write or review Go code. Follow it
   where it does not conflict with a rule in this file. A rule here wins.
4. Never put a `Claude-Session:` line, or any other claude.ai session link or ID,
   in a commit message, a pull request, an issue, a release note or a comment.

`CLAUDE.md` holds one line that imports this file, so that Claude Code and
every other agent read the same rules. Edit this file, not that one.

## Which document to read

| Task                                                             | Document                                             |
| ---------------------------------------------------------------- | ---------------------------------------------------- |
| Writing or changing a page                                       | [docs/CONTENT.md](docs/CONTENT.md)                   |
| Making a terminal recording                                      | [docs/RECORDING.md](docs/RECORDING.md)               |
| Building and publishing the site                                 | [docs/DEPLOY.md](docs/DEPLOY.md)                     |
| The steps outside the repository after the site is served        | [docs/LAUNCH.md](docs/LAUNCH.md)                     |
| The plan of the pages, and the questions open for the maintainer | [docs/PLAN.md](docs/PLAN.md)                         |
| Planned work, and how to cite it                                 | [docs/BACKLOG.md](docs/BACKLOG.md)                   |
| Why something is the way it is                                   | [docs/decisions/README.md](docs/decisions/README.md) |
| Setting up, checking a change, and the agent skills              | [CONTRIBUTING.md](CONTRIBUTING.md)                   |
| What the repository is, for a person                             | [README.md](README.md)                               |

A document that is not in this table does not exist. If you find one, either
add a row for it or delete it.

## Hard rules

1. Do not edit generated files. `public/admin/`, `public/demo/` and
   `src/data/generated/` are made by `scripts/prepare.mjs`. A file of
   `public/casts/` and of `src/data/casts/` is made by `cmd/record` from the
   script of the same name in `recordings/`. `public/og.png` is made by
   `test/cmd/ogimage`. Change the source, then make the file again.

2. A page is a `.md` file, never `.mdx`, so that the web editor can open it.
   A page imports no component. Anything that is more than Markdown is a
   directive: `::recording`, `::program` or `::demo`. A directive has a plugin
   in `src/lib/directives.mjs`, Markdown for the twin in the same file, and
   an editor component in `cms/editor.js`. Change all three in the same
   change. D4 says why.

3. A page holds no Go code of its own. A program is a folder of
   `examples/`, and a page shows it with `::program`. `go.mod` requires the
   release of rline that `src/lib/site.mjs` names, with no `replace`. Check
   every name of the API with `go doc` against that release. Never use a
   feature of the main branch of rline that no release has. D10 says why.

4. The pages load nothing from another host: no font, no script, no style,
   no image and no analytics. `scripts/check-dist.mjs` and the browser test
   check this. The web editor at `/admin/` is the one exception. D6 says why.

5. Every page has a unique title, a description of 140 to 160 characters, one
   `h1`, and a Markdown twin. Every recording has a caption and a transcript.
   The build and `scripts/check-dist.mjs` fail when one is missing. D11 says
   why.

6. A field of a page is in two places: the schema in
   `src/content.config.ts` and the editor fields in `cms/fields/page.yml` or
   `cms/collections/`. Change both in the same change. A new folder of pages
   also needs a group in the sidebar in `astro.config.mjs`, a group in
   `src/lib/twins.ts` and a file in `cms/collections/`.

7. The repository root holds four documents: `README.md`, `AGENTS.md`,
   `CLAUDE.md` and `CONTRIBUTING.md`. Every other document goes under
   `docs/`. See D1.

8. A decision that a maintainer did not make is "Proposed". Never write
   "Decided" for a decision that a maintainer did not make.

9. Backlog identifiers are append only. Never reuse a `W` number and never
   renumber one. See the rules at the top of `docs/BACKLOG.md`.

10. The site uses pnpm only. Never run npm or npx in it, and never commit
    `package-lock.json`. Versions are exact (`saveExact` in
    `pnpm-workspace.yaml`), and `pnpm-lock.yaml` is committed.

## Writing

The pages and the documents are written in plain English. Short sentences,
active voice, no semicolons, and no em dashes. State the fact rather than its
importance. No page says that a library is the best.

Do not name a maintainer in a page, a document or a comment. Write "the
maintainer" for a decision that was made, with its date, and "a maintainer"
for a rule or for something still to decide.

## The local check

```bash
bash scripts/precommit.sh
```

It runs gofmt, `go vet`, `go test`, a `go vet` of `test/`, a `go vet` and a
`go test` of `highlight/`, the tests of `src/lib/`, prettier, `astro check`,
the build, and a check of the built pages. It prints one verdict on its last
line. Read the exit status, not only the last line.

`go.mod` sits next to `node_modules`, which can hold Go files. Name the Go
packages, `./cmd/...`, `./internal/...` and `./examples/...`, and never
`./...`.

`test/` is a Go module of its own, so that chromedp stays out of the root
`go.mod`. It holds the browser test, which the local check vets and does not
run. CONTRIBUTING.md says how to run it.

`highlight/` is a Go module of its own too, so that transit stays out of the
root `go.mod` (D8). Run `go` commands for it with `go -C highlight`.

## Sibling repositories

| Repository   | What it holds                                                                     |
| ------------ | --------------------------------------------------------------------------------- |
| `xo/rline`   | The library that the site documents. `go.mod` pins its release                    |
| `xo/usql`    | The program that rline is written for                                             |
| `xo/transit` | The grammars and the style `onedark` that color the code, which `highlight/` pins |
| `usql-site`  | The site that this one is patterned on, and the source of the player              |

Do not change a sibling repository from here. If rline must change for a
page, add an item to `docs/BACKLOG.md` here and tell a maintainer.
