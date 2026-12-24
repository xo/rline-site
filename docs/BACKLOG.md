# rline-site backlog

This file records the planned work for the site. Each item names the files it
touches, so that the work can start without finding the context again.

## How to refer to an item

Every item has an identifier of the form `W` followed by a number. Three rules
govern it:

1. Identifiers are append only. A new item takes the next unused number.
2. An identifier is never reused.
3. An identifier is never renumbered.

An item that is finished or abandoned keeps its heading and gains a status in
that heading, as in `## W1. Publish the site: Done`. The statuses in use are
`Done`, `Dropped` and `Superseded by Wn`. A heading with no status is open.

These numbers are separate from the `W` numbers and the backlog items of
rline. A reference to an item of rline names the repository.

## W1. Publish the site at rline.xoxo.sh: Done

The repository exists, and GitHub Pages builds it from GitHub Actions.
`.github/workflows/site.yml` publishes `dist/` from `main`, because the
variable `PAGES_ENABLED` is `true`. `public/CNAME` holds `rline.xoxo.sh`.
"Enforce HTTPS" is on since 2026-12-11. See [DEPLOY.md](DEPLOY.md).

## W2. Do the steps of the launch

[LAUNCH.md](LAUNCH.md) lists the steps outside this repository, in order.
Only the website field of rline is done.

## W3. The Terminal of rline does not say who turns LF into CR LF: Done

Found while the live demo was written. rline v0.18.0 wrote a newline as LF
alone to a `Terminal` of `WithTerminal`, which has no driver to put a CR
before it, and `examples/web/main.go` put the CR in its `Write`. rline
v0.19.0 writes CR LF to a `Terminal` (its D152), released on 2026-12-11.
`examples/web` now writes the bytes as they are, and gives `WithStderr` the
`Terminal` too, so that the bell reaches the page (its D153). The guide
`src/content/docs/guides/web-page.md` says so.

## W4. A recording of the Windows console

The page `src/content/docs/guides/windows.md` has no recording. The recorder
runs on Linux in a terminal of libghostty-vt, and cannot show `cmd.exe` or
PowerShell. rline itself records the screen of a Windows console after each
step (its D135), and v0.19.0 has that. A maintainer decides whether the
site shows a picture of it. The README of rline v0.19.0 still says that
Windows has no recorded sessions.

## W5. A smaller live demo

`public/demo/rline.wasm.gz` is about 1.8 MB, from about 7.0 MB of
WebAssembly. TinyGo builds rline for js/wasm too, and makes a smaller file.
CI has no TinyGo. Measure the size with TinyGo and with brotli, which made
about 1.3 MB on 2026-12-11, and decide whether the build of CI installs
TinyGo. The files are `scripts/prepare.mjs` and
`.github/workflows/site.yml`.

## W6. Check the cells "not documented" of the comparison

`src/content/docs/compare/index.md` was written from the documentation of
each project on 2026-12-11. Some cells say "not documented" because the
session that wrote the page could not find the fact, such as Windows for
chzyer/readline. Read each project again, fill in what its documentation
says, and change the date.

## W7. The links to the repository of the site: Done

The pages, the editor and `AGENTS.md` name `github.com/xo/rline-site`, which
did not exist when the draft was written. It exists since 2026-12-11. The
check of links of the build does not follow a link to another host, so it
did not catch this.

## W8. Read the quality and compare pages again from rline v0.19.0: Done

Found when the site moved to rline v0.19.0 on 2026-12-12, and done on
2026-12-25. `src/content/docs/project/quality.md` is written from the three
documents of v0.19.0, and links to them at that tag. In
`src/content/docs/compare/index.md`, only the version and the date of the
column of rline changed. The README of v0.19.0 still says that Windows has no
recorded sessions, and `docs/TESTING.md` of the same release describes them.
The page gives both. The main branch of rline corrects the README, so when
the site moves to the next release, change that paragraph.
