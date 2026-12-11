# rline-site

The site of [rline](https://github.com/xo/rline), the readline library for
Go, at [rline.xoxo.sh](https://rline.xoxo.sh).

[![Site Build][site-ci-status]][site-ci]

The site is static. [Astro](https://astro.build) and
[Starlight](https://starlight.astro.build) build it. The pages are Markdown
files in this repository. Each program that a page shows is a Go program in
`examples/`, which the tests build against the release of rline in `go.mod`.
Each recording is made by a program from a script. People can edit the pages
in the browser at `/admin/`, which is [Sveltia CMS](https://sveltiacms.app).

## Run it

You need Node.js 22.23.4 or later, pnpm 12.23.0 and Go. The build runs Go to
color the code with transit and to build the live demo. The recordings also
need CMake, Zig and a C compiler. The site uses pnpm only.

```bash
pnpm install
pnpm run dev
```

The site is at `http://localhost:4321/`, and the editor is at
`http://localhost:4321/admin/`. `pnpm run build` writes the site to `dist/`.

## Check a change

```bash
bash scripts/precommit.sh
```

Read the last line for the verdict.

## Layout

| Path                                             | What it holds                                                              |
| ------------------------------------------------ | -------------------------------------------------------------------------- |
| `src/content/docs/`                              | the pages, one Markdown file each                                          |
| `src/lib/`                                       | the Markdown plugins, such as the ones for recordings and programs         |
| `src/pages/`                                     | the Markdown twins, `/llms.txt`, `/llms-full.txt` and `/robots.txt`        |
| `src/scripts/`, `src/components/`, `src/styles/` | the player of the recordings, the live demo, the head and the look         |
| `examples/`                                      | the Go programs that the pages show, and the live demo in `examples/web`   |
| `recordings/`                                    | the scripts of the terminal recordings                                     |
| `public/casts/`, `src/data/casts/`               | the recordings and their transcripts, which `cmd/record` makes             |
| `cmd/record/`                                    | the Go program that makes the recordings                                   |
| `highlight/`                                     | the Go program that colors the code with transit                           |
| `cms/`                                           | the web editor. `scripts/prepare.mjs` makes `/admin/` from it              |
| `test/`                                          | the browser test, and the program that makes `public/og.png`               |
| `docs/`                                          | the plan, the backlog, the decisions, and how to write, record and publish |

Read `AGENTS.md` and `CONTRIBUTING.md` before you change anything.

[site-ci]: https://github.com/xo/rline-site/actions/workflows/site.yml "Site Build"
[site-ci-status]: https://github.com/xo/rline-site/actions/workflows/site.yml/badge.svg "Site Build"
