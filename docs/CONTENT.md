# Writing a page

A page is a Markdown file in `src/content/docs/`. Its address is its path
without `.md`, with a slash at the end: `guides/history.md` is
`/guides/history/`. A page is never `.mdx`, so that the editor at `/admin/`
can open it (D4).

## The front matter

```yaml
---
title: Command history in a Go CLI
description: "A sentence of 140 to 160 characters that says what the page holds, with the words a reader searches for."
---
```

| Field                 | What it holds                                                            |
| --------------------- | ------------------------------------------------------------------------ |
| `title`               | the `h1` of the page and the start of its title tag. It must be unique   |
| `description`         | 140 to 160 characters. `scripts/check-dist.mjs` fails outside 120 to 170 |
| `head`                | only on the home page, which sets its own title tag                      |
| `template` and `hero` | only on the home page                                                    |

Quote a description that holds `: `, or YAML reads it as a mapping. Write
every description in quotes, so that nobody has to think about it.

A field is in two places: the schema in `src/content.config.ts` and the
editor fields in `cms/fields/page.yml`. Change both in the same change.

## The directives

A directive is on a line of its own, with a blank line before and after it.

| Directive                              | What it shows                                                               |
| -------------------------------------- | --------------------------------------------------------------------------- |
| `::recording[Caption]{name="sql"}`     | the recording `public/casts/sql.cast`, its caption and its transcript (D12) |
| `::program{name="hello"}`              | every Go file of `examples/hello/`, `main.go` first                         |
| `::program{name="web" file="main.go"}` | one file of a program                                                       |
| `::demo`                               | the live demo (D13)                                                         |

A directive that names a recording or a program that does not exist stops
the build.

## Code

A page holds no Go code of its own. A program goes in `examples/<name>/`,
and the page shows it with `::program` (D10). Run the program before you
write about it. A shell command goes in a block with the language `sh`. Only
a command that works with the release of rline in `go.mod` goes on a page.

## Facts

- A fact about rline comes from the documentation of the release in `go.mod`,
  or from `go doc github.com/xo/rline.Name`. Never from the main branch.
- A fact about another library names the version or the date that was read.
  A fact that was not checked is "not documented".
- No page says that a library is the best.

## Writing

Load the `simple-english` skill first. Short sentences, active voice, no
semicolons and no em dashes. State the fact, not its importance. Do not name
a maintainer. Write "the maintainer" with a date for a decision that was
made, and "a maintainer" for a rule.

## A new folder of pages

A new folder needs a group in the sidebar in `astro.config.mjs`, a group in
`src/lib/twins.ts` for `/llms.txt`, and a file in `cms/collections/`.
