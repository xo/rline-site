# D3. Astro and Starlight build the site

Status: Proposed.

Proposed on 2026-12-11. Astro builds the site, with Starlight for the layout
of documentation: the sidebar, the search, the light and dark themes, and the
link to edit a page. The versions are those of usql-site, pinned exactly in
`package.json`, and pnpm installs them.

## Why

usql-site and chromedp-site use the same stack, so their plugins, their
player and their checks work here with few changes. Starlight builds a
search index with Pagefind, which is served from the site.
