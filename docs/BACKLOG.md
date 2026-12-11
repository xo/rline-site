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

## W3. The Terminal of rline does not say who turns LF into CR LF

Found while the live demo was written. rline writes a newline as LF alone,
and a terminal on Unix puts a CR before it with its flag `ONLCR`. A
`Terminal` of `WithTerminal` has no driver, so each line after a newline
started in the column where the line before it ended. `examples/web/main.go`
puts the CR in its `Write`. The `convertEol` option of xterm.js does the same
only for a string, and the demo writes bytes.

This is a change to rline, which this repository does not make. Ask a
maintainer of rline whether the documentation of `Terminal` and
`WithTerminal` must say that the host turns LF into CR LF, or whether rline
must write CR LF to a `Terminal`. Then change `examples/web` and the guide
`src/content/docs/guides/web-page.md` to match.

## W4. A recording of the Windows console

The page `src/content/docs/guides/windows.md` has no recording. The recorder
runs on Linux in a terminal of libghostty-vt, and cannot show `cmd.exe` or
PowerShell. rline itself records the screen of a Windows console after each
step on its main branch (its D135), which v0.18.0 does not have. When a
release of rline has that, decide whether the site shows a picture of it.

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
