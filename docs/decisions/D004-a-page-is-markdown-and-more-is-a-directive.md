# D4. A page is Markdown, and more is a directive

Status: Proposed.

Proposed on 2026-12-11. A page is a `.md` file in `src/content/docs/`, never
`.mdx`. A page imports no component. Anything that is more than Markdown is
a leaf directive on a line of its own:

- `::recording[Caption]{name="sql"}` shows a recording and its transcript.
- `::program{name="hello"}` shows the files of a program of `examples/`.
- `::demo` shows the live demo.

`src/lib/directives.mjs` turns each one into HTML for the page and into
Markdown for the twin of the page (D9). `cms/editor.js` gives each one a form
in the editor.

## Why

Sveltia CMS, at `/admin/`, opens a Markdown file and cannot open MDX. A
person can then change a page in the browser, and a save is a commit to
`main`. `TestEveryPageIsMarkdown` fails on any other file in
`src/content/docs/`.
