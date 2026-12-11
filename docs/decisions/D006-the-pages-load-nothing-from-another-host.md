# D6. The pages load nothing from another host

Status: Proposed.

Proposed on 2026-12-11. A page of the site loads no font, script, style,
image or analytics from another host. `scripts/check-dist.mjs` checks the
built pages, and the browser test checks the requests of each page that it
opens.

## Why

A reader of the site does not tell a third party which pages they read. The
site works when a CDN is down or blocked.

## The editor

The editor at `/admin/` is not a page that readers see. Sveltia CMS loads its
fonts from a CDN, and `scripts/prepare.mjs` copies them to `/admin/fonts/`.
What it loads beyond its own files, such as the translations of its
interface, comes from unpkg.com, and the check does not look at `/admin/`.
