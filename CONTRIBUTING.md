# Contributing

## Setup

You need Node.js 22.23.4 or later, pnpm 12.23.0, and Go, the version that
`go.mod` names. The build runs the Go module `highlight/`, which colors the
code with transit (D8), and builds the live demo for WebAssembly (D13). The
recordings also need CMake, Zig and a C compiler, because
`scripts/record.sh` builds libghostty-vt for the recorder
([docs/RECORDING.md](docs/RECORDING.md)).

```bash
pnpm install
pnpm run dev
```

The site uses pnpm only. `package.json` names pnpm in `devEngines`, so npm
refuses to install the packages or to run a script. `pnpm-lock.yaml` is the
only lock file.

## Change a page

Open the page in `src/content/docs/`, or in the editor at
`http://localhost:4321/admin/`. [docs/CONTENT.md](docs/CONTENT.md) says how
a page is written, and [docs/RECORDING.md](docs/RECORDING.md) says how to add
a terminal recording.

## Report a problem

Open an issue on the repository of the site for a problem with a page. Open
an issue on `github.com/xo/rline` for a problem with rline itself.

## Before you commit

```bash
bash scripts/precommit.sh
```

The last line says whether the change passes, and the exit status is 0 only
when it passes.

## The browser test

The browser test in `test/` builds the site, serves `dist/` on localhost,
and opens it in a headless Chrome. It checks that:

- A page with no recording loads neither the player nor ghostty-web.
- Each recording shows the screen of its transcript when it loads, plays to
  its end, and shows the same screen again.
- The live demo loads nothing before its button is pressed. After it, Tab
  completes a word, a statement runs, Escape twice moves the focus out of
  the terminal, and `\q` ends the demo.
- No page loads anything from another host or logs an error.

The local check only vets it, because it needs Chrome. The workflow of
GitHub runs it. To run it yourself, run this in the repository root:

```bash
cd test
RLINE_SITE_BROWSER_TEST=1 go test -count=1 .
```

It skips when `RLINE_SITE_BROWSER_TEST` is not set, and says what went
unchecked. These variables change what it does:

| Variable              | What it does                                                     |
| --------------------- | ---------------------------------------------------------------- |
| `RLINE_SITE_CHROME`   | the path of Chrome, when it is not on the `PATH` by a usual name |
| `RLINE_SITE_NO_BUILD` | uses `dist/` as it is, with no `pnpm run build`                  |

## The image for link previews

`public/og.png` is the image that a link preview shows. Make it again after
the SQL recording or the look of the site changes. Build the site first:

```bash
pnpm run build
cd test
go run ./cmd/ogimage
```

## Rules

- One commit does one thing.
- A durable choice gets a decision in `docs/decisions/`, with the status
  Proposed until a maintainer decides it.
- Known work goes in `docs/BACKLOG.md`, with the next `W` number.

# Agent skills

The repository carries two agent skills. A skill is a set of instructions that
a coding agent loads for a task. `simple-english` sets how prose is written,
and `go-pedantry` sets how Go is written. The standing rules in
[AGENTS.md](AGENTS.md) say when to load each.

`skills-lock.json` names the source of each skill. The `skills` command, a
package of the npm registry, writes that file. It writes each skill into two
folders. Codex and the other agents read `.agents/skills/<name>`, and Claude
Code reads `.claude/skills/<name>`.

To add a skill or to update one, run this in the repository root:

```bash
pnpm dlx skills@1.7.0 add AminBlg/SimpleEnglish --skill simple-english --agent codex claude-code --copy -y
```

```bash
pnpm dlx skills@1.7.0 add oborchers/fractional-cto --skill go-pedantry --agent codex claude-code --copy -y
```

Keep `--copy`. Without it, the command writes `.claude/skills/<name>` as a
symbolic link. A Windows checkout writes a symbolic link as a text file, and
Claude Code then loads no skill and says nothing. `TestSkillsAreCopies` fails
on a link, on a missing copy, and when the two folders differ. See D1.

`.claude/settings.local.json` holds the Claude Code permissions of one person.
The root `.gitignore` ignores it.
