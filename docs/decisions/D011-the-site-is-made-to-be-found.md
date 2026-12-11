# D11. The site is made to be found

Status: Proposed.

Proposed on 2026-12-11. The site does these things so that a search engine,
a link preview and an agent can find it and read it:

1. `astro.config.mjs` sets `site` from `SITE_URL`, which defaults to
   `https://rline.xoxo.sh`. Every address ends with a slash
   (`trailingSlash: "always"`). The sitemap of Starlight holds the HTML pages
   only: no twin, recording or WebAssembly file.
2. Every page has a title of its own, the topic and then "| rline", and the
   home page has "Go readline library: rline". The titles use the words that
   Go developers search for, such as "Tab completion in a Go CLI". Every page
   has a description of 140 to 160 characters, an absolute canonical link to
   itself, `lang="en"` and one `h1`.
3. Every page has Open Graph and Twitter tags: `og:title`, `og:description`,
   `og:url`, `og:type`, `og:image` with its width, height and alt text, and
   `twitter:card` with `summary_large_image`. No account is named. The image
   is `public/og.png`, 1200 by 630 pixels, which `test/cmd/ogimage` makes from
   the last frame of the SQL recording in headless Chrome.
4. JSON-LD: `SoftwareSourceCode` on the home page, `TechArticle` on the
   guides and the migration pages, and `BreadcrumbList` on every page in the
   sidebar. No ratings, no offers and no FAQ markup.
5. `robots.txt` is served at the root of the site. It allows every crawler,
   those that train models too, and names the sitemap.
6. Every page links to its Markdown twin, and the twins stay out of the
   sitemap (D9).
7. `/llms.txt` and `/llms-full.txt` exist (D9).
8. Each recording has a caption and a transcript as text (D12).
9. The player loads only when it is needed, and the size of a recording is
   reserved (D7).
10. starlight-links-validator stops the build on a broken link, and
    `scripts/check-dist.mjs` fails on a page without its tags.

## Why allow every crawler

The site documents an open source library. A model that has read it can
answer a question about rline correctly. Blocking a crawler protects nothing
on this site.

## What is outside this repository

`docs/LAUNCH.md` lists the steps outside this repository, such as the website
field of the repository of rline and Search Console. They are not done.
